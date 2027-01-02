package p272

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p271"
	"unsafe"
)

func Fn41(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var W, b, X, Y, c, n, f, o, t, u, p, Z, v, w, aa, x int32
	var y, ab, ac, ad, ae, z, af, ag, ah, h, j, ai, d, A, aj, ak int32
	var al, am, an, ao, ap, q, g, B, aq, ar, as, C, at, D, au, av int32
	var E, aw, ax, k int32
	var e, F, ay, az, aA, l, G, H, I, aB, aC, aD, J, aE, aF, aG int64
	var aH, K, aI, aJ, aK, aL, aM, aN, aO, aP, L, N, O, aQ, r, P int64
	var Q, aR, aS, aT, R, aU, aV, aW, S, aX, aY, aZ, a0, a1 int64
	var a2, s, T, a3, i, a4, U, V, a5, a6, a7 float64
	W = m.G0
	b = W - 2496
	m.G0 = b
	if 33030144 <= uint32(b+432) {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, _consts[3]))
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
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = e
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	n = Fn10114(m, l1, 1)
	a = m.M
	f = c + n
	a2 = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = a2
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(F)
	if uint32(base.I32_wrap_i64(F)) < 3 {
		goto k
	}
	Fn10056(m, n)
	a = m.M
k:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	t = *(*int32)(unsafe.Add(a, uint32(c+o)))
	u = c + t
	p = int32(*(*uint8)(unsafe.Add(a, uint32(u)+48)))
	s = *(*float64)(unsafe.Add(a, uint32(u)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = base.I64_extend_i32_u(p) & 255
	if 1 < uint32((p+-1)&255) {
		goto l
	}
	T = float64(0)
	if base.F64_gt(s, T)|base.F64_lt(s, T) != 1 {
		w = o
		goto e
	}
	C = o
m:
	at = *(*int32)(unsafe.Add(a, uint32(c+C)))
	D = c + at
	au = 2
	*(*uint8)(unsafe.Add(a, uint32(D)+48)) = uint8(au)
	*(*int64)(unsafe.Add(a, uint32(D)+40)) = 0
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	E = c + av
	a7 = *(*float64)(unsafe.Add(a, uint32(E)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = a7
	S = int64(*(*uint8)(unsafe.Add(a, uint32(E)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = S
	aX = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aX
	aw = Fn10129(m, b+224, 123752, 5)
	a = m.M
	if aw == 0 {
		k = l2
		goto b
	}
	aY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aZ
	Fn10015(m, b+208)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	a0 = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a1
	m.G0 = b + 2496
	return
f:
	y = c + x
	ab = 2
	*(*uint8)(unsafe.Add(a, uint32(y)+48)) = uint8(ab)
	*(*int64)(unsafe.Add(a, uint32(y)+40)) = 4607182418800017408
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	ad = *(*int32)(unsafe.Add(a, uint32(c+ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(c+ad)))
	z = c + ae
	aA = int64(*(*uint8)(unsafe.Add(a, uint32(z)+288)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aA
	a3 = *(*float64)(unsafe.Add(a, uint32(z)+280))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a3
	af = *(*int32)(unsafe.Add(a, _consts[1]))
	ag = Fn10113(m, af+4862, n)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = base.F64_convert_i32_u(ag)
	l = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = l
	G = 4680772182291251200
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = l
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = H
	I = 7
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = l
	aB = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aB
	Fn8718(m, b+336, b+192, b+176, b+160)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aD
	J = *(*int64)(unsafe.Add(a, uint32(b)+344))
	i = *(*float64)(unsafe.Add(a, uint32(b)+336))
	h = b + 288
	j = b + 144
	ai = m.G0
	d = ai - 48
	m.G0 = d
	A = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if A == 6 {
		goto n
	}
	if A != 33 {
		goto o
	}
	aE = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aF
	Fn8721(m, d+32, d+16)
	a = m.M
	aG = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = aH
	Fn8779(m, h, d)
	a = m.M
g:
	m.G0 = d + 48
	K = *(*int64)(unsafe.Add(a, uint32(b)+296))
	if 1 < uint64(K+-1) {
		goto p
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+288))
	V = float64(0)
	if base.F64_gt(U, V)|base.F64_lt(U, V) == 1 {
		goto h
	}
i:
	Fn10017(m, 42, 243456)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aa = *(*int32)(unsafe.Add(a, uint32(c+w)))
	x = aa
	goto f
l:
	if p&255 == 0 {
		x = t
		goto f
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = az
	Z = Fn10003(m, b+240)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if Z != 0 {
		C = v
		goto m
	}
	w = v
	goto e
n:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	a4 = *(*float64)(unsafe.Add(a, uint32(j)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+base.I32_trunc_sat_f64_u(a4))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+uint32(_consts[2]))))
	*(*float64)(unsafe.Add(a, uint32(h))) = base.F64_convert_i32_u(int32(uint32(al)>>4) & 1)
	goto g
o:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	goto g
h:
	Fn9120(m, b+400, 2)
	a = m.M
	aK = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aL
	Fn10157(m, b+384, b+112, 376, 4478568)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aP
	Fn9306(m, b+336, b+96, b+80)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	L = J + -1
	if 3 < uint64(L) {
		goto c
	}
	switch base.I32_wrap_i64(L) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto q
	}
	N = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(N) {
		goto r
	}
	O = N
s:
	r = O
j:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = r
	P = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Q
	aR = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Q
	Fn9895(m, b+336, b+64, b+48, b+32, 2, b+272)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+336))
	aT = *(*int64)(unsafe.Add(a, uint32(b)+344))
	q = 2
	Fn9120(m, b+368, q)
	a = m.M
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+368))
	g = c + base.I32_trunc_sat_f64_u(a6)
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(aT)
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = a5
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 0
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(q)
	B = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[4])))
	if B != 0 {
		goto t
	}
	aq = Fn10115(m, 540352)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(aq)
	R = 72
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = R
	aU = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b))) = aW
	Fn9394(m, b+336, b+16, 2330952, b)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	k = b + 368
	goto b
p:
	if K == 0 {
		goto i
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aJ
	am = Fn10003(m, b+128)
	a = m.M
	if am == 0 {
		goto i
	}
	goto h
c:
	r = J<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto j
q:
	if base.F64_ge(i, float64(0)) == 0 {
		goto u
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto c
	}
u:
	aQ = Fn9997(m, i)
	a = m.M
	r = aQ
	goto j
r:
	O = 9221120237041090560
	goto s
t:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(B)
	k = b + 368
	goto b
}
func Fn164(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var H, b, I, J, f, e, K, L, N, O, c, P, Q, R, S, T int32
	var U, V, W, X, Y, Z int32
	var d, g, h, aa, ab, ac, ad, ae, af, ag, ah, i, j, k, ai, aj int64
	var l, ak, al, am, an, ao, n, ap, aq, o, p, ar, as, q, at, r int64
	var s, au, av, t, aw, ax, ay, az, u, aA, aB, v, w, aC, aD, x int64
	var y, aE, aF, z, A, aG, aH int64
	var B, C, aI, aJ, D, E, aK, aL, F, G float64
	H = m.G0
	b = H - 2608
	m.G0 = b
	if 33030144 <= uint32(b+560) {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(I-(b+560)) < 131073 {
		goto f
	}
	Fn8678(m, b+560)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d
	B = *(*float64)(unsafe.Add(a, uint32(l4)))
	g = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	C = *(*float64)(unsafe.Add(a, uint32(l5)))
	h = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if h != 1 {
		goto k
	}
	if g != 1 {
		goto c
	}
	if base.F64_eq(B, C) != 0 {
		goto d
	}
c:
	i = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if i == 0 {
		goto l
	}
	if i != 7 {
		goto g
	}
	aI = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(aI) != 0 {
		goto g
	}
l:
	N = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if N == 0 {
		goto m
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	ai = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	Fn10004(m, l0, b+16, b)
	a = m.M
a:
	m.G0 = b + 2608
	return
b:
	return
d:
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Z == 0 {
		goto n
	}
	z = 2
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = z
	A = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = z
	aG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aH
	Fn10004(m, l0, b+304, b+288)
	a = m.M
	goto a
k:
	f = base.I32_wrap_i64(g)
	e = base.I32_wrap_i64(h)
	if e&-129 != 67 {
		goto o
	}
	if f&-129 == 67 {
		goto p
	}
o:
	if e != f {
		goto c
	}
	if e != 4 {
		goto q
	}
	aa = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ad
	K = Fn10146(m, b+368, b+352)
	a = m.M
	if K == 0 {
		goto d
	}
	goto c
q:
	if base.I32_trunc_sat_f64_u(B) == base.I32_trunc_sat_f64_u(C) {
		goto d
	}
	goto c
p:
	ae = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ah
	L = Fn10130(m, b+336, b+320)
	a = m.M
	if L == 0 {
		goto c
	}
	goto d
g:
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	c = O + l1
	aJ = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = aJ
	l = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = l
	ak = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ak
	Fn10157(m, b+528, b+272, 112264, 2692320)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ao
	Fn9878(m, b+464, b+256, b+240)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if 1 < uint64(n+-1) {
		goto r
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+464))
	E = float64(0)
	if base.F64_gt(D, E)|base.F64_lt(D, E) == 1 {
		goto h
	}
i:
	aK = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = aK
	q = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = q
	at = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = at
	Fn10157(m, b+432, b+176, 112280, 2692392)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = r
	au = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = av
	Fn9878(m, b+512, b+160, b+144)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if t == 0 {
		goto e
	}
	if t != 7 {
		goto s
	}
	aL = *(*float64)(unsafe.Add(a, uint32(b)+512))
	if base.I32_trunc_sat_f64_u(aL) == 0 {
		goto e
	}
s:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = az
	Fn9889(m, b+416, b+128, b+112)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if 1 < uint64(u+-1) {
		goto t
	}
	F = *(*float64)(unsafe.Add(a, uint32(b)+416))
	G = float64(0)
	if base.F64_gt(F, G)|base.F64_lt(F, G) == 1 {
		goto j
	}
e:
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Y == 0 {
		goto u
	}
	x = 2
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = x
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aF
	Fn10004(m, l0, b+48, b+32)
	a = m.M
	goto a
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
h:
	S = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if S == 0 {
		goto v
	}
	o = 2
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = o
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = o
	ar = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = as
	Fn10004(m, l0, b+208, b+192)
	a = m.M
	goto a
r:
	if n == 0 {
		goto i
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aq
	R = Fn10003(m, b+224)
	a = m.M
	if R == 0 {
		goto i
	}
	goto h
v:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if X == 0 {
		goto w
	}
	v = 2
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = v
	w = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = v
	aC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aD
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
t:
	if u == 0 {
		goto e
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aB
	W = Fn10003(m, b+96)
	a = m.M
	if W == 0 {
		goto e
	}
	goto j
w:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto a
u:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
n:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto a
}
func Fn250(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var l, b, n, o, f, d, c, p, g, q, r, s, t int32
	var h, i, u, j, e, v, w, x, k, y, z, A, B, C, D int64
	var E, F, G float64
	l = m.G0
	b = l - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(n-(b+144)) < 131073 {
		goto a
	}
	Fn8678(m, b+144)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
a:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = h
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	d = Fn10114(m, l1, 2)
	a = m.M
	c = f + d
	E = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = E
	i = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(i)
	if uint32(base.I32_wrap_i64(i)) < 3 {
		goto c
	}
	Fn10056(m, d)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	g = f + p
	u = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[5]))))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = u
	F = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[6])))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = F
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	r = Fn10113(m, q+6819, d)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(r)
	j = 6
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = j
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	v = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	Fn9870(m, b+128, b+64, b+48, b+32)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+128))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = G
	k = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(k)
	if uint32(base.I32_wrap_i64(k)) < 3 {
		goto d
	}
	Fn10056(m, d)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if t == 0 {
		goto e
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2192
	return
b:
	return
e:
	C = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
	goto f
}
func Fn796(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var F, b, G, H, I, J, K, L, N, O, P, Q, w, R, S, x int32
	var g, T, e, f, U, y, c, z, V, W, X, Y int32
	var d, A, Z, aa, B, ab, ac, ad, h, ae, af, i, ag, ah, ai, aj int64
	var j, ak, al, C, am, an, ao, k, ap, aq, l, ar, as, at, au, n int64
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, D, aH, aI, aJ int64
	var aK, E, aL, aM, aN, aO, aP, aQ, aR, aS, aT int64
	var aU, o, aV, p, q, aW, r, s, aX, t, u, aY, v, aZ, a0, a1 float64
	var a2 float64
	F = m.G0
	b = F - 2448
	m.G0 = b
	if 33030144 <= uint32(b+400) {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(G-(b+400)) < 131073 {
		goto b
	}
	Fn8678(m, b+400)
	a = m.M
	H = m.ExcPending
	if H != 0 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	A = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if A == d {
		goto c
	}
	if A != 7 {
		goto h
	}
	aU = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(aU) == 0 {
		goto c
	}
h:
	Z = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aa
	Fn10157(m, b+320, b+272, 221344, 2952168)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	o = *(*float64)(unsafe.Add(a, uint32(b)+320))
	B = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if B != 0 {
		p = o
		h = B
		goto d
	}
	if base.I32_trunc_sat_f64_u(o) != 0 {
		p = o
		h = 0
		goto d
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ac
	Fn10157(m, b+384, b+256, 221344, 2952240)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+392))
	aV = *(*float64)(unsafe.Add(a, uint32(b)+384))
	p = aV
	h = ad
d:
	ae = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = af
	Fn10157(m, b+320, b+240, 221368, 2952312)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = i
	ag = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ag
	q = *(*float64)(unsafe.Add(a, uint32(b)+384))
	if i != 0 {
		j = i
		r = q
		goto e
	}
	if base.I32_trunc_sat_f64_u(q) != 0 {
		j = 0
		r = q
		goto e
	}
	ah = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ai
	Fn10157(m, b+320, b+224, 221368, 2952384)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+328))
	aW = *(*float64)(unsafe.Add(a, uint32(b)+320))
	j = aj
	r = aW
e:
	ak = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = al
	Fn10157(m, b+320, b+208, 211232, 2952456)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	s = *(*float64)(unsafe.Add(a, uint32(b)+320))
	C = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if C != 0 {
		t = s
		k = C
		goto f
	}
	if base.I32_trunc_sat_f64_u(s) != 0 {
		t = s
		k = 0
		goto f
	}
	am = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = an
	Fn10157(m, b+368, b+192, 211232, 2952528)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+376))
	aX = *(*float64)(unsafe.Add(a, uint32(b)+368))
	t = aX
	k = ao
f:
	ap = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aq
	Fn10157(m, b+320, b+176, 221392, 2952600)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = l
	ar = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ar
	u = *(*float64)(unsafe.Add(a, uint32(b)+368))
	if l != 0 {
		n = l
		v = u
		goto g
	}
	if base.I32_trunc_sat_f64_u(u) != 0 {
		n = 0
		v = u
		goto g
	}
	as = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = at
	Fn10157(m, b+352, b+160, 221392, 2952672)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+360))
	aY = *(*float64)(unsafe.Add(a, uint32(b)+352))
	n = au
	v = aY
g:
	w = b + 320
	Fn9120(m, w, 2)
	a = m.M
	av = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = av
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+320))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = aZ
	aw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ax
	Fn10157(m, w, b+144, 221424, 2952744)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ay
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+320))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = a0
	az = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aA
	Fn10157(m, b+320, b+128, 221424, 2952816)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aC
	x = 0
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	T = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	e = Fn10049(m, T, 72)
	a = m.M
	f = g + e
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e + 16
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	aD = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aE
	Fn10109(m, e, x, b+112)
	a = m.M
	aF = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aG
	Fn10109(m, e, 1, b+96)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(e)
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = D
	aH = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aJ
	Fn9309(m, b+320, b+80, b+64)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+320))
	aK = *(*int64)(unsafe.Add(a, uint32(b)+328))
	y = 5
	Fn9120(m, b+336, y)
	a = m.M
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+336))
	c = g + base.I32_trunc_sat_f64_u(a2)
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(aK)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(n)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = p
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = a1
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = r
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = t
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = v
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(y)
	z = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[8])))
	if z != 0 {
		goto i
	}
	V = Fn10115(m, 221440)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(V)
	E = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	aL = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aN
	Fn9394(m, b+320, b+48, 2199768, b+32)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
j:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if X == 0 {
		goto k
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aR
	Fn10004(m, l0, b+16, b)
	a = m.M
l:
	m.G0 = b + 2448
	return
a:
	return
c:
	Fn10017(m, 42, 96968)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(z)
	goto j
k:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aT
	goto l
}
func Fn866(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var P, b, Q, R, s, c, S, t, T, U, u, V, v, w, x, y int32
	var W, X int32
	var i, z, Y, Z, aa, ab, ac, ad, l, j, A, B, ae, af, ag, ah int64
	var k, ai, C, D, E, aj, n, F, G, ak, o, H, I, al, p, J int64
	var K, am, q, L, N, an, r, ao, ap, aq, ar, as, at, au, av, aw int64
	var ax, ay, az int64
	var aA, O, aB, aC, aD, aE, d, e, f, g, h, aF, aG float64
	P = m.G0
	b = P - 2448
	m.G0 = b
	if 33030144 <= uint32(b+400) {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(Q-(b+400)) < 131073 {
		goto c
	}
	Fn8678(m, b+400)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
c:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = i
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	c = s + l1
	aA = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = aA
	z = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = z
	Y = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Y
	Fn10157(m, b+368, b+184, 585360, 4515360)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	O = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = O
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = base.I64_extend_i32_u(t) & 255
	Z = *(*int64)(unsafe.Add(a, uint32(b)+376))
	if Z != 1 {
		goto d
	}
	if t&255 != 1 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 1
	aB = *(*float64)(unsafe.Add(a, uint32(b)+368))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_add(O, aB)
l:
	l = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if l&4294967167 != 67 {
		goto m
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	u = s + U
	aC = *(*float64)(unsafe.Add(a, uint32(u)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = aC
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = j
	A = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = A
	aD = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = aD
	B = int64(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = j
	ae = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ah = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
	Fn9876(m, b+320, b+88, b+72, b+56, b+40)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
n:
	au = *(*int64)(unsafe.Add(a, uint32(b)+344))
	if au != 1 {
		goto e
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if av != 1 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	aF = *(*float64)(unsafe.Add(a, uint32(b)+336))
	aG = *(*float64)(unsafe.Add(a, uint32(b)+320))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(aF, aG)
f:
	m.G0 = b + 2448
	return
a:
	return
d:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ad
	Fn9558(m, b+336, b+168, b+152)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto l
m:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = k
	ai = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ai
	aE = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = aE
	d = *(*float64)(unsafe.Add(a, uint32(l2)))
	e = *(*float64)(unsafe.Add(a, uint32(c)+72))
	f = *(*float64)(unsafe.Add(a, uint32(c)+56))
	g = *(*float64)(unsafe.Add(a, uint32(c)+24))
	h = *(*float64)(unsafe.Add(a, uint32(c)+8))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	C = l + -1
	if 3 < uint64(C) {
		goto b
	}
	switch base.I32_wrap_i64(C) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto o
	}
	D = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(D) {
		goto p
	}
	E = D
q:
	n = E
g:
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = n
	switch y + -1 {
	case 0:
		goto r
	default:
	case 3:
		goto s
	}
t:
	o = base.I64_extend_i32_u(y)<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
h:
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = o
	switch x + -1 {
	case 0:
		goto u
	default:
	case 3:
		goto v
	}
w:
	p = base.I64_extend_i32_u(x)<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
i:
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = p
	switch w + -1 {
	case 0:
		goto x
	default:
	case 3:
		goto y
	}
z:
	q = base.I64_extend_i32_u(w)<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
j:
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = q
	switch v + -1 {
	case 0:
		goto A
	default:
	case 3:
		goto B
	}
C:
	r = base.I64_extend_i32_u(v)<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
k:
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = r
	ao = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = at
	Fn9895(m, b+320, b+136, b+120, b+104, 5, b+200)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto n
b:
	n = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto g
o:
	if base.F64_ge(d, float64(0)) == 0 {
		goto D
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto b
	}
D:
	aj = Fn9997(m, d)
	a = m.M
	n = aj
	goto g
p:
	E = 9221120237041090560
	goto q
s:
	if base.F64_ge(h, float64(0)) == 0 {
		goto E
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto t
	}
E:
	ak = Fn9997(m, h)
	a = m.M
	o = ak
	goto h
r:
	F = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(F) {
		goto F
	}
	G = F
G:
	o = G
	goto h
F:
	G = 9221120237041090560
	goto G
v:
	if base.F64_ge(g, float64(0)) == 0 {
		goto H
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto w
	}
H:
	al = Fn9997(m, g)
	a = m.M
	p = al
	goto i
u:
	H = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(H) {
		goto I
	}
	I = H
J:
	p = I
	goto i
I:
	I = 9221120237041090560
	goto J
y:
	if base.F64_ge(f, float64(0)) == 0 {
		goto K
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto z
	}
K:
	am = Fn9997(m, f)
	a = m.M
	q = am
	goto j
x:
	J = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(J) {
		goto L
	}
	K = J
M:
	q = K
	goto j
L:
	K = 9221120237041090560
	goto M
B:
	if base.F64_ge(e, float64(0)) == 0 {
		goto N
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto C
	}
N:
	an = Fn9997(m, e)
	a = m.M
	r = an
	goto k
A:
	L = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(L) {
		goto O
	}
	N = L
P:
	r = N
	goto k
O:
	N = 9221120237041090560
	goto P
e:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = az
	Fn9558(m, l0, b+24, b+8)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn1560(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var N, b, O, P, Q, o, c, e, R, f, k, S, p, q, r, T int32
	var U, V, W, s, g, X, h, l, Y, t, u, v, Z, aa, ab, ac int32
	var ad, w, i, ae, j, n, af, x, y, z, ag, ah, ai, aj int32
	var d, ak, al, am, an, ao, ap, aq, ar, A, B, as, at, au, av, aw int64
	var ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, C, D, E, F, aI int64
	var aJ, aK, aL, aM, aN, G, H, aO, aP, aQ, aR, aS, aT, aU, aV, I int64
	var J, K, L, aW, aX, aY, aZ int64
	var a0, a1, a2, a3, a4, a5 float64
	N = m.G0
	b = N - 2512
	m.G0 = b
	if 33030144 <= uint32(b+464) {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(O-(b+464)) < 131073 {
		goto b
	}
	Fn8678(m, b+464)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	ak = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = al
	Fn9907(m, b+432, b+304)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = an
	o = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	a0 = *(*float64)(unsafe.Add(a, uint32(l1)))
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ao == 7 {
		goto g
	}
	e = o
h:
	if e == 0 {
		f = o
		goto i
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = R
i:
	if f == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[9])))
	if int32(uint32(k)>>16) != f {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	p = c + S
	q = k & 65535
	r = q << 3
	ap = int64(*(*uint8)(unsafe.Add(a, uint32(p+q+r&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ap
	a1 = *(*float64)(unsafe.Add(a, uint32(p+r+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = a1
j:
	A = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = A
	as = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = av
	Fn9870(m, b+448, b+272, b+256, b+240)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+456))
	if V == 0 {
		goto k
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = az
	Fn9166(m, b+432, b+224, 171528, b+208, 3496056, 1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aD
	s = 0
	a2 = *(*float64)(unsafe.Add(a, uint32(l1)))
	aE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aE == 7 {
		goto l
	}
	g = s
m:
	if g == 0 {
		h = s
		goto n
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = X
n:
	if h == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[10])))
	if int32(uint32(l)>>16) != h {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	t = c + Y
	u = l & 65535
	v = u << 3
	aF = int64(*(*uint8)(unsafe.Add(a, uint32(t+u+v&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aF
	a3 = *(*float64)(unsafe.Add(a, uint32(t+v+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = a3
o:
	C = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = D
	E = 2
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = E
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = C
	aI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aI
	Fn9870(m, b+384, b+176, b+160, b+144)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+440))
	if ab == 0 {
		goto p
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aN
	Fn9166(m, b+368, b+128, 127912, b+112, 3496200, 1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = G
	H = 2
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = H
	aO = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aP
	Fn9166(m, b+368, b+96, 171584, b+80, 3496272, 1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aR
	w = 0
	a4 = *(*float64)(unsafe.Add(a, uint32(l1)))
	aS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aS == 7 {
		goto q
	}
	i = w
r:
	if i == 0 {
		j = w
		goto s
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = ae
s:
	if j == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[11])))
	if int32(uint32(n)>>16) != j {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	x = c + af
	y = n & 65535
	z = y << 3
	aT = int64(*(*uint8)(unsafe.Add(a, uint32(x+y+z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aT
	a5 = *(*float64)(unsafe.Add(a, uint32(x+z+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = a5
f:
	I = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = J
	K = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = K
	L = 4682299953698045952
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = I
	aW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aX = *(*int64)(unsafe.Add(a, uint32(l1)))
	aY = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aW
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	ah = m.ExcPending
	if ah == 0 {
		m.G0 = b + 2512
		return
	}
a:
	return
g:
	e = base.I32_trunc_sat_f64_u(a0)
	goto h
c:
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ar
	Fn9162(m, b+368, b+288, 244376, 3495984)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto j
p:
	Fn10017(m, 42, 96824)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn10017(m, 42, 96824)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	g = base.I32_trunc_sat_f64_u(a2)
	goto m
d:
	aG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aH
	Fn9162(m, b+368, b+192, 305744, 3496128)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto o
q:
	i = base.I32_trunc_sat_f64_u(a4)
	goto r
e:
	aU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aV
	Fn9162(m, b+368, b+64, 245008, 3496344)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn1705(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var R, b, S, T, q, c, d, U, e, l, V, r, s, t, W, X int32
	var Y, u, f, Z, g, n, aa, v, w, x, ab, ac, y, h, ad, i int32
	var o, ae, z, A, B, af, ag, C, j, ah, k, p, ai, D, E, F int32
	var aj, ak, al, am int32
	var G, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB int64
	var aC, aD, aE, aF, aG, H, I, J, K, aH, aI, aJ, aK, aL, aM, L int64
	var N, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, O, P, aX, aY, aZ int64
	var a0, a1, a2, Q int64
	var a3, a4, a5, a6, a7, a8, a9, ba float64
	R = m.G0
	b = R - 2400
	m.G0 = b
	if 33030144 <= uint32(b+352) {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(S-(b+352)) < 131073 {
		goto b
	}
	Fn8678(m, b+352)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
b:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = G
	q = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	a3 = *(*float64)(unsafe.Add(a, uint32(l2)))
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if an == 7 {
		goto g
	}
	d = q
h:
	if d == 0 {
		e = q
		goto i
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = U
i:
	if e == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[12])))
	if int32(uint32(l)>>16) != e {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	r = c + V
	s = l & 65535
	t = s << 3
	ao = int64(*(*uint8)(unsafe.Add(a, uint32(r+s+t&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ao
	a4 = *(*float64)(unsafe.Add(a, uint32(r+t+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = a4
j:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = au
	Fn10157(m, b+304, b+240, 132312, 3825744)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	az = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ax
	Fn9870(m, b+336, b+224, b+208, b+192)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aC
	u = 0
	a5 = *(*float64)(unsafe.Add(a, uint32(l2)))
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aD == 7 {
		goto k
	}
	f = u
l:
	if f == 0 {
		g = u
		goto m
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = Z
m:
	if g == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[13])))
	if int32(uint32(n)>>16) != g {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	v = c + aa
	w = n & 65535
	x = w << 3
	aE = int64(*(*uint8)(unsafe.Add(a, uint32(v+w+x&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aE
	a6 = *(*float64)(unsafe.Add(a, uint32(v+x+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = a6
n:
	H = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = I
	J = 4633359591634108416
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = J
	K = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = H
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aH
	Fn9870(m, b+288, b+160, b+144, b+128)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	y = 0
	a7 = *(*float64)(unsafe.Add(a, uint32(l2)))
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aJ == 7 {
		goto o
	}
	h = y
p:
	if h == 0 {
		i = y
		goto q
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = ad
q:
	if i == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[14])))
	if int32(uint32(o)>>16) != i {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	z = c + ae
	A = o & 65535
	B = A << 3
	aK = int64(*(*uint8)(unsafe.Add(a, uint32(z+A+B&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aK
	a8 = *(*float64)(unsafe.Add(a, uint32(z+B+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = a8
r:
	L = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = L
	aN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aO
	Fn9881(m, b+288, b+96, b+80)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	C = 0
	a9 = *(*float64)(unsafe.Add(a, uint32(l2)))
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aP == 7 {
		goto s
	}
	j = C
t:
	if j == 0 {
		k = C
		goto u
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = ah
u:
	if k == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[15])))
	if int32(uint32(p)>>16) != k {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	D = c + ai
	E = p & 65535
	F = E << 3
	aQ = int64(*(*uint8)(unsafe.Add(a, uint32(D+E+F&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aQ
	ba = *(*float64)(unsafe.Add(a, uint32(D+F+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = ba
v:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aW
	Fn10157(m, b+288, b+48, 127048, 3826032)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = P
	aX = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aZ
	Fn9870(m, b+288, b+32, b+16, b)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if am == 0 {
		goto w
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a2
x:
	m.G0 = b + 2400
	return
a:
	return
g:
	d = base.I32_trunc_sat_f64_u(a3)
	goto h
c:
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aq
	Fn9162(m, b+336, b+256, 443768, 3825672)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto j
k:
	f = base.I32_trunc_sat_f64_u(a5)
	goto l
d:
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aG
	Fn9162(m, b+288, b+176, 444056, 3825816)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto n
o:
	h = base.I32_trunc_sat_f64_u(a7)
	goto p
e:
	aL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aM
	Fn9162(m, b+288, b+112, 444040, 3825888)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto r
s:
	j = base.I32_trunc_sat_f64_u(a9)
	goto t
f:
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aS
	Fn9162(m, b+288, b+64, 443768, 3825960)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto v
w:
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(l0))) = Q
	goto x
}
func Fn1732(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var F, b, G, H, i, e, I, J, o, l, p, q, f, K, r, L int32
	var N, O, P, Q, g, j, R, d, s, S, T, U, V, W, X, Y int32
	var Z, aa int32
	var c, ab, ac, ad, ae, af, ag, t, ah, ai, aj, u, ak, al, am, an int64
	var ao, ap, aq, k, ar, as, at, au, av, aw, ax, ay, v, az, aA, aB int64
	var aC, w, aD, aE, aF, aG, aH, aI, aJ, aK, x, y, z, aL, n, A int64
	var B, aM, aN, aO, aP, aQ, aR, aS, aT int64
	var aU, aV, aW, aX, C, aY, aZ, h, a0, D, E float64
	F = m.G0
	b = F - 2624
	m.G0 = b
	if 33030144 <= uint32(b+576) {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(G-(b+576)) < 131073 {
		goto c
	}
	Fn8678(m, b+576)
	a = m.M
	H = m.ExcPending
	if H != 0 {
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
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	e = i + l1
	aU = *(*float64)(unsafe.Add(a, uint32(e)+2392))
	ab = int64(*(*uint8)(unsafe.Add(a, uint32(e)+2400)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = aU
	aV = *(*float64)(unsafe.Add(a, uint32(e)+1608))
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ac
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = aV
	ad = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ae
	Fn8719(m, b+416, b+344)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	aW = *(*float64)(unsafe.Add(a, uint32(b)+416))
	if base.F64_eq(aW, float64(0)) != 0 {
		goto h
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+8)))
	aX = *(*float64)(unsafe.Add(a, uint32(l4)))
	C = aX
	p = J
i:
	q = 2
	Fn9120(m, b+528, q)
	a = m.M
	aY = *(*float64)(unsafe.Add(a, uint32(b)+528))
	f = i + base.I32_trunc_sat_f64_u(aY)
	K = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(K)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(p)
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = C
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4685220531459325952
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(q)
	r = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[16])))
	if r != 0 {
		goto j
	}
	L = Fn10115(m, 724592)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(L)
	t = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = t
	ah = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aj
	Fn9394(m, b+416, b+312, 2480352, b+296)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
k:
	aZ = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[17])))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = aZ
	u = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[18]))))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = u
	ak = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ak
	Fn10157(m, b+496, b+280, 721384, 5492328)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aq
	Fn9870(m, b+480, b+264, b+248, b+232)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = k
	ar = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aw
	Fn9876(m, b+416, b+216, b+200, b+184, b+168)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ay
	v = *(*int64)(unsafe.Add(a, uint32(b)+424))
	h = *(*float64)(unsafe.Add(a, uint32(b)+416))
	g = b + 368
	j = b + 152
	R = m.G0
	d = R - 48
	m.G0 = d
	s = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if s == 6 {
		goto l
	}
	if s != 33 {
		goto m
	}
	az = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aA
	Fn8721(m, d+32, d+16)
	a = m.M
	aB = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = aC
	Fn8779(m, g, d)
	a = m.M
d:
	m.G0 = d + 48
	w = *(*int64)(unsafe.Add(a, uint32(b)+376))
	if 1 < uint64(w+-1) {
		goto n
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+368))
	E = float64(0)
	if base.F64_gt(D, E)|base.F64_lt(D, E) == 1 {
		goto e
	}
f:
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
h:
	o = 0
	l = Fn10106(m, o, 2)
	a = m.M
	af = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ag
	Fn10109(m, l, o, b+328)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i+l))) = 1
	C = base.F64_convert_i32_u(l)
	p = 72
	goto i
j:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(r)
	goto k
l:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	a0 = *(*float64)(unsafe.Add(a, uint32(j)))
	T = *(*int32)(unsafe.Add(a, uint32(S+base.I32_trunc_sat_f64_u(a0))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[2]))))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(int32(uint32(U)>>4) & 1)
	goto d
m:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	goto d
e:
	Fn9120(m, b+464, 4)
	a = m.M
	aF = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aG
	Fn10157(m, b+448, b+120, 376, 5492400)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aK
	Fn9306(m, b+416, b+104, b+88)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	x = v + -1
	if 3 < uint64(x) {
		goto b
	}
	switch base.I32_wrap_i64(x) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto o
	}
	y = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(y) {
		goto p
	}
	z = y
q:
	n = z
g:
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = n
	A = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = B
	aM = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = B
	Fn9895(m, b+432, b+72, b+56, b+40, 1, b+360)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Z == 0 {
		goto r
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aR
	Fn10004(m, l0, b+24, b+8)
	a = m.M
s:
	m.G0 = b + 2624
	return
n:
	if w == 0 {
		goto f
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aE
	V = Fn10003(m, b+136)
	a = m.M
	if V == 0 {
		goto f
	}
	goto e
b:
	n = v<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto g
o:
	if base.F64_ge(h, float64(0)) == 0 {
		goto t
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto b
	}
t:
	aL = Fn9997(m, h)
	a = m.M
	n = aL
	goto g
p:
	z = 9221120237041090560
	goto q
r:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aT
	goto s
}
func Fn1758(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var z, b, A, B, i, C, D, j, f, E, F, G, H, I, J, K int32
	var k, g, L, N, O, P, Q, R int32
	var e, c, S, T, l, n, U, V, W, X, Y, Z, aa, ab, ac, ad int64
	var o, p, ae, af, ag, ah, ai, aj, ak, al, h, am, q, an, ao, ap int64
	var aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int64
	var aG, r, s, aH, aI, t, u, aJ, aK int64
	var d, v, w, x, y float64
	_ = C
	z = m.G0
	b = z - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(A-(b+448)) < 131073 {
		goto i
	}
	Fn8678(m, b+448)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
i:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = e
	d = *(*float64)(unsafe.Add(a, uint32(l6)))
	c = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if c != 1 {
		goto k
	}
	if base.F64_eq(d, float64(6)) != 0 {
		goto e
	}
	if base.F64_eq(d, float64(7)) != 0 {
		goto e
	}
l:
	if base.F64_eq(d, float64(10)) != 0 {
		goto j
	}
a:
	av = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aA
	Fn1757(m, b+432, l1, b+64, b+48, b+32, float64(2))
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if P == 0 {
		goto m
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aE
	Fn10004(m, l0, b+16, b)
	a = m.M
c:
	m.G0 = b + 2496
	return
b:
	return
f:
	R = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if R == 0 {
		goto n
	}
	t = 2
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = t
	u = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = t
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aK
	Fn10004(m, l0, b+272, b+256)
	a = m.M
	goto c
g:
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Q == 0 {
		goto o
	}
	r = 2
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = r
	s = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = r
	aH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aI
	Fn10004(m, l0, b+96, b+80)
	a = m.M
	goto c
j:
	ac = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ad
	Fn10157(m, b+384, b+240, 131160, 3792624)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = o
	H = Fn10129(m, b+224, 127632, 1)
	a = m.M
	if H != 0 {
		goto p
	}
	ae = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = af
	Fn10157(m, b+416, b+208, 131160, 3792696)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ah
	J = Fn10129(m, b+192, 127624, 1)
	a = m.M
	if J == 0 {
		goto a
	}
p:
	ai = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = al
	Fn10157(m, b+384, b+176, 127160, 3792768)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = h
	am = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = am
	x = *(*float64)(unsafe.Add(a, uint32(l4)))
	y = *(*float64)(unsafe.Add(a, uint32(b)+416))
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if q != 1 {
		goto q
	}
	if h != 1 {
		goto a
	}
	if base.F64_eq(x, y) != 0 {
		goto g
	}
	goto a
h:
	if base.I32_wrap_i64(c) != 1 {
		goto a
	}
	if base.I32_trunc_sat_f64_u(d) != 10 {
		goto a
	}
	goto j
e:
	S = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = T
	Fn10157(m, b+432, b+352, 127160, 3792552)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	l = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	v = *(*float64)(unsafe.Add(a, uint32(l4)))
	w = *(*float64)(unsafe.Add(a, uint32(b)+432))
	n = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if n != 1 {
		goto r
	}
	if l != 1 {
		goto d
	}
	if base.F64_eq(w, v) != 0 {
		goto f
	}
d:
	if c != 1 {
		goto h
	}
	goto l
k:
	i = base.I32_trunc_sat_f64_u(d)
	C = base.B2i32(base.I32_wrap_i64(c) != 1)
	if base.I32_wrap_i64(c) != 1 {
		goto s
	}
	if i == 6 {
		goto e
	}
s:
	if base.I32_wrap_i64(c) != 1 {
		goto h
	}
	if i != 7 {
		goto h
	}
	goto e
r:
	j = base.I32_wrap_i64(l)
	f = base.I32_wrap_i64(n)
	if f&-129 != 67 {
		goto t
	}
	if j&-129 == 67 {
		goto u
	}
t:
	if f != j {
		goto d
	}
	if f != 4 {
		goto v
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = X
	E = Fn10146(m, b+336, b+320)
	a = m.M
	if E == 0 {
		goto f
	}
	goto d
v:
	if base.I32_trunc_sat_f64_u(w) == base.I32_trunc_sat_f64_u(v) {
		goto f
	}
	goto d
u:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ab
	F = Fn10130(m, b+304, b+288)
	a = m.M
	if F == 0 {
		goto d
	}
	goto f
q:
	k = base.I32_wrap_i64(h)
	g = base.I32_wrap_i64(q)
	if g&-129 != 67 {
		goto w
	}
	if k&-129 == 67 {
		goto x
	}
w:
	if g != k {
		goto a
	}
	if g != 4 {
		goto y
	}
	an = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aq
	L = Fn10146(m, b+160, b+144)
	a = m.M
	if L == 0 {
		goto g
	}
	goto a
y:
	if base.I32_trunc_sat_f64_u(x) == base.I32_trunc_sat_f64_u(y) {
		goto g
	}
	goto a
x:
	ar = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = au
	N = Fn10130(m, b+128, b+112)
	a = m.M
	if N == 0 {
		goto a
	}
	goto g
m:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aG
	goto c
o:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto c
n:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto c
}
func Fn2267(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var S, b, T, U, v, c, g, V, h, q, W, w, x, y, X, Y int32
	var z, i, Z, j, r, aa, A, B, C, ab, ac, ad, ae, D, af, E int32
	var k, ag, l, s, ah, F, G, H, ai, I, aj, ak, al int32
	var n, am, an, ao, ap, t, aq, ar, as, d, at, au, av, aw, J, ax int64
	var K, ay, az, L, N, O, aA, aB, P, aC, aD, aE, aF, aG, aH, aI int64
	var aJ, aK, aL, aM, u, Q, e, R, aN, aO, aP, o int64
	var aQ, aR, aS, f, aT, aU, aV, aW, aX, p float64
	S = m.G0
	b = S - 2416
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(T-(b+368)) < 131073 {
		goto c
	}
	Fn8678(m, b+368)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
c:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = n
	v = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	aQ = *(*float64)(unsafe.Add(a, uint32(l1)))
	am = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if am == 7 {
		goto i
	}
	g = v
j:
	if g == 0 {
		h = v
		goto k
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = V
k:
	if h == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[19])))
	if int32(uint32(q)>>16) != h {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	w = c + W
	x = q & 65535
	y = x << 3
	an = int64(*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = an
	aR = *(*float64)(unsafe.Add(a, uint32(w+y+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = aR
l:
	t = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = t
	aq = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aq
	if t == 0 {
		goto e
	}
	if t != 7 {
		goto m
	}
	aS = *(*float64)(unsafe.Add(a, uint32(b)+352))
	if base.I32_trunc_sat_f64_u(aS) == 0 {
		goto e
	}
m:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = as
	Fn10157(m, b+304, b+208, 97528, 3246432)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	f = *(*float64)(unsafe.Add(a, uint32(b)+304))
	d = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if d != 1 {
		goto n
	}
	if base.F64_eq(f, float64(51)) != 0 {
		goto f
	}
	o = d
	p = f
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*float64)(unsafe.Add(a, uint32(l0))) = p
	m.G0 = b + 2416
	return
a:
	return
i:
	g = base.I32_trunc_sat_f64_u(aQ)
	goto j
d:
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ap
	Fn9162(m, b+304, b+224, 245536, 3246360)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto l
o:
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
	Fn10017(m, 42, 96968)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	z = 0
	aT = *(*float64)(unsafe.Add(a, uint32(l1)))
	at = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if at == 7 {
		goto p
	}
	i = z
q:
	if i == 0 {
		j = z
		goto r
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = Z
r:
	if j == 0 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[20])))
	if int32(uint32(r)>>16) != j {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	A = c + aa
	B = r & 65535
	C = B << 3
	au = int64(*(*uint8)(unsafe.Add(a, uint32(A+B+C&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = au
	aU = *(*float64)(unsafe.Add(a, uint32(A+C+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = aU
s:
	J = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = J
	ax = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ax
	if base.I32_wrap_i64(J) == 0 {
		goto o
	}
	K = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = K
	ay = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = az
	L = 4683347788279316480
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = K
	Fn9303(m, b+336, b+176, b+160, 1558171334)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+344))
	if base.I32_wrap_i64(N) != 4 {
		goto t
	}
	O = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = O
	aA = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aB
	P = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = O
	Fn9070(m, b+320, 1, b+128, b+112)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
u:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aH
	Fn9166(m, b+304, b+96, 125312, b+80, 3246576, 1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	E = 0
	aW = *(*float64)(unsafe.Add(a, uint32(l1)))
	aI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aI == 7 {
		goto v
	}
	k = E
w:
	if k == 0 {
		l = E
		goto x
	}
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = ag
x:
	if l == 0 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[21])))
	if int32(uint32(s)>>16) != l {
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	F = c + ah
	G = s & 65535
	H = G << 3
	aJ = int64(*(*uint8)(unsafe.Add(a, uint32(F+G+H&524224))))
	I = F + H + s&65528 + 8
	u = aJ
y:
	aX = *(*float64)(unsafe.Add(a, uint32(I)))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = u
	Q = 4631811479262199808
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = Q
	e = 1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	R = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	aN = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aO
	Fn9876(m, b+304, b+48, b+32, b+16, b)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	o = e
	p = float64(47)
	goto b
n:
	if base.I32_wrap_i64(d) != 1 {
		o = d
		p = f
		goto b
	}
	if base.I32_trunc_sat_f64_u(f) != 51 {
		o = d
		p = f
		goto b
	}
	goto f
p:
	i = base.I32_trunc_sat_f64_u(aT)
	goto q
g:
	av = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aw
	Fn9162(m, b+304, b+192, 245536, 3246504)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto s
t:
	if N == 1 {
		D = b + 336
		goto z
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aD
	Fn9067(m, b+304, b+144)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	D = b + 304
z:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 1
	aV = *(*float64)(unsafe.Add(a, uint32(D)))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_add(aV, float64(-2))
	goto u
v:
	k = base.I32_trunc_sat_f64_u(aW)
	goto w
h:
	aK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aL
	Fn9162(m, b+304, b+64, 265416, 3246648)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+312))
	I = b + 304
	u = aM
	goto y
}
func Fn2274(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var P, b, Q, R, S, T, U, V, W, r, d, e, X, f, l, Y int32
	var s, t, u, Z, aa, c, v, g, ab, h, n, ac, w, x, y, ad int32
	var ae, z, i, af, j, o, ag, A, B, C, ah, ai, aj, ak int32
	var k, al, am, D, an, ao, ap, aq, E, ar, as, at, au, av, aw, ax int64
	var ay, p, q, F, G, az, aA, aB, aC, aD, aE, H, I, aF, aG, aH int64
	var aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX int64
	var aY, aZ, a0, J int64
	var K, L, N, O, a1, a2, a3, a4, a5, a6 float64
	P = m.G0
	b = P - 2432
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(Q-(b+384)) < 131073 {
		goto c
	}
	Fn8678(m, b+384)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
c:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = k
	al = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = am
	Fn10157(m, b+368, b+256, 135528, 3840000)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+376))
	if 1 < uint64(D+-1) {
		goto j
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+368))
	L = float64(0)
	if base.F64_gt(K, L)|base.F64_lt(K, L) == 1 {
		goto d
	}
b:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ak == 0 {
		goto k
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a0
l:
	m.G0 = b + 2432
	return
a:
	return
d:
	ap = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aq
	Fn10157(m, b+352, b+224, 127960, 3840072)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+360))
	if 1 < uint64(E+-1) {
		goto m
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+352))
	O = float64(0)
	if base.F64_gt(N, O)|base.F64_lt(N, O) == 1 {
		goto e
	}
f:
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = au
	r = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	a1 = *(*float64)(unsafe.Add(a, uint32(l2)))
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if av == 7 {
		goto n
	}
	e = r
o:
	if e == 0 {
		f = r
		goto p
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = X
p:
	if f == 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[22])))
	if int32(uint32(l)>>16) != f {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	s = d + Y
	t = l & 65535
	u = t << 3
	aw = int64(*(*uint8)(unsafe.Add(a, uint32(s+t+u&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aw
	a2 = *(*float64)(unsafe.Add(a, uint32(s+u+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = a2
q:
	p = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = p
	F = 4633359591634108416
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = F
	G = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = q
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = F
	Fn9870(m, b+288, b+176, b+160, b+144)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	c = d
r:
	v = 0
	a3 = *(*float64)(unsafe.Add(a, uint32(l2)))
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aB == 7 {
		goto s
	}
	g = v
t:
	if g == 0 {
		h = v
		goto u
	}
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = ab
u:
	if h == 0 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[23])))
	if int32(uint32(n)>>16) != h {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	w = c + ac
	x = n & 65535
	y = x << 3
	aC = int64(*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aC
	a4 = *(*float64)(unsafe.Add(a, uint32(w+y+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = a4
v:
	H = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = H
	aF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aG
	Fn9881(m, b+288, b+112, b+96)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aI
	z = 0
	a5 = *(*float64)(unsafe.Add(a, uint32(l2)))
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aJ == 7 {
		goto w
	}
	i = z
x:
	if i == 0 {
		j = z
		goto y
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = af
y:
	if j == 0 {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[24])))
	if int32(uint32(o)>>16) != j {
		goto i
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	A = c + ag
	B = o & 65535
	C = B << 3
	aK = int64(*(*uint8)(unsafe.Add(a, uint32(A+B+C&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aK
	a6 = *(*float64)(unsafe.Add(a, uint32(A+C+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = a6
z:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aQ
	Fn10157(m, b+304, b+64, 135528, 3840360)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aU = *(*int64)(unsafe.Add(a, uint32(l2)))
	aV = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aT
	aX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aY
	Fn9876(m, b+288, b+48, b+32, b+16, b)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
j:
	if D == 0 {
		goto b
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ao
	T = Fn10003(m, b+240)
	a = m.M
	if T == 0 {
		goto b
	}
	goto d
e:
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	c = W
	goto r
m:
	if E == 0 {
		goto f
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = as
	V = Fn10003(m, b+208)
	a = m.M
	if V == 0 {
		goto f
	}
	goto e
n:
	e = base.I32_trunc_sat_f64_u(a1)
	goto o
g:
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ay
	Fn9162(m, b+288, b+192, 444056, 3840144)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto q
s:
	g = base.I32_trunc_sat_f64_u(a3)
	goto t
h:
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aE
	Fn9162(m, b+288, b+128, 444040, 3840216)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto v
w:
	i = base.I32_trunc_sat_f64_u(a5)
	goto x
i:
	aL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aM
	Fn9162(m, b+288, b+80, 443768, 3840288)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto z
k:
	J = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
	goto l
}
func Fn2420(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var S, b, T, U, v, c, g, V, h, q, W, w, x, y, X, Y int32
	var z, i, Z, j, r, aa, A, B, C, ab, ac, ad, ae, D, af, E int32
	var k, ag, l, s, ah, F, G, H, ai, I, aj, ak, al int32
	var n, am, an, ao, ap, t, aq, ar, as, d, at, au, av, aw, J, ax int64
	var K, ay, az, L, N, O, aA, aB, P, aC, aD, aE, aF, aG, aH, aI int64
	var aJ, aK, aL, aM, u, Q, e, R, aN, aO, aP, o int64
	var aQ, aR, aS, f, aT, aU, aV, aW, aX, p float64
	S = m.G0
	b = S - 2416
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(T-(b+368)) < 131073 {
		goto c
	}
	Fn8678(m, b+368)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
c:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = n
	v = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	aQ = *(*float64)(unsafe.Add(a, uint32(l1)))
	am = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if am == 7 {
		goto i
	}
	g = v
j:
	if g == 0 {
		h = v
		goto k
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = V
k:
	if h == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[25])))
	if int32(uint32(q)>>16) != h {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	w = c + W
	x = q & 65535
	y = x << 3
	an = int64(*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = an
	aR = *(*float64)(unsafe.Add(a, uint32(w+y+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = aR
l:
	t = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = t
	aq = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aq
	if t == 0 {
		goto e
	}
	if t != 7 {
		goto m
	}
	aS = *(*float64)(unsafe.Add(a, uint32(b)+352))
	if base.I32_trunc_sat_f64_u(aS) == 0 {
		goto e
	}
m:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = as
	Fn10157(m, b+304, b+208, 97528, 3613488)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	f = *(*float64)(unsafe.Add(a, uint32(b)+304))
	d = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if d != 1 {
		goto n
	}
	if base.F64_eq(f, float64(51)) != 0 {
		goto f
	}
	o = d
	p = f
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*float64)(unsafe.Add(a, uint32(l0))) = p
	m.G0 = b + 2416
	return
a:
	return
i:
	g = base.I32_trunc_sat_f64_u(aQ)
	goto j
d:
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ap
	Fn9162(m, b+304, b+224, 245536, 3613416)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto l
o:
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
	Fn10017(m, 42, 96968)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	z = 0
	aT = *(*float64)(unsafe.Add(a, uint32(l1)))
	at = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if at == 7 {
		goto p
	}
	i = z
q:
	if i == 0 {
		j = z
		goto r
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = Z
r:
	if j == 0 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[26])))
	if int32(uint32(r)>>16) != j {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	A = c + aa
	B = r & 65535
	C = B << 3
	au = int64(*(*uint8)(unsafe.Add(a, uint32(A+B+C&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = au
	aU = *(*float64)(unsafe.Add(a, uint32(A+C+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = aU
s:
	J = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = J
	ax = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ax
	if base.I32_wrap_i64(J) == 0 {
		goto o
	}
	K = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = K
	ay = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = az
	L = 4683347788279316480
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = K
	Fn9303(m, b+336, b+176, b+160, 1558171334)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+344))
	if base.I32_wrap_i64(N) != 4 {
		goto t
	}
	O = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = O
	aA = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aB
	P = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = O
	Fn9070(m, b+320, 1, b+128, b+112)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
u:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aH
	Fn9166(m, b+304, b+96, 125312, b+80, 3613632, 1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	E = 0
	aW = *(*float64)(unsafe.Add(a, uint32(l1)))
	aI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aI == 7 {
		goto v
	}
	k = E
w:
	if k == 0 {
		l = E
		goto x
	}
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = ag
x:
	if l == 0 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[27])))
	if int32(uint32(s)>>16) != l {
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	F = c + ah
	G = s & 65535
	H = G << 3
	aJ = int64(*(*uint8)(unsafe.Add(a, uint32(F+G+H&524224))))
	I = F + H + s&65528 + 8
	u = aJ
y:
	aX = *(*float64)(unsafe.Add(a, uint32(I)))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = u
	Q = 4631811479262199808
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = Q
	e = 1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	R = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	aN = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aO
	Fn9876(m, b+304, b+48, b+32, b+16, b)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	o = e
	p = float64(47)
	goto b
n:
	if base.I32_wrap_i64(d) != 1 {
		o = d
		p = f
		goto b
	}
	if base.I32_trunc_sat_f64_u(f) != 51 {
		o = d
		p = f
		goto b
	}
	goto f
p:
	i = base.I32_trunc_sat_f64_u(aT)
	goto q
g:
	av = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aw
	Fn9162(m, b+304, b+192, 245536, 3613560)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto s
t:
	if N == 1 {
		D = b + 336
		goto z
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aD
	Fn9067(m, b+304, b+144)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	D = b + 304
z:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 1
	aV = *(*float64)(unsafe.Add(a, uint32(D)))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_add(aV, float64(-2))
	goto u
v:
	k = base.I32_trunc_sat_f64_u(aW)
	goto w
h:
	aK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aL
	Fn9162(m, b+304, b+64, 265416, 3613704)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+312))
	I = b + 304
	u = aM
	goto y
}
func Fn2597(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var J, b, K, L, N, l, O, P, Q, h, n, o, R, p, i, S int32
	var T, e, U, q, j, V, W, d, X int32
	var c, r, Y, Z, aa, ab, ac, ad, ae, s, af, ag, t, u, ah, ai int64
	var f, aj, ak, v, w, al, am, an, ao, ap, aq, ar, as, at, au, x int64
	var y, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int64
	var aK int64
	var aL, z, A, g, k, B, C, D, E, F, G, H, I float64
	J = m.G0
	b = J - 2480
	m.G0 = b
	if 33030144 <= uint32(b+432) {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(K-(b+432)) < 131073 {
		goto e
	}
	Fn8678(m, b+432)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	l = N + l1
	aL = *(*float64)(unsafe.Add(a, uint32(l)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	r = int64(*(*uint8)(unsafe.Add(a, uint32(l)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = r
	Y = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	Z = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ae
	Fn9933(m, b+352, b+304, b+288, b+272, b+256, b+240)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+360))
	if 1 < uint64(s+-1) {
		goto l
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+352))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) == 1 {
		goto f
	}
g:
	g = *(*float64)(unsafe.Add(a, uint32(l6)))
	f = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if f != 1 {
		goto m
	}
	h = base.F64_eq(g, float64(219))
h:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 2
	k = base.F64_convert_i32_u(h)
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = k
	B = float64(0)
	if base.F64_gt(k, B)|base.F64_lt(k, B) != 0 {
		goto n
	}
	if f != 1 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 2
	n = base.F64_eq(g, float64(161))
	if n != 0 {
		goto p
	}
	C = float64(0)
q:
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = C
	if n != 0 {
		goto i
	}
j:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aE
n:
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if X == 0 {
		goto r
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aI
	Fn10004(m, l0, b+16, b)
	a = m.M
c:
	m.G0 = b + 2480
	return
b:
	return
f:
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Q == 0 {
		goto s
	}
	t = 2
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = t
	u = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = t
	ah = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ai
	Fn10004(m, l0, b+208, b+192)
	a = m.M
	goto c
l:
	if s == 0 {
		goto g
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ag
	P = Fn10003(m, b+224)
	a = m.M
	if P == 0 {
		goto g
	}
	goto f
s:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto c
m:
	if base.I32_wrap_i64(f) != 1 {
		h = 0
		goto h
	}
	h = base.B2i32(base.I32_trunc_sat_f64_u(g) == 219)
	goto h
k:
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = I
	goto j
i:
	aj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ak
	Fn10157(m, b+384, b+176, 172760, 3793560)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	v = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	E = *(*float64)(unsafe.Add(a, uint32(l4)))
	F = *(*float64)(unsafe.Add(a, uint32(b)+384))
	w = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if w != 1 {
		goto t
	}
	e = base.B2i32(v == 1) & base.F64_eq(F, E)
d:
	if e != 0 {
		d = e
		goto a
	}
u:
	at = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = au
	Fn10157(m, b+368, b+96, 172776, 3793632)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	x = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	G = *(*float64)(unsafe.Add(a, uint32(l4)))
	H = *(*float64)(unsafe.Add(a, uint32(b)+368))
	y = *(*int64)(unsafe.Add(a, uint32(b)+376))
	if y != 1 {
		goto v
	}
	d = base.B2i32(x == 1) & base.F64_eq(H, G)
a:
	I = base.F64_convert_i32_s(d)
	goto k
o:
	if base.I32_wrap_i64(f) != 1 {
		I = float64(0)
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 2
	o = base.I32_trunc_sat_f64_u(g)
	if o == 161 {
		goto w
	}
	D = float64(0)
x:
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = D
	if o != 161 {
		goto j
	}
	goto i
p:
	C = float64(1)
	goto q
w:
	D = float64(1)
	goto x
t:
	p = base.I32_wrap_i64(v)
	i = base.I32_wrap_i64(w)
	if i&-129 != 67 {
		goto y
	}
	if p&-129 == 67 {
		al = *(*int64)(unsafe.Add(a, uint32(b)+392))
		*(*int64)(unsafe.Add(a, uint32(b)+136)) = al
		am = *(*int64)(unsafe.Add(a, uint32(b)+384))
		*(*int64)(unsafe.Add(a, uint32(b)+128)) = am
		an = *(*int64)(unsafe.Add(a, uint32(l4)))
		*(*int64)(unsafe.Add(a, uint32(b)+112)) = an
		ao = *(*int64)(unsafe.Add(a, uint32(l4)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+120)) = ao
		S = Fn10130(m, b+128, b+112)
		a = m.M
		e = S
		goto d
	}
y:
	if i != p {
		goto u
	}
	if i == 4 {
		ap = *(*int64)(unsafe.Add(a, uint32(b)+392))
		*(*int64)(unsafe.Add(a, uint32(b)+168)) = ap
		aq = *(*int64)(unsafe.Add(a, uint32(b)+384))
		*(*int64)(unsafe.Add(a, uint32(b)+160)) = aq
		ar = *(*int64)(unsafe.Add(a, uint32(l4)))
		*(*int64)(unsafe.Add(a, uint32(b)+144)) = ar
		as = *(*int64)(unsafe.Add(a, uint32(l4)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+152)) = as
		T = Fn10146(m, b+160, b+144)
		a = m.M
		e = base.B2i32(T == 0)
		goto d
	}
	e = base.B2i32(base.I32_trunc_sat_f64_u(F) == base.I32_trunc_sat_f64_u(E))
	goto d
v:
	q = base.I32_wrap_i64(x)
	j = base.I32_wrap_i64(y)
	if j&-129 != 67 {
		goto z
	}
	if q&-129 == 67 {
		av = *(*int64)(unsafe.Add(a, uint32(b)+376))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = av
		aw = *(*int64)(unsafe.Add(a, uint32(b)+368))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = aw
		ax = *(*int64)(unsafe.Add(a, uint32(l4)))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = ax
		ay = *(*int64)(unsafe.Add(a, uint32(l4)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = ay
		V = Fn10130(m, b+48, b+32)
		a = m.M
		d = V
		goto a
	}
z:
	if j != q {
		d = 0
		goto a
	}
	if j == 4 {
		az = *(*int64)(unsafe.Add(a, uint32(b)+376))
		*(*int64)(unsafe.Add(a, uint32(b)+88)) = az
		aA = *(*int64)(unsafe.Add(a, uint32(b)+368))
		*(*int64)(unsafe.Add(a, uint32(b)+80)) = aA
		aB = *(*int64)(unsafe.Add(a, uint32(l4)))
		*(*int64)(unsafe.Add(a, uint32(b)+64)) = aB
		aC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+72)) = aC
		W = Fn10146(m, b+80, b+64)
		a = m.M
		d = base.B2i32(W == 0)
		goto a
	}
	d = base.B2i32(base.I32_trunc_sat_f64_u(H) == base.I32_trunc_sat_f64_u(G))
	goto a
r:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aK
	goto c
}
func Fn2818(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var w, b, x, y, z, A, B, C, n, e, l, D, E, d, F, G int32
	var H, I, J, K, L, f, g, o, p, N, O, P, Q int32
	var c, R, S, q, T, U, V, W, X, h, Y, Z, aa, ab, r, ac int64
	var i, ad, ae, j, s, t, af, ag, ah, ai, aj, ak, k, al, am, an int64
	var ao, ap, aq, ar, as, at, au, av, aw, ax, ay, u, az, aA, aB, aC int64
	var aD, aE, aF, aG, aH, aI, aJ, v int64
	var aK, aL, aM, aN, aO float64
	w = m.G0
	b = w - 2752
	m.G0 = b
	if 33030144 <= uint32(b+704) {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(x-(b+704)) < 131073 {
		goto c
	}
	Fn8678(m, b+704)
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
	R = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = S
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	A = Fn10113(m, z+4051, l1)
	a = m.M
	q = 6
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(A)
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	T = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	V = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = q
	Fn9870(m, b+496, b+400, b+384, b+368)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = X
	Fn10157(m, b+688, b+352, 127048, 4330752)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = h
	Y = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = Y
	if h == 0 {
		goto d
	}
	aK = *(*float64)(unsafe.Add(a, uint32(b)+672))
	n = base.I32_trunc_sat_f64_u(aK)
	if h != 7 {
		goto e
	}
	if n == 0 {
		goto d
	}
e:
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	l = e + l1
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	E = *(*int32)(unsafe.Add(a, uint32(e+D)))
	d = e + E
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(d)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = Z
	aL = *(*float64)(unsafe.Add(a, uint32(d)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = aL
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(d)+272)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aa
	aM = *(*float64)(unsafe.Add(a, uint32(d)+264))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = aM
	ab = int64(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ab
	aN = *(*float64)(unsafe.Add(a, uint32(l)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = aN
	r = int64(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	aO = *(*float64)(unsafe.Add(a, uint32(d)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = r
	ac = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ac
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = i
	ad = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ae
	Fn9870(m, b+592, b+336, b+320, b+304)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = j
	s = 4683517662825807872
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = s
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = t
	af = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ak
	Fn9933(m, b+576, b+288, b+272, b+256, b+240, b+224)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = k
	al = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ao
	Fn9870(m, b+560, b+208, b+192, b+176)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if base.I32_wrap_i64(h) != 72 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(e+n)+12))
	if I == 0 {
		goto g
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aq
	Fn10157(m, b+544, b+96, 111680, 4330824)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aw
	Fn9870(m, b+496, b+80, b+64, b+48)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	m.G0 = b + 2752
	return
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
f:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aD
	Fn10157(m, b+528, b+160, 111680, 6243144)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aJ
	Fn9870(m, b+496, b+144, b+128, b+112)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
g:
	L = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	f = Fn10049(m, L, 72)
	a = m.M
	g = e + f
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	o = 16
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = f + o
	p = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = p
	ax = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ay
	Fn10109(m, f, p, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(f)
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	az = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b))) = aB
	Fn9301(m, b+496, b+o, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3022(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var N, b, s, t, O, P, Q, u, v, R, S, w, k, l, g, x int32
	var T, U, y, V, z, W, A, B, C, X, d, n, Y, Z, aa, ab int32
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, D, E int32
	var o, F, G, aq, p, ar int32
	var c, as, h, at, au, av, aw, ax, ay, az, aA, aB, aC, e, i, aD int64
	var aE, aF, aG, aH, H, I, J, aI, aJ, aK, aL, aM, aN, aO, aP, aQ int64
	var aR, aS, aT, aU, aV, aW, q, aX, aY, aZ, a0, a1, a2, a3, a4 int64
	var a5, j, K, L, a6, a7, f, r, a8, a9 float64
	_, _, _, _, _ = Q, S, T, ad, af
	N = m.G0
	b = N - 2544
	m.G0 = b
	s = -1
	t = 0
j:
	if s == 1 {
		C = t
		goto c
	}
	if 33030144 <= uint32(b+496) {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(O-(b+496)) < 131073 {
		goto d
	}
	Fn8678(m, b+496)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
d:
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
	Q = 0
	u = *(*int32)(unsafe.Add(a, _consts[28]))
	v = u + 1
	*(*int32)(unsafe.Add(a, _consts[28])) = v
	R = *(*int32)(unsafe.Add(a, _consts[29]))
	if u < R {
		z = v
		goto e
	}
	S = 0
	w = *(*int32)(unsafe.Add(a, _consts[28]))
	k = *(*int32)(unsafe.Add(a, _consts[29]))
	if w <= k {
		x = k
		goto k
	}
	l = k
l:
	if l != 0 {
		goto m
	}
	g = 8
n:
	if g < w {
		l = g
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[29])) = g
	x = g
k:
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[30]))
	y = Fn8674(m, U, x*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[30])) = y
	if y != 0 {
		goto o
	}
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	goto p
f:
	goto q
a:
	ap = int32(m.ExcTag)
	a4 = int64(m.ExcVals[0])
	m.ExcPending = 0
	if ap == 0 {
		goto r
	}
	m.ExcPending = 1
s:
	return
c:
	if C != 0 {
		goto t
	}
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	d = X + l1
	as = int64(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = as
	a5 = *(*float64)(unsafe.Add(a, uint32(d)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = a5
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	j = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = j
	h = base.I64_extend_i32_u(n) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = h
	if 1 < uint32((n+-1)&255) {
		goto u
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+432))
	L = float64(0)
	if base.F64_gt(K, L)|base.F64_lt(K, L) == 1 {
		goto g
	}
	f = j
	e = h
b:
	if e == 0 {
		goto v
	}
	if e != 7 {
		r = f
		i = e
		goto h
	}
	if base.I32_trunc_sat_f64_u(f) != 0 {
		r = f
		i = e
		goto h
	}
v:
	r = float64(0)
	i = 7
h:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = r
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	Fn3023(m, b+352, ab, b+40, b+24, b+8)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	H = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = ae + -1
	m.G0 = b + 2544
	return
e:
	W = *(*int32)(unsafe.Add(a, _consts[30]))
	A = W + z*164 + -164
	B = b + 236
	if B == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	C = 0
	goto c
o:
	V = *(*int32)(unsafe.Add(a, _consts[28]))
	z = V
	goto e
m:
	g = l << 1
	goto n
w:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = ag + -1
	I = *(*int64)(unsafe.Add(a, _consts[31]))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = I
	J = *(*int64)(unsafe.Add(a, _consts[32]))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = J
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aJ
	Fn10157(m, b+464, b+216, 368, 3666624)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if aK&4294967167 != 67 {
		goto x
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aM
y:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+344))
	a8 = *(*float64)(unsafe.Add(a, uint32(b)+336))
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aR
	Fn10157(m, b+448, b+184, 392, 3666696)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if aS&4294967167 != 67 {
		goto z
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aU
A:
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = 0
	aX = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aX
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+320))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = 4689204062086758400
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aP
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4689203374891991040
	Fn10143(m, b+432, 5, b+240)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if al != 0 {
		goto B
	}
	Fn10017(m, 42, 96824)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto f
g:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(l1)
	av = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = av
	a6 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = a6
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ax
	Fn10157(m, b+384, b+88, 368, 3666552)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aB
	Fn9878(m, b+432, b+72, b+56)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+440))
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+432))
	f = a7
	e = aC
	goto b
u:
	if n&255 == 0 {
		f = j
		e = h
		goto b
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = au
	Y = Fn10003(m, b+104)
	a = m.M
	if Y == 0 {
		f = j
		e = h
		goto b
	}
	goto g
x:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aO
	Fn9072(m, b+336, b+200)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto y
z:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aW
	Fn9072(m, b+320, b+168)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto A
B:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a1
	Fn9166(m, b+416, b+152, 392, b+136, 3666768, 1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a3
	Fn10015(m, b+120)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto f
r:
	D = int32(a4)
	m.G0 = b
	E = *(*int32)(unsafe.Add(a, uint32(D+4)))
	o = *(*int32)(unsafe.Add(a, uint32(D)))
	F = b + 236
	G = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if G == 0 {
		goto i
	}
	if F == 0 {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(o)))
	if aq == F {
		goto C
	}
	p = 0
D:
	if p != 0 {
		goto E
	}
	Fn66(m, o, E)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	s = p
	t = E
	goto j
i:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	p = G
	goto D
}
func Fn3470(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var G, b, H, I, s, d, e, J, f, q, K, t, u, v, L, w int32
	var g, h, x, i, N, j, r, O, y, z, A, P, Q, R, S, T int32
	var U, V, k, l, B, C, W, X, Y, Z int32
	var c, aa, ab, ac, ad, n, ae, af, ag, ah, ai, aj, ak, D, E, o int64
	var al, am, p, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az int64
	var aA, aB, aC, F, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO int64
	var aP int64
	var aQ, aR, aS, aT, aU, aV, aW float64
	G = m.G0
	b = G - 2576
	m.G0 = b
	if 33030144 <= uint32(b+528) {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(H-(b+528)) < 131073 {
		goto c
	}
	Fn8678(m, b+528)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
c:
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
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	s = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	aQ = *(*float64)(unsafe.Add(a, uint32(l2)))
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aa == 7 {
		goto g
	}
	e = s
h:
	if e == 0 {
		f = s
		goto i
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = J
i:
	if f == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[33])))
	if int32(uint32(q)>>16) != f {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	t = d + K
	u = q & 65535
	v = u << 3
	ab = int64(*(*uint8)(unsafe.Add(a, uint32(t+u+v&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ab
	aR = *(*float64)(unsafe.Add(a, uint32(t+v+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = aR
j:
	n = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = n
	ae = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ae
	if n == 0 {
		goto e
	}
	aS = *(*float64)(unsafe.Add(a, uint32(b)+512))
	w = base.I32_trunc_sat_f64_u(aS)
	if n != 7 {
		goto k
	}
	if w == 0 {
		goto e
	}
k:
	g = d + l1
	af = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = af
	aT = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = aT
	h = 0
	x = Fn10106(m, h, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+x))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(x)
	aU = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = aU
	ag = int64(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ag
	aV = *(*float64)(unsafe.Add(a, uint32(l2)))
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ah == 7 {
		goto l
	}
	i = h
m:
	if i == 0 {
		j = h
		goto n
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(d+i)+6)))
	j = N
n:
	if j == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(d+j<<2&28)+uint32(_consts[34])))
	if int32(uint32(r)>>16) != j {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(d+i)+12))
	y = d + O
	z = r & 65535
	A = z << 3
	ai = int64(*(*uint8)(unsafe.Add(a, uint32(y+z+A&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ai
	aW = *(*float64)(unsafe.Add(a, uint32(y+A+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = aW
o:
	D = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = E
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = o
	al = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = D
	Fn9870(m, b+432, b+272, b+256, b+240)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = p
	an = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = as
	Fn9876(m, b+416, b+224, b+208, b+192, b+176)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if base.I32_wrap_i64(n) != 72 {
		goto p
	}
	S = *(*int32)(unsafe.Add(a, uint32(d+w)+12))
	if S == 0 {
		goto q
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = au
	Fn10157(m, b+400, b+96, 111680, 4242408)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aA
	Fn9870(m, b+368, b+80, b+64, b+48)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
b:
	aO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aP
	m.G0 = b + 2576
	return
a:
	return
g:
	e = base.I32_trunc_sat_f64_u(aQ)
	goto h
d:
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ad
	Fn9162(m, b+368, b+304, 469752, 4242264)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto j
e:
	Fn10017(m, 42, 97192)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	i = base.I32_trunc_sat_f64_u(aV)
	goto m
f:
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ak
	Fn9162(m, b+368, b+288, 469784, 4242336)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto o
p:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aH
	Fn10157(m, b+384, b+160, 111680, 6241416)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aN
	Fn9870(m, b+368, b+144, b+128, b+112)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
q:
	V = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	k = Fn10049(m, V, 72)
	a = m.M
	l = d + k
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	B = 16
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = k + B
	C = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = C
	aB = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aC
	Fn10109(m, k, C, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(k)
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = F
	aD = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b))) = aF
	Fn9301(m, b+368, b+B, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3980(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var y, b, z, A, i, d, e, B, j, C, D, E, F, G, f, H int32
	var I, k, J, K, L, l, c, N, O, n, P, Q, R, S, T, U int32
	var V int32
	var o, p, W, X, Y, q, r, Z, aa, ab, ac, h, ad, g, ae, af int64
	var ag, ah, ai, aj, ak, al, am, s, an, ao, ap, aq, ar, as, at, au int64
	var av, aw, ax, ay, t, u, v, w, az, aA, aB, aC, aD, aE, aF, x int64
	var aG, aH, aI float64
	y = m.G0
	b = y - 2448
	m.G0 = b
	if 33030144 <= uint32(b+400) {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[3]))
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
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = o
	i = 2
	Fn9120(m, b+384, i)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	aG = *(*float64)(unsafe.Add(a, uint32(b)+384))
	e = d + base.I32_trunc_sat_f64_u(aG)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(i)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4607182418800017408
	B = 1
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(B)
	j = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[35])))
	if j != 0 {
		goto c
	}
	C = Fn10115(m, 488880)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(C)
	p = 72
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = p
	W = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Y
	Fn9394(m, b+336, b+256, 2298912, b+240)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
d:
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = q
	r = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = r
	Z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = q
	ab = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ac
	Fn9304(m, b+336, b+224, b+208, b+192)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = h
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ad
	if base.I32_wrap_i64(h) == 0 {
		goto e
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = g
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	Fn9166(m, b+368, b+176, 488928, b+160, 4371792, 1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if h&4294967295 == 0 {
		goto f
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aj
	Fn9166(m, b+336, b+144, 488904, b+128, 4371864, 1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	ak = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	Fn9120(m, b+336, 2)
	a = m.M
	al = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = am
	aH = *(*float64)(unsafe.Add(a, uint32(b)+384))
	f = d + base.I32_trunc_sat_f64_u(aH)
	H = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(H)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4692143743862571008
	I = 1
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(I)
	k = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[36])))
	if k != 0 {
		goto g
	}
	J = Fn10115(m, 488976)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(J)
	s = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = s
	an = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ap
	Fn9394(m, b+336, b+112, 2298984, b+96)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	if ak == 0 {
		goto i
	}
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = at
	Fn9166(m, b+336, b+80, 488904, b+64, 4371936, 1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = av
	aw = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	l = 15
	Fn9120(m, b+336, l)
	a = m.M
	ax = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ay
	aI = *(*float64)(unsafe.Add(a, uint32(b)+384))
	c = d + base.I32_trunc_sat_f64_u(aI)
	t = 4692144843374198784
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = t
	u = 4692144568496291840
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 4692145118252105728
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = u
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 4692145393130012672
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = t
	v = 4692145530568966144
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = v
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = v
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = 4692145668007919616
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = -4340410370284600381
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = 4686613337813811200
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = 4692145805446873088
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = 4692145942885826560
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = -1010580541
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = 4692146217763733504
	N = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+92)) = uint8(N)
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = 4692143881301524480
	O = 50115
	*(*uint16)(unsafe.Add(a, uint32(c)+93)) = uint16(O)
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = 4692146492641640448
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(l)
	n = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[37])))
	if n != 0 {
		goto j
	}
	P = Fn10115(m, 489208)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(P)
	w = 72
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	az = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aB
	Fn9394(m, b+336, b+48, 2299056, b+32)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
k:
	if aw == 0 {
		goto l
	}
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b))) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aF
	Fn9166(m, b+336, b+16, 488928, b, 4372008, 1)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		x = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
		*(*int64)(unsafe.Add(a, uint32(l0))) = x
		m.G0 = b + 2448
		return
	}
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(j)
	goto d
l:
	Fn10017(m, 42, 96824)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn10017(m, 42, 96824)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn10017(m, 42, 96824)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn10017(m, 42, 96824)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(k)
	goto h
j:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(n)
	goto k
}
func Fn4042(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var q, a, r, s, t, u, v, w, x, h, y, z, i, A, B, C int32
	var D, E, F, G, H, I, J, K, L, N, O int32
	var c, j, P, Q, k, d, R, S, T, e, U, V, W, X, Y, Z int64
	var aa, ab, ac, f, ad, ae, af, ag, ah, ai, aj, ak, l, al, am, an int64
	var ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, g int64
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO int64
	var n, aP, o, p float64
	q = m.G0
	a = q - 2720
	m.G0 = a
	if 33030144 <= uint32(a+672) {
		goto c
	}
	r = *(*int32)(unsafe.Add(b, _consts[3]))
	if uint32(r-(a+672)) < 131073 {
		goto c
	}
	Fn8678(m, a+672)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = c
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
	j = 1
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = c
	P = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = c
	Fn9878(m, a+640, a+432, a+416)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(b, _consts[38]))
	if u != 0 {
		n = float64(87744)
		goto h
	}
	v = Fn9340(m)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	n = base.F64_convert_i32_u(v)
h:
	*(*float64)(unsafe.Add(b, uint32(a)+528)) = n
	k = 6
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = k
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = k
	R = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = d
	T = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = T
	Fn9128(m, a+656, a+400, a+384, a+368, a+352)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = e
	U = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = U
	if e == 0 {
		goto d
	}
	aP = *(*float64)(unsafe.Add(b, uint32(a)+640))
	h = base.I32_trunc_sat_f64_u(aP)
	if e != 7 {
		goto i
	}
	if h == 0 {
		goto d
	}
i:
	y = *(*int32)(unsafe.Add(b, _consts[1]))
	z = Fn10113(m, y+4069, l1)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+624)) = base.F64_convert_i32_u(z)
	i = base.I32_wrap_i64(e)
	if i == 81 {
		goto j
	}
	if i != 72 {
		goto k
	}
	A = 0
	B = *(*int32)(unsafe.Add(b, _consts[0]))
	C = *(*int32)(unsafe.Add(b, uint32(B+h)+12))
	if C == A {
		goto l
	}
	V = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = W
	Fn10157(m, a+576, a+192, 97256, 4336728)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = ac
	Fn9870(m, a+592, a+176, a+160, a+144)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
m:
	ah = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = ai
e:
	O = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if O == 0 {
		goto n
	}
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aM
	Fn10004(m, l0, a+16, a)
	b = m.M
o:
	m.G0 = a + 2720
	return
a:
	return
f:
	aH = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = aI
	goto e
b:
	g = 0
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = g
	aD = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = g
	Fn9106(m, a+592, a+240, a+224, a+208)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto f
d:
	Fn10017(m, 42, 97192)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	av = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aw
	Fn10157(m, a+560, a+80, 97256, 6244008)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = aC
	Fn9870(m, a+608, a+64, a+48, a+32)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto e
j:
	aj = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = aj
	ak = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = ak
	Fn8778(m, a+464, a+336)
	b = m.M
	l = *(*int64)(unsafe.Add(b, uint32(a)+472))
	if 1 < uint64(l+-1) {
		goto p
	}
	o = *(*float64)(unsafe.Add(b, uint32(a)+464))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) == 1 {
		goto g
	}
	goto b
l:
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = f
	ad = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = af
	ag = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = f
	Fn8733(m, a+592, a+128, a+112, a+96)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto m
g:
	an = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = an
	ao = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = ao
	Fn10157(m, a+576, a+304, 97256, 4336800)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = at
	au = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = au
	Fn9870(m, a+592, a+288, a+272, a+256)
	b = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto f
p:
	if l == 0 {
		goto b
	}
	al = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = al
	am = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = am
	G = Fn10003(m, a+320)
	b = m.M
	if G == 0 {
		goto b
	}
	goto g
n:
	aN = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(l0))) = aO
	goto o
}
func Fn4184(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Y, b, Z, aa, ab, v, f, g, ac, h, o, ad, w, x, y, ae int32
	var af, ag, z, A, ah, ai, B, c, i, aj, j, p, ak, C, D, E int32
	var al, am, an, F, ao, G, H, e, ap, k, q, aq, I, J, K, L int32
	var ar, as int32
	var l, at, au, av, aw, ax, N, O, P, ay, az, aA, aB, Q, R, aC int64
	var aD, aE, aF, aG, aH, aI, aJ, r, aK, S, aL, aM, aN, aO, aP, aQ int64
	var aR, aS, aT, n, aU, aV, aW, aX, aY, T int64
	var aZ, a0, a1, a2, a3, a4, d, U, s, V, W, t, X, a5, a6, a7 float64
	var a8, a9, u, ba float64
	Y = m.G0
	b = Y - 2368
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(Z-(b+288)) < 131073 {
		goto c
	}
	Fn8678(m, b+288)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
c:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = l
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ab != 0 {
		goto g
	}
	v = 0
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	aZ = *(*float64)(unsafe.Add(a, uint32(l1)))
	at = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if at == 7 {
		goto h
	}
	g = v
i:
	if g == 0 {
		h = v
		goto j
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(f+g)+6)))
	h = ac
j:
	if h == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(f+h<<2&28)+uint32(_consts[39])))
	if int32(uint32(o)>>16) != h {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f+g)+12))
	w = f + ad
	x = o & 65535
	y = x << 3
	au = int64(*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = au
	a0 = *(*float64)(unsafe.Add(a, uint32(w+y+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = a0
k:
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = ax
	*(*float64)(unsafe.Add(a, uint32(l2))) = a1
g:
	N = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(N) != 4 {
		goto l
	}
	O = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = O
	P = 4619567317775286272
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = P
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = O
	Fn9070(m, b+272, 6, b+160, b+144)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+272))
	t = a2
m:
	X = float64(0)
	if base.F64_gt(t, X)|base.F64_lt(t, X) != 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ah == 0 {
		goto n
	}
	Q = 4691486373348114432
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Q
	R = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = R
	aC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = R
	Fn9303(m, b+2352, b+128, b+112, -1984987660)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aF
	B = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	a5 = *(*float64)(unsafe.Add(a, uint32(l1)))
	aG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aG == 7 {
		goto o
	}
	i = B
p:
	if i == 0 {
		j = B
		goto q
	}
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = aj
q:
	if j == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[40])))
	if int32(uint32(p)>>16) != j {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	C = c + ak
	D = p & 65535
	E = D << 3
	aH = int64(*(*uint8)(unsafe.Add(a, uint32(C+D+E&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = aH
	a6 = *(*float64)(unsafe.Add(a, uint32(C+E+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = a6
r:
	r = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = r
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aK
	S = *(*int64)(unsafe.Add(a, uint32(b)+280))
	if base.I32_wrap_i64(S) == 4 {
		goto s
	}
	if r&4294967295 != 4 {
		goto t
	}
s:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aO
	Fn9070(m, b+2352, 1, b+48, b+32)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	u = a7
	n = aP
u:
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = u
	H = 0
	ba = *(*float64)(unsafe.Add(a, uint32(l1)))
	aU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aU == 7 {
		goto v
	}
	e = H
w:
	if e == 0 {
		k = H
		goto x
	}
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	k = ap
x:
	if k == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[41])))
	if int32(uint32(q)>>16) != k {
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	I = c + aq
	J = q & 65535
	K = 3
	L = J << (uint(K) % 32)
	*(*float64)(unsafe.Add(a, uint32(I+L+q&65528)+8)) = u
	*(*uint8)(unsafe.Add(a, uint32(I+J+L&524224))) = uint8(n)
	if uint32(base.I32_wrap_i64(n)) < uint32(K) {
		goto b
	}
	Fn10056(m, e)
	a = m.M
b:
	T = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
	m.G0 = b + 2368
	return
a:
	return
h:
	g = base.I32_trunc_sat_f64_u(aZ)
	goto i
d:
	av = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aw
	Fn9162(m, b+2352, b+192, 450824, 3997248)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto k
l:
	if N != 1 {
		goto y
	}
	a3 = *(*float64)(unsafe.Add(a, uint32(l2)))
	d = a3
z:
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto A
	}
	A = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
B:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 1
	W = base.F64_convert_i32_u(A & 7)
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = W
	t = W
	goto m
y:
	aA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aB
	Fn9067(m, b+2352, b+176)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	d = a4
	goto z
A:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		z = 0
		goto C
	}
	U = float64(4.294967296e+09)
	s = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), U)), d)
	if base.F64_lt(s, float64(0)) != 0 {
		goto D
	}
	V = s
E:
	z = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(V))
C:
	A = z
	goto B
D:
	V = base.F64_add(s, U)
	goto E
n:
	Fn10017(m, 42, 96824)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	i = base.I32_trunc_sat_f64_u(a5)
	goto p
e:
	aI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aJ
	Fn9162(m, b+2352, b+96, 450704, 6225864)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto r
t:
	if S == 1 {
		F = b + 272
		goto F
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aR
	Fn9067(m, b+2352, b+80)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	F = b + 2352
F:
	a8 = *(*float64)(unsafe.Add(a, uint32(F)))
	if r == 1 {
		G = b + 256
		goto G
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aT
	Fn9067(m, b+208, b+64)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	G = b + 208
G:
	a9 = *(*float64)(unsafe.Add(a, uint32(G)))
	u = base.F64_sub(a8, a9)
	n = 1
	goto u
v:
	e = base.I32_trunc_sat_f64_u(ba)
	goto w
f:
	aV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b))) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aY
	Fn9166(m, b+2352, b+16, 450688, b, 3997320, 1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4359(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var C, b, D, E, k, e, F, n, f, G, o, H, I, J, K, L int32
	var g, i, N, d, p, O, P, Q, R, S, T, U, V, W int32
	var c, X, Y, q, Z, aa, ab, r, ac, ad, ae, s, af, ag, ah, ai int64
	var aj, ak, al, j, am, an, ao, ap, aq, ar, as, at, t, au, av, aw int64
	var ax, u, ay, az, aA, aB, aC, aD, aE, aF, v, w, x, aG, l, y int64
	var z, aH, aI, aJ, aK, aL, aM, aN, aO int64
	var aP, aQ, aR, aS, aT, aU, aV, h, aW, A, B float64
	C = m.G0
	b = C - 2656
	m.G0 = b
	if 33030144 <= uint32(b+608) {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(D-(b+608)) < 131073 {
		goto c
	}
	Fn8678(m, b+608)
	a = m.M
	E = m.ExcPending
	if E != 0 {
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
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	e = k + l1
	aP = *(*float64)(unsafe.Add(a, uint32(e)+2552))
	X = int64(*(*uint8)(unsafe.Add(a, uint32(e)+2560)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = X
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = aP
	aQ = *(*float64)(unsafe.Add(a, uint32(e)+1608))
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = Y
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = aQ
	q = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[42]))))
	aR = *(*float64)(unsafe.Add(a, uint32(l4)))
	Z = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	aS = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[43])))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = q
	aa = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	Fn9881(m, b+544, b+344, b+328)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	aT = *(*float64)(unsafe.Add(a, uint32(b)+544))
	ab = *(*int64)(unsafe.Add(a, uint32(b)+552))
	n = 3
	Fn9120(m, b+544, n)
	a = m.M
	aU = *(*float64)(unsafe.Add(a, uint32(b)+544))
	f = k + base.I32_trunc_sat_f64_u(aU)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(Z)
	G = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(G)
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(ab)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4682409355105009664
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = aR
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = aT
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(n)
	o = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[44])))
	if o != 0 {
		goto h
	}
	H = Fn10115(m, 726288)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(H)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = r
	ac = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ae
	Fn9394(m, b+400, b+312, 2483520, b+296)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
i:
	aV = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[17])))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = aV
	s = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[18]))))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = s
	af = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = af
	Fn10157(m, b+512, b+280, 721384, 5496720)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = al
	Fn9870(m, b+496, b+264, b+248, b+232)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = j
	am = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ar
	Fn9876(m, b+400, b+216, b+200, b+184, b+168)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = at
	t = *(*int64)(unsafe.Add(a, uint32(b)+408))
	h = *(*float64)(unsafe.Add(a, uint32(b)+400))
	g = b + 368
	i = b + 152
	N = m.G0
	d = N - 48
	m.G0 = d
	p = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if p == 6 {
		goto j
	}
	if p != 33 {
		goto k
	}
	au = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = au
	av = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = av
	Fn8721(m, d+32, d+16)
	a = m.M
	aw = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = ax
	Fn8779(m, g, d)
	a = m.M
d:
	m.G0 = d + 48
	u = *(*int64)(unsafe.Add(a, uint32(b)+376))
	if 1 < uint64(u+-1) {
		goto l
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+368))
	B = float64(0)
	if base.F64_gt(A, B)|base.F64_lt(A, B) == 1 {
		goto e
	}
f:
	Fn10017(m, 42, 243456)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
h:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(o)
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	aW = *(*float64)(unsafe.Add(a, uint32(i)))
	P = *(*int32)(unsafe.Add(a, uint32(O+base.I32_trunc_sat_f64_u(aW))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[2]))))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(int32(uint32(Q)>>4) & 1)
	goto d
k:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	goto d
e:
	Fn9120(m, b+480, 4)
	a = m.M
	aA = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aB
	Fn10157(m, b+464, b+120, 376, 5496792)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aF
	Fn9306(m, b+400, b+104, b+88)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	v = t + -1
	if 3 < uint64(v) {
		goto b
	}
	switch base.I32_wrap_i64(v) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto m
	}
	w = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(w) {
		goto n
	}
	x = w
o:
	l = x
g:
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = l
	y = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = z
	aH = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	Fn9895(m, b+448, b+72, b+56, b+40, 1, b+360)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if V == 0 {
		goto p
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aM
	Fn10004(m, l0, b+24, b+8)
	a = m.M
q:
	m.G0 = b + 2656
	return
l:
	if u == 0 {
		goto f
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = az
	R = Fn10003(m, b+136)
	a = m.M
	if R == 0 {
		goto f
	}
	goto e
b:
	l = t<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto g
m:
	if base.F64_ge(h, float64(0)) == 0 {
		goto r
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto b
	}
r:
	aG = Fn9997(m, h)
	a = m.M
	l = aG
	goto g
n:
	x = 9221120237041090560
	goto o
p:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aO
	goto q
}
func Fn4724(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var P, b, Q, R, p, c, e, S, f, l, T, q, r, s, U, V int32
	var W, t, g, X, h, n, Y, u, v, w, Z, aa, ab, ac, ad, ae int32
	var x, i, af, j, o, ag, y, z, A, ah, ai int32
	var d, aj, ak, al, am, B, C, D, E, an, ao, ap, aq, ar, as, at int64
	var au, F, G, av, aw, H, ax, ay, az, aA, aB, aC, k, aD, aE, aF int64
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, I, J, K, L, aP, aQ, aR int64
	var aS, aT, aU int64
	var aV, aW, aX, aY, N, O, aZ, a0 float64
	P = m.G0
	b = P - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(Q-(b+448)) < 131073 {
		goto c
	}
	Fn8678(m, b+448)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	p = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	aV = *(*float64)(unsafe.Add(a, uint32(l1)))
	aj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aj == 7 {
		goto i
	}
	e = p
j:
	if e == 0 {
		f = p
		goto k
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = S
k:
	if f == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[45])))
	if int32(uint32(l)>>16) != f {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	q = c + T
	r = l & 65535
	s = r << 3
	ak = int64(*(*uint8)(unsafe.Add(a, uint32(q+r+s&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ak
	aW = *(*float64)(unsafe.Add(a, uint32(q+s+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = aW
l:
	B = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = B
	Fn10157(m, b+400, b+272, 262944, 3309144)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	D = 1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = D
	E = 4635541022703616000
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = E
	an = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ap
	Fn9906(m, b+384, b+256, b+240)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	t = 0
	aX = *(*float64)(unsafe.Add(a, uint32(l1)))
	ar = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ar == 7 {
		goto m
	}
	g = t
n:
	if g == 0 {
		h = t
		goto o
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = X
o:
	if h == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[46])))
	if int32(uint32(n)>>16) != h {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	u = c + Y
	v = n & 65535
	w = v << 3
	as = int64(*(*uint8)(unsafe.Add(a, uint32(u+v+w&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = as
	aY = *(*float64)(unsafe.Add(a, uint32(u+w+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = aY
p:
	F = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = F
	av = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aw
	Fn9881(m, b+368, b+208, b+192)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if 1 < uint64(H+-1) {
		goto q
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+384))
	O = float64(0)
	if base.F64_gt(N, O)|base.F64_lt(N, O) == 1 {
		goto f
	}
b:
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aK
	x = 0
	aZ = *(*float64)(unsafe.Add(a, uint32(l1)))
	aL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aL == 7 {
		goto r
	}
	i = x
s:
	if i == 0 {
		j = x
		goto t
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = af
t:
	if j == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[47])))
	if int32(uint32(o)>>16) != j {
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	y = c + ag
	z = o & 65535
	A = z << 3
	aM = int64(*(*uint8)(unsafe.Add(a, uint32(y+z+A&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aM
	a0 = *(*float64)(unsafe.Add(a, uint32(y+A+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = a0
h:
	I = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = J
	K = 2
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = K
	L = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = I
	aP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	aR = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aP
	aT = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	Fn9933(m, l0, b+64, b+48, b+32, b+16, b)
	a = m.M
	ai = m.ExcPending
	if ai == 0 {
		m.G0 = b + 2496
		return
	}
a:
	return
i:
	e = base.I32_trunc_sat_f64_u(aV)
	goto j
d:
	al = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = am
	Fn9162(m, b+432, b+288, 245536, 3309072)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto l
m:
	g = base.I32_trunc_sat_f64_u(aX)
	goto n
e:
	at = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = au
	Fn9162(m, b+336, b+224, 277632, 3309216)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto p
f:
	az = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aA
	Fn10157(m, b+416, b+160, 97528, 3309288)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aC
	ad = Fn10129(m, b+144, 101960, 16)
	a = m.M
	if ad == 0 {
		goto b
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = k
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = k
	aH = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aI
	Fn9870(m, b+336, b+128, b+112, b+96)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
q:
	if H == 0 {
		goto b
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ay
	ab = Fn10003(m, b+176)
	a = m.M
	if ab == 0 {
		goto b
	}
	goto f
r:
	i = base.I32_trunc_sat_f64_u(aZ)
	goto s
g:
	aN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aO
	Fn9162(m, b+336, b+80, 281096, 3309360)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn4810(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var E, b, F, G, f, H, h, c, I, J, K, L, N, O, i, d int32
	var P, j, Q, R, S, T, U, V, W, X, Y int32
	var e, k, Z, aa, l, ab, ac, n, ad, ae, o, af, ag, p, q, ah int64
	var r, ai, s, aj, ak, al, t, u, v, am, w, an, ao, x, ap, aq int64
	var ar, as, at, au, av, aw, y int64
	var ax, ay, az, aA, aB, aC, g, z, aD, A, B, aE, aF, C, D, aG float64
	var aH float64
	E = m.G0
	b = E - 2416
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(F-(b+368)) < 131073 {
		goto c
	}
	Fn8678(m, b+368)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = e
	f = Fn10114(m, l1, 5)
	a = m.M
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if k == e {
		goto d
	}
	if k != 7 {
		goto g
	}
	ax = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(ax) == 0 {
		goto d
	}
g:
	Z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aa
	Fn10157(m, b+288, b+224, 242744, 2957928)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	ay = *(*float64)(unsafe.Add(a, uint32(b)+288))
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + f
	l = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(l)
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = ay
	if uint32(base.I32_wrap_i64(l)) < 3 {
		goto h
	}
	Fn10056(m, f)
	a = m.M
h:
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ac
	Fn10157(m, b+288, b+208, 125304, 2958000)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	az = *(*float64)(unsafe.Add(a, uint32(b)+288))
	n = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(n)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = az
	if uint32(base.I32_wrap_i64(n)) < 3 {
		goto i
	}
	Fn10056(m, f)
	a = m.M
i:
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ae
	Fn10157(m, b+288, b+192, 242760, 2958072)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	aA = *(*float64)(unsafe.Add(a, uint32(b)+288))
	o = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(o)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = aA
	if uint32(base.I32_wrap_i64(o)) < 3 {
		goto j
	}
	Fn10056(m, f)
	a = m.M
j:
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ag
	Fn10157(m, b+288, b+176, 242776, 2958144)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	aB = *(*float64)(unsafe.Add(a, uint32(b)+288))
	p = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(p)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = aB
	if uint32(base.I32_wrap_i64(p)) < 3 {
		goto k
	}
	Fn10056(m, f)
	a = m.M
k:
	aC = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aC
	q = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = q
	ah = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ah
	L = Fn10129(m, b+160, 236216, 13)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 2
	g = base.F64_convert_i32_s(L)
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = g
	z = float64(0)
	if base.F64_gt(g, z)|base.F64_lt(g, z) != 0 {
		B = g
		goto l
	}
	aD = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = aD
	r = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = r
	ai = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ai
	N = Fn10129(m, b+144, 236240, 19)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 2
	A = base.F64_convert_i32_s(N)
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = A
	B = A
l:
	O = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(O)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = B
	i = 6
	Fn9120(m, b+352, i)
	a = m.M
	aE = *(*float64)(unsafe.Add(a, uint32(b)+352))
	d = h + base.I32_trunc_sat_f64_u(aE)
	P = 50115
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(P)
	*(*int32)(unsafe.Add(a, uint32(d)+18)) = -1010580541
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = 4687583656825323520
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4687582282435788800
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 4687585031214858240
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = 4687587505116020736
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = 4687589154383462400
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = 4687590528772997120
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(i)
	j = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[48])))
	if j != 0 {
		goto m
	}
	Q = Fn10115(m, 243352)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(Q)
	s = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = s
	aj = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = al
	Fn9394(m, b+288, b+128, 2201208, b+112)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
n:
	t = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	u = *(*int64)(unsafe.Add(a, uint32(b)+352))
	aF = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = aF
	v = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = t
	am = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = am
	Fn9290(m, b+320, b+96, b+80)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if 1 < uint64(w+-1) {
		goto o
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+320))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) == 1 {
		goto e
	}
b:
	W = *(*int32)(unsafe.Add(a, _consts[1]))
	X = Fn10113(m, W+1333, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(X)
	m.G0 = b + 2416
	return
a:
	return
d:
	Fn10017(m, 42, 96968)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(j)
	goto n
e:
	x = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = x
	aG = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = aG
	if x != 1 {
		goto p
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b))) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = as
	Fn9290(m, b+288, b+16, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
f:
	aH = *(*float64)(unsafe.Add(a, uint32(b)+288))
	y = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(y)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = aH
	if uint32(base.I32_wrap_i64(y)) < 3 {
		goto b
	}
	Fn10056(m, f)
	a = m.M
	goto b
o:
	if w == 0 {
		goto b
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ao
	T = Fn10003(m, b+64)
	a = m.M
	if T == 0 {
		goto b
	}
	goto e
p:
	at = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aw
	Fn9290(m, b+288, b+48, b+32)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn4965(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var U, b, V, W, v, c, e, X, f, n, Y, w, x, y, Z, aa int32
	var z, g, ab, h, o, ac, A, B, C, ad, ae, D, i, af, j, p int32
	var ag, E, F, G, ah, ai, aj, ak, H, k, al, l, q, am, I, J int32
	var K, an, ao, ap int32
	var d, aq, ar, as, at, L, N, au, av, aw, ax, ay, az, r, s, O int64
	var P, aA, aB, aC, aD, aE, aF, aG, aH, Q, R, aI, aJ, aK, aL, aM int64
	var aN, aO, aP, aQ, aR, t, u, S, T, aS, aT, aU, aV int64
	var aW, aX, aY, aZ, a0, a1, a2, a3 float64
	U = m.G0
	b = U - 2432
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(V-(b+384)) < 131073 {
		goto b
	}
	Fn8678(m, b+384)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	v = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	aW = *(*float64)(unsafe.Add(a, uint32(l1)))
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aq == 7 {
		goto h
	}
	e = v
i:
	if e == 0 {
		f = v
		goto j
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = X
j:
	if f == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[49])))
	if int32(uint32(n)>>16) != f {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	w = c + Y
	x = n & 65535
	y = x << 3
	ar = int64(*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ar
	aX = *(*float64)(unsafe.Add(a, uint32(w+y+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = aX
k:
	L = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = L
	au = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = av
	Fn9881(m, b+368, b+240, b+224)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	z = 0
	aY = *(*float64)(unsafe.Add(a, uint32(l1)))
	aw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aw == 7 {
		goto l
	}
	g = z
m:
	if g == 0 {
		h = z
		goto n
	}
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = ab
n:
	if h == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[50])))
	if int32(uint32(o)>>16) != h {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	A = c + ac
	B = o & 65535
	C = B << 3
	ax = int64(*(*uint8)(unsafe.Add(a, uint32(A+B+C&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ax
	aZ = *(*float64)(unsafe.Add(a, uint32(A+C+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = aZ
o:
	r = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = r
	O = 4635822497680326656
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = O
	P = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = s
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn9870(m, b+304, b+192, b+176, b+160)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aD
	D = 0
	a0 = *(*float64)(unsafe.Add(a, uint32(l1)))
	aE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aE == 7 {
		goto p
	}
	i = D
q:
	if i == 0 {
		j = D
		goto r
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = af
r:
	if j == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[51])))
	if int32(uint32(p)>>16) != j {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	E = c + ag
	F = p & 65535
	G = F << 3
	aF = int64(*(*uint8)(unsafe.Add(a, uint32(E+F+G&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aF
	a1 = *(*float64)(unsafe.Add(a, uint32(E+G+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = a1
s:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	aI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aJ
	Fn9881(m, b+320, b+128, b+112)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if aj == 0 {
		goto t
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aN
	Fn9166(m, b+304, b+96, 141216, b+80, 3162840, 1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	H = 0
	a2 = *(*float64)(unsafe.Add(a, uint32(l1)))
	aO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aO == 7 {
		goto u
	}
	k = H
v:
	if k == 0 {
		l = H
		goto w
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = al
w:
	if l == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[52])))
	if int32(uint32(q)>>16) != l {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	I = c + am
	J = q & 65535
	K = J << 3
	aP = int64(*(*uint8)(unsafe.Add(a, uint32(I+J+K&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aP
	a3 = *(*float64)(unsafe.Add(a, uint32(I+K+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = a3
g:
	t = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = u
	S = 4681827713453916160
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = S
	T = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	aS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aV
	*(*int64)(unsafe.Add(a, uint32(b))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = T
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	ao = m.ExcPending
	if ao == 0 {
		m.G0 = b + 2432
		return
	}
a:
	return
h:
	e = base.I32_trunc_sat_f64_u(aW)
	goto i
c:
	as = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = at
	Fn9162(m, b+304, b+256, 244960, 3162624)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto k
l:
	g = base.I32_trunc_sat_f64_u(aY)
	goto m
d:
	ay = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = az
	Fn9162(m, b+304, b+208, 268080, 3162696)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto o
p:
	i = base.I32_trunc_sat_f64_u(a0)
	goto q
e:
	aG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aH
	Fn9162(m, b+304, b+144, 279016, 3162768)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto s
t:
	Fn10017(m, 42, 96824)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	k = base.I32_trunc_sat_f64_u(a2)
	goto v
f:
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aR
	Fn9162(m, b+304, b+64, 245008, 3162912)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn5061(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var I, b, J, K, L, N, O, j, l, f, h, P, d, n, Q, R int32
	var S, T, U, V, W, o, e, X, p, Y, Z, aa, ab, q, ac, ad int32
	var ae, af int32
	var c, r, ag, ah, i, ai, aj, ak, s, al, am, an, ao, ap, t, aq int64
	var ar, as, at, au, av, aw, ax, u, v, w, x, ay, k, y, z, az int64
	var aA, aB, A, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, B, aN int64
	var C, D, aO, aP, aQ, aR, E int64
	var aS, F, aT, aU, G, H, g, aV, aW, aX float64
	I = m.G0
	b = I - 2560
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(J-(b+512)) < 131073 {
		goto d
	}
	Fn8678(m, b+512)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	r = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if r == c {
		goto e
	}
	if r != 7 {
		goto j
	}
	aS = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(aS) == 0 {
		goto e
	}
j:
	ag = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ah
	Fn10157(m, b+448, b+328, 592976, 5456328)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	F = *(*float64)(unsafe.Add(a, uint32(b)+448))
	i = *(*int64)(unsafe.Add(a, uint32(b)+456))
	ai = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aj
	Fn10157(m, b+496, b+312, 222304, 5456400)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if i == 0 {
		goto b
	}
	if i != 7 {
		goto k
	}
	if base.I32_trunc_sat_f64_u(F) == 0 {
		goto b
	}
k:
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = i
	ak = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ak
	Fn10157(m, b+464, b+296, 686680, 5456472)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	l = j + l1
	aT = *(*float64)(unsafe.Add(a, uint32(l)+1096))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = aT
	s = int64(*(*uint8)(unsafe.Add(a, uint32(l)+1104)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = s
	al = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = al
	f = b + 384
	h = b + 280
	P = m.G0
	d = P - 48
	m.G0 = d
	n = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if n == 6 {
		goto l
	}
	if n != 33 {
		goto m
	}
	am = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = am
	an = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = an
	Fn8721(m, d+32, d+16)
	a = m.M
	ao = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = ap
	Fn8779(m, f, d)
	a = m.M
f:
	m.G0 = d + 48
	t = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if 1 < uint64(t+-1) {
		goto n
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+384))
	H = float64(0)
	if base.F64_gt(G, H)|base.F64_lt(G, H) == 1 {
		goto g
	}
h:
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
e:
	Fn10017(m, 42, 96968)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	q = ab + l1
	aX = *(*float64)(unsafe.Add(a, uint32(q)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = aX
	B = int64(*(*uint8)(unsafe.Add(a, uint32(q)+1120)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = B
	aN = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aN
	Fn10157(m, b+368, b+56, 605456, 5456616)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	aO = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aR
	Fn9870(m, b+368, b+40, b+24, b+8)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	E = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
	m.G0 = b + 2560
	return
l:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	aU = *(*float64)(unsafe.Add(a, uint32(h)))
	R = *(*int32)(unsafe.Add(a, uint32(Q+base.I32_trunc_sat_f64_u(aU))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[2]))))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(int32(uint32(S)>>4) & 1)
	goto f
m:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto f
g:
	Fn9120(m, b+432, 4)
	a = m.M
	as = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = at
	Fn10157(m, b+416, b+248, 376, 5456544)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ax
	Fn9306(m, b+368, b+232, b+216)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	g = *(*float64)(unsafe.Add(a, uint32(l2)))
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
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
	w = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(w) {
		goto p
	}
	x = w
q:
	k = x
i:
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = k
	y = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = z
	az = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = z
	Fn9895(m, b+368, b+200, b+184, b+168, 1, b+360)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aV = *(*float64)(unsafe.Add(a, uint32(b)+368))
	aB = *(*int64)(unsafe.Add(a, uint32(b)+376))
	o = 3
	Fn9120(m, b+400, o)
	a = m.M
	aW = *(*float64)(unsafe.Add(a, uint32(b)+400))
	e = j + base.I32_trunc_sat_f64_u(aW)
	X = 1987
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(X)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(aB)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4694291983424815104
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 0
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = aV
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[53])))
	if p != 0 {
		goto r
	}
	Y = Fn10115(m, 712672)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+344)) = base.F64_convert_i32_u(Y)
	A = 72
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = A
	aC = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aE
	Fn9394(m, b+368, b+152, 2471352, b+136)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
s:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aM
	Fn9876(m, b+368, b+120, b+104, b+88, b+72)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
n:
	if t == 0 {
		goto h
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ar
	T = Fn10003(m, b+264)
	a = m.M
	if T == 0 {
		goto h
	}
	goto g
c:
	k = u<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto i
o:
	if base.F64_ge(g, float64(0)) == 0 {
		goto t
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto c
	}
t:
	ay = Fn9997(m, g)
	a = m.M
	k = ay
	goto i
p:
	x = 9221120237041090560
	goto q
r:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(p)
	goto s
}
func Fn5081(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var T, b, U, V, r, c, e, W, f, n, X, s, t, u, Y, Z int32
	var v, g, aa, h, o, ab, w, x, y, ac, ad, z, i, ae, j, p int32
	var af, A, B, C, ag, ah, ai, D, k, aj, l, q, ak, E, F, G int32
	var al, am int32
	var d, an, ao, ap, aq, H, I, ar, as, at, au, av, aw, J, K, ax int64
	var ay, az, aA, aB, aC, aD, aE, L, N, aF, aG, aH, aI, O, aJ, aK int64
	var aL, aM, aN, aO, P, Q, aP, aQ, aR, aS, aT, aU, aV, aW int64
	var aX, aY, aZ, a0, a1, a2, R, S, a3, a4 float64
	T = m.G0
	b = T - 2416
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(U-(b+368)) < 131073 {
		goto c
	}
	Fn8678(m, b+368)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	r = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	aX = *(*float64)(unsafe.Add(a, uint32(l1)))
	an = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if an == 7 {
		goto j
	}
	e = r
k:
	if e == 0 {
		f = r
		goto l
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = W
l:
	if f == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[54])))
	if int32(uint32(n)>>16) != f {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	s = c + X
	t = n & 65535
	u = t << 3
	ao = int64(*(*uint8)(unsafe.Add(a, uint32(s+t+u&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ao
	aY = *(*float64)(unsafe.Add(a, uint32(s+u+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aY
m:
	H = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = H
	ar = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = as
	Fn9881(m, b+352, b+240, b+224)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = 0
	aZ = *(*float64)(unsafe.Add(a, uint32(l1)))
	at = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if at == 7 {
		goto n
	}
	g = v
o:
	if g == 0 {
		h = v
		goto p
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = aa
p:
	if h == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[55])))
	if int32(uint32(o)>>16) != h {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	w = c + ab
	x = o & 65535
	y = x << 3
	au = int64(*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = au
	a0 = *(*float64)(unsafe.Add(a, uint32(w+y+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = a0
q:
	J = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = J
	ax = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ay = *(*int64)(unsafe.Add(a, uint32(l1)))
	az = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ax
	Fn9870(m, b+320, b+192, b+176, b+160)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	z = 0
	a1 = *(*float64)(unsafe.Add(a, uint32(l1)))
	aB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aB == 7 {
		goto r
	}
	i = z
s:
	if i == 0 {
		j = z
		goto t
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = ae
t:
	if j == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[56])))
	if int32(uint32(p)>>16) != j {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	A = c + af
	B = p & 65535
	C = B << 3
	aC = int64(*(*uint8)(unsafe.Add(a, uint32(A+B+C&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aC
	a2 = *(*float64)(unsafe.Add(a, uint32(A+C+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = a2
u:
	L = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = L
	aF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aG = *(*int64)(unsafe.Add(a, uint32(l1)))
	aH = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aF
	Fn9870(m, l0, b+128, b+112, b+96)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if 1 < uint64(O+-1) {
		goto v
	}
	R = *(*float64)(unsafe.Add(a, uint32(l0)))
	S = float64(0)
	if base.F64_gt(R, S)|base.F64_lt(R, S) != 1 {
		goto b
	}
g:
	m.G0 = b + 2416
	return
a:
	return
j:
	e = base.I32_trunc_sat_f64_u(aX)
	goto k
d:
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aq
	Fn9162(m, b+272, b+256, 264744, 3382368)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto m
n:
	g = base.I32_trunc_sat_f64_u(aZ)
	goto o
e:
	av = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aw
	Fn9162(m, b+272, b+208, 264936, 3382440)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto q
r:
	i = base.I32_trunc_sat_f64_u(a1)
	goto s
f:
	aD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aE
	Fn9162(m, b+272, b+144, 293616, 3382512)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto u
b:
	D = 0
	a3 = *(*float64)(unsafe.Add(a, uint32(l1)))
	aL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aL == 7 {
		goto w
	}
	k = D
x:
	if k == 0 {
		l = D
		goto y
	}
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = aj
y:
	if l == 0 {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[57])))
	if int32(uint32(q)>>16) != l {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	E = c + ak
	F = q & 65535
	G = F << 3
	aM = int64(*(*uint8)(unsafe.Add(a, uint32(E+F+G&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aM
	a4 = *(*float64)(unsafe.Add(a, uint32(E+G+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = a4
i:
	P = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = P
	aP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	aR = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aP
	aT = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aU
	Fn9876(m, b+272, b+48, b+32, b+16, b)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aW
	goto g
v:
	if O == 0 {
		goto b
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aK
	ai = Fn10003(m, b+80)
	a = m.M
	if ai != 0 {
		goto g
	}
	goto b
w:
	k = base.I32_trunc_sat_f64_u(a3)
	goto x
h:
	aN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aO
	Fn9162(m, b+272, b+64, 293528, 3382584)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn5246(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var C, b, D, E, k, e, F, n, f, G, o, H, I, J, K, L int32
	var g, i, N, d, p, O, P, Q, R, S, T, U, V, W int32
	var c, X, Y, q, Z, aa, ab, r, ac, ad, ae, s, af, ag, ah, ai int64
	var aj, ak, al, j, am, an, ao, ap, aq, ar, as, at, t, au, av, aw int64
	var ax, u, ay, az, aA, aB, aC, aD, aE, aF, v, w, x, aG, l, y int64
	var z, aH, aI, aJ, aK, aL, aM, aN, aO int64
	var aP, aQ, aR, aS, aT, aU, aV, h, aW, A, B float64
	C = m.G0
	b = C - 2656
	m.G0 = b
	if 33030144 <= uint32(b+608) {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(D-(b+608)) < 131073 {
		goto c
	}
	Fn8678(m, b+608)
	a = m.M
	E = m.ExcPending
	if E != 0 {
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
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	e = k + l1
	aP = *(*float64)(unsafe.Add(a, uint32(e)+2552))
	X = int64(*(*uint8)(unsafe.Add(a, uint32(e)+2560)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = X
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = aP
	aQ = *(*float64)(unsafe.Add(a, uint32(e)+1608))
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = Y
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = aQ
	q = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[58]))))
	aR = *(*float64)(unsafe.Add(a, uint32(l4)))
	Z = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	aS = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[59])))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = q
	aa = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	Fn9881(m, b+544, b+344, b+328)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	aT = *(*float64)(unsafe.Add(a, uint32(b)+544))
	ab = *(*int64)(unsafe.Add(a, uint32(b)+552))
	n = 3
	Fn9120(m, b+544, n)
	a = m.M
	aU = *(*float64)(unsafe.Add(a, uint32(b)+544))
	f = k + base.I32_trunc_sat_f64_u(aU)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(Z)
	G = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(G)
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(ab)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4682409355105009664
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = aR
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = aT
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(n)
	o = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[60])))
	if o != 0 {
		goto h
	}
	H = Fn10115(m, 724640)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(H)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = r
	ac = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ae
	Fn9394(m, b+400, b+312, 2480424, b+296)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
i:
	aV = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[17])))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = aV
	s = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[18]))))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = s
	af = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = af
	Fn10157(m, b+512, b+280, 721384, 5492472)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = al
	Fn9870(m, b+496, b+264, b+248, b+232)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = j
	am = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ar
	Fn9876(m, b+400, b+216, b+200, b+184, b+168)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = at
	t = *(*int64)(unsafe.Add(a, uint32(b)+408))
	h = *(*float64)(unsafe.Add(a, uint32(b)+400))
	g = b + 368
	i = b + 152
	N = m.G0
	d = N - 48
	m.G0 = d
	p = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if p == 6 {
		goto j
	}
	if p != 33 {
		goto k
	}
	au = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = au
	av = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = av
	Fn8721(m, d+32, d+16)
	a = m.M
	aw = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = ax
	Fn8779(m, g, d)
	a = m.M
d:
	m.G0 = d + 48
	u = *(*int64)(unsafe.Add(a, uint32(b)+376))
	if 1 < uint64(u+-1) {
		goto l
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+368))
	B = float64(0)
	if base.F64_gt(A, B)|base.F64_lt(A, B) == 1 {
		goto e
	}
f:
	Fn10017(m, 42, 243456)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
h:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(o)
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	aW = *(*float64)(unsafe.Add(a, uint32(i)))
	P = *(*int32)(unsafe.Add(a, uint32(O+base.I32_trunc_sat_f64_u(aW))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[2]))))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(int32(uint32(Q)>>4) & 1)
	goto d
k:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	goto d
e:
	Fn9120(m, b+480, 4)
	a = m.M
	aA = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aB
	Fn10157(m, b+464, b+120, 376, 5492544)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aF
	Fn9306(m, b+400, b+104, b+88)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	v = t + -1
	if 3 < uint64(v) {
		goto b
	}
	switch base.I32_wrap_i64(v) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto m
	}
	w = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(w) {
		goto n
	}
	x = w
o:
	l = x
g:
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = l
	y = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = z
	aH = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	Fn9895(m, b+448, b+72, b+56, b+40, 1, b+360)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if V == 0 {
		goto p
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aM
	Fn10004(m, l0, b+24, b+8)
	a = m.M
q:
	m.G0 = b + 2656
	return
l:
	if u == 0 {
		goto f
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = az
	R = Fn10003(m, b+136)
	a = m.M
	if R == 0 {
		goto f
	}
	goto e
b:
	l = t<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto g
m:
	if base.F64_ge(h, float64(0)) == 0 {
		goto r
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto b
	}
r:
	aG = Fn9997(m, h)
	a = m.M
	l = aG
	goto g
n:
	x = 9221120237041090560
	goto o
p:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aO
	goto q
}
func Fn6111(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var X, b, Y, Z, aa, x, ab, o, i, y, p, q, c, z, ac, ad int32
	var A, ae, af, ag, ah, ai, B, aj, d, ak, al, am, an, C, j, ao int32
	var ap int32
	var g, aq, ar, D, E, as, at, au, av, e, aw, r, F, ax, ay, s int64
	var az, aA, t, f, G, H, aB, aC, h, I, J, aD, K, aE, aF, aG int64
	var aH, L, N, O, aI, aJ, P, aK, k, aL, aM, aN, Q, R int64
	var aO, aP, aQ, aR, S, aS, u, v, w, T, l, U, V, aT, W, aU float64
	var n float64
	X = m.G0
	b = X - 2416
	m.G0 = b
	if 33030144 <= uint32(b+352) {
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(Y-(b+352)) < 131073 {
		goto h
	}
	Fn8678(m, b+352)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
h:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = g
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ar
	Fn8719(m, b+2400, b+208)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aO = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	if base.F64_eq(aO, float64(0)) != 0 {
		goto i
	}
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = D
	aP = *(*float64)(unsafe.Add(a, uint32(l2)))
	x = 0
	E = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if E == 72 {
		o = x
		goto m
	}
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = at
	Fn9115(m, b+336, b+192)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = av
	Fn10116(m, b+176)
	a = m.M
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+336))
	o = base.I32_trunc_sat_f64_u(aQ)
m:
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	y = base.I32_trunc_sat_f64_u(aP)
	p = i + y
	q = i + o
	c = x
b:
	if E != 72 {
		goto n
	}
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if z <= c {
		goto j
	}
	if uint32(z) <= uint32(c) {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(ac) <= uint32(c) {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(p)+4))
	e = *(*int64)(unsafe.Add(a, uint32(i+ad+c<<3)))
	if e == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(e) {
		goto o
	}
	u = base.F64_reinterpret_i64(e)
	s = 1
k:
	l = u
	d = c + 1
	h = s
d:
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = h
	I = 4683710627116482560
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = I
	J = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = J
	aD = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aD
	Fn6078(m, b+2400, b+112, b+96)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	if 1 < uint64(K+-1) {
		goto p
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	V = float64(0)
	if base.F64_gt(U, V)|base.F64_lt(U, V) != 1 {
		c = d
		goto b
	}
l:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aH
	Fn10157(m, b+2400, b+64, 130592, 5454672)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = L
	aT = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = aT
	if L&4294967167 != 67 {
		c = d
		goto b
	}
	N = 4694366475337596928
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = N
	O = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = O
	aI = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = O
	Fn9879(m, b+2400, b+48, b+32)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	C = 1
	W = float64(1)
	P = 2
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	if aK != 1 {
		j = C
		k = P
		n = W
		goto e
	}
	aU = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	if base.F64_eq(aU, float64(-1)) != 0 {
		c = d
		goto b
	}
	j = C
	k = P
	n = W
e:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+344))
	if aL != 0 {
		goto q
	}
	if o == 0 {
		goto r
	}
q:
	Fn10117(m)
	a = m.M
	aM = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aN
	Fn9116(m, b+2400, b+16)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
r:
	if j == 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*float64)(unsafe.Add(a, uint32(l0))) = n
s:
	m.G0 = b + 2416
	return
a:
	return
i:
	Q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Q
	R = 4694366475337596928
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = R
	*(*int64)(unsafe.Add(a, uint32(b))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Q
	Fn6110(m, l0, l1, b)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto s
j:
	j = 0
	k = 0
	n = float64(0)
	goto e
n:
	az = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aA
	Fn9207(m, b+2400, b+160)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	v = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(ag) < 3 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(ah) <= 2 {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)+4))
	f = *(*int64)(unsafe.Add(a, uint32(i+ai)+16))
	if f == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(f) {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = f
g:
	H = *(*int64)(unsafe.Add(a, uint32(b)+280))
	if 1 < uint64(H+-1) {
		goto u
	}
	w = float64(0)
	T = *(*float64)(unsafe.Add(a, uint32(b)+272))
	if base.F64_gt(T, w)|base.F64_lt(T, w) != 1 {
		l = v
		d = c
		h = t
		goto d
	}
	j = 0
	k = 0
	n = w
	goto e
c:
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(y)
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = F
	ax = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ax
	Fn9424(m, b+2400, b+128, c)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	aS = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	u = aS
	s = ay
	goto k
o:
	if e&4398046511104 == 0 {
		goto v
	}
	A = b + 2400
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(A))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	aR = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	S = aR
	r = aw
w:
	if base.I32_wrap_i64(r) != 0 {
		u = S
		s = r
		goto k
	}
	goto c
v:
	S = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	r = int64(uint64(e)>>43) & 255
	goto w
f:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = G
	goto g
t:
	if f&4398046511104 != 0 {
		B = b + 272
		*(*int64)(unsafe.Add(a, uint32(B)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(B))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto g
u:
	if H == 0 {
		l = v
		d = c
		h = t
		goto d
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aC
	aj = Fn10003(m, b+144)
	a = m.M
	if aj != 0 {
		goto j
	}
	l = v
	d = c
	h = t
	goto d
p:
	if K == 0 {
		c = d
		goto b
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aF
	al = Fn10003(m, b+80)
	a = m.M
	if al == 0 {
		c = d
		goto b
	}
	goto l
	goto l
}
func Fn6766(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var E, b, F, G, l, f, H, I, o, p, e, J, q, K, L, N int32
	var O, g, i, P, d, r, Q, R, S, T, U, V, W, X, Y int32
	var c, s, Z, aa, ab, ac, ad, ae, af, ag, ah, t, ai, aj, ak, j int64
	var u, al, am, an, k, ao, ap, aq, ar, as, at, v, au, av, aw, ax int64
	var ay, az, w, aA, aB, aC, aD, aE, aF, aG, aH, x, y, z, aI, n int64
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU int64
	var aV, A, aW, aX, B, aY, aZ, a0, a1, h, a2, C, D float64
	E = m.G0
	b = E - 2624
	m.G0 = b
	if 33030144 <= uint32(b+576) {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(F-(b+576)) < 131073 {
		goto c
	}
	Fn8678(m, b+576)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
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
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	f = l + l1
	s = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[61]))))
	aV = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[62])))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = s
	Z = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = s
	Fn9164(m, b+432, b+328, b+312)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	A = float64(0)
	aW = *(*float64)(unsafe.Add(a, uint32(b)+432))
	if base.F64_eq(aW, A) != 0 {
		goto h
	}
	ac = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ad
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+8)))
	aX = *(*float64)(unsafe.Add(a, uint32(l6)))
	o = I
	B = aX
i:
	ag = int64(*(*uint8)(unsafe.Add(a, uint32(f)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ag
	aY = *(*float64)(unsafe.Add(a, uint32(f)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = aY
	aZ = *(*float64)(unsafe.Add(a, uint32(l5)))
	ah = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	p = 3
	Fn9120(m, b+528, p)
	a = m.M
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+528))
	e = l + base.I32_trunc_sat_f64_u(a0)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(ah)
	J = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(J)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(o)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4694443372432064512
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = aZ
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = B
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(p)
	q = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[63])))
	if q != 0 {
		goto j
	}
	K = Fn10115(m, 733424)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(K)
	t = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = t
	ai = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ak
	Fn9394(m, b+432, b+296, 2488488, b+280)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
k:
	a1 = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[64])))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = a1
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = j
	u = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[65]))))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = j
	al = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = an
	Fn9870(m, b+496, b+264, b+248, b+232)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = k
	ao = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = at
	Fn9876(m, b+432, b+216, b+200, b+184, b+168)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+440))
	h = *(*float64)(unsafe.Add(a, uint32(b)+432))
	au = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = av
	g = b + 352
	i = b + 152
	P = m.G0
	d = P - 48
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if r == 6 {
		goto l
	}
	if r != 33 {
		goto m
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
	Fn8779(m, g, d)
	a = m.M
d:
	m.G0 = d + 48
	w = *(*int64)(unsafe.Add(a, uint32(b)+360))
	if 1 < uint64(w+-1) {
		goto n
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+352))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) == 1 {
		goto e
	}
f:
	Fn10017(m, 42, 243456)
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
h:
	ae = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = af
	o = 7
	B = A
	goto i
j:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(q)
	goto k
l:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	a2 = *(*float64)(unsafe.Add(a, uint32(i)))
	R = *(*int32)(unsafe.Add(a, uint32(Q+base.I32_trunc_sat_f64_u(a2))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[2]))))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(int32(uint32(S)>>4) & 1)
	goto d
m:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	goto d
e:
	Fn9120(m, b+480, 4)
	a = m.M
	aC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aD
	Fn10157(m, b+464, b+120, 376, 5508528)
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
	Fn9306(m, b+432, b+104, b+88)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	x = v + -1
	if 3 < uint64(x) {
		goto b
	}
	switch base.I32_wrap_i64(x) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto o
	}
	y = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(y) {
		goto p
	}
	z = y
q:
	n = z
g:
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = n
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
	Fn9895(m, b+448, b+72, b+56, b+40, 1, b+344)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if X == 0 {
		goto r
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aS
	Fn10004(m, l0, b+24, b+8)
	a = m.M
s:
	m.G0 = b + 2624
	return
n:
	if w == 0 {
		goto f
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aB
	T = Fn10003(m, b+136)
	a = m.M
	if T == 0 {
		goto f
	}
	goto e
b:
	n = v<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto g
o:
	if base.F64_ge(h, float64(0)) == 0 {
		goto t
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto b
	}
t:
	aI = Fn9997(m, h)
	a = m.M
	n = aI
	goto g
p:
	z = 9221120237041090560
	goto q
r:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aU
	goto s
}
func Fn6815(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, b, u, v, w, i, g, j, k, x, y, z, A, B, l, C int32
	var D, n, E, F, G, H, I, J, K, L, N, O, P, d int32
	var c, o, Q, R, S, T, U, V, p, W, X, Y, Z, aa, h, ab int64
	var ac, ad, ae, af, ag, ah, ai, e, aj, ak, al, am, an, ao, ap, aq int64
	var q, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int64
	var aG, aH, aI, f, aJ, aK, aL, aM, aN, aO, aP, aQ int64
	var aR, aS, aT, r, s float64
	t = m.G0
	b = t - 2608
	m.G0 = b
	if 33030144 <= uint32(b+544) {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(u-(b+544)) < 131073 {
		goto e
	}
	Fn8678(m, b+544)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
e:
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
	w = 0
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	g = Fn10114(m, w, 1)
	a = m.M
	j = i + g
	aR = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(j)+8)) = aR
	o = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(o)
	k = base.I32_wrap_i64(o)
	if uint32(k) < 3 {
		goto j
	}
	Fn10056(m, g)
	a = m.M
j:
	switch k + -11 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = V
	Fn10157(m, b+528, b+352, 293344, 4842528)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
f:
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = 0
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = p
	W = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if W != p {
		goto m
	}
	aS = *(*float64)(unsafe.Add(a, uint32(b)+528))
	if base.F64_gt(aS, float64(0)) != 0 {
		goto g
	}
	d = l2
b:
	aP = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aQ
	m.G0 = b + 2608
	return
a:
	return
k:
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = T
	Fn8796(m, b+528, b+384)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto f
l:
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = R
	Fn8760(m, b+528, b+368)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto f
g:
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if h == 0 {
		goto h
	}
	aT = *(*float64)(unsafe.Add(a, uint32(l2)))
	l = base.I32_trunc_sat_f64_u(aT)
	if h != 7 {
		goto n
	}
	if l == 0 {
		goto h
	}
n:
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	D = Fn10113(m, C+8480, g)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(D)
	n = base.I32_wrap_i64(h)
	if n == 81 {
		goto o
	}
	if n != 72 {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(i+l)+12))
	if E == 0 {
		goto q
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ac
	Fn10157(m, b+464, b+160, 129848, 4842672)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	ah = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = af
	Fn9870(m, b+480, b+144, b+128, b+112)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
r:
	an = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ao
	d = b + 496
	goto b
m:
	X = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aa
	A = Fn10149(m, b+336, b+320)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 1 {
		d = l2
		goto b
	}
	goto g
i:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aO
	d = b + 496
	goto b
c:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = f
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	Fn9052(m, b+480, b+208, b+192, b+176)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto i
h:
	Fn10017(m, 42, 97192)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aC
	Fn10157(m, b+448, b+48, 129848, 6273528)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aG = *(*int64)(unsafe.Add(a, uint32(l2)))
	aH = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b))) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aF
	Fn9870(m, b+496, b+32, b+16, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	d = b + 496
	goto b
o:
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aq
	Fn8778(m, b+416, b+304)
	a = m.M
	q = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if 1 < uint64(q+-1) {
		goto s
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+416))
	s = float64(0)
	if base.F64_gt(r, s)|base.F64_lt(r, s) == 1 {
		goto d
	}
	goto c
q:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = e
	aj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	Fn8724(m, b+480, b+96, b+80, b+64)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto r
d:
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = au
	Fn10157(m, b+464, b+272, 129848, 4842744)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	az = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ax
	Fn9870(m, b+480, b+256, b+240, b+224)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto i
s:
	if q == 0 {
		goto c
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = as
	I = Fn10003(m, b+288)
	a = m.M
	if I == 0 {
		goto c
	}
	goto d
	goto d
}
func Fn6896(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var G, b, H, I, J, n, r, K, L, N, O, P, s, h, Q, i int32
	var R, t, u, d, S, T, U, v, V, W, j, k, w, X, Y int32
	var e, x, g, Z, aa, y, z, ab, ac, ad, ae, af, ag, ah, ai, aj int64
	var ak, al, am, an, ao, ap, aq, f, ar, as, at, au, A, B, av, C int64
	var aw, ax, ay, az, aA, D, aB, o, aC, aD, aE, aF, aG, aH, aI, aJ int64
	var aK, aL, p int64
	var E, l, c, F, aM, aN, aO, q float64
	G = m.G0
	b = G - 2432
	m.G0 = b
	if 33030144 <= uint32(b+352) {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(H-(b+352)) < 131073 {
		goto f
	}
	Fn8678(m, b+352)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
f:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = e
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e
	J = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	E = float64(0)
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	g = x
	l = E
	c = E
k:
	if r == 72 {
		goto l
	}
	Z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aa
	Fn9872(m, b+2416, b+240)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	F = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	y = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = F
	z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = z
	if y != z {
		goto m
	}
	if base.F64_lt(c, F) != 0 {
		goto g
	}
h:
	if g&-129 != 67 {
		goto n
	}
	i = -32
o:
	R = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[66])))
	if R != base.I32_trunc_sat_f64_u(l) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[67]))) = 0
p:
	t = i + 4
	if t != 0 {
		i = t
		goto o
	}
n:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*float64)(unsafe.Add(a, uint32(l0))) = l
	m.G0 = b + 2432
	return
a:
	return
b:
	j = Fn10049(m, J, 72)
	a = m.M
	k = n + j
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = j + 16
	w = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = w
	az = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aA
	Fn10109(m, j, w, b+80)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(j)
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = D
	aB = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aB
	Fn9495(m, b+2416, b+64)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = o
	aC = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aC
	if g&4294967167 != 67 {
		goto q
	}
	if o&4294967167 != 67 {
		goto c
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b))) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aG
	Fn10122(m, b+2416, b+16, b)
	a = m.M
r:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	aO = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	p = aL
	q = aO
s:
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = q
	g = p
	l = q
	c = base.F64_add(c, float64(1))
	goto k
t:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = c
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
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(S) <= uint32(d) {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(T) <= uint32(d) {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(h)+4))
	f = *(*int64)(unsafe.Add(a, uint32(n+U+d<<3)))
	if f == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(f) {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = f
e:
	B = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = B
	av = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = av
	if base.I32_wrap_i64(B) != 0 {
		goto w
	}
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(s)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = C
	aw = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aw
	Fn9424(m, b+288, b+96, d)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
w:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ay
	goto b
l:
	aM = *(*float64)(unsafe.Add(a, uint32(l2)))
	s = base.I32_trunc_sat_f64_u(aM)
	h = n + s
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if base.F64_lt(c, base.F64_convert_i32_u(Q)) != 0 {
		goto t
	}
	goto h
g:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = c
	if r&-129 != 67 {
		goto x
	}
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ai
	Fn9060(m, b+2416, b+160, b+144)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ak
	goto b
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ae
	L = Fn10149(m, b+224, b+208)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != -1 {
		goto h
	}
	goto g
x:
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ao
	Fn9878(m, b+2416, b+192, b+176)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aq
	goto b
i:
	if base.F64_gt(c, float64(0)) != 0 {
		goto y
	}
	u = 0
z:
	d = u
	goto u
y:
	u = -1
	goto z
d:
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = A
	goto e
j:
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = au
	Fn9878(m, b+304, b+128, b+112)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
v:
	if f&4398046511104 != 0 {
		v = b + 2416
		*(*int64)(unsafe.Add(a, uint32(v)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(v))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto e
c:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aK
	Fn9559(m, b+2416, b+48, b+32)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto r
q:
	if g != 1 {
		goto c
	}
	if o != 1 {
		goto c
	}
	aN = *(*float64)(unsafe.Add(a, uint32(b)+288))
	p = 1
	q = base.F64_add(l, aN)
	goto s
}
func Fn7408(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var S, b, T, U, V, f, h, d, n, o, W, p, X, Y, Z, aa int32
	var ab, ac, q, r, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap, aq, g, e, s, ar, as, at, au, av, aw, ax, ay int32
	var c, t, u, v, az, w, aA, i, x, y, z, aB, A, aC, aD, B int64
	var C, D, aE, aF, aG, E, aH, F, G, aI, aJ, aK, aL, j, H, I int64
	var aM, aN, aO, aP, aQ, J int64
	var K, L, k, aR, N, O, P, Q, l, R float64
	S = m.G0
	b = S - 2512
	m.G0 = b
	if 33030144 <= uint32(b+464) {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(T-(b+464)) < 131073 {
		goto c
	}
	Fn8678(m, b+464)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	V = 0
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	h = Fn10114(m, l2, 1)
	a = m.M
	d = f + h
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	W = Fn10113(m, o+4424, V)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 6
	K = base.F64_convert_i32_u(W)
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = K
	p = f + n
	X = 6
	*(*uint8)(unsafe.Add(a, uint32(p)+64)) = uint8(X)
	*(*float64)(unsafe.Add(a, uint32(p)+56)) = K
	Fn10056(m, n)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, _consts[68]))
	if Y != 0 {
		L = float64(87784)
		goto h
	}
	Z = Fn9337(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	L = base.F64_convert_i32_u(Z)
h:
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = L
	t = 6
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = t
	u = 4681404951233036288
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = u
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = v
	az = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = az
	Fn9303(m, b+336, b+224, b+208, 597382131)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	k = *(*float64)(unsafe.Add(a, uint32(b)+336))
	w = *(*int64)(unsafe.Add(a, uint32(b)+344))
	if w != 0 {
		N = k
		i = w
		goto d
	}
	if base.I32_trunc_sat_f64_u(k) == 0 {
		goto i
	}
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(ac)
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = k
e:
	ad = *(*int32)(unsafe.Add(a, _consts[68]))
	if ad != 0 {
		O = float64(87784)
		goto j
	}
	ae = Fn9337(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	O = base.F64_convert_i32_u(ae)
j:
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = O
	x = 6
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = x
	y = 4681403301965594624
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = y
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = z
	aB = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aB
	Fn9303(m, b+432, b+192, b+176, -1177073701)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if 1 < uint64(A+-1) {
		goto k
	}
	P = *(*float64)(unsafe.Add(a, uint32(b)+432))
	Q = float64(0)
	if base.F64_gt(P, Q)|base.F64_lt(P, Q) == 1 {
		goto f
	}
b:
	at = *(*int32)(unsafe.Add(a, _consts[68]))
	if at != 0 {
		R = float64(87784)
		goto l
	}
	au = Fn9337(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	R = base.F64_convert_i32_u(au)
l:
	j = 6
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = R
	aw = Fn10113(m, o+4425, h)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(aw)
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = j
	H = 4681404951233036288
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = H
	I = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	aM = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b))) = aO
	Fn9183(m, b+336, b+32, b+16, b, 597382131)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ay == 0 {
		goto m
	}
	aP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aQ
n:
	m.G0 = b + 2512
	return
a:
	return
d:
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(i)
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = N
	if uint32(base.I32_wrap_i64(i)) < 3 {
		goto e
	}
	Fn10056(m, h)
	a = m.M
	goto e
i:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 37
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(q)
	r = f + q
	aA = int64(*(*uint8)(unsafe.Add(a, uint32(r)+112)))
	aR = *(*float64)(unsafe.Add(a, uint32(r)+104))
	N = aR
	i = aA
	goto d
f:
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[68]))
	if aj == ai {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 6
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = 4680768883756367872
	l = float64(87784)
g:
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = l
	B = 6
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = B
	C = 4681403301965594624
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = C
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = D
	aE = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aE
	Fn9303(m, b+368, b+144, b+128, -1177073701)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	g = Fn10049(m, aq, 72)
	a = m.M
	e = f + g
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g + 16
	s = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	aF = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aG
	Fn10109(m, g, s, b+112)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e))) = 2
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4632233691727265792
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(g)
	E = 72
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = E
	aH = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aH
	Fn8761(m, b+352, b+96)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = F
	G = 4681403301965594624
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = F
	aI = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aL
	Fn9183(m, b+336, b+80, b+64, b+48, -1177073701)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto b
k:
	if A == 0 {
		goto b
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aD
	ah = Fn10003(m, b+160)
	a = m.M
	if ah == 0 {
		goto b
	}
	goto f
o:
	ak = Fn9337(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(ak)
	am = *(*int32)(unsafe.Add(a, _consts[68]))
	if am != 0 {
		l = float64(87784)
		goto g
	}
	an = Fn9337(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	l = base.F64_convert_i32_u(an)
	goto g
m:
	J = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
	goto n
}
func Fn7471(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, A, g, B, C, D, E int32
	var d, e, h, F, G, H, I, J, i, K, L int32
	var c, N, O, P, Q, j, R, S, T, k, U, V, W, X, Y, Z int64
	var l, n, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, o, ak, al, am int64
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, f, aB int64
	var aC, aD, aE, aF, p, aG, aH, q, aI, aJ, aK, aL, aM, aN, aO, aP int64
	var aQ, aR, aS, aT float64
	r = m.G0
	b = r - 4592
	m.G0 = b
	if 33030144 <= uint32(b+496) {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(s-(b+496)) < 131073 {
		goto b
	}
	Fn8678(m, b+496)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	c = 0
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
	N = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = Q
	Fn7470(m, b+480, b, b+320, b+304)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = j
	R = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = R
	if base.I32_wrap_i64(j) != 0 {
		goto e
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+464))
	if base.I32_trunc_sat_f64_u(aQ) == 0 {
		goto f
	}
e:
	S = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
g:
	m.G0 = b + 4592
	return
a:
	return
c:
	Fn10017(m, 42, 96968)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if 33030144 <= uint32(b+2544) {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(v-(b+2544)) < 131073 {
		goto d
	}
	Fn8678(m, b+2544)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
d:
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if k == 0 {
		goto c
	}
	if k != 7 {
		goto h
	}
	aR = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(aR) == 0 {
		goto c
	}
h:
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = V
	Fn10157(m, b+464, b+288, 128576, 3765552)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = X
	aS = *(*float64)(unsafe.Add(a, uint32(b)+464))
	y = *(*int32)(unsafe.Add(a, uint32(b)+472))
	Fn10157(m, b+432, b+272, 439816, 3765624)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = Z
	if y != 72 {
		goto i
	}
	A = 0
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	B = *(*int32)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(aS))+12))
	if B == A {
		goto j
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = l
	Fn10157(m, b+400, b+192, 111680, 3765696)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = af
	Fn9870(m, b+2544, b+176, b+160, b+144)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ah
k:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aq
l:
	f = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = f
	aB = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aF
	if base.I32_wrap_i64(f) != 4 {
		goto m
	}
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = p
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aH
	q = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	Fn9070(m, b+416, 1, b+64, b+48)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
n:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aN = *(*int64)(unsafe.Add(a, uint32(l3)))
	aO = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b))) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aM
	Fn9873(m, l0, b+32, b+16, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto g
i:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = as
	Fn10157(m, b+384, b+256, 111680, 6216936)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ay
	Fn9870(m, b+2544, b+240, b+224, b+208)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aA
	goto l
j:
	E = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	d = Fn10049(m, E, 72)
	a = m.M
	e = g + d
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d + 16
	h = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	ai = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aj
	Fn10109(m, d, h, b+128)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(d)
	o = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = o
	ak = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = am
	Fn9301(m, b+2544, b+112, b+96)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ao
	goto k
m:
	if f == 1 {
		i = b + 2544
		goto o
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aJ
	Fn9067(m, b+336, b+80)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	i = b + 336
o:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 1
	aT = *(*float64)(unsafe.Add(a, uint32(i)))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_add(aT, float64(-1))
	goto n
}
func Fn7486(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var x, b, n, y, z, A, B, C, D, E, F, G, H, I, J, K int32
	var L, N, O, P, o, p, c, Q, q, R, S, T, U int32
	var h, r, V, W, s, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah int64
	var ai, aj, ak, al, am, d, an, ao, i, ap, aq, ar, as, at, e, au int64
	var av, j, aw, ax, ay, az, aA, aB, t, aC, aD, aE, aF, aG, aH, aI int64
	var aJ, aK int64
	var aL, u, aM, aN, aO, aP, f, v, k, aQ, g, w, l, aR, aS, aT float64
	x = m.G0
	b = x - 4464
	m.G0 = b
	n = 33030144
	if uint32(n) <= uint32(b+368) {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(y-(b+368)) < 131073 {
		goto d
	}
	Fn8678(m, b+368)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
d:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = h
	if uint32(n) <= uint32(b+2416) {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(A-(b+2416)) < 131073 {
		goto e
	}
	Fn8678(m, b+2416)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
e:
	r = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if r == 0 {
		goto f
	}
	if r != 7 {
		goto i
	}
	aL = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(aL) == 0 {
		goto f
	}
i:
	V = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = W
	Fn10157(m, b+2416, b+256, 439744, 3768504)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = s
	u = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = u
	X = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Y
	Fn10157(m, b+2416, b+240, 439760, 3768576)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = Z
	aM = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = aM
	aa = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ab
	Fn10157(m, b+2416, b+224, 439776, 3768648)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	aN = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	ad = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ae
	Fn10157(m, b+2416, b+208, 439800, 3768720)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = af
	aO = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = aO
	ag = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ah
	Fn10157(m, b+2416, b+192, 440024, 3768792)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ai
	aP = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = aP
	aj = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ak
	Fn7487(m, b+2416, b+176)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = am
	Fn10157(m, b+2416, b+160, 182856, 3768936)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	f = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	d = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = f
	if 1 < uint64(d+-1) {
		goto j
	}
	v = float64(0)
	if base.F64_gt(f, v)|base.F64_lt(f, v) != 1 {
		goto b
	}
	i = d
	k = f
g:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aq
	Fn10157(m, b+2416, b+128, 128576, 3769008)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	as = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = at
	Fn10157(m, b+2416, b+112, 437960, 3769080)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	g = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	e = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = g
	if 1 < uint64(e+-1) {
		goto k
	}
	w = float64(0)
	if base.F64_gt(g, w)|base.F64_lt(g, w) != 1 {
		goto c
	}
	l = g
	j = e
h:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ax
	Fn10157(m, b+2416, b+80, 128576, 3769152)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = az
	aR = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	aA = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	Fn10157(m, b+2416, b+64, 128576, 3769224)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	aS = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	aB = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	o = 8
	Fn9120(m, b+288, o)
	a = m.M
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	aT = *(*float64)(unsafe.Add(a, uint32(b)+288))
	c = p + base.I32_trunc_sat_f64_u(aT)
	*(*uint8)(unsafe.Add(a, uint32(c)+22)) = uint8(s)
	Q = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(Q)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(ar)
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(aA)
	*(*uint8)(unsafe.Add(a, uint32(c)+21)) = uint8(ac)
	*(*uint8)(unsafe.Add(a, uint32(c)+23)) = uint8(aB)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4613937818241073152
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = aQ
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = l
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = aR
	*(*float64)(unsafe.Add(a, uint32(c)+64)) = aN
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = u
	*(*float64)(unsafe.Add(a, uint32(c)+80)) = aS
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[69])))
	if q != 0 {
		goto l
	}
	R = Fn10115(m, 440088)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(R)
	t = 72
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	aC = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aE
	Fn9394(m, b+2416, b+48, 2259744, b+32)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
m:
	T = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if T == 0 {
		goto n
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aI
	Fn10004(m, l0, b+16, b)
	a = m.M
o:
	m.G0 = b + 4464
	return
a:
	return
f:
	Fn10017(m, 42, 96968)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	i = 0
	k = float64(0)
	goto g
j:
	if d == 0 {
		goto b
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ao
	J = Fn10003(m, b+144)
	a = m.M
	if J != 0 {
		i = d
		k = f
		goto g
	}
	goto b
c:
	l = float64(0)
	j = 0
	goto h
k:
	if e == 0 {
		goto c
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = av
	N = Fn10003(m, b+96)
	a = m.M
	if N != 0 {
		l = g
		j = e
		goto h
	}
	goto c
l:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(q)
	goto m
n:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aK
	goto o
}
func Fn7582(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var W, b, X, Y, Z, q, c, d, aa, e, j, ab, r, s, t, ac int32
	var ad, ae, u, f, af, g, k, ag, v, w, x, ah, ai, aj, y, h int32
	var ak, i, l, al, z, A, B, am, an int32
	var C, D, ao, ap, aq, ar, as, at, E, F, G, H, au, av, I, aw int64
	var ax, ay, az, aA, aB, aC, aD, n, o, J, K, aE, aF, aG, aH, p int64
	var aI, aJ, aK, aL, aM, aN, aO, L, N, O, P, aP, aQ, aR, aS int64
	var Q, R, aT, aU, S, T, aV, aW, U, V, aX, aY float64
	W = m.G0
	b = W - 2432
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(X-(b+384)) < 131073 {
		goto d
	}
	Fn8678(m, b+384)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
d:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(D+-1) {
		goto m
	}
	Q = *(*float64)(unsafe.Add(a, uint32(l2)))
	R = float64(0)
	if base.F64_gt(Q, R)|base.F64_lt(Q, R) == 1 {
		goto e
	}
f:
	q = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	aT = *(*float64)(unsafe.Add(a, uint32(l1)))
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aq == 7 {
		goto n
	}
	d = q
o:
	if d == 0 {
		e = q
		goto p
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = aa
p:
	if e == 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[70])))
	if int32(uint32(j)>>16) != e {
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	r = c + ab
	s = j & 65535
	t = s << 3
	ar = int64(*(*uint8)(unsafe.Add(a, uint32(r+s+t&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ar
	aU = *(*float64)(unsafe.Add(a, uint32(r+t+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = aU
q:
	E = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = F
	G = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = G
	H = 4637159503819702272
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = E
	au = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	av = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = au
	Fn9870(m, b+352, b+192, b+176, b+160)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+360))
	if 1 < uint64(I+-1) {
		goto r
	}
	S = *(*float64)(unsafe.Add(a, uint32(b)+352))
	T = float64(0)
	if base.F64_gt(S, T)|base.F64_lt(S, T) != 1 {
		goto b
	}
h:
	p = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = p
	aI = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aI
	if 1 < uint64(p+-1) {
		goto s
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+352))
	V = float64(0)
	if base.F64_gt(U, V)|base.F64_lt(U, V) != 1 {
		goto c
	}
i:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aS
t:
	m.G0 = b + 2432
	return
a:
	return
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto t
m:
	if D == 0 {
		goto f
	}
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ap
	Z = Fn10003(m, b+224)
	a = m.M
	if Z == 0 {
		goto f
	}
	goto e
n:
	d = base.I32_trunc_sat_f64_u(aT)
	goto o
g:
	as = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = at
	Fn9162(m, b+336, b+208, 267832, 3469776)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto q
b:
	ay = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = az
	u = 0
	aV = *(*float64)(unsafe.Add(a, uint32(l1)))
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aA == 7 {
		goto u
	}
	f = u
v:
	if f == 0 {
		g = u
		goto w
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = af
w:
	if g == 0 {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[71])))
	if int32(uint32(k)>>16) != g {
		goto j
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	v = c + ag
	w = k & 65535
	x = w << 3
	aB = int64(*(*uint8)(unsafe.Add(a, uint32(v+w+x&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aB
	aW = *(*float64)(unsafe.Add(a, uint32(v+x+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aW
x:
	n = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	J = 1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = J
	K = 4636596553866280960
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = o
	aE = *(*int64)(unsafe.Add(a, uint32(l1)))
	aF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aE
	Fn9870(m, b+272, b+112, b+96, b+80)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aH
	goto h
r:
	if I == 0 {
		goto b
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ax
	ae = Fn10003(m, b+144)
	a = m.M
	if ae != 0 {
		goto h
	}
	goto b
u:
	f = base.I32_trunc_sat_f64_u(aV)
	goto v
j:
	aC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aD
	Fn9162(m, b+272, b+128, 267832, 3469848)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto x
c:
	y = 0
	aX = *(*float64)(unsafe.Add(a, uint32(l1)))
	aL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aL == 7 {
		goto y
	}
	h = y
z:
	if h == 0 {
		i = y
		goto A
	}
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = ak
A:
	if i == 0 {
		goto k
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[72])))
	if int32(uint32(l)>>16) != i {
		goto k
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	z = c + al
	A = l & 65535
	B = A << 3
	aM = int64(*(*uint8)(unsafe.Add(a, uint32(z+A+B&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aM
	aY = *(*float64)(unsafe.Add(a, uint32(z+B+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aY
l:
	L = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = N
	O = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = O
	P = 4638707616191610880
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = L
	aP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aP
	Fn9870(m, b+336, b+32, b+16, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto i
s:
	if p == 0 {
		goto c
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aK
	aj = Fn10003(m, b+64)
	a = m.M
	if aj != 0 {
		goto i
	}
	goto c
y:
	h = base.I32_trunc_sat_f64_u(aX)
	goto z
k:
	aN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aO
	Fn9162(m, b+272, b+48, 267832, 3469920)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto l
	goto l
}
func Fn8047(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var I, b, l, n, J, K, L, o, p, N, O, q, g, h, d, r int32
	var P, Q, s, R, t, S, u, v, w, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, x, y, i int32
	var z, A, an, j, ao int32
	var c, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, B, C, aB int64
	var aC, aD, aE, k, aF, aG, aH, e, aI, aJ, aK, aL, f, aM, aN, aO int64
	var aP, D, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3 int64
	var a4, a5, a6, a7, a8, a9, E int64
	var F, G, H float64
	_, _, _, _, _ = L, O, P, W, ab
	I = m.G0
	b = I - 2672
	m.G0 = b
	l = -1
	n = 0
i:
	if l == 1 {
		w = n
		goto c
	}
	if 33030144 <= uint32(b+624) {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(J-(b+624)) < 131073 {
		goto d
	}
	Fn8678(m, b+624)
	a = m.M
	K = m.ExcPending
	if K != 0 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	L = 0
	o = *(*int32)(unsafe.Add(a, _consts[28]))
	p = o + 1
	*(*int32)(unsafe.Add(a, _consts[28])) = p
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	N = *(*int32)(unsafe.Add(a, _consts[29]))
	if o < N {
		t = p
		goto e
	}
	O = 0
	q = *(*int32)(unsafe.Add(a, _consts[28]))
	g = *(*int32)(unsafe.Add(a, _consts[29]))
	if q <= g {
		r = g
		goto j
	}
	h = g
k:
	if h != 0 {
		goto l
	}
	d = 8
m:
	if d < q {
		h = d
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[29])) = d
	r = d
j:
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[30]))
	s = Fn8674(m, Q, r*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[30])) = s
	if s != 0 {
		goto n
	}
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	E = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
	m.G0 = b + 2672
	return
b:
	goto o
a:
	am = int32(m.ExcTag)
	a9 = int64(m.ExcVals[0])
	m.ExcPending = 0
	if am == 0 {
		goto p
	}
	m.ExcPending = 1
q:
	return
c:
	if w != 0 {
		goto r
	}
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = au
	Fn9878(m, b+576, b+328, b+312)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aA
	Fn9870(m, b+496, b+296, b+280, b+264)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = C
	Fn10157(m, b+592, b+248, 3152, 4337736)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = X + -1
	aB = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aE
	Fn10157(m, b+448, b+232, 5512, 4337808)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = k
	aF = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aF
	if 1 < uint64(k+-1) {
		goto s
	}
	F = *(*float64)(unsafe.Add(a, uint32(b)+592))
	G = float64(0)
	if base.F64_gt(F, G)|base.F64_lt(F, G) == 1 {
		goto f
	}
g:
	ae = *(*int32)(unsafe.Add(a, _consts[73]))
	if ae != 0 {
		H = float64(87832)
		goto t
	}
	af = Fn9365(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	H = base.F64_convert_i32_u(af)
t:
	D = 6
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = D
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aS
	Fn9043(m, b+544, b+152, b+136)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+552))
	if ai != 32 {
		goto u
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aY
	Fn8768(m, b+528, b+40, b+24, b+8)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
e:
	S = *(*int32)(unsafe.Add(a, _consts[30]))
	u = S + t*164 + -164
	v = b + 396
	if v == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	w = 0
	goto c
n:
	R = *(*int32)(unsafe.Add(a, _consts[28]))
	t = R
	goto e
l:
	d = h << 1
	goto m
v:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = ac + -1
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = f
	aM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = f
	aO = *(*int64)(unsafe.Add(a, _consts[31]))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aO
	aP = *(*int64)(unsafe.Add(a, _consts[32]))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aP
	Fn9870(m, b+464, b+376, b+360, b+344)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
f:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = e
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e
	aK = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aL
	Fn9870(m, b+432, b+200, b+184, b+168)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
s:
	if k == 0 {
		goto g
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aH
	Z = Fn10003(m, b+216)
	a = m.M
	if Z == 0 {
		goto g
	}
	goto f
u:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a0
	Fn10157(m, b+512, b+120, 54560, 6244440)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a8
	Fn9876(m, b+528, b+104, b+88, b+72, b+56)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
p:
	x = int32(a9)
	m.G0 = b
	y = *(*int32)(unsafe.Add(a, uint32(x+4)))
	i = *(*int32)(unsafe.Add(a, uint32(x)))
	z = b + 396
	A = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if A == 0 {
		goto h
	}
	if z == 0 {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	if an == z {
		goto w
	}
	j = 0
x:
	if j != 0 {
		goto y
	}
	Fn66(m, i, y)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	l = j
	n = y
	goto i
h:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	j = A
	goto x
}
func Fn8785(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var P, Q, b, s, R, c, t, l, S, T, U, V, g, u, W, d int32
	var v, X, h, i, Y, e, w, Z, aa, ab, ac, ad, ae, af, ag, n int32
	var o, x, y, z, ah, ai, aj, ak, p, al, am, an, ao, ap, aq, ar int32
	var as int32
	var j, at, au, A, f, B, av, aw, ax, ay, az, aA, aB, aC, aD, aE int64
	var aF, aG, aH, aI, aJ, aK, C, D, aL, aM, q, E, F, G, aN, aO int64
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4 int64
	var a5, a6, a7, a8, a9, H, I, J, ba, bb, r, K, bc, k, bd, be int64
	var bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs int64
	var bt, bu, bv, bw, L, N, O float64
	P = 0
	j = 0
	Q = m.G0
	b = Q - 624
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = j
	at = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = au
	s = b + 608
	R = m.G0
	c = R - 16
	m.G0 = c
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	bt = *(*float64)(unsafe.Add(a, uint32(b+464)))
	l = t + base.I32_trunc_sat_f64_u(bt)
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if S == P {
		goto i
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if T != 0 {
		goto j
	}
i:
	A = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(c))) = A
b:
	av = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(s))) = aw
	m.G0 = c + 16
	ax = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ay
	Fn8720(m, b+592, b+448)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aA
	g = b + 544
	u = b + 432
	W = m.G0
	d = W - 48
	m.G0 = d
	aB = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aC
	Fn8721(m, d+32, d+16)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if v == 33 {
		goto k
	}
	if v != 6 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(g))) = 4607182418800017408
e:
	m.G0 = d + 48
	bu = *(*float64)(unsafe.Add(a, uint32(b)+544))
	if base.F64_eq(bu, float64(0)) != 0 {
		goto m
	}
	X = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if X == 0 {
		goto n
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aG
	h = b + 544
	i = b + 416
	Y = m.G0
	e = Y - 48
	m.G0 = e
	w = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if w == 6 {
		goto o
	}
	if w != 33 {
		goto p
	}
	aH = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aI
	Fn8721(m, e+32, e+16)
	a = m.M
	aJ = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e))) = aK
	Fn8779(m, h, e)
	a = m.M
f:
	m.G0 = e + 48
	bw = *(*float64)(unsafe.Add(a, uint32(b)+544))
	if base.F64_eq(bw, float64(0)) != 0 {
		goto q
	}
	C = 4672880437582888960
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = C
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = D
	aL = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = D
	Fn9224(m, b+544, b+400, b+384)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	L = *(*float64)(unsafe.Add(a, uint32(b)+544))
	q = *(*int64)(unsafe.Add(a, uint32(b)+552))
	E = q & 4294967295
	if E != 0 {
		goto g
	}
	if base.I32_trunc_sat_f64_u(L) != 0 {
		goto g
	}
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	af = 7
	ag = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	n = Fn10049(m, ag, af)
	a = m.M
	o = ae + n
	*(*int64)(unsafe.Add(a, uint32(o))) = 281474976972800
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ad
	x = n + 16
	y = 2147483647
	if uint32(x) < uint32(y) {
		goto r
	}
	z = y
s:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = z
	F = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = F
	G = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(n)
	aN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aN
	Fn9303(m, b+560, b+288, b+272, 132808088)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aS
	Fn9306(m, b+544, b+256, b+240)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a0
	Fn9894(m, l0, b+224, b+208, b+192, b+176)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
c:
	m.G0 = b + 624
	return
j:
	U = *(*int32)(unsafe.Add(a, uint32(l)+4))
	f = *(*int64)(unsafe.Add(a, uint32(t+U)))
	if f == 0 {
		B = 0
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = B
		*(*int64)(unsafe.Add(a, uint32(c))) = B
		goto b
	}
	if !(18444492273895866367 < uint64(f)) {
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(c))) = f
		goto b
	}
	if f&4398046511104 != 0 {
		Fn9998(m, c, f)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c))) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto b
a:
	return
l:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	goto e
k:
	aD = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = aE
	Fn8786(m, g, d)
	a = m.M
	goto e
t:
	Fn10017(m, 42, 26032)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn10017(m, 42, 26104)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn10017(m, 42, 26032)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn10017(m, 42, 25944)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn10017(m, 42, 25904)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	I = 4672917820978233344
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = I
	J = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = J
	ba = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = J
	Fn9224(m, b+544, b+160, b+144)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	O = *(*float64)(unsafe.Add(a, uint32(b)+544))
	r = *(*int64)(unsafe.Add(a, uint32(b)+552))
	K = r & 4294967295
	if K != 0 {
		goto h
	}
	if base.I32_trunc_sat_f64_u(O) != 0 {
		goto h
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bc
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = k
	bd = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = be
	bg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bh
	Fn9894(m, l0, b+48, b+32, b+16, b)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto c
o:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	bv = *(*float64)(unsafe.Add(a, uint32(i)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+base.I32_trunc_sat_f64_u(bv))))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+uint32(_consts[2]))))
	*(*float64)(unsafe.Add(a, uint32(h))) = base.F64_convert_i32_u(int32(uint32(ab)>>4) & 1)
	goto f
p:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	goto f
g:
	if E != 6 {
		goto u
	}
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = L
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = q
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a9
	Fn9933(m, b+576, b+368, b+352, b+336, b+320, b+304)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+584))
	p = base.I32_wrap_i64(H)
	if p&-129 == 67 {
		goto d
	}
	if p < 6 {
		goto d
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+576))
	if base.B2i32(p == 7)&base.B2i32(base.I32_trunc_sat_f64_u(N) == 0) != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	*(*float64)(unsafe.Add(a, uint32(l0))) = N
	goto c
r:
	z = x
	goto s
h:
	if K != 6 {
		goto t
	}
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = O
	bi = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = r
	bk = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bq
	Fn9933(m, b+576, b+128, b+112, b+96, b+80, b+64)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bs
	goto c
}
func Fn8841(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var al, b, am, an, ao, ap, v, aq, ar, w, as, f, i, x, r, y int32
	var at, s, z, au, av, A, B, C, D, aw, E, F, g, ax, ay, az int32
	var aA, aB, aC, G, H, j, aD, h, I, J, K, aE, L, aF, aG, N int32
	var O, aH, aI, P, Q, R, t, u, S, aJ, aK, T, U, V, W, X int32
	var aL int32
	var aM, Y, Z, aN, aa, aO, d, k, ab, aP, ac, ad, l, e, aQ, aR float64
	var n, ae, af, o, aS, c, aT float64
	var aU, aV, ag, aW, aX, ah, aY, aZ, a0, a1, a2, a3, a4, a5, ai, p int64
	var a6, a7, a8, aj, q, a9, ba, bb, ak, bc, bd, be, bf, bg, bh, bi int64
	var bj, bk, bl, bm, bn, bo, bp, bq, br, bs int64
	al = m.G0
	b = al - 400
	m.G0 = b
	am = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if am != 9 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 2
	an = *(*int32)(unsafe.Add(a, _consts[0]))
	aM = *(*float64)(unsafe.Add(a, uint32(l1)))
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(an+base.I32_trunc_sat_f64_u(aM))+4)))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(ao & 1)
j:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+344))
	if 1 < uint64(ag+-1) {
		goto k
	}
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = *(*float64)(unsafe.Add(a, uint32(b)+336))
	Z = float64(0)
	if base.F64_gt(Y, Z)|base.F64_lt(Y, Z) != 1 {
		t = v
		goto b
	}
	f = v
l:
	aN = *(*float64)(unsafe.Add(a, uint32(l1)))
	i = f + base.I32_trunc_sat_f64_u(aN)
	x = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = x
	r = Fn10106(m, x, 4)
	a = m.M
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aa = *(*float64)(unsafe.Add(a, uint32(l2)))
	y = base.I32_trunc_sat_f64_u(aa)
	at = *(*int32)(unsafe.Add(a, uint32(f+y)))
e:
	aO = *(*float64)(unsafe.Add(a, uint32(l1)))
	s = f + base.I32_trunc_sat_f64_u(aO)
	z = int32(*(*uint16)(unsafe.Add(a, uint32(s)+4)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(s)+20)))
	if au == 0 {
		goto m
	}
	aY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a1
	Fn9569(m, b+384, b+272, b+256, 2, z)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
n:
	d = *(*float64)(unsafe.Add(a, uint32(b)+384))
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto f
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto f
	}
	g = base.I32_trunc_sat_f64_s(d)
o:
	if g == -1 {
		goto p
	}
	ax = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(y)
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 0
	k = base.F64_convert_i32_s(g)
	ab = base.F64_convert_i32_s(ax)
	if ah&4294967295 != 195 {
		goto q
	}
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = k
	ai = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ai
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = p
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = p
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a8
	Fn9531(m, b+320, b+160, b+144, b+128)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
r:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+328))
	aP = *(*float64)(unsafe.Add(a, uint32(b)+320))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ak
	bc = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bc
	Fn10120(m, b+384, r, b+112)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, _consts[75]))
	if g != aA {
		goto e
	}
	if g < at {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
p:
	aB = *(*int32)(unsafe.Add(a, uint32(f+r)))
	if aB != 0 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
c:
	m.G0 = b + 400
	return
i:
	aU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aV
	Fn9173(m, b+336, b+304, 1)
	a = m.M
	ap = m.ExcPending
	if ap == 0 {
		goto j
	}
a:
	return
b:
	aT = *(*float64)(unsafe.Add(a, uint32(l1)))
	u = t + base.I32_trunc_sat_f64_u(aT)
	S = int32(*(*uint16)(unsafe.Add(a, uint32(u)+4)))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(u)+20)))
	if aJ == 0 {
		goto u
	}
	bl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bo
	Fn9569(m, l0, b+48, b+32, 0, S)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto c
k:
	if ag == 0 {
		aq = *(*int32)(unsafe.Add(a, _consts[0]))
		t = aq
		goto b
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aX
	ar = 0
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	as = Fn10003(m, b+288)
	a = m.M
	if as == ar {
		t = w
		goto b
	}
	f = w
	goto l
t:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(r)
	goto c
m:
	if z&33 != 0 {
		goto v
	}
	D = 0
w:
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a5
	Fn8839(m, b+384, b+240, b+224, 2, D)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto n
v:
	A = *(*int32)(unsafe.Add(a, uint32(s)+8))
	B = 0
	if B < A {
		goto x
	}
	C = B
y:
	D = C
	goto w
x:
	C = A
	goto y
f:
	if base.F64_lt(d, float64(0)) != 0 {
		goto z
	}
	E = 2147483647
A:
	if base.F64_ne(d, d) != 0 {
		goto B
	}
	F = E
C:
	g = F
	goto o
z:
	E = -2147483648
	goto A
B:
	F = 0
	goto C
s:
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ah
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 2
	G = aC & 144
	if G != 0 {
		goto D
	}
	ac = float64(0)
E:
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = ac
	if G != 0 {
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 1
	ad = base.F64_add(k, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = ad
	c = ad
G:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto g
	}
	R = base.I32_trunc_sat_f64_s(c)
H:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = R
	goto e
q:
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = k
	aj = 67
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aj
	q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = q
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = q
	ba = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bb
	Fn9566(m, b+320, b+208, b+192, b+176)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto r
D:
	ac = float64(1)
	goto E
F:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bi
	H = b + 320
	j = b + 96
	aD = m.G0
	h = aD - 16
	m.G0 = h
	l = *(*float64)(unsafe.Add(a, uint32(b+80)))
	e = base.F64_add(l, float64(1))
	aQ = *(*float64)(unsafe.Add(a, uint32(b+64)))
	if base.F64_eq(aQ, float64(0)) != 0 {
		o = e
		goto d
	}
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	aR = *(*float64)(unsafe.Add(a, uint32(j)))
	J = base.I32_trunc_sat_f64_u(aR)
	K = *(*int32)(unsafe.Add(a, uint32(I+J)))
	if K != -1 {
		L = K
		goto I
	}
	bj = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(h))) = bk
	aE = Fn9182(m, h)
	a = m.M
	L = aE
I:
	if base.F64_ge(e, base.F64_convert_i32_s(L)) != 0 {
		o = e
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if aF != 67 {
		o = e
		goto d
	}
	n = base.F64_add(base.F64_add(l, l), base.F64_convert_i32_u(J))
	if base.F64_gt(n, float64(-2.147483649e+09)) == 0 {
		goto h
	}
	if base.F64_lt(n, float64(2.147483648e+09)) == 0 {
		goto h
	}
	N = base.I32_trunc_sat_f64_s(n)
J:
	O = I + N
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(O)+6)))
	if uint32((aH+8192)&65535) < 64512 {
		goto K
	}
	ae = base.F64_add(l, float64(2))
L:
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(O)+4)))
	if aI&64512 != 55296 {
		goto M
	}
	af = ae
N:
	o = af
d:
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(H))) = o
	m.G0 = h + 16
	aS = *(*float64)(unsafe.Add(a, uint32(b)+320))
	c = aS
	goto G
h:
	aG = Fn10005(m, n)
	a = m.M
	N = aG
	goto J
K:
	ae = e
	goto L
M:
	af = e
	goto N
g:
	if base.F64_lt(c, float64(0)) != 0 {
		goto O
	}
	P = 2147483647
P:
	if base.F64_ne(c, c) != 0 {
		goto Q
	}
	Q = P
R:
	R = Q
	goto H
O:
	P = -2147483648
	goto P
Q:
	Q = 0
	goto R
u:
	T = 0
	if S&33 == T {
		X = T
		goto S
	}
	U = *(*int32)(unsafe.Add(a, uint32(u)+8))
	V = 0
	if V < U {
		goto T
	}
	W = V
U:
	X = W
S:
	bp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bs
	Fn8839(m, l0, b+16, b, 0, X)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto c
T:
	W = U
	goto U
}
func Fn8872(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, t, u, v, ae, af, w, x, ag, y, z, ah, ai, aj, ak, f int64
	var al, am, g, A, B, an, ao, ap, aq, ar, C, as, at, D, E, au int64
	var av, F, aw, ax, G, H, ay, az, aA, aB, aC, aD int64
	var aE, b, aF, I, l, aG, aH, J, aI, K, aJ, aK, i, aL, L, c int32
	var aM, N, O, aN, P, Q, aO, aP, aQ, R, aR, aS, n, aT, aU, aV int32
	var o, aW, aX, S, aY, aZ, a0, T, a1, p, j, q, r, d, U, a2 int32
	var a3, V, a4, a5, a6, a7, W, a8, a9, k, ba, bb, bc, bd, s, X int32
	var be int32
	var Y, bf, h, bg, Z, bh, bi, bj, aa, ab, ac, ad, bk, bl float64
	e = 0
	aE = m.G0
	b = aE - 352
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aF == 0 {
		goto n
	}
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = t
	u = 2
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = u
	I = b + 336
	Y = float64(0)
	l = Fn10106(m, 0, 4)
	a = m.M
	bf = *(*float64)(unsafe.Add(a, uint32(b+192)))
	if base.F64_eq(bf, Y) != 0 {
		h = Y
		goto o
	}
	aG = Fn10106(m, 0, 4)
	a = m.M
	h = base.F64_convert_i32_u(aG)
o:
	aH = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	J = Fn10049(m, aH, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(I))) = base.F64_convert_i32_u(J)
	if -1 < l {
		K = l
		goto p
	}
	aI = Fn10005(m, base.F64_convert_i32_u(l))
	a = m.M
	K = aI
p:
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, _consts[0]))
	i = aK + J
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	if base.F64_gt(h, float64(-2.147483649e+09)) == aJ {
		goto l
	}
	if base.F64_lt(h, float64(2.147483648e+09)) == 0 {
		goto l
	}
	L = base.I32_trunc_sat_f64_s(h)
q:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = L
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 30
	bg = *(*float64)(unsafe.Add(a, uint32(b)+336))
	c = base.I32_trunc_sat_f64_u(bg)
	Z = base.F64_convert_i32_u(c)
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = Z
	if c == 0 {
		goto a
	}
	aM = 0
	N = *(*int32)(unsafe.Add(a, _consts[77]))
	if N == aM {
		goto a
	}
	O = int32(uint32(c) >> 4)
	if uint32(c) < uint32(N) {
		goto r
	}
	aN = *(*int32)(unsafe.Add(a, _consts[78]))
	P = int32(uint32(c) >> 5)
	Q = aN + P&134217472 + P&224
	ae = *(*int64)(unsafe.Add(a, uint32(Q)))
	af = *(*int64)(unsafe.Add(a, uint32(Q)+16))
	if ae&(int64(1)<<(uint(base.I64_extend_i32_u(O))%64))&(af^-1) == 0 {
		goto s
	}
r:
	aO = *(*int32)(unsafe.Add(a, _consts[79]))
	aP = 1
	*(*uint8)(unsafe.Add(a, uint32(aO+int32(uint32(c)>>9)))) = uint8(aP)
s:
	aQ = *(*int32)(unsafe.Add(a, _consts[80]))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+O))))
	if R == 30 {
		goto a
	}
	if R == 246 {
		goto a
	}
	aR = 30
	aS = *(*int32)(unsafe.Add(a, _consts[81]))
	n = int32(uint32(c) >> 13)
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(aS+n))))
	switch aT + -1 {
	case 0:
		goto t
	case 1:
		goto u
	default:
	}
a:
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if w == 0 {
		goto d
	}
	if w != 7 {
		goto v
	}
	bh = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(bh) == 0 {
		goto d
	}
v:
	x = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	ag = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ag
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = y
	T = 0
	z = x & 4294967295
	if z == 72 {
		p = T
		goto w
	}
	ah = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ai
	Fn9115(m, b+272, b+176)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ak
	Fn10116(m, b+160)
	a = m.M
	bi = *(*float64)(unsafe.Add(a, uint32(b)+272))
	p = base.I32_trunc_sat_f64_u(bi)
w:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	q = j + p
	bj = *(*float64)(unsafe.Add(a, uint32(l0)))
	r = j + base.I32_trunc_sat_f64_u(bj)
	d = T
x:
	if z != 72 {
		goto y
	}
	U = *(*int32)(unsafe.Add(a, uint32(r)))
	if U <= d {
		goto e
	}
	if uint32(U) <= uint32(d) {
		goto f
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if uint32(a2) <= uint32(d) {
		goto f
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	f = *(*int64)(unsafe.Add(a, uint32(j+a3+d<<3)))
	if f == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(f) {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f
g:
	as = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = at
	k = d + 1
h:
	D = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = E
	au = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = D
	Fn8811(m, b+336, b+96, b+80)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
	d = k
	goto x
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 30
	*(*float64)(unsafe.Add(a, uint32(l0))) = Z
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(F+-1) {
		goto A
	}
	ac = *(*float64)(unsafe.Add(a, uint32(l1)))
	ad = float64(0)
	if base.F64_gt(ac, ad)|base.F64_lt(ac, ad) == 1 {
		goto i
	}
c:
	m.G0 = b + 352
	return
n:
	Fn10017(m, 42, 55200)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aL = Fn10005(m, h)
	a = m.M
	L = aL
	goto q
m:
	a0 = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*uint8)(unsafe.Add(a, uint32(a0+int32(uint32(c)>>4)))) = uint8(aR)
	goto a
u:
	if c&8191 != 0 {
		goto a
	}
	goto m
t:
	aU = 0
	aV = *(*int32)(unsafe.Add(a, _consts[82]))
	o = aV + n*12
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	if aW&8 == aU {
		S = n
		goto B
	}
	aX = *(*int32)(unsafe.Add(a, uint32(o)+8))
	S = aX
B:
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	aZ = base.I32_rem_u_s(c-S<<13, aY)
	if aZ == 0 {
		goto m
	}
	goto a
b:
	return
f:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = C
	goto g
e:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+280))
	if ap != 0 {
		goto C
	}
	if p == 0 {
		goto d
	}
C:
	Fn10117(m)
	a = m.M
	aq = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ar
	Fn9116(m, b+336, b+112)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	goto d
y:
	al = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = am
	Fn9207(m, b+240, b+144)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(a5) < 3 {
		goto j
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(a6) <= 2 {
		goto j
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	g = *(*int64)(unsafe.Add(a, uint32(j+a7)+16))
	if g == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(g) {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = g
k:
	B = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if 1 < uint64(B+-1) {
		goto E
	}
	aa = *(*float64)(unsafe.Add(a, uint32(b)+208))
	ab = float64(0)
	if base.F64_gt(aa, ab)|base.F64_lt(aa, ab) != 1 {
		k = d
		goto h
	}
	goto e
z:
	if f&4398046511104 != 0 {
		V = b + 336
		*(*int64)(unsafe.Add(a, uint32(V)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(V))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto g
j:
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = A
	goto k
D:
	if g&4398046511104 != 0 {
		W = b + 208
		*(*int64)(unsafe.Add(a, uint32(W)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(W))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto k
E:
	if B == 0 {
		k = d
		goto h
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ao
	a8 = Fn10003(m, b+128)
	a = m.M
	if a8 == 0 {
		k = d
		goto h
	}
	goto e
i:
	bk = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(bk) == 87944 {
		goto c
	}
	G = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = G
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = H
	ay = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	Fn9303(m, b+336, b+48, b+32, 132808088)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if s&-129 == 67 {
		goto c
	}
	if s < 6 {
		goto c
	}
	bl = *(*float64)(unsafe.Add(a, uint32(b)+336))
	X = 0
	if base.B2i32(s != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bl) != X) == X {
		goto c
	}
	aA = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b))) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aD
	Fn9306(m, b+304, b+16, b)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	goto c
A:
	if F == 0 {
		goto c
	}
	aw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ax
	bc = Fn10003(m, b+64)
	a = m.M
	if bc == 0 {
		goto c
	}
	goto i
	goto i
}
func Fn9116(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, f, ac, o, ad, ae, B, C, s, g, p, af, t, q, ag, ah int64
	var D, h, ai, d, E, F, aj, G, H, ak, al, I, u, am, an, ao int64
	var ap, v, w, e, aq, i, J, K, ar, L int64
	var as, b, j, N, c, at, au, av, O, aw, ax, ay, az, P, aA, aB int32
	var aC, aD, aE, Q, R, S, aF, T, aG, aH, aI, aJ, aK, U, aL, aM int32
	var V, aN, aO int32
	var aP, aQ, x, y, W, z, r, aR, X, Y, aS, k, Z, aa, A, aT float64
	var ab, l float64
	_ = aA
	n = 0
	as = m.G0
	b = as - 304
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = n
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	aP = *(*float64)(unsafe.Add(a, uint32(l1)))
	N = base.I32_trunc_sat_f64_u(aP)
	c = j + N
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(at) < 3 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(au) < 3 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = *(*int64)(unsafe.Add(a, uint32(j+av)+16))
	if f == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(f) {
		goto j
	}
	y = base.F64_reinterpret_i64(f)
k:
	W = float64(0)
	if base.F64_gt(y, W)|base.F64_lt(y, W) != 1 {
		goto b
	}
a:
	L = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(l0))) = L
	m.G0 = b + 304
	return
f:
	Fn10017(m, 42, 5840)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn10017(m, 42, 5728)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	B = 2
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = B
	C = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = B
	Fn10112(m, N, 2, b+160)
	a = m.M
	z = float64(0)
	s = 0
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if ax == 0 {
		p = s
		r = z
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ay == 0 {
		p = s
		r = z
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = *(*int64)(unsafe.Add(a, uint32(j+az)))
	if g == 0 {
		p = s
		r = z
		goto g
	}
	if 18444492273895866367 < uint64(g) {
		goto m
	}
	p = 1
	r = base.F64_reinterpret_i64(g)
g:
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = r
n:
	Y = float64(0)
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(aC) < 4 {
		goto h
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(aD) < 4 {
		goto h
	}
	D = 0
	aE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int64)(unsafe.Add(a, uint32(j+aE)+24))
	if h == D {
		d = D
		k = Y
		goto e
	}
	if 18444492273895866367 < uint64(h) {
		goto o
	}
	d = 1
	k = base.F64_reinterpret_i64(h)
e:
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = E
	F = 1
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = E
	aj = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aj
	R = Fn10151(m, b+112, b+96)
	a = m.M
	if R != 2 {
		T = R
		goto p
	}
	if base.I32_wrap_i64(d) == 2 {
		goto i
	}
	if d&4294967167 != 67 {
		goto i
	}
	S = base.I32_trunc_sat_f64_u(k)
	if S == 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(j+S)))
	T = base.B2i32(aF == 0)
p:
	if T != 0 {
		goto a
	}
i:
	G = 4663002425118949376
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = G
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	ak = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = H
	Fn9303(m, b+288, b+80, b+64, 1607383141)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto c
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = I
	Z = *(*float64)(unsafe.Add(a, uint32(b)+288))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = Z
	u = I & 4294967295
	if base.B2i32(u != 7)&base.B2i32(u != 0) != 0 {
		goto q
	}
	if base.I32_trunc_sat_f64_u(Z) == 0 {
		goto a
	}
q:
	if u != 6 {
		goto l
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ap
	Fn9881(m, b+288, b+48, b+32)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto c
	}
	v = int64(*(*uint32)(unsafe.Add(a, uint32(b)+296)))
	aa = *(*float64)(unsafe.Add(a, uint32(b)+288))
	A = float64(0)
	w = 0
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(aI) < 4 {
		i = w
		l = A
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(aJ) < 4 {
		i = w
		l = A
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = *(*int64)(unsafe.Add(a, uint32(j+aK)+24))
	if e == 0 {
		i = w
		l = A
		goto d
	}
	if 18444492273895866367 < uint64(e) {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e
	i = 1
	l = base.F64_reinterpret_i64(e)
d:
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	J = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	K = 1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = J
	ar = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ar
	aL = Fn10151(m, b+16, b)
	a = m.M
	switch aL {
	case 0, 2:
		goto s
	default:
	}
	if v != 32 {
		goto a
	}
	aM = 1
	*(*uint8)(unsafe.Add(a, uint32(j+base.I32_trunc_sat_f64_u(aa))+34)) = uint8(aM)
	goto a
t:
	if o == 0 {
		goto b
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ae
	aw = Fn10003(m, b+176)
	a = m.M
	if aw != 0 {
		goto a
	}
	goto b
j:
	if f&4398046511104 == 0 {
		goto u
	}
	O = b + 288
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(O))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
	ac = *(*int64)(unsafe.Add(a, uint32(b)+296))
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+288))
	x = aQ
	o = ac
v:
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = o
	if 1 < uint64(o+-1) {
		goto t
	}
	y = x
	goto k
u:
	x = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	o = int64(uint64(f)>>43) & 255
	goto v
m:
	if g&4398046511104 == 0 {
		goto w
	}
	P = b + 288
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(P))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
	af = *(*int64)(unsafe.Add(a, uint32(b)+296))
	aR = *(*float64)(unsafe.Add(a, uint32(b)+288))
	t = af
	X = aR
x:
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = t
	if t&4294967294 != 38 {
		goto n
	}
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = q
	ag = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = q
	aA = Fn9956(m, b+144, b+128, 2)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto c
	}
	goto a
w:
	t = int64(uint64(g)>>43) & 255
	X = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto x
c:
	return
h:
	d = 0
	k = Y
	goto e
o:
	if h&4398046511104 != 0 {
		Q = b + 288
		*(*int64)(unsafe.Add(a, uint32(Q)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(Q))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		ai = *(*int64)(unsafe.Add(a, uint32(b)+296))
		aS = *(*float64)(unsafe.Add(a, uint32(b)+288))
		d = ai
		k = aS
		goto e
	}
	d = int64(uint64(h)>>43) & 255
	k = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto e
r:
	if e&4398046511104 != 0 {
		U = b + 288
		*(*int64)(unsafe.Add(a, uint32(U)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(U))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		aq = *(*int64)(unsafe.Add(a, uint32(b)+296))
		aT = *(*float64)(unsafe.Add(a, uint32(b)+288))
		i = aq
		l = aT
		goto d
	}
	ab = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = ab
	i = int64(uint64(e)>>43) & 255
	l = ab
	goto d
s:
	V = base.I32_wrap_i64(v)
	if V&-129 == 67 {
		goto f
	}
	if V < 6 {
		goto f
	}
	if base.B2i32(v == 7)&base.B2i32(base.I32_trunc_sat_f64_u(aa) == 0) != 0 {
		goto f
	}
	goto a
	goto a
}
func Fn9491(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var E, aj, ak, u, F, G, al, am, an, h, ao, ap, aq, ar, H, I int64
	var as, at, au, av, J, K, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int64
	var aG, aH, L, f, N, aI, aJ, aK, aL, aM, O, aN, aO, aP, v, aQ int64
	var aR, aS, aT, aU, aV, aW, aX, P, Q, aY, aZ, a0, a1, a2, a3 int64
	var a4, b, a5, c, w, a6, R, a7, a8, S, x, a9, ba, bb, bc, T int32
	var g, d, U, y, bd, be, bf, bg, V, n, W, X, Y, Z, bh, aa int32
	var o, bi, p, q, ab, i, ac, ad, j, z, bj, A, B, bk, ae, af int32
	var bl, bm, bn, bo, bp, bq int32
	var br, C, bs, r, ag, ah, k, bt, l, ai, s, bu, t, e, D float64
	E = 0
	a4 = m.G0
	b = a4 - 400
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = E
	a5 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a5 != 0 {
		goto u
	}
	aj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = ak
u:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c&-129 == 67 {
		goto f
	}
	if c < 6 {
		goto f
	}
	br = *(*float64)(unsafe.Add(a, uint32(l1)))
	w = base.I32_trunc_sat_f64_u(br)
	if base.B2i32(c == 7)&base.B2i32(w == 0) != 0 {
		goto f
	}
	if c != 33 {
		goto v
	}
	C = *(*float64)(unsafe.Add(a, uint32(l2)))
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(u) != 7 {
		r = C
		h = u
		goto i
	}
	if base.I32_trunc_sat_f64_u(C) == 0 {
		r = C
		h = u
		goto i
	}
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = F
	G = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = G
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = F
	Fn9293(m, b+368, b+80, b+64)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	bs = *(*float64)(unsafe.Add(a, uint32(b)+368))
	an = *(*int64)(unsafe.Add(a, uint32(b)+376))
	r = bs
	h = an
i:
	R = base.I32_wrap_i64(h)
	if R != 5 {
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = r
j:
	H = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = I
	as = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	au = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = au
	av = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = av
	Fn9294(m, l0, b+32, b+16, b)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
k:
	m.G0 = b + 400
	return
b:
	aY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a3
	Fn9218(m, l0, b+128, b+112, b+96)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto k
f:
	Fn10017(m, 42, 58296)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	ag = *(*float64)(unsafe.Add(a, uint32(l3)))
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ah = *(*float64)(unsafe.Add(a, uint32(l1)))
	K = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if K != 1 {
		goto x
	}
	if J != 1 {
		goto b
	}
	if base.F64_ne(ag, ah) != 0 {
		goto b
	}
g:
	bb = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bb != 1 {
		goto y
	}
	if 80 < c {
		goto z
	}
	if c == 67 {
		goto l
	}
	if c != 72 {
		goto m
	}
	k = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(k, float64(-1)) == 0 {
		goto n
	}
	if base.F64_lt(k, float64(4.294967296e+09)) == 0 {
		goto n
	}
	g = base.I32_trunc_sat_f64_u(k)
A:
	if 2147483646 < uint32(g) {
		goto o
	}
	if base.F64_ne(k, base.F64_convert_i32_u(g)) != 0 {
		goto o
	}
	d = b + 384
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	y = U + w
	bd = *(*int32)(unsafe.Add(a, uint32(y)))
	if uint32(bd) <= uint32(g) {
		goto B
	}
	be = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if uint32(g) < uint32(be) {
		goto C
	}
B:
	L = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(d))) = L
c:
	bt = *(*float64)(unsafe.Add(a, uint32(b)+384))
	aM = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aM
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = bt
d:
	P = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = P
	goto k
a:
	return
w:
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = r
	if R&-129 == 67 {
		ao = *(*int64)(unsafe.Add(a, uint32(b)+392))
		*(*int64)(unsafe.Add(a, uint32(b)+376)) = ao
		ap = *(*int64)(unsafe.Add(a, uint32(b)+384))
		*(*int64)(unsafe.Add(a, uint32(b)+368)) = ap
		goto j
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ar
	Fn9072(m, b+368, b+48)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto j
x:
	S = base.I32_wrap_i64(J)
	x = base.I32_wrap_i64(K)
	if x&-129 != 67 {
		goto D
	}
	if S&-129 == 67 {
		goto E
	}
D:
	if x != S {
		goto b
	}
	if x != 4 {
		goto F
	}
	aw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = az
	a9 = Fn10146(m, b+336, b+320)
	a = m.M
	if a9 != 0 {
		goto b
	}
	goto g
F:
	if base.I32_trunc_sat_f64_u(ag) != base.I32_trunc_sat_f64_u(ah) {
		goto b
	}
	goto g
E:
	aA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aD
	ba = Fn10130(m, b+304, b+288)
	a = m.M
	if ba != 0 {
		goto g
	}
	goto b
y:
	aU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aX
	Fn9290(m, b+352, b+272, b+256)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto d
m:
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aT
	Fn9290(m, b+352, b+160, b+144)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto d
G:
	l = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(l, float64(-1)) == 0 {
		goto p
	}
	if base.F64_lt(l, float64(4.294967296e+09)) == 0 {
		goto p
	}
	n = base.I32_trunc_sat_f64_u(l)
H:
	ai = float64(0)
	O = 0
	if base.F64_ne(l, base.F64_convert_i32_u(n)) != 0 {
		v = O
		D = ai
		goto q
	}
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	X = W + w
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if Y != -1 {
		af = Y
		goto I
	}
	aN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aO
	Z = b + 240
	s = float64(0)
	bh = 0
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	bu = *(*float64)(unsafe.Add(a, uint32(Z)))
	o = aa + base.I32_trunc_sat_f64_u(bu)
	bi = *(*int32)(unsafe.Add(a, uint32(o)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	q = *(*int32)(unsafe.Add(a, uint32(aa+(bi-p)+-4)))
	if q < bh {
		e = s
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	if -1 < ab {
		B = ab
		goto r
	}
	aP = *(*int64)(unsafe.Add(a, uint32(Z)+8))
	i = base.I32_wrap_i64(aP)
	if 83 <= i {
		goto J
	}
	j = 1
h:
	z = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if -1 < z {
		goto K
	}
	if q < p {
		e = s
		goto e
	}
	t = base.F64_floor(base.F64_div(base.F64_convert_i32_s(q-p), base.F64_convert_i32_u(j)))
	if base.F64_gt(t, float64(-2.147483649e+09)) == 0 {
		goto s
	}
	if base.F64_lt(t, float64(2.147483648e+09)) == 0 {
		goto s
	}
	A = base.I32_trunc_sat_f64_s(t)
L:
	if A < 0 {
		e = s
		goto e
	}
	B = A
r:
	e = base.F64_convert_i32_u(B)
e:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto t
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto t
	}
	ae = base.I32_trunc_sat_f64_s(e)
M:
	af = ae
I:
	if uint32(af) <= uint32(n) {
		v = O
		D = ai
		goto q
	}
	bl = *(*int32)(unsafe.Add(a, uint32(X)+4))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(W+bl+n)+4)))
	v = 1
	D = base.F64_convert_i32_u(bm)
q:
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = D
	goto d
n:
	if base.F64_gt(k, float64(0)) != 0 {
		goto N
	}
	T = 0
O:
	g = T
	goto A
l:
	aE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aH
	Fn9060(m, b+352, b+224, b+208)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto d
z:
	if c == 81 {
		goto G
	}
	if c != 195 {
		goto m
	}
	goto l
N:
	T = -1
	goto O
o:
	aI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aL
	Fn9290(m, b+384, b+192, b+176)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto c
C:
	bf = *(*int32)(unsafe.Add(a, uint32(y)+4))
	f = *(*int64)(unsafe.Add(a, uint32(U+bf+g<<3)))
	if f == 0 {
		N = 0
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = N
		*(*int64)(unsafe.Add(a, uint32(d))) = N
		goto c
	}
	if !(18444492273895866367 < uint64(f)) {
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(d))) = f
		goto c
	}
	if f&4398046511104 != 0 {
		Fn9998(m, d, f)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d))) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto c
p:
	if base.F64_gt(l, float64(0)) != 0 {
		goto P
	}
	V = 0
Q:
	n = V
	goto H
P:
	V = -1
	goto Q
J:
	if !(85 <= uint32(i)) {
		j = 2
		goto h
	}
	if !(87 <= uint32(i)) {
		j = 4
		goto h
	}
	if i == 90 {
		goto R
	}
	ac = 8
S:
	if i == 89 {
		goto T
	}
	ad = ac
U:
	j = ad
	goto h
R:
	ac = 4
	goto S
T:
	ad = 2
	goto U
s:
	bj = Fn10005(m, t)
	a = m.M
	A = bj
	goto L
K:
	if z*j+p <= q {
		B = z
		goto r
	}
	e = s
	goto e
t:
	bk = Fn10005(m, e)
	a = m.M
	ae = bk
	goto M
}
func Fn9502(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var J, K, al, y, f, L, am, an, ao, N, ap, aq, ar, as, h, O int64
	var z, P, at, au, av, aw, ax, Q, ay, az, aA, aB, aC, aD, aE, aF int64
	var aG, R, aH, aI int64
	var aJ, b, aK, g, aL, n, c, aM, q, r, S, T, U, o, A, V int32
	var W, B, s, aN, p, d, X, i, aO, aP, aQ, aR, Y, aS, Z, t int32
	var aa, aT, u, v, C, ab, ac, ad, ae, D, aU, aV, aW, aX, aY, af int32
	var E, aZ, a0, a1 int32
	var a2, j, w, F, ag, a3, k, G, ah, x, e, H, ai, l, aj, ak float64
	var I float64
	J = 0
	aJ = m.G0
	b = aJ - 304
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = J
	aK = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aK != 0 {
		goto t
	}
	K = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(l3))) = K
t:
	al = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	g = base.I32_wrap_i64(al)
	if uint32(g+-92) <= 4294967283 {
		goto u
	}
	aL = 0
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	a2 = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = n + base.I32_trunc_sat_f64_u(a2)
	aM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = *(*int32)(unsafe.Add(a, uint32(n+(aM-q)+-4)))
	if r < aL {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if -1 < S {
		s = S
		goto e
	}
	if 83 <= uint32(g) {
		goto v
	}
	o = 1
f:
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if -1 < A {
		goto w
	}
	if r < q {
		goto d
	}
	j = base.F64_floor(base.F64_div(base.F64_convert_i32_s(r-q), base.F64_convert_i32_u(o)))
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto i
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto i
	}
	B = base.I32_trunc_sat_f64_s(j)
x:
	if -1 < B {
		s = B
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
y:
	Fn10017(m, 42, 55432)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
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
		goto y
	}
	if s == 0 {
		goto j
	}
	p = g & 255
	d = 0
z:
	if 80 < p {
		goto A
	}
	if p == 67 {
		goto k
	}
	if base.B2i32(p == 72) == 0 {
		goto l
	}
	w = base.F64_convert_i32_s(d)
	if -1 < d {
		i = d
		goto B
	}
	if base.F64_gt(w, float64(0)) != 0 {
		goto C
	}
	X = 0
D:
	i = X
B:
	if 2147483646 < uint32(i) {
		goto m
	}
	if base.F64_ne(w, base.F64_convert_i32_u(i)) != 0 {
		goto m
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
	f = *(*int64)(unsafe.Add(a, uint32(n+aQ+i<<3)))
	if f == 0 {
		k = F
		h = y
		goto b
	}
	if 18444492273895866367 < uint64(f) {
		goto E
	}
	k = base.F64_reinterpret_i64(f)
	h = 1
b:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = k
	l = w
g:
	Q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Q
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = l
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
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Q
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
	R = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if 1 < uint64(R+-1) {
		goto F
	}
	aj = *(*float64)(unsafe.Add(a, uint32(b)+208))
	ak = float64(0)
	if base.F64_gt(aj, ak)|base.F64_lt(aj, ak) != 1 {
		goto h
	}
	I = l
n:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = I
	m.G0 = b + 304
	return
v:
	if !(85 <= uint32(g)) {
		o = 2
		goto f
	}
	if !(87 <= uint32(g)) {
		o = 4
		goto f
	}
	if g == 90 {
		goto G
	}
	T = 8
H:
	if g == 89 {
		goto I
	}
	U = T
J:
	o = U
	goto f
G:
	T = 4
	goto H
I:
	U = 2
	goto J
w:
	if r < A*o+q {
		goto d
	}
	s = A
	goto e
i:
	if base.F64_lt(j, float64(0)) != 0 {
		goto K
	}
	V = 2147483647
L:
	if base.F64_ne(j, j) != 0 {
		goto M
	}
	W = V
N:
	B = W
	goto x
K:
	V = -2147483648
	goto L
M:
	W = 0
	goto N
j:
	I = float64(-1)
	goto n
l:
	P = 1
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = P
	ai = base.F64_convert_i32_s(d)
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = ai
	at = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	au = *(*int64)(unsafe.Add(a, uint32(l1)))
	av = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = P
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
	l = ai
	goto g
O:
	G = base.F64_convert_i32_s(d)
	if -1 < d {
		t = d
		goto P
	}
	if base.F64_gt(G, float64(0)) != 0 {
		goto Q
	}
	Z = 0
R:
	t = Z
P:
	ah = float64(0)
	O = 0
	if base.F64_ne(G, base.F64_convert_i32_u(t)) != 0 {
		H = ah
		z = O
		goto o
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if aa != -1 {
		D = aa
		goto p
	}
	x = float64(0)
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = *(*int32)(unsafe.Add(a, uint32(n+(aT-u)+-4)))
	if v < 0 {
		e = x
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if -1 < C {
		goto S
	}
	if v < u {
		e = x
		goto c
	}
	ab = v - u
	if 0 <= ab {
		ac = ab
		goto q
	}
	e = x
c:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto r
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto r
	}
	D = base.I32_trunc_sat_f64_s(e)
p:
	if uint32(D) <= uint32(t) {
		H = ah
		z = O
		goto o
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(n+aU+t)+4)))
	H = base.F64_convert_i32_u(aV)
	z = 1
o:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = H
	l = G
	goto g
s:
	as = *(*int64)(unsafe.Add(a, uint32(b)+280))
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+272))
	k = a3
	h = as
	goto b
m:
	N = 1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = N
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = w
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aq = *(*int64)(unsafe.Add(a, uint32(l1)))
	ar = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ap
	Fn9290(m, b+272, b+144, b+128)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto s
E:
	if f&4398046511104 == 0 {
		goto T
	}
	Y = b + 272
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(Y))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
	goto s
k:
	L = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = L
	ag = base.F64_convert_i32_s(d)
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = ag
	am = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = L
	Fn9060(m, b+288, b+176, b+160)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	l = ag
	goto g
A:
	if p == 81 {
		goto O
	}
	if base.B2i32(p == 195) == 0 {
		goto l
	}
	goto k
C:
	X = -1
	goto D
a:
	return
T:
	k = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	h = int64(uint64(f)>>43) & 255
	goto b
Q:
	Z = -1
	goto R
q:
	e = base.F64_convert_i32_u(ac)
	goto c
S:
	if v < C+u {
		e = x
		goto c
	}
	ac = C
	goto q
r:
	if base.F64_lt(e, float64(0)) != 0 {
		goto U
	}
	ad = 2147483647
V:
	if base.F64_ne(e, e) != 0 {
		goto W
	}
	ae = ad
X:
	D = ae
	goto p
U:
	ad = -2147483648
	goto V
W:
	ae = 0
	goto X
h:
	af = d + 1
	if af < d {
		goto Y
	}
	E = af
Z:
	if E < s {
		d = E
		goto z
	}
	goto j
F:
	if R == 0 {
		goto h
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = aI
	aY = Fn10003(m, b)
	a = m.M
	if aY != 0 {
		I = l
		goto n
	}
	goto h
Y:
	E = 2147483647
	goto Z
}
func Fn9939(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, o, p, d, e, q, r, f, s, t, u, v, w, x, y int32
	var z, A, B, C, D, E, F, G, H, I, J, K, L int32
	var c, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab int64
	var ac, ad, ae, g, af, ag, ah, ai, aj, ak, al, am, an, ao, h, ap int64
	var aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int64
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV int64
	var aW, aX, aY int64
	var i, j, k, l, aZ, a0 float64
	n = m.G0
	b = n - 2560
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(o-(b+512)) < 131073 {
		goto e
	}
	Fn8678(m, b+512)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 33 < d {
		goto l
	}
	switch d + -1 {
	case 0:
		goto m
	case 1:
		goto n
	default:
	case 3:
		goto o
	case 4:
		goto p
	case 9:
		goto q
	}
f:
	aH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aI
	Fn10157(m, b+464, b+32, 2920, 6362384)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aM
	Fn9881(m, l0, b+16, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	m.G0 = b + 2560
	return
a:
	return
g:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aY
	goto b
c:
	aV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aW
	Fn8875(m, b+496, b+128)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto g
h:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aU
	goto b
d:
	aR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aS
	Fn9423(m, b+496, b+224)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto h
r:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if I != 36 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 67
	a0 = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(a0))
i:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aQ
	goto b
t:
	if d == 67 {
		goto r
	}
	goto f
u:
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	aZ = *(*float64)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(B+base.I32_trunc_sat_f64_u(aZ))+12))
	if C == A {
		goto v
	}
	ax = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ay
	Fn10157(m, b+480, b+384, 2920, 6356696)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aC
	Fn9881(m, b+496, b+368, b+352)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
w:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aG
	goto b
x:
	an = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ao
	Fn8778(m, b+432, b+304)
	a = m.M
	h = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if 1 < uint64(h+-1) {
		goto y
	}
	k = *(*float64)(unsafe.Add(a, uint32(b)+432))
	l = float64(0)
	if base.F64_gt(k, l)|base.F64_lt(k, l) == 1 {
		goto j
	}
	goto d
z:
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ae
	Fn8778(m, b+448, b+208)
	a = m.M
	g = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if 1 < uint64(g+-1) {
		goto A
	}
	i = *(*float64)(unsafe.Add(a, uint32(b)+448))
	j = float64(0)
	if base.F64_gt(i, j)|base.F64_lt(i, j) == 1 {
		goto k
	}
	goto c
q:
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ac
	Fn8749(m, l0, b+112)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
p:
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aa
	Fn8956(m, l0, b+96)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
o:
	V = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = W
	f = b + 80
	X = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Y
	goto b
n:
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = U
	Fn8875(m, l0, b+64)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
m:
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = S
	Fn9423(m, l0, b+48)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
l:
	if 71 < d {
		goto B
	}
	switch d + -34 {
	case 0:
		goto z
	case 1:
		goto x
	default:
		goto t
	}
B:
	if d == 72 {
		goto u
	}
	if d != 195 {
		goto f
	}
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = O
	e = b + 400
	P = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Q
	goto b
k:
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ai
	Fn10157(m, b+480, b+176, 2920, 6356552)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = am
	Fn9881(m, b+496, b+160, b+144)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto g
A:
	if g == 0 {
		goto c
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ag
	u = Fn10003(m, b+192)
	a = m.M
	if u == 0 {
		goto c
	}
	goto k
j:
	ar = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = as
	Fn10157(m, b+480, b+272, 2920, 6356624)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aw
	Fn9881(m, b+496, b+256, b+240)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto h
y:
	if h == 0 {
		goto d
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aq
	x = Fn10003(m, b+288)
	a = m.M
	if x == 0 {
		goto d
	}
	goto j
v:
	aD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aE
	Fn8743(m, b+496, b+336)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto w
s:
	aN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aO
	Fn9445(m, b+416, b+320)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto i
	goto i
}
