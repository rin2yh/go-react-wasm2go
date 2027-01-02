package p258

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p257"
	"math"
	"unsafe"
)

func Fn386(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var E, b, F, G, g, d, e, k, l, H, I, J, K, L, N, O int32
	var P, Q, R, S, T, n, o, U, V, W, X, Y, h, i, p, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai int32
	var c, q, r, s, aj, t, u, ak, al, am, an, ao, ap, aq, ar, as int64
	var at, au, av, j, aw, ax, ay, az, aA, aB, aC, aD, aE, v, w, f int64
	var x, y, z, aF, aG, aH, aI, aJ, aK, aL, aM, A, aN, aO, aP, aQ int64
	var aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, B, C, a2, a3, a4 int64
	var a5, D int64
	var a6, a7, a8, a9, ba float64
	E = m.G0
	b = E - 2640
	m.G0 = b
	if 33030144 <= uint32(b+592) {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[3]))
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
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	d = Fn10114(m, l1, 2)
	a = m.M
	e = g + d
	a6 = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = a6
	q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(q)
	if uint32(base.I32_wrap_i64(q)) < 3 {
		goto f
	}
	Fn10056(m, d)
	a = m.M
f:
	a7 = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = a7
	r = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(r)
	if uint32(base.I32_wrap_i64(r)) < 3 {
		goto g
	}
	Fn10056(m, d)
	a = m.M
g:
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 37
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(k)
	l = g + k
	s = int64(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[1]))))
	a8 = *(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[2])))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = s
	aj = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aj
	Fn10157(m, b+544, b+400, 127168, 5544312)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = t
	ak = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ap
	Fn9876(m, b+432, b+384, b+368, b+352, b+336)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ar
	Fn10157(m, b+576, b+320, 721928, 5544384)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = at
	Fn10157(m, b+560, b+304, 722080, 5544456)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = av
	Fn10157(m, b+432, b+288, 749424, 5544528)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = j
	aw = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aw
	if j == 0 {
		goto h
	}
	if j != 7 {
		goto c
	}
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+544))
	if base.I32_trunc_sat_f64_u(a9) != 0 {
		goto c
	}
h:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ay
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[4]))
	P = Fn10113(m, O+6118, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(P)
	Q = *(*int32)(unsafe.Add(a, uint32(b)+520))
	if Q == N {
		goto i
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aC
	Fn9166(m, b+480, b+272, 749424, b+256, 5544672, 1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
c:
	aD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aE
	Fn10157(m, b+432, b+240, 721928, 5544744)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = v
	Fn10157(m, b+432, b+224, 747752, 5544816)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = f
	x = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = x
	if f == 0 {
		goto d
	}
	ba = *(*float64)(unsafe.Add(a, uint32(b)+544))
	n = base.I32_trunc_sat_f64_u(ba)
	if f != 7 {
		goto j
	}
	if n == 0 {
		goto d
	}
j:
	o = *(*int32)(unsafe.Add(a, _consts[4]))
	U = Fn10113(m, o+6119, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(U)
	if base.I32_wrap_i64(f) != 72 {
		goto k
	}
	V = *(*int32)(unsafe.Add(a, uint32(g+n)+12))
	if V == 0 {
		goto l
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = y
	Fn10157(m, b+464, b+144, 111680, 5545248)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aK
	Fn9870(m, b+496, b+128, b+112, b+96)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
e:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aR
m:
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a1
	Fn10157(m, b+432, b+32, 721928, 5545320)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = B
	ad = Fn10113(m, o+6120, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(ad)
	ae = *(*int32)(unsafe.Add(a, uint32(b)+568))
	if ae == 0 {
		goto n
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b))) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a5
	Fn9166(m, b+528, b+16, 721656, b, 5545752, 1)
	a = m.M
	af = m.ExcPending
	if af == 0 {
		D = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
		*(*int64)(unsafe.Add(a, uint32(l0))) = D
		m.G0 = b + 2640
		return
	}
a:
	return
n:
	Fn10017(m, 42, 96824)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn10017(m, 42, 97192)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn10017(m, 42, 96824)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aT
	Fn10157(m, b+448, b+208, 111680, 6297360)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aZ
	Fn9870(m, b+512, b+192, b+176, b+160)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto m
l:
	Y = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	h = Fn10049(m, Y, 72)
	a = m.M
	i = g + h
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = h + 16
	p = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = p
	aL = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aM
	Fn10109(m, h, p, b+80)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(h)
	A = 72
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	aN = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aP
	Fn9301(m, b+496, b+64, b+48)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn1032(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var E, b, F, G, g, d, e, k, l, H, I, J, K, L, N, O int32
	var P, Q, R, S, T, n, o, U, V, W, X, Y, h, i, p, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai int32
	var c, q, r, s, aj, t, u, ak, al, am, an, ao, ap, aq, ar, as int64
	var at, au, av, j, aw, ax, ay, az, aA, aB, aC, aD, aE, v, w, f int64
	var x, y, z, aF, aG, aH, aI, aJ, aK, aL, aM, A, aN, aO, aP, aQ int64
	var aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, B, C, a2, a3, a4 int64
	var a5, D int64
	var a6, a7, a8, a9, ba float64
	E = m.G0
	b = E - 2640
	m.G0 = b
	if 33030144 <= uint32(b+592) {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[3]))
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
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	d = Fn10114(m, l1, 2)
	a = m.M
	e = g + d
	a6 = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = a6
	q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(q)
	if uint32(base.I32_wrap_i64(q)) < 3 {
		goto f
	}
	Fn10056(m, d)
	a = m.M
f:
	a7 = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = a7
	r = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(r)
	if uint32(base.I32_wrap_i64(r)) < 3 {
		goto g
	}
	Fn10056(m, d)
	a = m.M
g:
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 37
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(k)
	l = g + k
	s = int64(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[1]))))
	a8 = *(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[2])))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = s
	aj = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aj
	Fn10157(m, b+544, b+400, 127168, 5534232)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = t
	ak = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ap
	Fn9876(m, b+432, b+384, b+368, b+352, b+336)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ar
	Fn10157(m, b+576, b+320, 721928, 5534304)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = at
	Fn10157(m, b+560, b+304, 722080, 5534376)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = av
	Fn10157(m, b+432, b+288, 749424, 5534448)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = j
	aw = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aw
	if j == 0 {
		goto h
	}
	if j != 7 {
		goto c
	}
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+544))
	if base.I32_trunc_sat_f64_u(a9) != 0 {
		goto c
	}
h:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ay
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[4]))
	P = Fn10113(m, O+6098, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(P)
	Q = *(*int32)(unsafe.Add(a, uint32(b)+520))
	if Q == N {
		goto i
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aC
	Fn9166(m, b+480, b+272, 749424, b+256, 5534664, 1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
c:
	aD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aE
	Fn10157(m, b+432, b+240, 721928, 5534736)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = v
	Fn10157(m, b+432, b+224, 747752, 5534808)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = f
	x = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = x
	if f == 0 {
		goto d
	}
	ba = *(*float64)(unsafe.Add(a, uint32(b)+544))
	n = base.I32_trunc_sat_f64_u(ba)
	if f != 7 {
		goto j
	}
	if n == 0 {
		goto d
	}
j:
	o = *(*int32)(unsafe.Add(a, _consts[4]))
	U = Fn10113(m, o+6099, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(U)
	if base.I32_wrap_i64(f) != 72 {
		goto k
	}
	V = *(*int32)(unsafe.Add(a, uint32(g+n)+12))
	if V == 0 {
		goto l
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = y
	Fn10157(m, b+464, b+144, 111680, 5535456)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aK
	Fn9870(m, b+496, b+128, b+112, b+96)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
e:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aR
m:
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a1
	Fn10157(m, b+432, b+32, 721928, 5535528)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = B
	ad = Fn10113(m, o+6100, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(ad)
	ae = *(*int32)(unsafe.Add(a, uint32(b)+568))
	if ae == 0 {
		goto n
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b))) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a5
	Fn9166(m, b+528, b+16, 721656, b, 5536104, 1)
	a = m.M
	af = m.ExcPending
	if af == 0 {
		D = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
		*(*int64)(unsafe.Add(a, uint32(l0))) = D
		m.G0 = b + 2640
		return
	}
a:
	return
n:
	Fn10017(m, 42, 96824)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn10017(m, 42, 97192)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn10017(m, 42, 96824)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aT
	Fn10157(m, b+448, b+208, 111680, 6296352)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aZ
	Fn9870(m, b+512, b+192, b+176, b+160)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto m
l:
	Y = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	h = Fn10049(m, Y, 72)
	a = m.M
	i = g + h
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = h + 16
	p = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = p
	aL = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aM
	Fn10109(m, h, p, b+80)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(h)
	A = 72
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	aN = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aP
	Fn9301(m, b+496, b+64, b+48)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn1680(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var O, b, P, Q, d, f, n, o, p, q, R, S, T, g, U, h int32
	var V, W, r, X, Y, Z, i, aa, ab, s, ac, ad, ae, j, af, ag int32
	var t, ah, ai, aj, k, ak, al, u, am, an, ao, l, ap, aq, v, ar int32
	var as, w, e, x, at, au, av, aw int32
	var c, y, z, ax, ay, az, aA, aB, aC, aD, aE, aF, A, B, aG, aH int64
	var aI, aJ, aK, aL, C, aM, aN, aO, aP, D, aQ, aR, aS, aT, E, aU int64
	var aV, aW, aX, F, aY, aZ, a0, a1, G, a2, a3, a4, a5, H, a6, a7 int64
	var a8, a9, ba, bb, bc, I int64
	var bd, be, bf, bg, J, K, L, N, bh float64
	O = m.G0
	b = O - 2640
	m.G0 = b
	if 33030144 <= uint32(b+592) {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(P-(b+592)) < 131073 {
		goto b
	}
	Fn8678(m, b+592)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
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
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	f = Fn10114(m, l1, 1)
	a = m.M
	n = d + f
	bd = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(n)+8)) = bd
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(y)
	o = base.I32_wrap_i64(y)
	if uint32(o) < 3 {
		goto c
	}
	Fn10056(m, f)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(p)
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 37
	q = d + p
	be = *(*float64)(unsafe.Add(a, uint32(q)+uint32(_consts[6])))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = be
	z = int64(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[7]))))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = z
	ax = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ax
	Fn10157(m, b+544, b+320, 127168, 5806968)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aF
	Fn9876(m, b+448, b+304, b+288, b+272, b+256)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if o == 0 {
		goto d
	}
	A = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = A
	B = 4694348745712599040
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = B
	aG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = A
	Fn9166(m, b+576, b+240, 368, b+224, 5807040, 1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aJ
	g = *(*int32)(unsafe.Add(a, _consts[4]))
	U = Fn10113(m, g+6868, f)
	a = m.M
	Fn9120(m, b+448, 2)
	a = m.M
	aK = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aL
	bf = *(*float64)(unsafe.Add(a, uint32(b)+544))
	h = d + base.I32_trunc_sat_f64_u(bf)
	V = 6
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(V)
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = base.F64_convert_i32_u(U)
	W = 1
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(W)
	r = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[8])))
	if r != 0 {
		goto e
	}
	X = Fn10115(m, 838248)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(X)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = C
	aM = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aO
	Fn9394(m, b+448, b+208, 2534496, b+192)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
f:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+552))
	bg = *(*float64)(unsafe.Add(a, uint32(b)+544))
	Z = Fn10113(m, g+6869, f)
	a = m.M
	Fn9120(m, b+528, 2)
	a = m.M
	J = *(*float64)(unsafe.Add(a, uint32(b)+528))
	i = d + base.I32_trunc_sat_f64_u(J)
	aa = 6
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(aa)
	*(*float64)(unsafe.Add(a, uint32(i)+24)) = base.F64_convert_i32_u(Z)
	ab = 1
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(ab)
	s = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[9])))
	if s != 0 {
		goto g
	}
	ac = Fn10115(m, 838272)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(ac)
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = D
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aS
	Fn9394(m, b+448, b+176, 2534568, b+160)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
h:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+536))
	ae = Fn10113(m, g+6870, f)
	a = m.M
	Fn9120(m, b+512, 2)
	a = m.M
	K = *(*float64)(unsafe.Add(a, uint32(b)+512))
	j = d + base.I32_trunc_sat_f64_u(K)
	af = 6
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(af)
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = base.F64_convert_i32_u(ae)
	ag = 1
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(ag)
	t = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[10])))
	if t != 0 {
		goto i
	}
	ah = Fn10115(m, 838296)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(ah)
	E = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = E
	aU = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aW
	Fn9394(m, b+448, b+144, 2534640, b+128)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
j:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+520))
	aj = Fn10113(m, g+6871, f)
	a = m.M
	Fn9120(m, b+496, 2)
	a = m.M
	L = *(*float64)(unsafe.Add(a, uint32(b)+496))
	k = d + base.I32_trunc_sat_f64_u(L)
	ak = 6
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(ak)
	*(*float64)(unsafe.Add(a, uint32(k)+24)) = base.F64_convert_i32_u(aj)
	al = 1
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(al)
	u = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[11])))
	if u != 0 {
		goto k
	}
	am = Fn10115(m, 838320)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(am)
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = F
	aY = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a0
	Fn9394(m, b+448, b+112, 2534712, b+96)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
l:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	ao = Fn10113(m, g+6872, f)
	a = m.M
	Fn9120(m, b+480, 2)
	a = m.M
	N = *(*float64)(unsafe.Add(a, uint32(b)+480))
	l = d + base.I32_trunc_sat_f64_u(N)
	ap = 6
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(ap)
	*(*float64)(unsafe.Add(a, uint32(l)+24)) = base.F64_convert_i32_u(ao)
	aq = 1
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(aq)
	v = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[12])))
	if v != 0 {
		goto m
	}
	ar = Fn10115(m, 838344)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(ar)
	G = 72
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = G
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a4
	Fn9394(m, b+448, b+80, 2534784, b+64)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
n:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	w = 5
	Fn9120(m, b+464, w)
	a = m.M
	bh = *(*float64)(unsafe.Add(a, uint32(b)+464))
	e = d + base.I32_trunc_sat_f64_u(bh)
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(a1)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(aP)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(aT)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(aX)
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(a5)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = J
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = bg
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = K
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = L
	*(*float64)(unsafe.Add(a, uint32(e)+56)) = N
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(w)
	x = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[13])))
	if x != 0 {
		goto o
	}
	at = Fn10115(m, 838416)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(at)
	H = 72
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a8
	Fn9394(m, b+448, b+48, 2534856, b+32)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
p:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b))) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bc
	Fn9139(m, b+448, b+16, b)
	a = m.M
	av = m.ExcPending
	if av == 0 {
		I = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
		*(*int64)(unsafe.Add(a, uint32(l0))) = I
		m.G0 = b + 2640
		return
	}
a:
	return
d:
	Fn10017(m, 42, 96824)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(r)
	goto f
g:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(s)
	goto h
i:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(t)
	goto j
k:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(u)
	goto l
m:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(v)
	goto n
o:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(x)
	goto p
}
func Fn1690(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var af, b, ag, ah, z, c, i, ai, j, n, aj, A, B, C, ak, al int32
	var am, an, ao, o, D, k, ap, l, p, aq, E, F, G, ar, H, I int32
	var e, J, q, as, at, au, K, av, aw, ax, ay, az, aA, aB, aC, L int32
	var N, aD int32
	var h, aE, aF, aG, aH, O, aI, aJ, aK, P, Q, R, aL, aM, aN, aO int64
	var aP, aQ, aR, aS, S, aT, f, aU, r, s, T, aV, aW, aX, aY, aZ int64
	var a0, a1, a2, a3, a4, a5, a6, a7, t, u, a8, a9, ba, bb, v, U int64
	var bc, bd, V, be, bf, bg, bh int64
	var bi, bj, bk, bl, bm, W, d, bn, bo, bp, bq, X, w, Y, Z, aa float64
	var br, bs, g, ab, x, ac, ad, y, ae float64
	af = m.G0
	b = af - 2464
	m.G0 = b
	if 33030144 <= uint32(b+416) {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(ag-(b+416)) < 131073 {
		goto d
	}
	Fn8678(m, b+416)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
d:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = h
	z = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	bi = *(*float64)(unsafe.Add(a, uint32(l1)))
	aE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aE == 7 {
		goto k
	}
	i = z
l:
	if i == 0 {
		j = z
		goto m
	}
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = ai
m:
	if j == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[14])))
	if int32(uint32(n)>>16) != j {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	A = c + aj
	B = n & 65535
	C = B << 3
	aF = int64(*(*uint8)(unsafe.Add(a, uint32(A+B+C&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aF
	bj = *(*float64)(unsafe.Add(a, uint32(A+C+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = bj
n:
	O = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = O
	aI = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aI
	if base.I32_wrap_i64(O) != 72 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 1
	bk = *(*float64)(unsafe.Add(a, uint32(b)+400))
	al = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(bk))))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(al)
	o = b + 384
f:
	bm = *(*float64)(unsafe.Add(a, uint32(o)))
	W = base.F64_add(bm, float64(-1))
p:
	d = W
q:
	D = 0
	bn = *(*float64)(unsafe.Add(a, uint32(l1)))
	aP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aP == 7 {
		goto r
	}
	k = D
s:
	if k == 0 {
		l = D
		goto t
	}
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = ap
t:
	if l == 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+2986944+l<<2&28)))
	if int32(uint32(p)>>16) != l {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	E = c + aq
	F = p & 65535
	G = F << 3
	aQ = int64(*(*uint8)(unsafe.Add(a, uint32(E+F+G&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aQ
	bo = *(*float64)(unsafe.Add(a, uint32(E+G+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = bo
u:
	S = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = S
	aT = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = d
	H = base.I32_wrap_i64(S)
	if H != 72 {
		goto v
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto h
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto h
	}
	e = base.I32_trunc_sat_f64_u(d)
w:
	if 2147483646 < uint32(e) {
		goto i
	}
	if base.F64_ne(d, base.F64_convert_i32_u(e)) != 0 {
		goto i
	}
	bp = *(*float64)(unsafe.Add(a, uint32(b)+400))
	J = base.I32_trunc_sat_f64_u(bp)
	q = c + J
	as = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(as) <= uint32(e) {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(at) <= uint32(e) {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(q)+4))
	f = *(*int64)(unsafe.Add(a, uint32(c+au+e<<3)))
	if f == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(f) {
		goto x
	}
	s = 1
	w = base.F64_reinterpret_i64(f)
y:
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = w
	u = s
	Z = w
z:
	if u != 7 {
		goto A
	}
	if base.I32_trunc_sat_f64_u(Z) == 0 {
		goto j
	}
A:
	if base.I32_wrap_i64(u) != 9 {
		goto B
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a9
	Fn8798(m, b+336, b+48)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
C:
	v = *(*int64)(unsafe.Add(a, uint32(b)+344))
	aa = *(*float64)(unsafe.Add(a, uint32(b)+336))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = v
	if base.I32_wrap_i64(v) != 4 {
		goto D
	}
	U = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = U
	bc = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bd
	V = 4655046358980362240
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = V
	*(*int64)(unsafe.Add(a, uint32(b))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = U
	Fn9070(m, b+400, 6, b+16, b)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	br = *(*float64)(unsafe.Add(a, uint32(b)+400))
	y = br
E:
	ae = float64(0)
	if base.F64_gt(y, ae)|base.F64_lt(y, ae) == 1 {
		goto F
	}
	d = base.F64_add(d, float64(-1))
	goto q
a:
	return
k:
	i = base.I32_trunc_sat_f64_u(bi)
	goto l
e:
	aG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aH
	Fn9162(m, b+336, b+272, 261336, 2986872)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto n
o:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aK
	Fn9872(m, b+384, b+256)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if base.I32_wrap_i64(P) != 4 {
		goto G
	}
	Q = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = Q
	R = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = R
	aL = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = R
	Fn9070(m, b+336, 1, b+224, b+208)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	bl = *(*float64)(unsafe.Add(a, uint32(b)+336))
	W = bl
	goto p
G:
	if P == 1 {
		o = b + 384
		goto f
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aO
	Fn9067(m, b+336, b+240)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	o = b + 336
	goto f
F:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bh
	m.G0 = b + 2464
	return
H:
	Fn10017(m, 42, 96968)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	k = base.I32_trunc_sat_f64_u(bn)
	goto s
g:
	aR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aS
	Fn9162(m, b+336, b+192, 261336, 2986944)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto u
j:
	goto H
c:
	t = *(*int64)(unsafe.Add(a, uint32(b)+344))
	Y = *(*float64)(unsafe.Add(a, uint32(b)+336))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = t
	if t == 0 {
		goto j
	}
	u = t
	Z = Y
	goto z
v:
	if H&-129 != 67 {
		goto I
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a3
	Fn9060(m, b+336, b+144, b+128)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto c
h:
	if base.F64_gt(d, float64(0)) != 0 {
		goto J
	}
	I = 0
K:
	e = I
	goto w
J:
	I = -1
	goto K
i:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aZ
	Fn9878(m, b+336, b+112, b+96)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto c
b:
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(J)
	T = 72
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = T
	aV = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aV
	Fn9424(m, b+336, b+80, e)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto c
x:
	if f&4398046511104 == 0 {
		goto L
	}
	K = b + 336
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(K))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
	aU = *(*int64)(unsafe.Add(a, uint32(b)+344))
	bq = *(*float64)(unsafe.Add(a, uint32(b)+336))
	r = aU
	X = bq
M:
	if base.I32_wrap_i64(r) == 0 {
		goto b
	}
	s = r
	w = X
	goto y
L:
	r = int64(uint64(f)>>43) & 255
	X = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto M
I:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a7
	Fn9878(m, b+336, b+176, b+160)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto c
B:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bb
	Fn10157(m, b+336, b+64, 46304, 2987016)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto C
D:
	if v == 1 {
		g = aa
		goto N
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bf
	Fn9067(m, b+336, b+32)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bs = *(*float64)(unsafe.Add(a, uint32(b)+336))
	g = bs
N:
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto O
	}
	N = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
P:
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 1
	ad = base.F64_convert_i32_u(N & 1667)
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = ad
	y = ad
	goto E
O:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		L = 0
		goto Q
	}
	ab = float64(4.294967296e+09)
	x = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), ab)), g)
	if base.F64_lt(x, float64(0)) != 0 {
		goto R
	}
	ac = x
S:
	L = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ac))
Q:
	N = L
	goto P
R:
	ac = base.F64_add(x, ab)
	goto S
}
func Fn2040(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var G, b, H, I, J, d, K, L, N, O, P, Q, R, S, T, U int32
	var V, W, X, Y, Z, aa, ab, ac, ad, ae int32
	var c, h, af, ag, ah, i, j, ai, aj, ak, al, k, l, am, an, ao int64
	var ap, f, g, n, e, aq, o, p, ar, as, q, at, au, av, r, aw int64
	var ax, ay, az, s, t, aA, aB, aC, aD, aE, aF, aG, aH, u, v, aI int64
	var aJ, aK, aL, aM, aN, w, x, aO, aP, aQ, aR, y, aS, z, A, aT int64
	var aU, B, C, aV, aW int64
	var D, aX, aY, aZ, a0, a1, E, F, a2 float64
	G = m.G0
	b = G - 2896
	m.G0 = b
	if 33030144 <= uint32(b+848) {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(H-(b+848)) < 131073 {
		goto c
	}
	Fn8678(m, b+848)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 37
	D = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	d = J + l1
	h = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[15]))))
	aX = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[16])))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = h
	af = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	ag = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ah
	Fn9870(m, b+752, b+528, b+512, b+496)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+760))
	if L != 2 {
		goto d
	}
	aY = *(*float64)(unsafe.Add(a, uint32(b)+752))
	if base.I32_trunc_sat_f64_u(aY) != 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if N == 0 {
		goto k
	}
	i = 2
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = i
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	ai = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	Fn10004(m, l0, b+16, b)
	a = m.M
b:
	m.G0 = b + 2896
	return
a:
	return
d:
	ak = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = al
	Fn10157(m, b+832, b+480, 80, 5504928)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+840))
	if P != 0 {
		goto e
	}
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+832))
	if base.I32_trunc_sat_f64_u(aZ) != 0 {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Q == 0 {
		goto l
	}
	k = 2
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = k
	l = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	am = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = an
	Fn10004(m, l0, b+48, b+32)
	a = m.M
	goto b
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
e:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ap
	Fn10157(m, b+800, b+464, 376, 5505000)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = f
	g = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = D
	n = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[15]))))
	a0 = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[16])))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = a0
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = n
	aq = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = f
	Fn9870(m, b+688, b+448, b+432, b+416)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+696))
	if T != 2 {
		goto f
	}
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+688))
	if base.I32_trunc_sat_f64_u(a1) != 0 {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if U == 0 {
		goto m
	}
	o = 2
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = o
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	ar = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = as
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto b
l:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
f:
	V = Fn9364(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(V)
	q = 7
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = q
	at = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = at
	Fn10157(m, b+816, b+400, 96544, 2486472)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+824))
	if Y != 6 {
		goto n
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = av
	Fn8778(m, b+640, b+304)
	a = m.M
	r = *(*int64)(unsafe.Add(a, uint32(b)+648))
	if 1 < uint64(r+-1) {
		goto o
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+640))
	F = float64(0)
	if base.F64_gt(E, F)|base.F64_lt(E, F) == 1 {
		goto g
	}
h:
	w = 4694535181652983808
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = w
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = x
	aO = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = x
	Fn9870(m, b+624, b+192, b+176, b+160)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
i:
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+624))
	y = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	aS = int64(*(*uint32)(unsafe.Add(a, uint32(b)+632)))
	if base.I32_wrap_i64(aS) != 2 {
		goto j
	}
	if base.I32_trunc_sat_f64_u(a2) != 0 {
		goto j
	}
	if y == 0 {
		goto p
	}
	z = 2
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = z
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = z
	aT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aU
	Fn10004(m, l0, b+112, b+96)
	a = m.M
	goto b
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
n:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aH
	Fn10157(m, b+768, b+384, 96720, 6292176)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	u = 4694535181652983808
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = u
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = v
	aI = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aN
	Fn9876(m, b+624, b+368, b+352, b+336, b+320)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto i
g:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = az
	Fn10157(m, b+784, b+272, 96720, 5505072)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	s = 4694535181652983808
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = s
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = t
	aA = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aF
	Fn9876(m, b+624, b+256, b+240, b+224, b+208)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto i
o:
	if r == 0 {
		goto h
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ax
	Z = Fn10003(m, b+288)
	a = m.M
	if Z == 0 {
		goto h
	}
	goto g
j:
	if y == 0 {
		goto q
	}
	B = 2
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = B
	C = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = B
	aV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aW
	Fn10004(m, l0, b+144, b+128)
	a = m.M
	goto b
p:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
q:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
}
func Fn2445(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var O, b, P, Q, R, S, T, e, h, c, U, V, W, i, X, Y int32
	var Z, j, aa, ab, ac, k, ad, ae, af, l, ag, ah, ai, n, aj, ak int32
	var al, am, an, o, ao, ap, aq, ar int32
	var d, p, as, at, q, r, au, av, aw, ax, s, ay, az, t, u, aA int64
	var aB, v, w, aC, aD, x, y, aE, aF, z, A, aG, aH, B, C, aI int64
	var aJ, D, aK, aL, aM, aN, E, aO, aP, F, G, H, aQ, f, aR, aS int64
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, I, J, a5, a6 int64
	var K, L, a7, a8, g, N, a9 float64
	O = m.G0
	b = O - 2752
	m.G0 = b
	if 33030144 <= uint32(b+704) {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(P-(b+704)) < 131073 {
		goto f
	}
	Fn8678(m, b+704)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = d
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(p+-1) {
		goto g
	}
	K = *(*float64)(unsafe.Add(a, uint32(l4)))
	L = float64(0)
	if base.F64_gt(K, L)|base.F64_lt(K, L) != 1 {
		goto e
	}
h:
	aw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ax
	Fn10157(m, b+688, b+432, 97528, 2643432)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+696))
	if e|128 != 195 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+688))
	c = h + base.I32_trunc_sat_f64_u(a7)
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	switch U + -10 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto l
	default:
	case 7:
		goto m
	}
a:
	ar = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ar == 0 {
		goto n
	}
	I = 2
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = I
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = I
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a6
	Fn10004(m, l0, b+48, b+32)
	a = m.M
d:
	m.G0 = b + 2752
	return
c:
	return
e:
	S = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if S == 0 {
		goto o
	}
	q = 2
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = q
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	au = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = au
	av = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = av
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto d
g:
	if p == 0 {
		goto e
	}
	as = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = at
	R = Fn10003(m, b+448)
	a = m.M
	if R != 0 {
		goto h
	}
	goto e
o:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto d
b:
	G = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(G == 0) == 0 {
		goto p
	}
	g = float64(1)
q:
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = g
	N = float64(0)
	if base.F64_gt(g, N)|base.F64_lt(g, N) != 0 {
		goto r
	}
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 37
	o = h + l1
	a9 = *(*float64)(unsafe.Add(a, uint32(o)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = a9
	H = int64(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = H
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aQ
	Fn10157(m, b+640, b+160, 6328, 2643576)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto c
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	aR = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aW
	Fn9876(m, b+480, b+144, b+128, b+112, b+96)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto c
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aY
r:
	aq = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aq == 0 {
		goto s
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a2
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto d
t:
	E = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = E
	aO = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aP
	F = 4681883788546932736
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = E
	an = Fn10130(m, b+224, b+208)
	a = m.M
	if an == 0 {
		goto a
	}
	goto b
u:
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = C
	aI = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aJ
	D = 4681491262895816704
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = C
	ak = Fn10130(m, b+320, b+304)
	a = m.M
	if ak == 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aL
	Fn10157(m, b+672, b+288, 98312, 2643504)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto c
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aN
	am = Fn10129(m, b+272, 102208, 10)
	a = m.M
	if am != 0 {
		goto b
	}
	goto a
l:
	if e != 195 {
		goto v
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	n = ah
w:
	if n != 79 {
		goto a
	}
	A = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = A
	aG = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aH
	B = 4681885987570188288
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = A
	aj = Fn10130(m, b+416, b+400)
	a = m.M
	if aj == 0 {
		goto a
	}
	goto b
k:
	if e != 195 {
		goto x
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	l = ae
y:
	if l != 65 {
		goto a
	}
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = y
	aE = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aF
	z = 4681453329744658432
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = y
	ag = Fn10130(m, b+384, b+368)
	a = m.M
	if ag == 0 {
		goto a
	}
	goto b
m:
	if e != 195 {
		goto z
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	k = ab
A:
	if k != 65 {
		goto a
	}
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = w
	aC = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aD
	x = 4681468173151633408
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = w
	ad = Fn10130(m, b+352, b+336)
	a = m.M
	if ad == 0 {
		goto a
	}
	goto b
j:
	if e != 195 {
		goto B
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	j = Y
C:
	switch j&65535 + -80 {
	case 0:
		goto u
	default:
		goto a
	case 2:
		goto t
	case 6:
		goto D
	}
i:
	if e != 195 {
		goto E
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	i = V
F:
	if i != 73 {
		goto a
	}
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = s
	ay = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = az
	t = 4681760093488807936
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
	X = Fn10130(m, b+192, b+176)
	a = m.M
	if X == 0 {
		goto a
	}
	goto b
E:
	W = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	i = W
	goto F
B:
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	j = Z
	goto C
D:
	u = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = u
	aA = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aB
	v = 4681884888058560512
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = u
	aa = Fn10130(m, b+256, b+240)
	a = m.M
	if aa == 0 {
		goto a
	}
	goto b
z:
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	k = ac
	goto A
x:
	af = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	l = af
	goto y
v:
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	n = ai
	goto w
p:
	a8 = *(*float64)(unsafe.Add(a, uint32(l5)))
	g = base.F64_convert_i32_u(base.B2i32(G == 7) & base.B2i32(base.I32_trunc_sat_f64_u(a8) == 0))
	goto q
s:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a4
	goto d
n:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto d
}
func Fn2805(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var S, b, T, U, d, e, V, l, W, X, Y, n, Z, aa, ab, o int32
	var ac, ad, ae, p, af, ag, q, f, ah, g, k, ai, r, s, t, aj int32
	var u, ak, al, am, an, ao, ap, aq int32
	var c, v, ar, as, at, w, au, av, h, x, aw, ax, ay, y, az, aA int64
	var i, z, aB, aC, aD, A, aE, aF, j, B, aG, aH, aI, C, aJ, aK int64
	var aL, aM, aN, aO, aP, aQ, aR, D, aS, aT, aU, aV, aW, aX, aY, aZ int64
	var E, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, F, G, bb, bc int64
	var bd, be int64
	var bf, H, I, bg, J, K, bh, L, N, bi, O, P, bj, bk, Q, R float64
	var bl float64
	S = m.G0
	b = S - 2720
	m.G0 = b
	if 33030144 <= uint32(b+672) {
		goto h
	}
	T = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(T-(b+672)) < 131073 {
		goto h
	}
	Fn8678(m, b+672)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
h:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = d + l1
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	l = d + V
	bf = *(*float64)(unsafe.Add(a, uint32(l)+360))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = bf
	v = int64(*(*uint8)(unsafe.Add(a, uint32(l)+368)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c
	ar = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	as = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = at
	Fn9870(m, b+576, b+432, b+416, b+400)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if 1 < uint64(w+-1) {
		goto m
	}
	H = *(*float64)(unsafe.Add(a, uint32(b)+576))
	I = float64(0)
	if base.F64_gt(H, I)|base.F64_lt(H, I) != 1 {
		goto c
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
d:
	m.G0 = b + 2720
	return
a:
	return
e:
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	p = d + ae
	bi = *(*float64)(unsafe.Add(a, uint32(p)+408))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = bi
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = j
	B = int64(*(*uint8)(unsafe.Add(a, uint32(p)+416)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = j
	aG = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aI
	Fn9870(m, b+480, b+240, b+224, b+208)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if 1 < uint64(C+-1) {
		goto n
	}
	O = *(*float64)(unsafe.Add(a, uint32(b)+480))
	P = float64(0)
	if base.F64_gt(O, P)|base.F64_lt(O, P) == 1 {
		goto i
	}
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto d
c:
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	n = d + Y
	bg = *(*float64)(unsafe.Add(a, uint32(n)+376))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = bg
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = h
	x = int64(*(*uint8)(unsafe.Add(a, uint32(n)+384)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = h
	aw = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ay
	Fn9870(m, b+544, b+368, b+352, b+336)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if 1 < uint64(y+-1) {
		goto o
	}
	J = *(*float64)(unsafe.Add(a, uint32(b)+544))
	K = float64(0)
	if base.F64_gt(J, K)|base.F64_lt(J, K) != 1 {
		goto f
	}
	goto b
m:
	if w == 0 {
		goto c
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = av
	X = Fn10003(m, b+384)
	a = m.M
	if X != 0 {
		goto b
	}
	goto c
f:
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 37
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	o = d + ab
	bh = *(*float64)(unsafe.Add(a, uint32(o)+392))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = bh
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = i
	z = int64(*(*uint8)(unsafe.Add(a, uint32(o)+400)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = i
	aB = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aD
	Fn9870(m, b+512, b+304, b+288, b+272)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if 1 < uint64(A+-1) {
		goto p
	}
	L = *(*float64)(unsafe.Add(a, uint32(b)+512))
	N = float64(0)
	if base.F64_gt(L, N)|base.F64_lt(L, N) == 1 {
		goto b
	}
	goto e
o:
	if y == 0 {
		goto f
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aA
	aa = Fn10003(m, b+320)
	a = m.M
	if aa != 0 {
		goto b
	}
	goto f
p:
	if A == 0 {
		goto e
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aF
	ad = Fn10003(m, b+256)
	a = m.M
	if ad == 0 {
		goto e
	}
	goto b
i:
	aL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aM
	q = 0
	bj = *(*float64)(unsafe.Add(a, uint32(l2)))
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aN == 7 {
		goto q
	}
	f = q
r:
	if f == 0 {
		g = q
		goto s
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(d+f)+6)))
	g = ah
s:
	if g == 0 {
		goto k
	}
	k = *(*int32)(unsafe.Add(a, uint32(d+g<<2&28)+uint32(_consts[17])))
	if int32(uint32(k)>>16) != g {
		goto k
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d+f)+12))
	r = d + ai
	s = k & 65535
	t = s << 3
	aO = int64(*(*uint8)(unsafe.Add(a, uint32(r+s+t&524224))))
	u = r + t + k&65528 + 8
	D = aO
t:
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = D
	bk = *(*float64)(unsafe.Add(a, uint32(u)))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = bk
	aS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aT
	Fn10157(m, b+592, b+160, 368, 3717168)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aX = *(*int64)(unsafe.Add(a, uint32(l2)))
	aY = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aW
	Fn9870(m, b+608, b+144, b+128, b+112)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if 1 < uint64(E+-1) {
		goto u
	}
	Q = *(*float64)(unsafe.Add(a, uint32(b)+608))
	R = float64(0)
	if base.F64_gt(Q, R)|base.F64_lt(Q, R) == 1 {
		goto g
	}
l:
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a7
	Fn10155(m, b+448, b+64, 433872, 3717312, 1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = a8
	bl = *(*float64)(unsafe.Add(a, uint32(b)+448))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = bl
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ba
	Fn10157(m, b+448, b+48, 368, 3717384)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = G
	bb = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	be = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bd
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto d
n:
	if C == 0 {
		goto j
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aK
	ag = Fn10003(m, b+192)
	a = m.M
	if ag == 0 {
		goto j
	}
	goto i
q:
	f = base.I32_trunc_sat_f64_u(bj)
	goto r
k:
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aQ
	Fn9162(m, b+448, b+176, 433120, 3717096)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+456))
	u = b + 448
	D = aR
	goto t
g:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a3
	Fn10157(m, b+640, b+80, 431160, 3717240)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a5
	goto d
u:
	if E == 0 {
		goto l
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a1
	am = Fn10003(m, b+96)
	a = m.M
	if am == 0 {
		goto l
	}
	goto g
	goto g
}
func Fn2885(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, b, t, u, v, c, w, x, d, h, y, z, A, B, C, D int32
	var e, i, E, F, G, j, H, I, k, J, K, l, L, N, O, P int64
	var Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af int64
	var ag, ah, ai, f int64
	var aj, n, o, p, q, r, ak, g float64
	s = m.G0
	b = s - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(t-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
d:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	c = v + l1
	aj = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = aj
	i = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = i
	E = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = G
	Fn9886(m, l0, b+224, b+208)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if 1 < uint64(j+-1) {
		goto i
	}
	n = *(*float64)(unsafe.Add(a, uint32(l0)))
	o = float64(0)
	if base.F64_gt(n, o)|base.F64_lt(n, o) != 1 {
		goto b
	}
e:
	m.G0 = b + 2384
	return
a:
	return
b:
	k = 2
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if d != 0 {
		goto j
	}
	f = k
	g = float64(0)
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*float64)(unsafe.Add(a, uint32(l0))) = g
	goto e
i:
	if j == 0 {
		goto b
	}
	H = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	x = Fn10003(m, b+192)
	a = m.M
	if x != 0 {
		goto e
	}
	goto b
j:
	p = *(*float64)(unsafe.Add(a, uint32(c)+24))
	h = base.B2i32(d != 7) | base.B2i32(base.I32_trunc_sat_f64_u(p) != 0)
	if h != 1 {
		f = k
		g = base.F64_convert_i32_u(h)
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = base.I64_extend_i32_u(d)
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = p
	if d != 9 {
		goto k
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	Fn8778(m, b+256, b+112)
	a = m.M
	l = *(*int64)(unsafe.Add(a, uint32(b)+264))
	if 1 < uint64(l+-1) {
		goto l
	}
	q = *(*float64)(unsafe.Add(a, uint32(b)+256))
	r = float64(0)
	if base.F64_gt(q, r)|base.F64_lt(q, r) == 1 {
		goto c
	}
g:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ah
	Fn8800(m, b+240, b+16, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
h:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+248))
	ak = *(*float64)(unsafe.Add(a, uint32(b)+240))
	f = ai
	g = ak
	goto f
k:
	W = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = X
	Fn10157(m, b+272, b+176, 97168, 6273168)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ad
	Fn9870(m, b+240, b+160, b+144, b+128)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto h
c:
	O = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = P
	Fn10157(m, b+288, b+80, 97168, 4825608)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = V
	Fn9870(m, b+240, b+64, b+48, b+32)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto h
l:
	if l == 0 {
		goto g
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = N
	y = Fn10003(m, b+96)
	a = m.M
	if y == 0 {
		goto g
	}
	goto c
	goto c
}
func Fn3053(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var E, b, F, G, g, d, e, k, l, H, I, J, K, L, N, O int32
	var P, Q, R, S, T, n, o, U, V, W, X, Y, h, i, p, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai int32
	var c, q, r, s, aj, t, u, ak, al, am, an, ao, ap, aq, ar, as int64
	var at, au, av, j, aw, ax, ay, az, aA, aB, aC, aD, aE, v, w, f int64
	var x, y, z, aF, aG, aH, aI, aJ, aK, aL, aM, A, aN, aO, aP, aQ int64
	var aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, B, C, a2, a3, a4 int64
	var a5, D int64
	var a6, a7, a8, a9, ba float64
	E = m.G0
	b = E - 2640
	m.G0 = b
	if 33030144 <= uint32(b+592) {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[3]))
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
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	d = Fn10114(m, l1, 2)
	a = m.M
	e = g + d
	a6 = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = a6
	q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(q)
	if uint32(base.I32_wrap_i64(q)) < 3 {
		goto f
	}
	Fn10056(m, d)
	a = m.M
f:
	a7 = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = a7
	r = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(r)
	if uint32(base.I32_wrap_i64(r)) < 3 {
		goto g
	}
	Fn10056(m, d)
	a = m.M
g:
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 37
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(k)
	l = g + k
	s = int64(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[1]))))
	a8 = *(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[2])))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = s
	aj = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aj
	Fn10157(m, b+544, b+400, 127168, 5536176)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = t
	ak = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ap
	Fn9876(m, b+432, b+384, b+368, b+352, b+336)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ar
	Fn10157(m, b+576, b+320, 721928, 5536248)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = at
	Fn10157(m, b+560, b+304, 722080, 5536320)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = av
	Fn10157(m, b+432, b+288, 749424, 5536392)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = j
	aw = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aw
	if j == 0 {
		goto h
	}
	if j != 7 {
		goto c
	}
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+544))
	if base.I32_trunc_sat_f64_u(a9) != 0 {
		goto c
	}
h:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ay
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[4]))
	P = Fn10113(m, O+6102, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(P)
	Q = *(*int32)(unsafe.Add(a, uint32(b)+520))
	if Q == N {
		goto i
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aC
	Fn9166(m, b+480, b+272, 749424, b+256, 5536608, 1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
c:
	aD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aE
	Fn10157(m, b+432, b+240, 721928, 5536680)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = v
	Fn10157(m, b+432, b+224, 747752, 5536752)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = f
	x = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = x
	if f == 0 {
		goto d
	}
	ba = *(*float64)(unsafe.Add(a, uint32(b)+544))
	n = base.I32_trunc_sat_f64_u(ba)
	if f != 7 {
		goto j
	}
	if n == 0 {
		goto d
	}
j:
	o = *(*int32)(unsafe.Add(a, _consts[4]))
	U = Fn10113(m, o+6103, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(U)
	if base.I32_wrap_i64(f) != 72 {
		goto k
	}
	V = *(*int32)(unsafe.Add(a, uint32(g+n)+12))
	if V == 0 {
		goto l
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = y
	Fn10157(m, b+464, b+144, 111680, 5537400)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aK
	Fn9870(m, b+496, b+128, b+112, b+96)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
e:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aR
m:
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a1
	Fn10157(m, b+432, b+32, 721928, 5537472)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = B
	ad = Fn10113(m, o+6104, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(ad)
	ae = *(*int32)(unsafe.Add(a, uint32(b)+568))
	if ae == 0 {
		goto n
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b))) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a5
	Fn9166(m, b+528, b+16, 721656, b, 5538048, 1)
	a = m.M
	af = m.ExcPending
	if af == 0 {
		D = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
		*(*int64)(unsafe.Add(a, uint32(l0))) = D
		m.G0 = b + 2640
		return
	}
a:
	return
n:
	Fn10017(m, 42, 96824)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn10017(m, 42, 97192)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn10017(m, 42, 96824)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aT
	Fn10157(m, b+448, b+208, 111680, 6296496)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aZ
	Fn9870(m, b+512, b+192, b+176, b+160)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto m
l:
	Y = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	h = Fn10049(m, Y, 72)
	a = m.M
	i = g + h
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = h + 16
	p = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = p
	aL = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aM
	Fn10109(m, h, p, b+80)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(h)
	A = 72
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	aN = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aP
	Fn9301(m, b+496, b+64, b+48)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn3774(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var am, b, an, ao, x, c, e, ap, f, r, aq, y, z, A, ar, as int32
	var B, g, at, h, s, au, C, D, E, av, aw, ax, F, i, ay, j int32
	var t, az, G, H, I, aA, aB, J, k, aC, l, u, aD, K, L, N int32
	var aE, aF, O, n, aG, o, v, aH, P, Q, R, aI, aJ, S, p, aK int32
	var q, w, aL, T, U, V, aM, aN int32
	var d, aO, aP, aQ, aR, W, X, Y, aS, aT, aU, aV, Z, aa, aW, aX int64
	var aY, aZ, a0, a1, ab, ac, ad, ae, a2, a3, a4, a5, af, ag, a6, a7 int64
	var a8, a9, ba, bb, ah, ai, bc, bd, be, bf, bg, bh, bi, bj, bk, bl int64
	var aj, ak, bm, bn int64
	var bo, bp, al, bq, br, bs, bt, bu, bv, bw, bx, by, bz float64
	am = m.G0
	b = am - 2432
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(an-(b+384)) < 131073 {
		goto c
	}
	Fn8678(m, b+384)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	x = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	bo = *(*float64)(unsafe.Add(a, uint32(l1)))
	aO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aO == 7 {
		goto l
	}
	e = x
m:
	if e == 0 {
		f = x
		goto n
	}
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = ap
n:
	if f == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[18])))
	if int32(uint32(r)>>16) != f {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	y = c + aq
	z = r & 65535
	A = z << 3
	aP = int64(*(*uint8)(unsafe.Add(a, uint32(y+z+A&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aP
	bp = *(*float64)(unsafe.Add(a, uint32(y+A+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = bp
o:
	W = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = W
	Fn10157(m, b+288, b+256, 97528, 3178968)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	al = *(*float64)(unsafe.Add(a, uint32(b)+288))
	Y = *(*int64)(unsafe.Add(a, uint32(b)+296))
	if Y != 1 {
		goto p
	}
	if base.F64_eq(al, float64(133)) != 0 {
		goto e
	}
b:
	S = 0
	by = *(*float64)(unsafe.Add(a, uint32(l1)))
	bi = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bi == 7 {
		goto q
	}
	p = S
r:
	if p == 0 {
		q = S
		goto s
	}
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = aK
s:
	if q == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[19])))
	if int32(uint32(w)>>16) != q {
		goto f
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	T = c + aL
	U = w & 65535
	V = U << 3
	bj = int64(*(*uint8)(unsafe.Add(a, uint32(T+U+V&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bj
	bz = *(*float64)(unsafe.Add(a, uint32(T+V+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = bz
g:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aj
	bm = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bn
	Fn9881(m, l0, b+16, b)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
t:
	m.G0 = b + 2432
	return
a:
	return
l:
	e = base.I32_trunc_sat_f64_u(bo)
	goto m
d:
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aR
	Fn9162(m, b+288, b+272, 245536, 3178896)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto o
e:
	B = 0
	bq = *(*float64)(unsafe.Add(a, uint32(l1)))
	aS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aS == 7 {
		goto u
	}
	g = B
v:
	if g == 0 {
		h = B
		goto w
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = at
w:
	if h == 0 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[20])))
	if int32(uint32(s)>>16) != h {
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	C = c + au
	D = s & 65535
	E = D << 3
	aT = int64(*(*uint8)(unsafe.Add(a, uint32(C+D+E&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aT
	br = *(*float64)(unsafe.Add(a, uint32(C+E+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = br
x:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Z
	Fn10157(m, b+336, b+224, 3152, 3179112)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aX
	ax = Fn10129(m, b+208, 210600, 1)
	a = m.M
	if ax == 0 {
		goto b
	}
	F = 0
	bs = *(*float64)(unsafe.Add(a, uint32(l1)))
	aY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aY == 7 {
		goto y
	}
	i = F
z:
	if i == 0 {
		j = F
		goto A
	}
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = ay
A:
	if j == 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[21])))
	if int32(uint32(t)>>16) != j {
		goto i
	}
	az = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	G = c + az
	H = t & 65535
	I = H << 3
	aZ = int64(*(*uint8)(unsafe.Add(a, uint32(G+H+I&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aZ
	bt = *(*float64)(unsafe.Add(a, uint32(G+I+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = bt
B:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ab
	Fn10157(m, b+288, b+176, 262944, 3179256)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ad
	J = 0
	bu = *(*float64)(unsafe.Add(a, uint32(l1)))
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a2 == 7 {
		goto C
	}
	k = J
D:
	if k == 0 {
		l = J
		goto E
	}
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = aC
E:
	if l == 0 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[22])))
	if int32(uint32(u)>>16) != l {
		goto j
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	K = c + aD
	L = u & 65535
	N = L << 3
	a3 = int64(*(*uint8)(unsafe.Add(a, uint32(K+L+N&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a3
	bv = *(*float64)(unsafe.Add(a, uint32(K+N+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = bv
F:
	af = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = af
	a6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a7
	Fn9881(m, b+304, b+144, b+128)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	O = 0
	bw = *(*float64)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a8 == 7 {
		goto G
	}
	n = O
H:
	if n == 0 {
		o = O
		goto I
	}
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = aG
I:
	if o == 0 {
		goto k
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[23])))
	if int32(uint32(v)>>16) != o {
		goto k
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	P = c + aH
	Q = v & 65535
	R = Q << 3
	a9 = int64(*(*uint8)(unsafe.Add(a, uint32(P+Q+R&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a9
	bx = *(*float64)(unsafe.Add(a, uint32(P+R+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = bx
J:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ah
	bc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bd = *(*int64)(unsafe.Add(a, uint32(l1)))
	be = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bc
	bg = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bh
	Fn9876(m, l0, b+96, b+80, b+64, b+48)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto t
p:
	if base.I32_wrap_i64(Y) != 1 {
		goto b
	}
	if base.I32_trunc_sat_f64_u(al) != 133 {
		goto b
	}
	goto e
u:
	g = base.I32_trunc_sat_f64_u(bq)
	goto v
h:
	aU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aV
	Fn9162(m, b+288, b+240, 245536, 3179040)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto x
y:
	i = base.I32_trunc_sat_f64_u(bs)
	goto z
i:
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a1
	Fn9162(m, b+288, b+192, 245536, 3179184)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto B
C:
	k = base.I32_trunc_sat_f64_u(bu)
	goto D
j:
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a5
	Fn9162(m, b+288, b+160, 269720, 3179328)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto F
G:
	n = base.I32_trunc_sat_f64_u(bw)
	goto H
k:
	ba = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bb
	Fn9162(m, b+288, b+112, 278968, 3179400)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto J
q:
	p = base.I32_trunc_sat_f64_u(by)
	goto r
f:
	bk = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bl
	Fn9162(m, b+288, b+32, 277048, 3179472)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn4421(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var U, b, V, W, c, j, g, X, o, Y, Z, aa, p, ab, ac, ad int32
	var ae, af, q, h, ag, r, ah, ai, s, t, u, n, k, aj, ak, al int32
	var i, l, v, w, am, an, ao, x, ap, y, aq, ar, z, e, as, A int32
	var at, au, av, aw, B, ax int32
	var d, C, ay, az, aA, D, aB, aC, E, aD, aE, aF, aG, aH, F, G int64
	var aI, aJ, aK, aL, aM, aN, aO, H, f, aP, I, J, K, aQ, aR, aS int64
	var aT, aU, L, aV, aW, aX, aY, aZ, N, a0, a1, a2, a3, a4, a5, a6 int64
	var a7, a8, a9, ba, O, bb, bc, bd, be, bf, bg, bh, bi, bj, P, bk int64
	var bl, bm int64
	var bn, Q, R, bo, bp, S, T, bq, br, bs, bt, bu, bv, bw float64
	U = m.G0
	b = U - 2752
	m.G0 = b
	if 33030144 <= uint32(b+704) {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(V-(b+704)) < 131073 {
		goto d
	}
	Fn8678(m, b+704)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = d
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	j = Fn10114(m, l1, 1)
	a = m.M
	g = c + j
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	o = c + X
	bn = *(*float64)(unsafe.Add(a, uint32(o)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = bn
	C = int64(*(*uint8)(unsafe.Add(a, uint32(o)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = C
	ay = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aA
	Fn9878(m, b+592, b+400, b+384)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if 1 < uint64(D+-1) {
		goto f
	}
	Q = *(*float64)(unsafe.Add(a, uint32(b)+592))
	R = float64(0)
	if base.F64_gt(Q, R)|base.F64_lt(Q, R) != 1 {
		goto b
	}
e:
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	B = c + aw
	bw = *(*float64)(unsafe.Add(a, uint32(B)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = bw
	P = int64(*(*uint8)(unsafe.Add(a, uint32(B)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = P
	bk = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bm
	Fn9878(m, l0, b+192, b+176)
	a = m.M
	ax = m.ExcPending
	if ax == 0 {
		m.G0 = b + 2752
		return
	}
a:
	return
b:
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	p = c + aa
	E = int64(*(*uint8)(unsafe.Add(a, uint32(p)+80)))
	bo = *(*float64)(unsafe.Add(a, uint32(p)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = E
	aD = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aD
	Fn10157(m, b+640, b+352, 6328, 3673104)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aH
	Fn9878(m, b+672, b+336, b+320)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	bp = *(*float64)(unsafe.Add(a, uint32(b)+672))
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = bp
	F = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(F)
	if uint32(base.I32_wrap_i64(F)) < 3 {
		goto g
	}
	Fn10056(m, j)
	a = m.M
g:
	G = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if 1 < uint64(G+-1) {
		goto h
	}
	S = *(*float64)(unsafe.Add(a, uint32(b)+672))
	T = float64(0)
	if base.F64_gt(S, T)|base.F64_lt(S, T) != 1 {
		goto c
	}
i:
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	x = c + ao
	a5 = int64(*(*uint8)(unsafe.Add(a, uint32(x)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = a5
	bt = *(*float64)(unsafe.Add(a, uint32(x)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = bt
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a9
	Fn10157(m, b+576, b+288, 318752, 3673176)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	bu = *(*float64)(unsafe.Add(a, uint32(b)+576))
	ba = *(*int64)(unsafe.Add(a, uint32(b)+584))
	y = *(*int32)(unsafe.Add(a, _consts[4]))
	aq = Fn10113(m, y+2568, j)
	a = m.M
	ar = Fn10113(m, y+2569, j)
	a = m.M
	z = 3
	Fn9120(m, b+608, z)
	a = m.M
	bv = *(*float64)(unsafe.Add(a, uint32(b)+608))
	e = c + base.I32_trunc_sat_f64_u(bv)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(ba)
	as = 1542
	*(*uint16)(unsafe.Add(a, uint32(e)+17)) = uint16(as)
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = bu
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_u(aq)
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = base.F64_convert_i32_u(ar)
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(z)
	A = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24])))
	if A != 0 {
		goto j
	}
	at = Fn10115(m, 427480)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(at)
	O = 72
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = O
	bb = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bd
	Fn9394(m, b+576, b+272, 2251824, b+256)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
k:
	be = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bh = *(*int64)(unsafe.Add(a, uint32(l2)))
	bi = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bg
	Fn9873(m, b+576, b+240, b+224, b+208)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto e
f:
	if D == 0 {
		goto b
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aC
	Z = Fn10003(m, b+368)
	a = m.M
	if Z != 0 {
		goto e
	}
	goto b
c:
	aK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aK&4294967167 != 67 {
		goto l
	}
	aL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aM
m:
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = H
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = f
	aP = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aP
	bq = *(*float64)(unsafe.Add(a, uint32(b)+576))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = 4691084501848162304
	Fn10143(m, b+656, 3, b+528)
	a = m.M
	I = 4680773831558692864
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = I
	J = 6
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = f
	K = 7
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aR
	Fn9123(m, b+576, b+144, b+128, b+112, b+96)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aT
	br = *(*float64)(unsafe.Add(a, uint32(l2)))
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	q = 2
	Fn9120(m, b+624, q)
	a = m.M
	bs = *(*float64)(unsafe.Add(a, uint32(b)+624))
	h = c + base.I32_trunc_sat_f64_u(bs)
	ag = 195
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(ag)
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(aU)
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = br
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4691084914165022720
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(q)
	r = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[25])))
	if r != 0 {
		goto n
	}
	ah = Fn10115(m, 427360)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(ah)
	L = 72
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = L
	aV = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aX
	Fn9394(m, b+576, b+80, 2251680, b+64)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
o:
	s = 72
	t = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[26]))))
	n = t * 12
	k = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[27])))
	aj = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[28])))
	if uint32(aj) <= uint32(k) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[27]))) = k + u
	ak = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*uint8)(unsafe.Add(a, uint32(ak+int32(uint32(k)>>4)))) = uint8(s)
	i = k
q:
	l = c + i
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	v = 16
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = i + v
	w = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = w
	aY = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aZ
	Fn10109(m, i, w, b+48)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(i)
	N = 72
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = N
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a2
	Fn9309(m, b+448, b+32, b+v)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b))) = a4
	Fn10015(m, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if G == 0 {
		goto c
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aJ
	ad = Fn10003(m, b+304)
	a = m.M
	if ad != 0 {
		goto i
	}
	goto c
l:
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aO
	Fn9072(m, b+576, b+160)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto m
n:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(r)
	goto o
p:
	al = Fn10019(m, u, s)
	a = m.M
	i = al
	goto q
j:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(A)
	goto k
}
func Fn4631(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var R, b, S, T, U, r, l, c, V, s, W, X, d, Y, Z, aa int32
	var ab, ac, ad, ae, af int32
	var h, ag, ah, ai, aj, ak, al, am, t, an, ao, ap, u, aq, v, w int64
	var x, ar, y, z, i, A, B, as, at, au, av, aw, ax, ay, az, aA int64
	var n, aB, j, C, D, E, aC, o, F, G, H, aD, p, I, J, K int64
	var L, aE, q, aF, aG, aH, aI, aJ, aK, aL, aM, aN, N, O, k, P int64
	var Q, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int64
	var a0, a1, a2, a3, a4, e, a5, a6, f, g, a7 float64
	R = m.G0
	b = R - 2656
	m.G0 = b
	if 33030144 <= uint32(b+608) {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(S-(b+608)) < 131073 {
		goto e
	}
	Fn8678(m, b+608)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
e:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = h
	U = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if U != 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l6))) = 4607182418800017408
i:
	ag = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	a0 = *(*float64)(unsafe.Add(a, uint32(l4)))
	r = 4
	Fn9120(m, b+560, r)
	a = m.M
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+560))
	c = l + base.I32_trunc_sat_f64_u(a1)
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+592))
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = a2
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = a0
	V = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(V)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681728207651602432
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(ak)
	al = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(al)
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+576))
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = a3
	am = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(am)
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(r)
	s = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[30])))
	if s != 0 {
		goto j
	}
	W = Fn10115(m, 195736)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(W)
	t = 72
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = t
	an = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ap
	Fn9394(m, b+512, b+360, 2181768, b+344)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
k:
	d = l + l1
	a4 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = a4
	u = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = u
	aq = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aq
	v = *(*int64)(unsafe.Add(a, uint32(b)+568))
	e = *(*float64)(unsafe.Add(a, uint32(b)+560))
	Fn10157(m, b+576, b+328, 101744, 2832000)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = x
	ar = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ar
	a5 = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = w
	Fn10157(m, b+512, b+312, 131160, 2832072)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = z
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = i
	A = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = A
	B = 4683746636122292224
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = i
	as = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = z
	au = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = B
	aw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ax
	Fn9924(m, b+512, b+296, b+280, b+264, b+248, b+232, b+216)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ay = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ay
	a6 = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = a6
	az = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aA
	Fn10157(m, b+512, b+200, 141216, 2832144)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = n
	aB = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aB
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = j
	f = *(*float64)(unsafe.Add(a, uint32(b)+576))
	C = n + -1
	if 3 < uint64(C) {
		goto b
	}
	switch base.I32_wrap_i64(C) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto l
	}
	D = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(D) {
		goto m
	}
	E = D
n:
	o = E
f:
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = o
	F = v + -1
	if 3 < uint64(F) {
		goto c
	}
	switch base.I32_wrap_i64(F) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto o
	}
	G = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(G) {
		goto p
	}
	H = G
q:
	p = H
g:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = -536561674213472
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = p
	g = *(*float64)(unsafe.Add(a, uint32(l5)))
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
		goto r
	}
	K = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(K) {
		goto s
	}
	L = K
t:
	q = L
h:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = q
	aF = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aK
	Fn9895(m, b+512, b+184, b+168, b+152, 5, b+408)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aL = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aL
	a7 = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = a7
	aM = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aN
	Fn10157(m, b+512, b+136, 142880, 2832216)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = O
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = k
	P = 195
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = P
	Q = 4684149332255965184
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = k
	aO = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = N
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	aS = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aT
	Fn9924(m, b+512, b+120, b+104, b+88, b+72, b+56, b+40)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if af == 0 {
		goto u
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aX
	Fn10004(m, l0, b+24, b+8)
	a = m.M
v:
	m.G0 = b + 2656
	return
a:
	return
j:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(s)
	goto k
b:
	o = n<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto f
l:
	if base.F64_ge(f, float64(0)) == 0 {
		goto w
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto b
	}
w:
	aC = Fn9997(m, f)
	a = m.M
	o = aC
	goto f
m:
	E = 9221120237041090560
	goto n
c:
	p = v<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto g
o:
	if base.F64_ge(e, float64(0)) == 0 {
		goto x
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto c
	}
x:
	aD = Fn9997(m, e)
	a = m.M
	p = aD
	goto g
p:
	H = 9221120237041090560
	goto q
d:
	q = I<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto h
r:
	if base.F64_ge(g, float64(0)) == 0 {
		goto y
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto d
	}
y:
	aE = Fn9997(m, g)
	a = m.M
	q = aE
	goto h
s:
	L = 9221120237041090560
	goto t
u:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aZ
	goto v
}
func Fn4722(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var R, b, S, T, U, r, l, c, V, s, W, X, d, Y, Z, aa int32
	var ab, ac, ad, ae, af int32
	var h, ag, ah, ai, aj, ak, al, am, t, an, ao, ap, u, aq, v, w int64
	var x, ar, y, z, i, A, B, as, at, au, av, aw, ax, ay, az, aA int64
	var n, aB, j, C, D, E, aC, o, F, G, H, aD, p, I, J, K int64
	var L, aE, q, aF, aG, aH, aI, aJ, aK, aL, aM, aN, N, O, k, P int64
	var Q, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int64
	var a0, a1, a2, a3, a4, e, a5, a6, f, g, a7 float64
	R = m.G0
	b = R - 2656
	m.G0 = b
	if 33030144 <= uint32(b+608) {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(S-(b+608)) < 131073 {
		goto e
	}
	Fn8678(m, b+608)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
e:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = h
	U = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if U != 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l6))) = 0
i:
	ag = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	a0 = *(*float64)(unsafe.Add(a, uint32(l4)))
	r = 4
	Fn9120(m, b+560, r)
	a = m.M
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+560))
	c = l + base.I32_trunc_sat_f64_u(a1)
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+592))
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = a2
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = a0
	V = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(V)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681741401791135744
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(ak)
	al = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(al)
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+576))
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = a3
	am = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(am)
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(r)
	s = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[31])))
	if s != 0 {
		goto j
	}
	W = Fn10115(m, 195864)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(W)
	t = 72
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = t
	an = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ap
	Fn9394(m, b+512, b+360, 2181912, b+344)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
k:
	d = l + l1
	a4 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = a4
	u = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = u
	aq = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aq
	v = *(*int64)(unsafe.Add(a, uint32(b)+568))
	e = *(*float64)(unsafe.Add(a, uint32(b)+560))
	Fn10157(m, b+576, b+328, 101936, 2832576)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = x
	ar = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ar
	a5 = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = w
	Fn10157(m, b+512, b+312, 131160, 2832648)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = z
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = i
	A = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = A
	B = 4683746636122292224
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = i
	as = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = z
	au = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = B
	aw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ax
	Fn9924(m, b+512, b+296, b+280, b+264, b+248, b+232, b+216)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ay = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ay
	a6 = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = a6
	az = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aA
	Fn10157(m, b+512, b+200, 141216, 2832720)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = n
	aB = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aB
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = j
	f = *(*float64)(unsafe.Add(a, uint32(b)+576))
	C = n + -1
	if 3 < uint64(C) {
		goto b
	}
	switch base.I32_wrap_i64(C) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto l
	}
	D = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(D) {
		goto m
	}
	E = D
n:
	o = E
f:
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = o
	F = v + -1
	if 3 < uint64(F) {
		goto c
	}
	switch base.I32_wrap_i64(F) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto o
	}
	G = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(G) {
		goto p
	}
	H = G
q:
	p = H
g:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = -536561674213472
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = p
	g = *(*float64)(unsafe.Add(a, uint32(l5)))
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
		goto r
	}
	K = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(K) {
		goto s
	}
	L = K
t:
	q = L
h:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = q
	aF = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aK
	Fn9895(m, b+512, b+184, b+168, b+152, 5, b+408)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aL = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aL
	a7 = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = a7
	aM = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aN
	Fn10157(m, b+512, b+136, 142880, 2832792)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = O
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = k
	P = 195
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = P
	Q = 4684149332255965184
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = k
	aO = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = N
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	aS = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aT
	Fn9924(m, b+512, b+120, b+104, b+88, b+72, b+56, b+40)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if af == 0 {
		goto u
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aX
	Fn10004(m, l0, b+24, b+8)
	a = m.M
v:
	m.G0 = b + 2656
	return
a:
	return
j:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(s)
	goto k
b:
	o = n<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto f
l:
	if base.F64_ge(f, float64(0)) == 0 {
		goto w
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto b
	}
w:
	aC = Fn9997(m, f)
	a = m.M
	o = aC
	goto f
m:
	E = 9221120237041090560
	goto n
c:
	p = v<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto g
o:
	if base.F64_ge(e, float64(0)) == 0 {
		goto x
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto c
	}
x:
	aD = Fn9997(m, e)
	a = m.M
	p = aD
	goto g
p:
	H = 9221120237041090560
	goto q
d:
	q = I<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto h
r:
	if base.F64_ge(g, float64(0)) == 0 {
		goto y
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto d
	}
y:
	aE = Fn9997(m, g)
	a = m.M
	q = aE
	goto h
s:
	L = 9221120237041090560
	goto t
u:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aZ
	goto v
}
func Fn4786(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Y, b, Z, aa, u, c, e, ab, f, p, ac, v, w, x, ad, ae int32
	var y, g, af, h, q, ag, z, A, B, ah, C, i, ai, j, r, aj int32
	var D, E, F, ak, al, am, an, ao, ap, G, k, aq, l, s, ar, H int32
	var I, J, as, at, K, au, L, n, av, o, t, aw, N, O, P, ax int32
	var ay, az int32
	var d, aA, aB, aC, aD, Q, R, aE, aF, aG, aH, aI, aJ, aK, aL, aM int64
	var aN, S, T, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int64
	var a1, a2, a3, a4, a5, a6, a7, U, a8, a9, ba, bb, bc, V, W, bd int64
	var be, bf, bg, bh, bi, bj, bk, X int64
	var bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx float64
	Y = m.G0
	b = Y - 2560
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(Z-(b+512)) < 131073 {
		goto b
	}
	Fn8678(m, b+512)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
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
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	u = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	bl = *(*float64)(unsafe.Add(a, uint32(l2)))
	aA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aA == 7 {
		goto l
	}
	e = u
m:
	if e == 0 {
		f = u
		goto n
	}
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = ab
n:
	if f == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[32])))
	if int32(uint32(p)>>16) != f {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	v = c + ac
	w = p & 65535
	x = w << 3
	aB = int64(*(*uint8)(unsafe.Add(a, uint32(v+w+x&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aB
	bm = *(*float64)(unsafe.Add(a, uint32(v+x+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = bm
o:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Q
	Fn10157(m, b+480, b+272, 128016, 3645024)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	y = 0
	bn = *(*float64)(unsafe.Add(a, uint32(l2)))
	aE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aE == 7 {
		goto p
	}
	g = y
q:
	if g == 0 {
		h = y
		goto r
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = af
r:
	if h == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[33])))
	if int32(uint32(q)>>16) != h {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	z = c + ag
	A = q & 65535
	B = A << 3
	aF = int64(*(*uint8)(unsafe.Add(a, uint32(z+A+B&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aF
	bo = *(*float64)(unsafe.Add(a, uint32(z+B+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = bo
s:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aJ
	C = 0
	bp = *(*float64)(unsafe.Add(a, uint32(l2)))
	aK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aK == 7 {
		goto t
	}
	i = C
u:
	if i == 0 {
		j = C
		goto v
	}
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = ai
v:
	if j == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[34])))
	if int32(uint32(r)>>16) != j {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	D = c + aj
	E = r & 65535
	F = E << 3
	aL = int64(*(*uint8)(unsafe.Add(a, uint32(D+E+F&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aL
	bq = *(*float64)(unsafe.Add(a, uint32(D+F+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = bq
w:
	S = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = S
	Fn10157(m, b+432, b+224, 245768, 3645240)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aP
	Fn10157(m, b+416, b+208, 45288, 3645312)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aT = *(*int64)(unsafe.Add(a, uint32(l2)))
	aU = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aS
	Fn9870(m, b+304, b+192, b+176, b+160)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if aW != 1 {
		goto f
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if aX != 1 {
		goto f
	}
	br = *(*float64)(unsafe.Add(a, uint32(b)+480))
	bs = *(*float64)(unsafe.Add(a, uint32(b)+304))
	if base.F64_gt(br, bs) != 0 {
		goto g
	}
h:
	X = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(l0))) = X
	m.G0 = b + 2560
	return
a:
	return
l:
	e = base.I32_trunc_sat_f64_u(bl)
	goto m
c:
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aD
	Fn9162(m, b+320, b+288, 245536, 3644952)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto o
p:
	g = base.I32_trunc_sat_f64_u(bn)
	goto q
d:
	aG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aH
	Fn9162(m, b+320, b+256, 262328, 3645096)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto s
t:
	i = base.I32_trunc_sat_f64_u(bp)
	goto u
e:
	aM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aN
	Fn9162(m, b+320, b+240, 245536, 3645168)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto w
g:
	G = 0
	bt = *(*float64)(unsafe.Add(a, uint32(l2)))
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a2 == 7 {
		goto x
	}
	k = G
y:
	if k == 0 {
		l = G
		goto z
	}
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = aq
z:
	if l == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[35])))
	if int32(uint32(s)>>16) != l {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	H = c + ar
	I = s & 65535
	J = I << 3
	a3 = int64(*(*uint8)(unsafe.Add(a, uint32(H+I+J&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a3
	bu = *(*float64)(unsafe.Add(a, uint32(H+J+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = bu
A:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a7
	at = *(*int32)(unsafe.Add(a, uint32(c+l1)))
	K = c + at
	bv = *(*float64)(unsafe.Add(a, uint32(K)+1288))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = bv
	U = int64(*(*uint8)(unsafe.Add(a, uint32(K)+1296)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = U
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a8
	Fn10157(m, b+368, b+96, 310256, 3645456)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	L = 0
	bw = *(*float64)(unsafe.Add(a, uint32(l2)))
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a9 == 7 {
		goto B
	}
	n = L
C:
	if n == 0 {
		o = L
		goto D
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = av
D:
	if o == 0 {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[36])))
	if int32(uint32(t)>>16) != o {
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	N = c + aw
	O = t & 65535
	P = O << 3
	ba = int64(*(*uint8)(unsafe.Add(a, uint32(N+O+P&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ba
	bx = *(*float64)(unsafe.Add(a, uint32(N+P+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = bx
k:
	V = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = V
	Fn10157(m, b+336, b+64, 245768, 3645600)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bg = *(*int64)(unsafe.Add(a, uint32(l2)))
	bh = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b))) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bf
	Fn9876(m, b+320, b+48, b+32, b+16, b)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto h
f:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a1
	ao = Fn10149(m, b+144, b+128)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao != 1 {
		goto h
	}
	goto g
x:
	k = base.I32_trunc_sat_f64_u(bt)
	goto y
i:
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a5
	Fn9162(m, b+320, b+112, 245448, 3645384)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto A
B:
	n = base.I32_trunc_sat_f64_u(bw)
	goto C
j:
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bc
	Fn9162(m, b+320, b+80, 245536, 3645528)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto k
	goto k
}
func Fn4878(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var G, b, H, I, J, K, L, d, e, N, O, i, P, Q, R, S int32
	var T, U, f, V, W, j, X, Y, Z, aa, ab, ac, ad, ae, af, g int32
	var h, k, l, ag, ah, ai, aj int32
	var c, n, ak, al, o, p, am, an, ao, ap, aq, ar, q, as, at, au int64
	var av, aw, ax, ay, az, aA, r, aB, aC, s, t, aD, aE, u, v, aF int64
	var aG, aH, aI, w, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, x, aS, aT int64
	var aU, aV, y, z, aW, aX, aY, aZ, a0, a1, A, a2, a3, a4, a5, a6 int64
	var a7, a8, a9, ba, bb, bc, B int64
	var bd, be, C, D, bf, E, F, bg float64
	G = m.G0
	b = G - 2752
	m.G0 = b
	if 33030144 <= uint32(b+704) {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(H-(b+704)) < 131073 {
		goto c
	}
	Fn8678(m, b+704)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
c:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if n == c {
		goto d
	}
	if n != 7 {
		goto g
	}
	bd = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(bd) == 0 {
		goto d
	}
g:
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = al
	Fn10157(m, b+672, b+464, 458488, 4138584)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = o
	p = 4682410454616637440
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = p
	am = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ao
	Fn9900(m, b+656, b+448, b+432)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ar
	Fn10157(m, b+640, b+416, 104176, 4138656)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn9120(m, b+624, 2)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	be = *(*float64)(unsafe.Add(a, uint32(b)+624))
	e = d + base.I32_trunc_sat_f64_u(be)
	N = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(N)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4683245533697933312
	O = 1
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(O)
	i = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[37])))
	if i != 0 {
		goto h
	}
	P = Fn10115(m, 461216)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(P)
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = q
	as = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = au
	Fn9394(m, b+560, b+400, 2273280, b+384)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
i:
	av = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aA
	Fn9870(m, b+544, b+368, b+352, b+336)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if 1 < uint64(r+-1) {
		goto j
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+544))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) == 1 {
		goto e
	}
b:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	m.G0 = b + 2752
	return
a:
	return
d:
	Fn10017(m, 42, 96968)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(i)
	goto i
e:
	s = 4682411554128265216
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = s
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = t
	aD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = t
	Fn9900(m, b+560, b+304, b+288)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = u
	Fn10157(m, b+560, b+272, 104176, 4138728)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aG
	Fn9120(m, b+560, 2)
	a = m.M
	aH = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aI
	bf = *(*float64)(unsafe.Add(a, uint32(b)+624))
	f = d + base.I32_trunc_sat_f64_u(bf)
	V = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(V)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4684376381407100928
	W = 1
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(W)
	j = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[38])))
	if j != 0 {
		goto k
	}
	X = Fn10115(m, 461240)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(X)
	w = 72
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = w
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aL
	Fn9394(m, b+560, b+256, 2273352, b+240)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
l:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aR
	Fn9870(m, b+496, b+224, b+208, b+192)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if 1 < uint64(x+-1) {
		goto m
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+496))
	F = float64(0)
	if base.F64_gt(E, F)|base.F64_lt(E, F) == 1 {
		goto f
	}
	goto b
j:
	if r == 0 {
		goto b
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aC
	S = Fn10003(m, b+320)
	a = m.M
	if S == 0 {
		goto b
	}
	goto e
k:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(j)
	goto l
f:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+696))
	if ab != 72 {
		goto n
	}
	bg = *(*float64)(unsafe.Add(a, uint32(b)+688))
	ac = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(bg))+12))
	if ac == 0 {
		goto o
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aV
	Fn10157(m, b+560, b+96, 111680, 4138800)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = y
	aW = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aZ
	Fn9870(m, b+560, b+80, b+64, b+48)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
m:
	if x == 0 {
		goto b
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aT
	aa = Fn10003(m, b+176)
	a = m.M
	if aa == 0 {
		goto b
	}
	goto f
n:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a6
	Fn10157(m, b+608, b+160, 111680, 6234360)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bc
	Fn9870(m, b+560, b+144, b+128, b+112)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
o:
	af = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	g = Fn10049(m, af, 72)
	a = m.M
	h = d + g
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	k = 16
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = g + k
	l = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = l
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a1
	Fn10109(m, g, l, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(g)
	A = 72
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b))) = a4
	Fn9301(m, b+560, b+k, b)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5546(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, f, ac, ad, ae, af, ag, ah, q, w, x, ai, aj, ak, al, am int64
	var e, y, z, A, B, an, r, ao, ap, aq, ar, as, at, k, au, av int64
	var aw, ax, ay, az, C, aA, aB, aC, aD, aE, aF, aG, D, d, E, F int64
	var aH, aI, aJ, aK, G, aL, aM, aN, aO, aP, aQ, aR, aS, H int64
	var aT, b, I, J, aU, aV, K, L, aW, l, aX, aY, aZ, a0, a1, a2 int32
	var a3, a4, g, a5, N, a6, a7, a8, a9, ba, bb, O, s, P, bc, Q int32
	var R, S, bd, t, be, bf, u, n, bg, T, v, bh, bi, bj, U, V int32
	var W, bk, o, p, h, i, bl, X, bm, Y, Z, bn, bo int32
	var bp, bq, j, br, bs, aa, ab float64
	_ = aY
	c = 0
	aT = m.G0
	b = aT - 448
	m.G0 = b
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
	I = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if I != 0 {
		goto m
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	if 1 <= aU {
		goto n
	}
	q = -2251799813685248
o:
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
f:
	w = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = w
	Fn10157(m, b+336, b+200, 594632, 4706808)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if a3 != 7 {
		goto p
	}
	bp = *(*float64)(unsafe.Add(a, uint32(b)+336))
	if base.I32_trunc_sat_f64_u(bp) == 0 {
		g = J
		goto g
	}
p:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aj
	Fn10157(m, b+416, b+184, 594632, 4706880)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	o = J
	p = 1
	h = b + 416
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = p
	aL = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l1)+168)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l1)+176)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l1)+184)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l1)+192)) = aO
	*(*int32)(unsafe.Add(a, uint32(l1)+200)) = o
	aP = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+72)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = aQ
	i = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	if i == 0 {
		goto d
	}
	bl = 0
	X = *(*int32)(unsafe.Add(a, _consts[42]))
	if X == bl {
		goto d
	}
	if uint32(i) < uint32(X) {
		goto q
	}
	bm = *(*int32)(unsafe.Add(a, _consts[43]))
	Y = int32(uint32(i) >> 5)
	Z = bm + Y&134217472 + Y&224
	aR = *(*int64)(unsafe.Add(a, uint32(Z)))
	aS = *(*int64)(unsafe.Add(a, uint32(Z)+16))
	if aR&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(i)>>4)))%64))&(aS^-1) == 0 {
		goto d
	}
q:
	bn = *(*int32)(unsafe.Add(a, _consts[44]))
	bo = 1
	*(*uint8)(unsafe.Add(a, uint32(bn+int32(uint32(i)>>9)))) = uint8(bo)
d:
	H = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
h:
	m.G0 = b + 448
	return
i:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aG
	Fn9150(m, b+352, b+40, b+24, u)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	bs = *(*float64)(unsafe.Add(a, uint32(b)+384))
	v = T + base.I32_trunc_sat_f64_u(bs)
	bh = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(bh) < 3 {
		goto r
	}
	bi = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if 2 < uint32(bi) {
		goto s
	}
r:
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = D
b:
	F = *(*int64)(unsafe.Add(a, uint32(b)+240))
	if 1 < uint64(F+-1) {
		goto t
	}
	aa = *(*float64)(unsafe.Add(a, uint32(b)+232))
	ab = float64(0)
	if base.F64_gt(aa, ab)|base.F64_lt(aa, ab) == 1 {
		goto j
	}
	o = n
	p = 2
	h = b + 352
	goto c
k:
	s = l1 + 64
u:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = P
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if bc == P {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	if aA == 38 {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[39])) = 1
x:
	t = s
y:
	aB = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aC
	be = *(*int32)(unsafe.Add(a, _consts[39]))
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if bf == 2 {
		goto u
	}
	u = be
	n = O
	goto i
g:
	a5 = *(*int32)(unsafe.Add(a, _consts[0]))
	N = a5 + g
	ak = int64(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[40]))))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ak
	bq = *(*float64)(unsafe.Add(a, uint32(N)+uint32(_consts[41])))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = bq
	al = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = am
	Fn10157(m, b+336, b+168, 3152, 4708392)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	a7 = *(*int32)(unsafe.Add(a, _consts[4]))
	j = *(*float64)(unsafe.Add(a, uint32(b)+336))
	y = *(*int64)(unsafe.Add(a, uint32(b)+344))
	z = y + -1
	if 3 < uint64(z) {
		goto e
	}
	switch base.I32_wrap_i64(z) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto z
	}
	A = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(A) {
		goto A
	}
	B = A
B:
	r = B
l:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = r
	ao = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = at
	Fn9927(m, b+400, 2, a7+7350, b+152, g, b+136, b+120, 1, b+280)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = k
	au = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ax
	Fn9870(m, b+264, b+104, b+88, b+72)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = az
	Fn9115(m, b+384, b+56)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = C
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if bb != 2 {
		u = 0
		n = g
		goto i
	}
	O = g
	goto k
m:
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l1)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = af
	L = *(*int32)(unsafe.Add(a, uint32(l1)+200))
	switch I + -1 {
	case 0:
		goto C
	case 1:
		O = L
		goto k
	default:
	}
	aW = m.G0
	l = aW - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 33554495
	*(*int32)(unsafe.Add(a, uint32(l))) = 33554836
	aX = *(*int32)(unsafe.Add(a, _consts[45]))
	aY = Fn9991(m, aX, 33554854, l)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	f = *(*int64)(unsafe.Add(a, uint32(l1+aV)+168))
	if !(18444492273895866367 < uint64(f)) {
		*(*int64)(unsafe.Add(a, uint32(b)+344)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+336)) = f
		goto f
	}
	if f&4398046511104 == 0 {
		q = f
		goto o
	}
	K = b + 336
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(K))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
	goto f
C:
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if aZ == 0 {
		a0 = 0
		*(*int32)(unsafe.Add(a, _consts[39])) = a0
		g = L
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ah
	Fn10015(m, b+216)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
e:
	r = y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto l
z:
	if base.F64_ge(j, float64(0)) == 0 {
		goto D
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto e
	}
D:
	an = Fn9997(m, j)
	a = m.M
	r = an
	goto l
A:
	B = 9221120237041090560
	goto B
v:
	bd = 0
	*(*int32)(unsafe.Add(a, _consts[39])) = bd
	goto x
w:
	br = *(*float64)(unsafe.Add(a, uint32(s)))
	Q = base.I32_trunc_sat_f64_u(br)
	if Q != 0 {
		goto E
	}
	R = 2
F:
	*(*int32)(unsafe.Add(a, _consts[39])) = R
	if Q != 0 {
		goto G
	}
	S = l1 + 48
H:
	t = S
	goto y
E:
	R = 1
	goto F
G:
	S = s
	goto H
s:
	bj = *(*int32)(unsafe.Add(a, uint32(v)+4))
	d = *(*int64)(unsafe.Add(a, uint32(T+bj)+16))
	if d == 0 {
		E = 0
		*(*int64)(unsafe.Add(a, uint32(b)+240)) = E
		*(*int64)(unsafe.Add(a, uint32(b)+232)) = E
		goto b
	}
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(b)+240)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
		goto b
	}
	if d&4398046511104 != 0 {
		U = b + 232
		*(*int64)(unsafe.Add(a, uint32(U)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(U))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+232)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto b
j:
	if u != 2 {
		goto I
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aK
	goto h
t:
	V = 2
	W = b + 352
	if F == 0 {
		o = n
		p = V
		h = W
		goto c
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aI
	bk = Fn10003(m, b+8)
	a = m.M
	if bk == 0 {
		o = n
		p = V
		h = W
		goto c
	}
	goto j
I:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
	goto h
}
func Fn5927(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var O, b, P, Q, R, S, p, c, T, U, V, W, g, h, k, X int32
	var Y, Z, aa, i, d, ab, ac, ad, ae, q, af, ag, e, ah, j, l int32
	var ai, aj, ak, al int32
	var f, am, an, r, ao, n, s, t, u, v, ap, aq, ar, as, at, au int64
	var av, aw, ax, ay, az, aA, aB, aC, w, x, aD, o, y, z, A, aE int64
	var aF, aG, aH, B, aI, aJ, aK, aL, C, D, aM, aN, aO, aP, aQ, aR int64
	var aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, E int64
	var a6, F, G, H, I, a7, a8, a9, ba, J, bb, bc, K, L, N, bd float64
	var be, bf float64
	O = m.G0
	b = O - 2480
	m.G0 = b
	if 33030144 <= uint32(b+432) {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(P-(b+432)) < 131073 {
		goto f
	}
	Fn8678(m, b+432)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
f:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = f
	Fn5926(m, l0, l1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = an
	S = Fn10129(m, b+320, 97272, 1)
	a = m.M
	if S == 0 {
		goto m
	}
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	c = p + l1
	a6 = *(*float64)(unsafe.Add(a, uint32(c)+536))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a6
	r = int64(*(*uint8)(unsafe.Add(a, uint32(c)+544)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = r
	ao = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ao
	Fn9067(m, b+368, b+304)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = n
	F = *(*float64)(unsafe.Add(a, uint32(b)+368))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = F
	if base.I32_wrap_i64(n) != 4 {
		goto n
	}
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = s
	t = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = s
	Fn9085(m, b+384, b+288)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
o:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aL
	Fn9558(m, b+368, b+272, b+256)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	bc = *(*float64)(unsafe.Add(a, uint32(b)+368))
	C = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*uint8)(unsafe.Add(a, uint32(c)+544)) = uint8(C)
	*(*float64)(unsafe.Add(a, uint32(c)+536)) = bc
	if uint32(base.I32_wrap_i64(C)) < 3 {
		goto g
	}
	Fn10056(m, l1)
	a = m.M
g:
	ag = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+560)) = uint8(ag)
	*(*int64)(unsafe.Add(a, uint32(c)+552)) = 0
	e = p
b:
	D = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if 1 < uint64(D+-1) {
		goto p
	}
	K = *(*float64)(unsafe.Add(a, uint32(l0)))
	L = float64(0)
	if base.F64_gt(K, L)|base.F64_lt(K, L) == 1 {
		goto h
	}
c:
	m.G0 = b + 2480
	return
a:
	return
m:
	v = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if 1 < uint64(v+-1) {
		goto q
	}
	G = *(*float64)(unsafe.Add(a, uint32(l0)))
	H = float64(0)
	if base.F64_gt(G, H)|base.F64_lt(G, H) == 1 {
		goto i
	}
j:
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	d = i + l1
	ba = *(*float64)(unsafe.Add(a, uint32(d)+552))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = ba
	x = int64(*(*uint8)(unsafe.Add(a, uint32(d)+560)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = x
	aD = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aD
	Fn9067(m, b+368, b+144)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = o
	J = *(*float64)(unsafe.Add(a, uint32(b)+368))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = J
	if base.I32_wrap_i64(o) != 4 {
		goto r
	}
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = y
	z = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = y
	Fn9085(m, b+384, b+128)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
s:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aH
	Fn9558(m, b+368, b+112, b+96)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	bb = *(*float64)(unsafe.Add(a, uint32(b)+368))
	B = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*uint8)(unsafe.Add(a, uint32(d)+560)) = uint8(B)
	*(*float64)(unsafe.Add(a, uint32(d)+552)) = bb
	if uint32(base.I32_wrap_i64(B)) < 3 {
		e = i
		goto b
	}
	q = i
t:
	Fn10056(m, l1)
	a = m.M
	e = q
	goto b
n:
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = 4607182418800017408
	u = 1
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = u
	if n != u {
		goto o
	}
	V = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+544)) = uint8(V)
	*(*float64)(unsafe.Add(a, uint32(c)+536)) = base.F64_add(F, float64(1))
	goto g
i:
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = g + l1
	I = *(*float64)(unsafe.Add(a, uint32(h)+552))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = I
	k = int32(*(*uint8)(unsafe.Add(a, uint32(h)+560)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = base.I64_extend_i32_u(k) & 255
	X = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if X != 72 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 1
	a7 = *(*float64)(unsafe.Add(a, uint32(l0)))
	Y = *(*int32)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(a7))))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(Y)
v:
	if k&127 != 67 {
		goto w
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if at&4294967167 != 67 {
		goto d
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ax
	Fn10122(m, b+384, b+176, b+160)
	a = m.M
k:
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+384))
	*(*float64)(unsafe.Add(a, uint32(h)+552)) = a9
	w = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*uint8)(unsafe.Add(a, uint32(h)+560)) = uint8(w)
	if uint32(base.I32_wrap_i64(w)) < 3 {
		e = g
		goto b
	}
	q = g
	goto t
q:
	if v == 0 {
		goto j
	}
	ap = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aq
	W = Fn10003(m, b+240)
	a = m.M
	if W == 0 {
		goto j
	}
	goto i
u:
	ar = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = as
	Fn9872(m, b+400, b+224)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto v
d:
	az = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aC
	Fn9559(m, b+384, b+208, b+192)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto k
w:
	if k&255 != 1 {
		goto d
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if ay != 1 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 1
	a8 = *(*float64)(unsafe.Add(a, uint32(b)+400))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_add(I, a8)
	goto k
r:
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = 4607182418800017408
	A = 1
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = A
	if o != A {
		goto s
	}
	ad = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+560)) = uint8(ad)
	*(*float64)(unsafe.Add(a, uint32(d)+552)) = base.F64_add(J, float64(1))
	e = i
	goto b
h:
	j = e + l1
	N = *(*float64)(unsafe.Add(a, uint32(j)+504))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = N
	l = int32(*(*uint8)(unsafe.Add(a, uint32(j)+512)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = base.I64_extend_i32_u(l) & 255
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ai != 72 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 1
	bd = *(*float64)(unsafe.Add(a, uint32(l0)))
	aj = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(bd))))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(aj)
y:
	if l&127 != 67 {
		goto z
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if aS&4294967167 != 67 {
		goto e
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b))) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aW
	Fn10122(m, b+368, b+16, b)
	a = m.M
	aX = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aY
l:
	bf = *(*float64)(unsafe.Add(a, uint32(b)+384))
	*(*float64)(unsafe.Add(a, uint32(j)+504)) = bf
	E = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*uint8)(unsafe.Add(a, uint32(j)+512)) = uint8(E)
	if uint32(base.I32_wrap_i64(E)) < 3 {
		goto c
	}
	Fn10056(m, l1)
	a = m.M
	goto c
p:
	if D == 0 {
		goto c
	}
	aM = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aN
	ah = Fn10003(m, b+80)
	a = m.M
	if ah == 0 {
		goto c
	}
	goto h
x:
	aO = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aP
	Fn9872(m, b+368, b+64)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aR
	goto y
e:
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a3
	Fn9559(m, b+368, b+48, b+32)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a5
	goto l
z:
	if l&255 != 1 {
		goto e
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if aZ != 1 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 1
	be = *(*float64)(unsafe.Add(a, uint32(b)+400))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_add(N, be)
	goto l
}
func Fn6763(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var A, a, B, C, D, E, F, d, G, H, I, h, J, K, e, L int32
	var N, O, f, P, Q, R, g, S, T int32
	var c, U, V, W, X, i, j, k, Y, l, n, Z, aa, ab, ac, ad int64
	var ae, o, af, ag, p, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar int64
	var as, at, au, q, av, aw, r, ax, ay, s, az, aA, t, aB, aC, u int64
	var aD, aE, v, aF, aG, aH, aI, aJ, aK, w, x, aL, aM, aN, aO, y int64
	var aP, aQ, z, aR, aS, aT, aU, aV, aW int64
	var aX, aY, aZ, a0, a1, a2, a3, a4 float64
	A = m.G0
	a = A - 2864
	m.G0 = a
	if 33030144 <= uint32(a+816) {
		goto f
	}
	B = *(*int32)(unsafe.Add(b, _consts[3]))
	if uint32(B-(a+816)) < 131073 {
		goto f
	}
	Fn8678(m, a+816)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
f:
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
	U = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = U
	V = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = V
	Fn10157(m, a+784, a+432, 587320, 4517520)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = X
	Fn10157(m, a+768, a+416, 150880, 4517592)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = i
	j = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = i
	Fn10157(m, a+560, a+400, 584912, 4517664)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = k
	Y = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = Y
	d = base.I32_wrap_i64(k)
	if d < 6 {
		goto b
	}
	aX = *(*float64)(unsafe.Add(b, uint32(a)+784))
	if base.B2i32(d == 7)&base.B2i32(base.I32_trunc_sat_f64_u(aX) == 0) != 0 {
		goto b
	}
	if d|128 == 195 {
		goto b
	}
	l = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = l
	n = 195
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = n
	Z = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = n
	Fn9293(m, a+560, a+384, a+368)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = ac
i:
	o = 195
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = o
	af = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = af
	ag = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = ag
	p = 4683494023325810688
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = o
	Fn9233(m, a+752, a+352, a+336)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(b, uint32(a)+760))
	if ah != 1 {
		goto g
	}
	ai = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	if ai != 1 {
		goto g
	}
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = 1
	aY = *(*float64)(unsafe.Add(b, uint32(a)+752))
	aZ = *(*float64)(unsafe.Add(b, uint32(l1)))
	*(*float64)(unsafe.Add(b, uint32(a)+736)) = base.F64_add(aY, aZ)
	h = 1
j:
	ao = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = ap
	Fn10157(m, a+720, a+288, 584920, 4517736)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if h == 0 {
		goto h
	}
	aq = *(*int64)(unsafe.Add(b, uint32(a)+728))
	if aq != 1 {
		goto h
	}
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = 1
	a0 = *(*float64)(unsafe.Add(b, uint32(a)+736))
	a1 = *(*float64)(unsafe.Add(b, uint32(a)+720))
	*(*float64)(unsafe.Add(b, uint32(a)+704)) = base.F64_add(a0, a1)
c:
	ax = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = ay
k:
	s = 67
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = s
	az = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = aA
	t = 4693292458635689984
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = s
	Fn9233(m, a+672, a+208, a+192)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = aC
	Fn10157(m, a+656, a+176, 584912, 4517808)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(a)+664))
	if f < 6 {
		goto d
	}
	a3 = *(*float64)(unsafe.Add(b, uint32(a)+656))
	if base.B2i32(f == 7)&base.B2i32(base.I32_trunc_sat_f64_u(a3) == 0) != 0 {
		goto d
	}
	if f|128 == 195 {
		goto d
	}
	u = 195
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = u
	aD = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = aE
	v = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = u
	Fn9293(m, a+640, a+160, a+144)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
l:
	aH = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = aK
	Fn9233(m, a+624, a+128, a+112)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	w = 195
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = w
	x = 4693292527355166720
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = w
	aL = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = aM
	Fn9234(m, a+608, a+96, a+80)
	b = m.M
	aN = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = aO
	Fn10157(m, a+592, a+64, 584920, 4517880)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(a)+600))
	if g < 6 {
		goto e
	}
	a4 = *(*float64)(unsafe.Add(b, uint32(a)+592))
	if base.B2i32(g == 7)&base.B2i32(base.I32_trunc_sat_f64_u(a4) == 0) != 0 {
		goto e
	}
	if g|128 == 195 {
		goto e
	}
	y = 195
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = y
	aP = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = aQ
	z = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = y
	Fn9293(m, a+576, a+48, a+32)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
m:
	aT = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a))) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aW
	Fn9233(m, l0, a+16, a)
	b = m.M
	T = m.ExcPending
	if T == 0 {
		m.G0 = a + 2864
		return
	}
a:
	return
b:
	ad = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = ae
	goto i
g:
	aj = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = aj
	ak = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = al
	am = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = am
	Fn9558(m, a+736, a+320, a+304)
	b = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(b, uint32(a)+744))
	h = base.B2i32(an == 1)
	goto j
h:
	ar = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = at
	au = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = au
	Fn9558(m, a+704, a+272, a+256)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(a)+712))
	if e < 6 {
		goto c
	}
	a2 = *(*float64)(unsafe.Add(b, uint32(a)+704))
	if base.B2i32(e == 7)&base.B2i32(base.I32_trunc_sat_f64_u(a2) == 0) != 0 {
		goto c
	}
	if e|128 == 195 {
		goto c
	}
	q = 195
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = q
	av = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = aw
	r = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = q
	Fn9293(m, a+688, a+240, a+224)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto k
d:
	aF = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = aG
	goto l
e:
	aR = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = aS
	goto m
}
func Fn6920(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, b, G, H, f, c, I, n, h, J, o, K, L, N, O, P int32
	var p, Q, q, i, R, r, S, T, U, s, V, W, t, e, X, Y int32
	var u, Z, aa, ab, ac, ad, ae, af, ag, v, g, ah, w, ai, aj int32
	var d, ak, x, al, am, an, ao, ap, aq, ar, as, at, au, j, av, aw int64
	var ax, ay, az, aA, aB, y, aC, aD, aE, aF, aG, k, aH, aI, aJ, aK int64
	var aL, aM, aN, z, aO, aP, aQ, aR, aS, aT, aU, A, aV, B, C, aW int64
	var aX, aY, aZ, D, a0, a1, a2 int64
	var l, a3, a4, a5, a6, a7, a8, a9, E, ba, bb, bc, bd, be, bf, bg float64
	var bh, bi float64
	F = m.G0
	b = F - 2672
	m.G0 = b
	if 33030144 <= uint32(b+624) {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(G-(b+624)) < 131073 {
		goto b
	}
	Fn8678(m, b+624)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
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
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 37
	l = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = l
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	c = f + l1
	ak = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	a3 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ak
	a4 = *(*float64)(unsafe.Add(a, uint32(c)+24))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	n = 3
	Fn9120(m, b+560, n)
	a = m.M
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+560))
	h = f + base.I32_trunc_sat_f64_u(a5)
	J = 195
	*(*uint16)(unsafe.Add(a, uint32(h)+16)) = uint16(J)
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(I)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4693366194634227712
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = d
	*(*float64)(unsafe.Add(a, uint32(h)+40)) = a4
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(n)
	o = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[46])))
	if o != 0 {
		goto c
	}
	K = Fn10115(m, 598176)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(K)
	x = 72
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = x
	al = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = an
	Fn9394(m, b+448, b+336, 2352336, b+320)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
d:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	ao = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ar
	Fn6919(m, b+608, N, b+304, b+288)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	as = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	a6 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = l
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	p = f + P
	at = int64(*(*uint8)(unsafe.Add(a, uint32(p)+1616)))
	a7 = *(*float64)(unsafe.Add(a, uint32(p)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = at
	Fn9120(m, b+544, 2)
	a = m.M
	au = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = au
	a8 = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(l0))) = a8
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	av = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aA
	Fn9876(m, b+448, b+272, b+256, b+240, b+224)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+448))
	aB = *(*int64)(unsafe.Add(a, uint32(b)+456))
	q = 2
	Fn9120(m, b+528, q)
	a = m.M
	E = *(*float64)(unsafe.Add(a, uint32(b)+528))
	i = f + base.I32_trunc_sat_f64_u(E)
	R = 195
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(R)
	*(*uint8)(unsafe.Add(a, uint32(i)+17)) = uint8(aB)
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = a9
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4693357261102252032
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(q)
	r = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[47])))
	if r != 0 {
		goto e
	}
	S = Fn10115(m, 598216)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(S)
	y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = y
	aC = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aE
	Fn9394(m, b+448, b+208, 2352408, b+192)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
f:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	s = f + U
	aF = int64(*(*uint8)(unsafe.Add(a, uint32(s)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aF
	ba = *(*float64)(unsafe.Add(a, uint32(s)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = ba
	aG = *(*int64)(unsafe.Add(a, uint32(b)+536))
	Fn9120(m, b+496, 2)
	a = m.M
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = k
	aH = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aM
	Fn9876(m, b+448, b+176, b+160, b+144, b+128)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	bb = *(*float64)(unsafe.Add(a, uint32(b)+448))
	aN = *(*int64)(unsafe.Add(a, uint32(b)+456))
	bc = *(*float64)(unsafe.Add(a, uint32(c)+24))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	t = 5
	Fn9120(m, b+480, t)
	a = m.M
	bd = *(*float64)(unsafe.Add(a, uint32(b)+480))
	e = f + base.I32_trunc_sat_f64_u(bd)
	X = 7
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(X)
	Y = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(Y)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(aG)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(aN)
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(W)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4693360284759228416
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = bb
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = 0
	*(*float64)(unsafe.Add(a, uint32(e)+56)) = bc
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(t)
	u = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[48])))
	if u != 0 {
		goto g
	}
	Z = Fn10115(m, 598248)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(Z)
	z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	aO = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aQ
	Fn9394(m, b+448, b+112, 2352480, b+96)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
h:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	aR = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aU
	Fn6919(m, b+448, ab, b+80, b+64)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	be = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = be
	A = int64(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	aV = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aV
	Fn10157(m, b+576, b+48, 111736, 4561800)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = B
	C = 1
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = C
	aW = *(*int64)(unsafe.Add(a, uint32(b)+584))
	bf = *(*float64)(unsafe.Add(a, uint32(b)+576))
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	Fn3492(m, b+448, ae, b+32)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aY
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = 37
	bg = *(*float64)(unsafe.Add(a, uint32(c)+24))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	v = 5
	Fn9120(m, l0, v)
	a = m.M
	bh = *(*float64)(unsafe.Add(a, uint32(l0)))
	g = f + base.I32_trunc_sat_f64_u(bh)
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = 4693384474015039488
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4686656218767294464
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = bf
	ah = 50115
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(ah)
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(aW)
	bi = *(*float64)(unsafe.Add(a, uint32(b)+560))
	*(*float64)(unsafe.Add(a, uint32(g)+48)) = bi
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*uint8)(unsafe.Add(a, uint32(g)+19)) = uint8(aZ)
	*(*uint8)(unsafe.Add(a, uint32(g)+20)) = uint8(ag)
	*(*float64)(unsafe.Add(a, uint32(g)+56)) = bg
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(v)
	w = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[49])))
	if w != 0 {
		goto i
	}
	ai = Fn10115(m, 598304)
	a = m.M
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(ai)
	a0 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn9394(m, b+448, b+16, 2352552, b)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
j:
	m.G0 = b + 2672
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(o)
	goto d
e:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(r)
	goto f
g:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(u)
	goto h
i:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(w)
	goto j
}
func Fn6922(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, b, G, H, f, c, I, n, h, J, o, K, L, N, O, P int32
	var p, Q, q, i, R, r, S, T, U, s, V, W, t, e, X, Y int32
	var u, Z, aa, ab, ac, ad, ae, af, ag, v, g, ah, w, ai, aj int32
	var d, ak, x, al, am, an, ao, ap, aq, ar, as, at, au, j, av, aw int64
	var ax, ay, az, aA, aB, y, aC, aD, aE, aF, aG, k, aH, aI, aJ, aK int64
	var aL, aM, aN, z, aO, aP, aQ, aR, aS, aT, aU, A, aV, B, C, aW int64
	var aX, aY, aZ, D, a0, a1, a2 int64
	var l, a3, a4, a5, a6, a7, a8, a9, E, ba, bb, bc, bd, be, bf, bg float64
	var bh, bi float64
	F = m.G0
	b = F - 2672
	m.G0 = b
	if 33030144 <= uint32(b+624) {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(G-(b+624)) < 131073 {
		goto b
	}
	Fn8678(m, b+624)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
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
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 37
	l = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = l
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	c = f + l1
	ak = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	a3 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ak
	a4 = *(*float64)(unsafe.Add(a, uint32(c)+24))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	n = 3
	Fn9120(m, b+560, n)
	a = m.M
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+560))
	h = f + base.I32_trunc_sat_f64_u(a5)
	J = 195
	*(*uint16)(unsafe.Add(a, uint32(h)+16)) = uint16(J)
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(I)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4693366194634227712
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = d
	*(*float64)(unsafe.Add(a, uint32(h)+40)) = a4
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(n)
	o = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[50])))
	if o != 0 {
		goto c
	}
	K = Fn10115(m, 597928)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(K)
	x = 72
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = x
	al = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = an
	Fn9394(m, b+448, b+336, 2351976, b+320)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
d:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	ao = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ar
	Fn6919(m, b+608, N, b+304, b+288)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	as = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	a6 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = l
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	p = f + P
	at = int64(*(*uint8)(unsafe.Add(a, uint32(p)+1616)))
	a7 = *(*float64)(unsafe.Add(a, uint32(p)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = at
	Fn9120(m, b+544, 2)
	a = m.M
	au = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = au
	a8 = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(l0))) = a8
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	av = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aA
	Fn9876(m, b+448, b+272, b+256, b+240, b+224)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+448))
	aB = *(*int64)(unsafe.Add(a, uint32(b)+456))
	q = 2
	Fn9120(m, b+528, q)
	a = m.M
	E = *(*float64)(unsafe.Add(a, uint32(b)+528))
	i = f + base.I32_trunc_sat_f64_u(E)
	R = 195
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(R)
	*(*uint8)(unsafe.Add(a, uint32(i)+17)) = uint8(aB)
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = a9
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4693357261102252032
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(q)
	r = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[51])))
	if r != 0 {
		goto e
	}
	S = Fn10115(m, 597968)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(S)
	y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = y
	aC = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aE
	Fn9394(m, b+448, b+208, 2352048, b+192)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
f:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	s = f + U
	aF = int64(*(*uint8)(unsafe.Add(a, uint32(s)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aF
	ba = *(*float64)(unsafe.Add(a, uint32(s)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = ba
	aG = *(*int64)(unsafe.Add(a, uint32(b)+536))
	Fn9120(m, b+496, 2)
	a = m.M
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = k
	aH = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aM
	Fn9876(m, b+448, b+176, b+160, b+144, b+128)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	bb = *(*float64)(unsafe.Add(a, uint32(b)+448))
	aN = *(*int64)(unsafe.Add(a, uint32(b)+456))
	bc = *(*float64)(unsafe.Add(a, uint32(c)+24))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	t = 5
	Fn9120(m, b+480, t)
	a = m.M
	bd = *(*float64)(unsafe.Add(a, uint32(b)+480))
	e = f + base.I32_trunc_sat_f64_u(bd)
	X = 7
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(X)
	Y = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(Y)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(aG)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(aN)
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(W)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4693360284759228416
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = bb
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = 0
	*(*float64)(unsafe.Add(a, uint32(e)+56)) = bc
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(t)
	u = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[52])))
	if u != 0 {
		goto g
	}
	Z = Fn10115(m, 598000)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(Z)
	z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	aO = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aQ
	Fn9394(m, b+448, b+112, 2352120, b+96)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
h:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	aR = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aU
	Fn6919(m, b+448, ab, b+80, b+64)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	be = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = be
	A = int64(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	aV = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aV
	Fn10157(m, b+576, b+48, 111736, 4560936)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = B
	C = 1
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = C
	aW = *(*int64)(unsafe.Add(a, uint32(b)+584))
	bf = *(*float64)(unsafe.Add(a, uint32(b)+576))
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	Fn3492(m, b+448, ae, b+32)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aY
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = 37
	bg = *(*float64)(unsafe.Add(a, uint32(c)+24))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	v = 5
	Fn9120(m, l0, v)
	a = m.M
	bh = *(*float64)(unsafe.Add(a, uint32(l0)))
	g = f + base.I32_trunc_sat_f64_u(bh)
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = 4693384474015039488
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4686656218767294464
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = bf
	ah = 50115
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(ah)
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(aW)
	bi = *(*float64)(unsafe.Add(a, uint32(b)+560))
	*(*float64)(unsafe.Add(a, uint32(g)+48)) = bi
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*uint8)(unsafe.Add(a, uint32(g)+19)) = uint8(aZ)
	*(*uint8)(unsafe.Add(a, uint32(g)+20)) = uint8(ag)
	*(*float64)(unsafe.Add(a, uint32(g)+56)) = bg
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(v)
	w = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[53])))
	if w != 0 {
		goto i
	}
	ai = Fn10115(m, 598088)
	a = m.M
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(ai)
	a0 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn9394(m, b+448, b+16, 2352192, b)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
j:
	m.G0 = b + 2672
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(o)
	goto d
e:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(r)
	goto f
g:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(u)
	goto h
i:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(w)
	goto j
}
func Fn7484(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var Z, b, aa, ab, ac, ad, ae, af, ag, D, j, E, F, q, G, H int32
	var d, ah, ai, aj, I, ak, al, am, an, r, J, K, e, L, s, ao int32
	var ap, aq, N, ar, as, at, au, av, aw int32
	var h, O, ax, ay, k, az, P, Q, aA, aB, aC, aD, aE, aF, aG, t int64
	var u, f, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, R int64
	var v, aU, S, aV, aW, T, w, aX, aY, g, aZ, x, U, a0, a1, a2 int64
	var a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, l, be, bf, bg, bh int64
	var V, n int64
	var bi, bj, bk, y, W, bl, bm, c, z, A, B, bn, bo, C, i, bp float64
	var X, bq, o, Y, p float64
	Z = m.G0
	b = Z - 2480
	m.G0 = b
	if 33030144 <= uint32(b+416) {
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(aa-(b+416)) < 131073 {
		goto j
	}
	Fn8678(m, b+416)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
j:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = h
	O = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if O != 72 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 1
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	bi = *(*float64)(unsafe.Add(a, uint32(l2)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+base.I32_trunc_sat_f64_u(bi))))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(ad)
r:
	k = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	az = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0))) = az
	if base.I32_wrap_i64(k) != 4 {
		goto s
	}
	P = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = P
	Q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = Q
	aA = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = Q
	Fn9070(m, b+2464, 1, b+272, b+256)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aD
	bj = *(*float64)(unsafe.Add(a, uint32(b)+400))
	y = bj
t:
	W = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.F64_ge(y, float64(0)) == 0 {
		n = k
		p = W
		goto d
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	E = j + l1
	bl = *(*float64)(unsafe.Add(a, uint32(l2)))
	F = base.I32_trunc_sat_f64_u(bl)
	q = j + F
	bm = *(*float64)(unsafe.Add(a, uint32(l3)))
	aG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	G = base.I32_wrap_i64(O)
	u = k
	z = y
	B = W
	t = u
	c = z
	A = B
u:
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = c
	if G != 72 {
		goto v
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto k
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto k
	}
	d = base.I32_trunc_sat_f64_u(c)
w:
	if 2147483646 < uint32(d) {
		goto l
	}
	if base.F64_ne(c, base.F64_convert_i32_u(d)) != 0 {
		goto l
	}
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(ah) <= uint32(d) {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(ai) <= uint32(d) {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(q)+4))
	f = *(*int64)(unsafe.Add(a, uint32(j+aj+d<<3)))
	if f == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(f) {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = f
f:
	v = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = v
	aU = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aU
	if base.I32_wrap_i64(v) != 0 {
		T = v
		goto y
	}
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(F)
	S = 72
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = S
	aV = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aV
	Fn9424(m, b+368, b+144, d)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+376))
	T = aW
y:
	bo = *(*float64)(unsafe.Add(a, uint32(b)+368))
	w = T
	C = bo
z:
	aX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aY
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = C
	r = int32(*(*uint8)(unsafe.Add(a, uint32(E)+384)))
	i = *(*float64)(unsafe.Add(a, uint32(E)+376))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = base.I64_extend_i32_u(r) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = w
	J = base.I32_wrap_i64(w)
	if J != 72 {
		goto A
	}
	if r&255 != 1 {
		goto g
	}
	if base.F64_gt(i, float64(-1)) == 0 {
		goto m
	}
	if base.F64_lt(i, float64(4.294967296e+09)) == 0 {
		goto m
	}
	e = base.I32_trunc_sat_f64_u(i)
B:
	if 2147483646 < uint32(e) {
		goto n
	}
	if base.F64_ne(i, base.F64_convert_i32_u(e)) != 0 {
		goto n
	}
	L = base.I32_trunc_sat_f64_u(C)
	s = j + L
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(ao) <= uint32(e) {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if uint32(ap) <= uint32(e) {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(s)+4))
	g = *(*int64)(unsafe.Add(a, uint32(j+aq+e<<3)))
	if g == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(g) {
		goto C
	}
	l = 1
	o = base.F64_reinterpret_i64(g)
o:
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = o
	if aG != 1 {
		goto p
	}
	if l != 1 {
		goto p
	}
	if base.F64_ge(bm, o) == 0 {
		goto h
	}
	n = t
	p = A
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*float64)(unsafe.Add(a, uint32(l0))) = p
	m.G0 = b + 2480
	return
a:
	return
q:
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ay
	Fn9872(m, b+400, b+304)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto r
s:
	if k == 1 {
		D = l0
		goto D
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aF
	Fn9067(m, b+2464, b+288)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	D = b + 2464
D:
	bk = *(*float64)(unsafe.Add(a, uint32(D)))
	y = base.F64_add(bk, float64(-1))
	goto t
E:
	n = V
	p = c
	goto d
e:
	R = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = R
	goto f
i:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	bn = *(*float64)(unsafe.Add(a, uint32(b)+2464))
	w = aT
	C = bn
	goto z
v:
	if G&-129 != 67 {
		goto F
	}
	aL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aO
	Fn9060(m, b+2464, b+208, b+192)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto i
k:
	if base.F64_gt(c, float64(0)) != 0 {
		goto G
	}
	H = 0
H:
	d = H
	goto w
G:
	H = -1
	goto H
l:
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aK
	Fn9878(m, b+2464, b+176, b+160)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto i
x:
	if f&4398046511104 != 0 {
		I = b + 2464
		*(*int64)(unsafe.Add(a, uint32(I)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(I))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto f
F:
	aP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aS
	Fn9878(m, b+2464, b+240, b+224)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto i
c:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	bq = *(*float64)(unsafe.Add(a, uint32(b)+2464))
	l = bd
	o = bq
	goto o
g:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bc
	Fn9878(m, b+2464, b+96, b+80)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto c
A:
	if J&-129 != 67 {
		goto g
	}
	if r&255 != 1 {
		goto g
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a8
	Fn9060(m, b+2464, b+128, b+112)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto c
m:
	if base.F64_gt(i, float64(0)) != 0 {
		goto I
	}
	K = 0
J:
	e = K
	goto B
I:
	K = -1
	goto J
n:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a4
	Fn9878(m, b+2464, b+64, b+48)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto c
b:
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(L)
	U = 72
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = U
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a0
	Fn9424(m, b+2464, b+32, e)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto c
C:
	if g&4398046511104 == 0 {
		goto K
	}
	N = b + 2464
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(N))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	bp = *(*float64)(unsafe.Add(a, uint32(b)+2464))
	x = aZ
	X = bp
L:
	if base.I32_wrap_i64(x) != 0 {
		l = x
		o = X
		goto o
	}
	goto b
K:
	x = int64(uint64(g)>>43) & 255
	X = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto L
h:
	V = 1
	Y = base.F64_add(c, float64(-1))
	if base.F64_ge(Y, float64(0)) != 0 {
		u = V
		z = Y
		B = c
		t = u
		c = z
		A = B
		goto u
	}
	goto E
p:
	be = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b))) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bh
	av = Fn10149(m, b+16, b)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if uint32(av) < 2 {
		n = t
		p = A
		goto d
	}
	goto h
	goto h
}
func Fn8001(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var E, b, F, G, g, d, e, k, l, H, I, J, K, L, N, O int32
	var P, Q, R, S, T, n, o, U, V, W, X, Y, h, i, p, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai int32
	var c, q, r, s, aj, t, u, ak, al, am, an, ao, ap, aq, ar, as int64
	var at, au, av, j, aw, ax, ay, az, aA, aB, aC, aD, aE, v, w, f int64
	var x, y, z, aF, aG, aH, aI, aJ, aK, aL, aM, A, aN, aO, aP, aQ int64
	var aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, B, C, a2, a3, a4 int64
	var a5, D int64
	var a6, a7, a8, a9, ba float64
	E = m.G0
	b = E - 2640
	m.G0 = b
	if 33030144 <= uint32(b+592) {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[3]))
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
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	d = Fn10114(m, l1, 2)
	a = m.M
	e = g + d
	a6 = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = a6
	q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(q)
	if uint32(base.I32_wrap_i64(q)) < 3 {
		goto f
	}
	Fn10056(m, d)
	a = m.M
f:
	a7 = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = a7
	r = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(r)
	if uint32(base.I32_wrap_i64(r)) < 3 {
		goto g
	}
	Fn10056(m, d)
	a = m.M
g:
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 37
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(k)
	l = g + k
	s = int64(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[1]))))
	a8 = *(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[2])))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = s
	aj = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aj
	Fn10157(m, b+544, b+400, 127168, 5542296)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = t
	ak = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ap
	Fn9876(m, b+432, b+384, b+368, b+352, b+336)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ar
	Fn10157(m, b+576, b+320, 721928, 5542368)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = at
	Fn10157(m, b+560, b+304, 722080, 5542440)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = av
	Fn10157(m, b+432, b+288, 749424, 5542512)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = j
	aw = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aw
	if j == 0 {
		goto h
	}
	if j != 7 {
		goto c
	}
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+544))
	if base.I32_trunc_sat_f64_u(a9) != 0 {
		goto c
	}
h:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ay
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[4]))
	P = Fn10113(m, O+6114, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(P)
	Q = *(*int32)(unsafe.Add(a, uint32(b)+520))
	if Q == N {
		goto i
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aC
	Fn9166(m, b+480, b+272, 749424, b+256, 5542656, 1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
c:
	aD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aE
	Fn10157(m, b+432, b+240, 721928, 5542728)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = v
	Fn10157(m, b+432, b+224, 747752, 5542800)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = f
	x = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = x
	if f == 0 {
		goto d
	}
	ba = *(*float64)(unsafe.Add(a, uint32(b)+544))
	n = base.I32_trunc_sat_f64_u(ba)
	if f != 7 {
		goto j
	}
	if n == 0 {
		goto d
	}
j:
	o = *(*int32)(unsafe.Add(a, _consts[4]))
	U = Fn10113(m, o+6115, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(U)
	if base.I32_wrap_i64(f) != 72 {
		goto k
	}
	V = *(*int32)(unsafe.Add(a, uint32(g+n)+12))
	if V == 0 {
		goto l
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = y
	Fn10157(m, b+464, b+144, 111680, 5543448)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aK
	Fn9870(m, b+496, b+128, b+112, b+96)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
e:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aR
m:
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a1
	Fn10157(m, b+432, b+32, 721928, 5543520)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = B
	ad = Fn10113(m, o+6116, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(ad)
	ae = *(*int32)(unsafe.Add(a, uint32(b)+568))
	if ae == 0 {
		goto n
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b))) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a5
	Fn9166(m, b+528, b+16, 721656, b, 5544240, 1)
	a = m.M
	af = m.ExcPending
	if af == 0 {
		D = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
		*(*int64)(unsafe.Add(a, uint32(l0))) = D
		m.G0 = b + 2640
		return
	}
a:
	return
n:
	Fn10017(m, 42, 96824)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn10017(m, 42, 97192)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn10017(m, 42, 96824)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aT
	Fn10157(m, b+448, b+208, 111680, 6297072)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aZ
	Fn9870(m, b+512, b+192, b+176, b+160)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto m
l:
	Y = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	h = Fn10049(m, Y, 72)
	a = m.M
	i = g + h
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = h + 16
	p = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = p
	aL = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aM
	Fn10109(m, h, p, b+80)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(h)
	A = 72
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	aN = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aP
	Fn9301(m, b+496, b+64, b+48)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn8151(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var E, b, F, G, g, d, e, k, l, H, I, J, K, L, N, O int32
	var P, Q, R, S, T, n, o, U, V, W, X, Y, h, i, p, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai int32
	var c, q, r, s, aj, t, u, ak, al, am, an, ao, ap, aq, ar, as int64
	var at, au, av, j, aw, ax, ay, az, aA, aB, aC, aD, aE, v, w, f int64
	var x, y, z, aF, aG, aH, aI, aJ, aK, aL, aM, A, aN, aO, aP, aQ int64
	var aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, B, C, a2, a3, a4 int64
	var a5, D int64
	var a6, a7, a8, a9, ba float64
	E = m.G0
	b = E - 2640
	m.G0 = b
	if 33030144 <= uint32(b+592) {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[3]))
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
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	d = Fn10114(m, l1, 2)
	a = m.M
	e = g + d
	a6 = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = a6
	q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(q)
	if uint32(base.I32_wrap_i64(q)) < 3 {
		goto f
	}
	Fn10056(m, d)
	a = m.M
f:
	a7 = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = a7
	r = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(r)
	if uint32(base.I32_wrap_i64(r)) < 3 {
		goto g
	}
	Fn10056(m, d)
	a = m.M
g:
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 37
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(k)
	l = g + k
	s = int64(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[1]))))
	a8 = *(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[2])))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = s
	aj = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aj
	Fn10157(m, b+544, b+400, 127168, 5540280)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = t
	ak = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ap
	Fn9876(m, b+432, b+384, b+368, b+352, b+336)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ar
	Fn10157(m, b+576, b+320, 721928, 5540352)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = at
	Fn10157(m, b+560, b+304, 722080, 5540424)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = av
	Fn10157(m, b+432, b+288, 749424, 5540496)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = j
	aw = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aw
	if j == 0 {
		goto h
	}
	if j != 7 {
		goto c
	}
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+544))
	if base.I32_trunc_sat_f64_u(a9) != 0 {
		goto c
	}
h:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ay
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[4]))
	P = Fn10113(m, O+6110, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(P)
	Q = *(*int32)(unsafe.Add(a, uint32(b)+520))
	if Q == N {
		goto i
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aC
	Fn9166(m, b+480, b+272, 749424, b+256, 5540640, 1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
c:
	aD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aE
	Fn10157(m, b+432, b+240, 721928, 5540712)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = v
	Fn10157(m, b+432, b+224, 747752, 5540784)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = f
	x = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = x
	if f == 0 {
		goto d
	}
	ba = *(*float64)(unsafe.Add(a, uint32(b)+544))
	n = base.I32_trunc_sat_f64_u(ba)
	if f != 7 {
		goto j
	}
	if n == 0 {
		goto d
	}
j:
	o = *(*int32)(unsafe.Add(a, _consts[4]))
	U = Fn10113(m, o+6111, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(U)
	if base.I32_wrap_i64(f) != 72 {
		goto k
	}
	V = *(*int32)(unsafe.Add(a, uint32(g+n)+12))
	if V == 0 {
		goto l
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = y
	Fn10157(m, b+464, b+144, 111680, 5541432)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aK
	Fn9870(m, b+496, b+128, b+112, b+96)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
e:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aR
m:
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a1
	Fn10157(m, b+432, b+32, 721928, 5541504)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = B
	ad = Fn10113(m, o+6112, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(ad)
	ae = *(*int32)(unsafe.Add(a, uint32(b)+568))
	if ae == 0 {
		goto n
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b))) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a5
	Fn9166(m, b+528, b+16, 721656, b, 5542224, 1)
	a = m.M
	af = m.ExcPending
	if af == 0 {
		D = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
		*(*int64)(unsafe.Add(a, uint32(l0))) = D
		m.G0 = b + 2640
		return
	}
a:
	return
n:
	Fn10017(m, 42, 96824)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn10017(m, 42, 97192)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn10017(m, 42, 96824)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aT
	Fn10157(m, b+448, b+208, 111680, 6296784)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aZ
	Fn9870(m, b+512, b+192, b+176, b+160)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto m
l:
	Y = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	h = Fn10049(m, Y, 72)
	a = m.M
	i = g + h
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = h + 16
	p = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = p
	aL = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aM
	Fn10109(m, h, p, b+80)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(h)
	A = 72
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	aN = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aP
	Fn9301(m, b+496, b+64, b+48)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn8173(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Z, b, aa, ab, t, c, e, ac, f, n, ad, u, v, w, ae, af int32
	var x, g, ag, h, o, ah, y, z, A, ai, aj, ak, al, am, an, B int32
	var i, ao, j, p, ap, C, D, E, aq, ar, as, at, au, av, aw, ax int32
	var F, k, ay, l, q, az, G, H, I, aA, aB, aC int32
	var d, aD, aE, aF, aG, J, K, aH, aI, aJ, aK, aL, aM, aN, aO, L int64
	var N, aP, aQ, aR, aS, aT, aU, O, P, aV, aW, Q, aX, aY, aZ, a0 int64
	var a1, a2, a3, a4, R, S, a5, a6, a7, a8, a9, ba, bb, bc, T, bd int64
	var be, U, bf, bg, bh, bi, bj, bk, r, s, V, W, bl, bm, bn, bo int64
	var bp, bq, br, bs, X, Y, bt, bu, bv, bw float64
	Z = m.G0
	b = Z - 2560
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(aa-(b+512)) < 131073 {
		goto b
	}
	Fn8678(m, b+512)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	t = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	bp = *(*float64)(unsafe.Add(a, uint32(l1)))
	aD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aD == 7 {
		goto j
	}
	e = t
k:
	if e == 0 {
		f = t
		goto l
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = ac
l:
	if f == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[54])))
	if int32(uint32(n)>>16) != f {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	u = c + ad
	v = n & 65535
	w = v << 3
	aE = int64(*(*uint8)(unsafe.Add(a, uint32(u+v+w&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aE
	bq = *(*float64)(unsafe.Add(a, uint32(u+w+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = bq
m:
	J = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = J
	aH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aI
	Fn9881(m, b+496, b+336, b+320)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aK
	x = 0
	br = *(*float64)(unsafe.Add(a, uint32(l1)))
	aL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aL == 7 {
		goto n
	}
	g = x
o:
	if g == 0 {
		h = x
		goto p
	}
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = ag
p:
	if h == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[55])))
	if int32(uint32(o)>>16) != h {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	y = c + ah
	z = o & 65535
	A = z << 3
	aM = int64(*(*uint8)(unsafe.Add(a, uint32(y+z+A&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aM
	bs = *(*float64)(unsafe.Add(a, uint32(y+A+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = bs
q:
	L = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = L
	aP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aQ
	Fn9881(m, b+448, b+288, b+272)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if ak == 0 {
		goto r
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aU
	Fn9166(m, b+432, b+256, 111736, b+240, 3134976, 1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	O = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = O
	P = 4631811479262199808
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = P
	aV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = P
	Fn9906(m, b+416, b+224, b+208)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if 1 < uint64(Q+-1) {
		goto s
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+416))
	Y = float64(0)
	if base.F64_gt(X, Y)|base.F64_lt(X, Y) == 1 {
		goto e
	}
f:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if aw == 0 {
		goto t
	}
	T = 7
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = T
	bd = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = be
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = T
	Fn9166(m, b+480, b+96, 127936, b+80, 3135192, 1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
u:
	bf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bg
	F = 0
	bv = *(*float64)(unsafe.Add(a, uint32(l1)))
	bh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bh == 7 {
		goto v
	}
	k = F
w:
	if k == 0 {
		l = F
		goto x
	}
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = ay
x:
	if l == 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[56])))
	if int32(uint32(q)>>16) != l {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	G = c + az
	H = q & 65535
	I = H << 3
	bi = int64(*(*uint8)(unsafe.Add(a, uint32(G+H+I&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bi
	bw = *(*float64)(unsafe.Add(a, uint32(G+I+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = bw
h:
	r = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = s
	V = 4681817817849266176
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = V
	W = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	bl = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bo
	*(*int64)(unsafe.Add(a, uint32(b))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = W
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	aB = m.ExcPending
	if aB == 0 {
		m.G0 = b + 2560
		return
	}
a:
	return
j:
	e = base.I32_trunc_sat_f64_u(bp)
	goto k
c:
	aF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aG
	Fn9162(m, b+432, b+352, 244960, 3134832)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto m
n:
	g = base.I32_trunc_sat_f64_u(br)
	goto o
d:
	aN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aO
	Fn9162(m, b+432, b+304, 278016, 3134904)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto q
t:
	Fn10017(m, 42, 96824)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
r:
	Fn10017(m, 42, 96824)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a0
	B = 0
	bt = *(*float64)(unsafe.Add(a, uint32(l1)))
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a1 == 7 {
		goto z
	}
	i = B
A:
	if i == 0 {
		j = B
		goto B
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = ao
B:
	if j == 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[57])))
	if int32(uint32(p)>>16) != j {
		goto i
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	C = c + ap
	D = p & 65535
	E = D << 3
	a2 = int64(*(*uint8)(unsafe.Add(a, uint32(C+D+E&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a2
	bu = *(*float64)(unsafe.Add(a, uint32(C+E+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = bu
C:
	R = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = R
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a6
	Fn9881(m, b+432, b+160, b+144)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a8
	as = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if as == 0 {
		goto y
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bc
	Fn9166(m, b+432, b+128, 127936, b+112, 3135120, 1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto u
s:
	if Q == 0 {
		goto f
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aY
	an = Fn10003(m, b+192)
	a = m.M
	if an == 0 {
		goto f
	}
	goto e
z:
	i = base.I32_trunc_sat_f64_u(bt)
	goto A
i:
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a4
	Fn9162(m, b+432, b+176, 278056, 3135048)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto C
v:
	k = base.I32_trunc_sat_f64_u(bv)
	goto w
g:
	bj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bk
	Fn9162(m, b+432, b+64, 245008, 3135264)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn8210(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var E, b, F, G, g, d, e, k, l, H, I, J, K, L, N, O int32
	var P, Q, R, S, T, n, o, U, V, W, X, Y, h, i, p, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai int32
	var c, q, r, s, aj, t, u, ak, al, am, an, ao, ap, aq, ar, as int64
	var at, au, av, j, aw, ax, ay, az, aA, aB, aC, aD, aE, v, w, f int64
	var x, y, z, aF, aG, aH, aI, aJ, aK, aL, aM, A, aN, aO, aP, aQ int64
	var aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, B, C, a2, a3, a4 int64
	var a5, D int64
	var a6, a7, a8, a9, ba float64
	E = m.G0
	b = E - 2640
	m.G0 = b
	if 33030144 <= uint32(b+592) {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[3]))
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
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	d = Fn10114(m, l1, 2)
	a = m.M
	e = g + d
	a6 = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = a6
	q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(q)
	if uint32(base.I32_wrap_i64(q)) < 3 {
		goto f
	}
	Fn10056(m, d)
	a = m.M
f:
	a7 = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = a7
	r = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(r)
	if uint32(base.I32_wrap_i64(r)) < 3 {
		goto g
	}
	Fn10056(m, d)
	a = m.M
g:
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 37
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(k)
	l = g + k
	s = int64(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[1]))))
	a8 = *(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[2])))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = s
	aj = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aj
	Fn10157(m, b+544, b+400, 127168, 5538120)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = t
	ak = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ap
	Fn9876(m, b+432, b+384, b+368, b+352, b+336)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ar
	Fn10157(m, b+576, b+320, 721928, 5538192)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = at
	Fn10157(m, b+560, b+304, 722080, 5538264)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = av
	Fn10157(m, b+432, b+288, 749424, 5538336)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = j
	aw = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aw
	if j == 0 {
		goto h
	}
	if j != 7 {
		goto c
	}
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+544))
	if base.I32_trunc_sat_f64_u(a9) != 0 {
		goto c
	}
h:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ay
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[4]))
	P = Fn10113(m, O+6106, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(P)
	Q = *(*int32)(unsafe.Add(a, uint32(b)+520))
	if Q == N {
		goto i
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aC
	Fn9166(m, b+480, b+272, 749424, b+256, 5538552, 1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
c:
	aD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aE
	Fn10157(m, b+432, b+240, 721928, 5538624)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = v
	Fn10157(m, b+432, b+224, 747752, 5538696)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = f
	x = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = x
	if f == 0 {
		goto d
	}
	ba = *(*float64)(unsafe.Add(a, uint32(b)+544))
	n = base.I32_trunc_sat_f64_u(ba)
	if f != 7 {
		goto j
	}
	if n == 0 {
		goto d
	}
j:
	o = *(*int32)(unsafe.Add(a, _consts[4]))
	U = Fn10113(m, o+6107, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(U)
	if base.I32_wrap_i64(f) != 72 {
		goto k
	}
	V = *(*int32)(unsafe.Add(a, uint32(g+n)+12))
	if V == 0 {
		goto l
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = y
	Fn10157(m, b+464, b+144, 111680, 5539344)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aK
	Fn9870(m, b+496, b+128, b+112, b+96)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
e:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aR
m:
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a1
	Fn10157(m, b+432, b+32, 721928, 5539416)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = B
	ad = Fn10113(m, o+6108, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(ad)
	ae = *(*int32)(unsafe.Add(a, uint32(b)+568))
	if ae == 0 {
		goto n
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b))) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a5
	Fn9166(m, b+528, b+16, 721656, b, 5540208, 1)
	a = m.M
	af = m.ExcPending
	if af == 0 {
		D = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
		*(*int64)(unsafe.Add(a, uint32(l0))) = D
		m.G0 = b + 2640
		return
	}
a:
	return
n:
	Fn10017(m, 42, 96824)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn10017(m, 42, 97192)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn10017(m, 42, 96824)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aT
	Fn10157(m, b+448, b+208, 111680, 6296640)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aZ
	Fn9870(m, b+512, b+192, b+176, b+160)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto m
l:
	Y = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	h = Fn10049(m, Y, 72)
	a = m.M
	i = g + h
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = h + 16
	p = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = p
	aL = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aM
	Fn10109(m, h, p, b+80)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(h)
	A = 72
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	aN = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aP
	Fn9301(m, b+496, b+64, b+48)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn9109(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, x, al int64
	var by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, am, bJ, y, bK, bL int64
	var bM, bN, bO, bP, bQ, bR, bS, bT, bU, an, bV, bW, bX, bY, bZ, b0 int64
	var b1, b2, b3, b4, b5, b6 int64
	var b7, b, i, b8, b9, ca, cb, cc, ao, cd, ap, z, ce, A, B, aq int32
	var k, ar, as, l, at, U, cf, au, V, n, av, W, cg, X, ch, ci int32
	var c, Y, aw, ax, C, Z, e, ay, az, cj, aA, D, ck, E, F, aB int32
	var o, aC, aD, p, aE, aa, cl, aF, ab, q, aG, aH, aI, cm, cn, co int32
	var cp, cq, cr, aJ, cs, ct, cu, aK, cv, aL, G, cw, H, I, aM, r int32
	var aN, aO, s, aP, ac, cx, aQ, ad, t, aR, aS, ae, cy, aT, aU, cz int32
	var aV, cA, cB, cC, aW, cD, aX, aY, J, cE, cF, aZ, K, a0, a1, a2 int32
	var cG, cH, cI, cJ, a3, L, cK, N, O, a4, u, a5, a6, v, a7, af int32
	var cL, a8, ag, w, a9, ba, ah, cM, bb, bc int32
	var cN, cO, j, ai, bd, be, P, d, cP, Q, bf, cQ, cR, cS, R, cT float64
	var cU, f, cV, S, bg, aj, bh, cW, cX, g, bi, cY, cZ, T, bj, ak float64
	var bk float64
	_ = ci
	h = 0
	b7 = m.G0
	b = b7 - 448
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = h
	bl = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bm
	i = Fn9097(m, b+288)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if b9 != 1 {
		goto z
	}
	cN = *(*float64)(unsafe.Add(a, uint32(l2)))
	j = cN
A:
	ai = float64(0)
	if base.F64_gt(j, ai)|base.F64_lt(j, ai) != 1 {
		d = ai
		goto c
	}
	if base.F64_eq(base.F64_abs(j), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		P = j
		goto B
	}
	bd = float64(0)
	be = base.F64_trunc(j)
	if base.F64_eq(be, bd) != 0 {
		d = bd
		goto c
	}
	P = be
B:
	if base.F64_ge(P, float64(0)) == 0 {
		goto C
	}
	d = P
c:
	bp = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	cb = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cb != 1 {
		goto D
	}
	bq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = br
E:
	bu = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bx
	ao = b + 240
	cd = 0
	ap = *(*int32)(unsafe.Add(a, _consts[0]))
	cP = *(*float64)(unsafe.Add(a, uint32(ao)))
	z = ap + base.I32_trunc_sat_f64_u(cP)
	ce = *(*int32)(unsafe.Add(a, uint32(z)+4))
	A = *(*int32)(unsafe.Add(a, uint32(z)+8))
	B = *(*int32)(unsafe.Add(a, uint32(ap+(ce-A)+-4)))
	if cd <= B {
		goto F
	}
	n = -1
d:
	if base.F64_lt(d, float64(0)) != 0 {
		goto q
	}
	av = 0
	if av < n {
		goto G
	}
	W = av
H:
	if base.F64_ge(d, base.F64_convert_i32_u(W)) != 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 1
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(i)
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = x
	if bp != 81 {
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 6
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = 4680778779361017856
	cg = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	X = Fn10049(m, cg, 81)
	a = m.M
	bf = base.F64_convert_i32_u(X)
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = bf
	al = 81
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = al
	by = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bE
	Fn9096(m, b+416, b+224, b+208, b+192, b+176)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bG
	ci = Fn10003(m, b+160)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 81
	*(*float64)(unsafe.Add(a, uint32(l0))) = bf
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	cQ = *(*float64)(unsafe.Add(a, uint32(l1)))
	Y = c + base.I32_trunc_sat_f64_u(cQ)
	if uint32(i) <= uint32(W) {
		goto J
	}
	aw = c + 4
	cR = *(*float64)(unsafe.Add(a, uint32(l0)))
	ax = base.I32_trunc_sat_f64_u(cR)
	C = c + ax
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = 0
K:
	ay = *(*int32)(unsafe.Add(a, uint32(Y)))
	if ay != -1 {
		aI = ay
		goto L
	}
	bH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bI
	az = b + 144
	cj = 0
	aA = *(*int32)(unsafe.Add(a, _consts[0]))
	cS = *(*float64)(unsafe.Add(a, uint32(az)))
	D = aA + base.I32_trunc_sat_f64_u(cS)
	ck = *(*int32)(unsafe.Add(a, uint32(D)+4))
	E = *(*int32)(unsafe.Add(a, uint32(D)+8))
	F = *(*int32)(unsafe.Add(a, uint32(aA+(ck-E)+-4)))
	if cj <= F {
		goto M
	}
	q = -1
e:
	aG = 0
	if aG < q {
		goto N
	}
	aH = aG
O:
	aI = aH
L:
	if uint32(aI) <= uint32(e) {
		goto P
	}
	am = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = am
	cm = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(aw+(e+cm)))))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(cn)
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = am
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bJ
Q:
	bK = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bL
	if Z == 72 {
		goto R
	}
	if Z == 81 {
		goto S
	}
	if Z != 0 {
		goto T
	}
	Fn10017(m, 42, 68264)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
z:
	bn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bo
	Fn9062(m, b+432, b+272)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	cO = *(*float64)(unsafe.Add(a, uint32(b)+432))
	j = cO
	goto A
C:
	d = base.F64_add(P, base.F64_convert_i32_u(i))
	goto c
D:
	bs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bt
	Fn9062(m, b+432, b+256)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto E
F:
	aq = *(*int32)(unsafe.Add(a, uint32(z)))
	if -1 < aq {
		V = aq
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	if 83 <= k {
		goto U
	}
	l = 1
g:
	at = -1
	U = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if at < U {
		goto V
	}
	if B < A {
		V = at
		goto f
	}
	Q = base.F64_floor(base.F64_div(base.F64_convert_i32_s(B-A), base.F64_convert_i32_u(l)))
	if base.F64_gt(Q, float64(-2.147483649e+09)) == 0 {
		goto r
	}
	if base.F64_lt(Q, float64(2.147483648e+09)) == 0 {
		goto r
	}
	n = base.I32_trunc_sat_f64_s(Q)
	goto d
f:
	n = V
	goto d
U:
	if !(85 <= uint32(k)) {
		l = 2
		goto g
	}
	if !(87 <= uint32(k)) {
		l = 4
		goto g
	}
	if k == 90 {
		goto W
	}
	ar = 8
X:
	if k == 89 {
		goto Y
	}
	as = ar
Z:
	l = as
	goto g
W:
	ar = 4
	goto X
Y:
	as = 2
	goto Z
V:
	if B < U*l+A {
		goto aa
	}
	au = U
ab:
	V = au
	goto f
r:
	cf = Fn10005(m, Q)
	a = m.M
	n = cf
	goto d
aa:
	au = -1
	goto ab
h:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto s
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto s
	}
	J = base.I32_trunc_sat_f64_s(d)
ac:
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+344))
	if b0 != 1 {
		goto ad
	}
	cW = *(*float64)(unsafe.Add(a, uint32(b)+336))
	g = cW
ae:
	bi = base.F64_convert_i32_s(J)
	if -1 < J {
		K = J
		goto af
	}
	if base.F64_gt(bi, float64(0)) != 0 {
		goto ag
	}
	aZ = 0
ah:
	K = aZ
af:
	if base.F64_ne(bi, base.F64_convert_i32_u(K)) != 0 {
		goto t
	}
	a0 = c + X
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if a1 != -1 {
		ah = a1
		goto u
	}
	cY = *(*float64)(unsafe.Add(a, uint32(l0)))
	a2 = c + base.I32_trunc_sat_f64_u(cY)
	cG = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(cG-cH+c)))
	if cI&2147483647 == 2147483646 {
		ah = 0
		goto u
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = b6
	cJ = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[0]))
	cZ = *(*float64)(unsafe.Add(a, uint32(b)))
	L = a3 + base.I32_trunc_sat_f64_u(cZ)
	cK = *(*int32)(unsafe.Add(a, uint32(L)+4))
	N = *(*int32)(unsafe.Add(a, uint32(L)+8))
	O = *(*int32)(unsafe.Add(a, uint32(a3+(cK-N)+-4)))
	if cJ <= O {
		goto ai
	}
	w = -1
i:
	a9 = 0
	if a9 < w {
		goto aj
	}
	ba = a9
ak:
	ah = ba
u:
	if uint32(ah) <= uint32(K) {
		goto t
	}
	cM = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto al
	}
	bc = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
am:
	*(*uint8)(unsafe.Add(a, uint32(c+cM+K)+4)) = uint8(bc)
t:
	m.G0 = b + 448
	return
J:
	if i == 0 {
		goto h
	}
	cC = *(*int32)(unsafe.Add(a, uint32(c+X)+4))
	aW = 4
	cD = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	base.MemoryCopy(m, c+cC+aW, c+cD+aW, i)
	goto h
I:
	Fn10017(m, 42, 53176)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn10017(m, 45, 60152)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	W = n
	goto H
M:
	aB = *(*int32)(unsafe.Add(a, uint32(D)))
	if -1 < aB {
		ab = aB
		goto j
	}
	o = *(*int32)(unsafe.Add(a, uint32(az)+8))
	if 83 <= o {
		goto an
	}
	p = 1
k:
	aE = -1
	aa = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if aE < aa {
		goto ao
	}
	if F < E {
		ab = aE
		goto j
	}
	R = base.F64_floor(base.F64_div(base.F64_convert_i32_s(F-E), base.F64_convert_i32_u(p)))
	if base.F64_gt(R, float64(-2.147483649e+09)) == 0 {
		goto v
	}
	if base.F64_lt(R, float64(2.147483648e+09)) == 0 {
		goto v
	}
	q = base.I32_trunc_sat_f64_s(R)
	goto e
j:
	q = ab
	goto e
an:
	if !(85 <= uint32(o)) {
		p = 2
		goto k
	}
	if !(87 <= uint32(o)) {
		p = 4
		goto k
	}
	if o == 90 {
		goto ap
	}
	aC = 8
aq:
	if o == 89 {
		goto ar
	}
	aD = aC
as:
	p = aD
	goto k
ap:
	aC = 4
	goto aq
ar:
	aD = 2
	goto as
ao:
	if F < aa*p+E {
		goto at
	}
	aF = aa
au:
	ab = aF
	goto j
v:
	cl = Fn10005(m, R)
	a = m.M
	q = cl
	goto e
at:
	aF = -1
	goto au
N:
	aH = q
	goto O
P:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = y
	Fn9062(m, b+432, b+128)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto Q
b:
	aV = e + 1
	if i != aV {
		e = aV
		goto K
	}
	goto h
T:
	an = 1
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = an
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(e)
	bV = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	bW = *(*int64)(unsafe.Add(a, uint32(l0)))
	bX = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = an
	bY = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bV
	Fn9292(m, b+432, b+64, b+48, b+32)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	goto b
S:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if bO != 1 {
		goto av
	}
	cT = *(*float64)(unsafe.Add(a, uint32(b)+320))
	f = cT
aw:
	aJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if aJ != -1 {
		ae = aJ
		goto w
	}
	cs = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(cs-ct+c)))
	if cu&2147483647 == 2147483646 {
		ae = 0
		goto w
	}
	bT = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bU
	aK = b + 96
	cv = 0
	aL = *(*int32)(unsafe.Add(a, _consts[0]))
	cV = *(*float64)(unsafe.Add(a, uint32(aK)))
	G = aL + base.I32_trunc_sat_f64_u(cV)
	cw = *(*int32)(unsafe.Add(a, uint32(G)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+8))
	I = *(*int32)(unsafe.Add(a, uint32(aL+(cw-H)+-4)))
	if cv <= I {
		goto ax
	}
	t = -1
l:
	aR = 0
	if aR < t {
		goto ay
	}
	aS = aR
az:
	ae = aS
w:
	if uint32(ae) <= uint32(e) {
		goto b
	}
	cy = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto aA
	}
	aU = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
aB:
	*(*uint8)(unsafe.Add(a, uint32(aw+(e+cy)))) = uint8(aU)
	goto b
R:
	bM = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bN
	Fn10112(m, ax, e, b+80)
	a = m.M
	goto b
av:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if cq != 1 {
		goto aC
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bQ
aD:
	cU = *(*float64)(unsafe.Add(a, uint32(b)+432))
	f = cU
	goto aw
aC:
	bR = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bS
	Fn9062(m, b+432, b+112)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto aD
ax:
	aM = *(*int32)(unsafe.Add(a, uint32(G)))
	if -1 < aM {
		ad = aM
		goto m
	}
	r = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	if 83 <= r {
		goto aE
	}
	s = 1
n:
	aP = -1
	ac = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if aP < ac {
		goto aF
	}
	if I < H {
		ad = aP
		goto m
	}
	S = base.F64_floor(base.F64_div(base.F64_convert_i32_s(I-H), base.F64_convert_i32_u(s)))
	if base.F64_gt(S, float64(-2.147483649e+09)) == 0 {
		goto x
	}
	if base.F64_lt(S, float64(2.147483648e+09)) == 0 {
		goto x
	}
	t = base.I32_trunc_sat_f64_s(S)
	goto l
m:
	t = ad
	goto l
aE:
	if !(85 <= uint32(r)) {
		s = 2
		goto n
	}
	if !(87 <= uint32(r)) {
		s = 4
		goto n
	}
	if r == 90 {
		goto aG
	}
	aN = 8
aH:
	if r == 89 {
		goto aI
	}
	aO = aN
aJ:
	s = aO
	goto n
aG:
	aN = 4
	goto aH
aI:
	aO = 2
	goto aJ
aF:
	if I < ac*s+H {
		goto aK
	}
	aQ = ac
aL:
	ad = aQ
	goto m
x:
	cx = Fn10005(m, S)
	a = m.M
	t = cx
	goto l
aK:
	aQ = -1
	goto aL
ay:
	aS = t
	goto az
aA:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		aT = 0
		goto aM
	}
	bg = float64(4.294967296e+09)
	aj = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), bg)), f)
	if base.F64_lt(aj, float64(0)) != 0 {
		goto aN
	}
	bh = aj
aO:
	aT = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bh))
aM:
	aU = aT
	goto aB
aN:
	bh = base.F64_add(aj, bg)
	goto aO
s:
	if base.F64_lt(d, float64(0)) != 0 {
		goto aP
	}
	aX = 2147483647
aQ:
	if base.F64_ne(d, d) != 0 {
		goto aR
	}
	aY = aX
aS:
	J = aY
	goto ac
aP:
	aX = -2147483648
	goto aQ
aR:
	aY = 0
	goto aS
ad:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if cE != 1 {
		goto aT
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = b2
aU:
	cX = *(*float64)(unsafe.Add(a, uint32(b)+432))
	g = cX
	goto ae
aT:
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b4
	Fn9062(m, b+432, b+16)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	goto aU
ag:
	aZ = -1
	goto ah
ai:
	a4 = *(*int32)(unsafe.Add(a, uint32(L)))
	if -1 < a4 {
		ag = a4
		goto o
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 83 <= u {
		goto aV
	}
	v = 1
p:
	a7 = -1
	af = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if a7 < af {
		goto aW
	}
	if O < N {
		ag = a7
		goto o
	}
	T = base.F64_floor(base.F64_div(base.F64_convert_i32_s(O-N), base.F64_convert_i32_u(v)))
	if base.F64_gt(T, float64(-2.147483649e+09)) == 0 {
		goto y
	}
	if base.F64_lt(T, float64(2.147483648e+09)) == 0 {
		goto y
	}
	w = base.I32_trunc_sat_f64_s(T)
	goto i
o:
	w = ag
	goto i
aV:
	if !(85 <= uint32(u)) {
		v = 2
		goto p
	}
	if !(87 <= uint32(u)) {
		v = 4
		goto p
	}
	if u == 90 {
		goto aX
	}
	a5 = 8
aY:
	if u == 89 {
		goto aZ
	}
	a6 = a5
a0:
	v = a6
	goto p
aX:
	a5 = 4
	goto aY
aZ:
	a6 = 2
	goto a0
aW:
	if O < af*v+N {
		goto a1
	}
	a8 = af
a2:
	ag = a8
	goto o
y:
	cL = Fn10005(m, T)
	a = m.M
	w = cL
	goto i
a1:
	a8 = -1
	goto a2
aj:
	ba = w
	goto ak
al:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		bb = 0
		goto a3
	}
	bj = float64(4.294967296e+09)
	ak = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), bj)), g)
	if base.F64_lt(ak, float64(0)) != 0 {
		goto a4
	}
	bk = ak
a5:
	bb = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bk))
a3:
	bc = bb
	goto am
a4:
	bk = base.F64_add(ak, bj)
	goto a5
}
func Fn9151(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ac, b, d, j, o, k, ad, ae, af, p, ag, ah, ai, aj, ak, al int32
	var q, h, am, an, ao, r, i, s, t, u, l, ap, aq, e, v, w int32
	var ar, as, at, x, y, z, A, B, au, C, D, av, aw, ax, ay, az int32
	var aA, E, F, aB, aC, aD, f, aE, aF, c, g, aG, G, n, H float64
	var I, J, aH, aI, aJ, aK, aL, aM, aN, aO, K, aP, aQ, aR, aS, L int64
	var N, O, aT, aU, aV, P, Q, R, S, aW, aX, T, U, V, W, aY int64
	var aZ, X, Y, Z, aa, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba int64
	var bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq int64
	var br, bs, bt, bu, bv, bw, bx, by, bz, bA, ab int64
	ac = m.G0
	b = ac - 672
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d&-129 == 67 {
		goto e
	}
	if d < 6 {
		goto e
	}
	aA = *(*float64)(unsafe.Add(a, uint32(l1)))
	j = base.I32_trunc_sat_f64_u(aA)
	if base.B2i32(d == 7)&base.B2i32(j == 0) != 0 {
		goto e
	}
	E = *(*float64)(unsafe.Add(a, uint32(l1)))
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	F = *(*float64)(unsafe.Add(a, uint32(l2)))
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if J != 1 {
		goto j
	}
	if I != 1 {
		goto c
	}
	if base.F64_eq(E, F) != 0 {
		goto d
	}
c:
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if K == 0 {
		goto f
	}
	if K != 7 {
		goto k
	}
	aB = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(aB) == 0 {
		goto f
	}
k:
	aP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aS
	Fn9316(m, b+656, b+448, b+432)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	aC = *(*float64)(unsafe.Add(a, uint32(b)+656))
	if base.F64_ne(aC, float64(0)) != 0 {
		goto l
	}
	p = b + 640
	Fn9120(m, p, 2)
	a = m.M
	aD = *(*float64)(unsafe.Add(a, uint32(b)+640))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(aD))
	L = 7
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = L
	N = 4659149736375222272
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = N
	O = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = O
	aT = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aV
	Fn9183(m, p, b+224, b+208, b+192, 344506837)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	P = 4659114552003133440
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = P
	Q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = Q
	R = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = R
	S = 2
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = S
	aW = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aX
	Fn9183(m, b+640, b+176, b+160, b+144, 1217607948)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	T = 4659044183258955776
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = T
	U = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = U
	V = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = V
	W = 2
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = W
	aY = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aZ
	Fn9183(m, b+640, b+128, b+112, b+96, -2091850227)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	X = 4658921037956644864
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = X
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = Y
	Z = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = Z
	aa = 2
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aa
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a1
	Fn9183(m, b+640, b+80, b+64, b+48, 378559351)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b))) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a7
	Fn9304(m, b+640, b+32, b+16, b)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
b:
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(l0))) = ab
	m.G0 = b + 672
	return
d:
	Fn10017(m, 42, 68416)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn10017(m, 42, 47024)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn10017(m, 42, 68384)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	o = base.I32_wrap_i64(I)
	k = base.I32_wrap_i64(J)
	if k&-129 != 67 {
		goto m
	}
	if o&-129 == 67 {
		goto n
	}
m:
	if k != o {
		goto c
	}
	if k != 4 {
		goto o
	}
	aH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aK
	ad = Fn10146(m, b+512, b+496)
	a = m.M
	if ad == 0 {
		goto d
	}
	goto c
o:
	if base.I32_trunc_sat_f64_u(E) == base.I32_trunc_sat_f64_u(F) {
		goto d
	}
	goto c
n:
	aL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aO
	ae = Fn10130(m, b+480, b+464)
	a = m.M
	if ae == 0 {
		goto c
	}
	goto d
a:
	return
l:
	al = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if al != 1 {
		goto p
	}
	if d == 81 {
		goto q
	}
	if d != 72 {
		goto r
	}
	f = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_gt(f, float64(-1)) == 0 {
		goto g
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto g
	}
	h = base.I32_trunc_sat_f64_u(f)
s:
	if 2147483646 < uint32(h) {
		goto h
	}
	if base.F64_ne(f, base.F64_convert_i32_u(h)) != 0 {
		goto h
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a9
	Fn10112(m, j, h, b+288)
	a = m.M
	goto b
p:
	bv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bA
	Fn9292(m, b+656, b+416, b+400, b+384)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto b
r:
	bp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bu
	Fn9292(m, b+656, b+272, b+256, b+240)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
q:
	bg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if bg != 1 {
		goto t
	}
	aE = *(*float64)(unsafe.Add(a, uint32(l4)))
	c = aE
u:
	g = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_gt(g, float64(-1)) == 0 {
		goto i
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto i
	}
	i = base.I32_trunc_sat_f64_u(g)
v:
	if base.F64_ne(g, base.F64_convert_i32_u(i)) != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	t = s + j
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if u != -1 {
		B = u
		goto w
	}
	bl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bm
	l = b + 352
	ap = 0
	aq = m.G0
	e = aq - 16
	m.G0 = e
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	aG = *(*float64)(unsafe.Add(a, uint32(l)))
	w = v + base.I32_trunc_sat_f64_u(aG)
	ar = *(*int32)(unsafe.Add(a, uint32(w)+4))
	as = *(*int32)(unsafe.Add(a, uint32(w)+8))
	at = *(*int32)(unsafe.Add(a, uint32(ar-as+v)))
	if at&2147483647 == 2147483646 {
		A = ap
		goto x
	}
	bn = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(e))) = bo
	x = Fn9061(m, e)
	a = m.M
	y = 0
	if y < x {
		goto y
	}
	z = y
z:
	A = z
x:
	m.G0 = e + 16
	B = A
w:
	if uint32(B) <= uint32(i) {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto A
	}
	D = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
B:
	*(*uint8)(unsafe.Add(a, uint32(s+au+i)+4)) = uint8(D)
	goto b
g:
	if base.F64_gt(f, float64(0)) != 0 {
		goto C
	}
	q = 0
D:
	h = q
	goto s
C:
	q = -1
	goto D
h:
	ba = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bf
	Fn9292(m, b+656, b+336, b+320, b+304)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
t:
	an = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if an != 1 {
		goto E
	}
	bh = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bi
F:
	aF = *(*float64)(unsafe.Add(a, uint32(b)+656))
	c = aF
	goto u
E:
	bj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bk
	Fn9062(m, b+656, b+368)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto F
i:
	if base.F64_gt(g, float64(0)) != 0 {
		goto G
	}
	r = 0
H:
	i = r
	goto v
G:
	r = -1
	goto H
y:
	z = x
	goto z
A:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		C = 0
		goto I
	}
	G = float64(4.294967296e+09)
	n = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), G)), c)
	if base.F64_lt(n, float64(0)) != 0 {
		goto J
	}
	H = n
K:
	C = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(H))
I:
	D = C
	goto B
J:
	H = base.F64_add(n, G)
	goto K
}
func Fn9293(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, T, U, V, W, X, Y, g, Z, aa, ab, ac, ad, ae, p, q int64
	var r, h, af, ag, s, t, ah, ai, u, aj, ak, al, am, v, w, an int64
	var ao, x, ap, aq, ar, as, y, at, au, av, aw, c, z, A, i, ax int64
	var ay, B, C, az, aA, j, aB, aC, aD, aE, aF, D, E, aG, aH, k int64
	var aI, aJ, aK, aL, aM, d, F int64
	var aN, b, f, G, aO, aP, l, H, aQ, aR, aS, I, aT, aU, aV, aW int32
	var aX, aY, aZ, J, K, a0, a1, a2, L, a3, a4, a5, a6, N, a7 int32
	var a8, a9, O, P, Q, ba, bb, n, R, S, bc, bd, o float64
	e = 0
	aN = m.G0
	b = aN - 544
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f&-129 == 67 {
		goto i
	}
	if f < 6 {
		goto i
	}
	a8 = *(*float64)(unsafe.Add(a, uint32(l1)))
	G = 0
	if base.B2i32(f == 7)&base.B2i32(base.I32_trunc_sat_f64_u(a8) == G) == G {
		goto m
	}
i:
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = U
b:
	m.G0 = b + 544
	return
m:
	V = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = W
	X = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = X
	Y = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = Y
	Fn9290(m, b+512, b+416, b+400)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if g == 0 {
		goto j
	}
	if g != 7 {
		goto n
	}
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+512))
	if base.I32_trunc_sat_f64_u(a9) == 0 {
		goto j
	}
n:
	if base.I32_wrap_i64(g) != 6 {
		goto o
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ae
	Fn9870(m, b+528, b+384, b+368, b+352)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	O = *(*float64)(unsafe.Add(a, uint32(b)+528))
	p = *(*int64)(unsafe.Add(a, uint32(b)+536))
	l = base.I32_wrap_i64(p)
	if l&-129 == 67 {
		goto k
	}
	if l < 6 {
		goto k
	}
	if base.B2i32(l != 7)|base.B2i32(base.I32_trunc_sat_f64_u(O) != 0) != 0 {
		goto p
	}
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*float64)(unsafe.Add(a, uint32(l0))) = O
	goto b
a:
	return
c:
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = z
	A = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = A
	i = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	R = *(*float64)(unsafe.Add(a, uint32(l2)))
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = A
	K = Fn10151(m, b+144, b+128)
	a = m.M
	if K != 2 {
		L = K
		goto q
	}
	if base.B2i32(i != 2)&base.B2i32(i != 1) != 0 {
		goto g
	}
	if i == 2 {
		goto r
	}
	S = R
s:
	if base.F64_ne(S, float64(0)) != 0 {
		goto g
	}
	a0 = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[0]))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+2856))
	L = base.B2i32(a2 == a0)
q:
	if L == 0 {
		goto g
	}
	B = 4658639562979934208
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = B
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = C
	az = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = C
	Fn9303(m, b+528, b+112, b+96, -1308455042)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = j
	aB = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aB
	if j == 0 {
		goto d
	}
	if j != 7 {
		goto t
	}
	bc = *(*float64)(unsafe.Add(a, uint32(b)+496))
	if base.I32_trunc_sat_f64_u(bc) == 0 {
		goto d
	}
t:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aF
	Fn9881(m, b+528, b+80, b+64)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
u:
	d = *(*int64)(unsafe.Add(a, uint32(b)+536))
	o = *(*float64)(unsafe.Add(a, uint32(b)+528))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d
	if d == 0 {
		goto e
	}
	if d != 7 {
		goto v
	}
	if base.I32_trunc_sat_f64_u(o) == 0 {
		goto e
	}
v:
	N = base.I32_wrap_i64(d)
	if N < 6 {
		goto w
	}
	if N&-129 != 67 {
		goto e
	}
w:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*float64)(unsafe.Add(a, uint32(l0))) = o
	goto b
l:
	c = *(*int64)(unsafe.Add(a, uint32(b)+536))
	n = *(*float64)(unsafe.Add(a, uint32(b)+528))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	if c == 0 {
		goto c
	}
	if c != 7 {
		goto x
	}
	if base.I32_trunc_sat_f64_u(n) == 0 {
		goto c
	}
x:
	J = base.I32_wrap_i64(c)
	if J < 6 {
		goto y
	}
	if J&-129 != 67 {
		goto c
	}
y:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*float64)(unsafe.Add(a, uint32(l0))) = n
	goto b
p:
	Fn10017(m, 42, 2808)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn10017(m, 42, 2768)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	if 2 < uint32(f+-34) {
		goto z
	}
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = q
	r = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = r
	h = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	P = *(*float64)(unsafe.Add(a, uint32(l2)))
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = r
	H = Fn10151(m, b+304, b+288)
	a = m.M
	if H != 2 {
		I = H
		goto A
	}
	if base.B2i32(h != 2)&base.B2i32(h != 1) != 0 {
		goto h
	}
	if h == 2 {
		goto B
	}
	Q = P
C:
	if base.F64_ne(Q, float64(0)) != 0 {
		goto h
	}
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[0]))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+2856))
	I = base.B2i32(aS == aQ)
A:
	if I == 0 {
		goto h
	}
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = s
	t = 4658604378607845376
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = t
	ah = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = s
	Fn9303(m, b+496, b+272, b+256, 1769632442)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if u == 0 {
		goto f
	}
	if u != 7 {
		goto D
	}
	ba = *(*float64)(unsafe.Add(a, uint32(b)+496))
	if base.I32_trunc_sat_f64_u(ba) == 0 {
		goto f
	}
D:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = am
	Fn9881(m, b+528, b+240, b+224)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto l
z:
	at = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aw
	Fn9056(m, l0, b+336, b+320)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto b
f:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = y
	goto c
h:
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = v
	w = 4658639562979934208
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = w
	an = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = v
	Fn9303(m, b+496, b+208, b+192, -1308455042)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if x == 0 {
		goto f
	}
	if x != 7 {
		goto E
	}
	bb = *(*float64)(unsafe.Add(a, uint32(b)+496))
	if base.I32_trunc_sat_f64_u(bb) == 0 {
		goto f
	}
E:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = as
	Fn9881(m, b+528, b+176, b+160)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto l
B:
	Q = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(P))
	goto C
e:
	Fn10017(m, 42, 2808)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = F
	goto e
g:
	D = 4658604378607845376
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = D
	E = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = E
	aG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	Fn9303(m, b+528, b+48, b+32, 1769632442)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = k
	aI = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aI
	if k == 0 {
		goto d
	}
	if k != 7 {
		goto F
	}
	bd = *(*float64)(unsafe.Add(a, uint32(b)+496))
	if base.I32_trunc_sat_f64_u(bd) == 0 {
		goto d
	}
F:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aM
	Fn9881(m, b+528, b+16, b)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto u
r:
	S = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(R))
	goto s
}
func Fn9294(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, d, Q, i, p, e, q, R, S, r, s, T, U, j, t, V int64
	var W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al int64
	var k, am, an, u, v, ao, ap, w, x, aq, ar, y, z, as, at, A int64
	var B, au, av, C, D, aw, ax, ay, az, aA, aB, E, F, aC, aD int64
	var aE, b, l, f, aF, aG, aH, G, aI, aJ, aK, H, aL, aM, aN, aO int32
	var aP, aQ, aR, aS, I, J, K, aT, L, N, O, aU, aV, aW, aX, aY int32
	var aZ, a0, a1, a2, a3 int32
	var a4, a5, n, P, o, a6, a7, g, h, a8, a9, ba float64
	c = 0
	aE = m.G0
	b = aE - 640
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	a4 = *(*float64)(unsafe.Add(a, uint32(l1)))
	f = l + base.I32_trunc_sat_f64_u(a4)
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(aF) < 2 {
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(aG) < 2 {
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = *(*int64)(unsafe.Add(a, uint32(l+aH)+8))
	if d == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(d) {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = d
j:
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aJ != 0 {
		goto k
	}
l:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = p
d:
	R = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = S
	r = 4659079367631044608
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = r
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = s
	T = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = s
	Fn9224(m, b+624, b+400, b+384)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	P = *(*float64)(unsafe.Add(a, uint32(b)+624))
	j = *(*int64)(unsafe.Add(a, uint32(b)+632))
	t = j & 4294967295
	if t != 0 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(P) != 0 {
		goto e
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aa
	Fn9218(m, l0, b+32, b+16, b)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
m:
	m.G0 = b + 640
	return
f:
	Fn10017(m, 42, 69520)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn10017(m, 42, 69360)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn10017(m, 42, 25856)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e = *(*int64)(unsafe.Add(a, uint32(l+aK)))
	if e != 0 {
		goto o
	}
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = q
	goto d
i:
	if d&4398046511104 == 0 {
		goto p
	}
	G = b + 624
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(G))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
	Q = *(*int64)(unsafe.Add(a, uint32(b)+632))
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+624))
	i = Q
	n = a5
q:
	if i == 0 {
		goto c
	}
	if i != 7 {
		goto r
	}
	if base.I32_trunc_sat_f64_u(n) == 0 {
		goto c
	}
r:
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = n
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	if aI == 0 {
		goto l
	}
	goto j
p:
	i = int64(uint64(d)>>43) & 255
	n = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto q
o:
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(b)+632)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+624)) = e
		goto d
	}
	if e&4398046511104 != 0 {
		H = b + 624
		*(*int64)(unsafe.Add(a, uint32(H)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(H))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto d
a:
	return
e:
	if t != 6 {
		goto n
	}
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = j
	ab = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = j
	ad = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aj
	Fn9933(m, b+624, b+368, b+352, b+336, b+320, b+304)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = al
	k = *(*int64)(unsafe.Add(a, uint32(b)+632))
	o = *(*float64)(unsafe.Add(a, uint32(b)+624))
	am = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = an
	Fn9305(m, b+512, b+288, b+272)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+520))
	if aP != 0 {
		goto s
	}
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+512))
	if base.I32_trunc_sat_f64_u(a6) == 0 {
		goto b
	}
s:
	u = 4658921037956644864
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = u
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = v
	ao = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = v
	Fn9303(m, b+624, b+256, b+240, 378559351)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+632))
	if aR != 2 {
		goto b
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+624))
	if base.I32_trunc_sat_f64_u(a7) != 0 {
		goto b
	}
	w = 4659149736375222272
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = w
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = x
	aq = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = x
	Fn8774(m, b+624, b+224, b+208)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	g = *(*float64)(unsafe.Add(a, uint32(b)+624))
	if base.F64_gt(g, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(g, float64(2.147483648e+09)) == 0 {
		goto g
	}
	K = base.I32_trunc_sat_f64_s(g)
t:
	y = 4659114552003133440
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = y
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = z
	as = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = z
	Fn8774(m, b+592, b+192, b+176)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+592))
	if base.F64_gt(h, float64(-2.147483649e+09)) == 0 {
		goto h
	}
	if base.F64_lt(h, float64(2.147483648e+09)) == 0 {
		goto h
	}
	O = base.I32_trunc_sat_f64_s(h)
u:
	if O|K == 0 {
		goto v
	}
	A = 4659114552003133440
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = A
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = B
	au = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = B
	Fn9303(m, b+624, b+160, b+144, 1217607948)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+632))
	if aV != 2 {
		goto b
	}
	a8 = *(*float64)(unsafe.Add(a, uint32(b)+624))
	if base.I32_trunc_sat_f64_u(a8) != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = o
	C = 4659149736375222272
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = C
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = D
	aw = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = D
	Fn9303(m, b+496, b+128, b+112, 344506837)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aB
	Fn8764(m, b+624, b+96, b+80)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+624))
	if base.F64_ne(a9, float64(0)) != 0 {
		goto b
	}
	Fn10017(m, 42, 69432)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*float64)(unsafe.Add(a, uint32(l0))) = o
	goto m
g:
	if base.F64_lt(g, float64(0)) != 0 {
		goto w
	}
	I = 2147483647
x:
	if base.F64_ne(g, g) != 0 {
		goto y
	}
	J = I
z:
	K = J
	goto t
w:
	I = -2147483648
	goto x
y:
	J = 0
	goto z
h:
	if base.F64_lt(h, float64(0)) != 0 {
		goto A
	}
	L = 2147483647
B:
	if base.F64_ne(h, h) != 0 {
		goto C
	}
	N = L
D:
	O = N
	goto u
A:
	L = -2147483648
	goto B
C:
	N = 0
	goto D
v:
	E = 4659079367631044608
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = E
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = F
	aC = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = F
	Fn9303(m, b+624, b+64, b+48, -1892672149)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+632))
	if a0 != 0 {
		goto b
	}
	ba = *(*float64)(unsafe.Add(a, uint32(b)+624))
	if base.I32_trunc_sat_f64_u(ba) != 0 {
		goto b
	}
	if base.I32_wrap_i64(k) != 0 {
		goto f
	}
	if base.I32_trunc_sat_f64_u(o) != 0 {
		goto f
	}
	goto b
	goto b
}
func Fn9301(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, C, ag, h, ah, ai, D, aj, ak, al, am, E, an, F, ao, ap int64
	var aq, ar, as, e, G, at, au, av, aw, ax, ay, H, az, aA, aB, aC int64
	var aD, q, d, aE, aF, aG, aH, I, J, aI, aJ, f, K, L, N, aK int64
	var aL, aM, aN, O, aO, aP, aQ int64
	var aR, b, j, g, i, aS, P, l, aT, aU, Q, R, r, S, aV, aW int32
	var s, t, aX, T, U, aY, V, W, aZ, u, k, a0, a1, a2, X, v int32
	var Y, n, a3, Z, w, a4, a5, o, x, a6, a7, a8, aa, a9, ab, ba int32
	var bb, bc int32
	var bd, be, p, ac, ad, bf, y, bg, bh, z, A, ae, B, af float64
	c = 0
	aR = m.G0
	b = aR - 464
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	bd = *(*float64)(unsafe.Add(a, uint32(l2)))
	g = j + base.I32_trunc_sat_f64_u(bd)
	i = *(*int32)(unsafe.Add(a, uint32(g)))
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aS != 72 {
		goto b
	}
	be = *(*float64)(unsafe.Add(a, uint32(l1)))
	P = base.I32_trunc_sat_f64_u(be)
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(P)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = C
	l = *(*int32)(unsafe.Add(a, uint32(j+P)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = C
	ag = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ag
	Fn8778(m, b+448, b+288)
	a = m.M
	aT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[61]))
	Q = base.B2i32(-1 < l) & base.B2i32(aU == aT)
	p = *(*float64)(unsafe.Add(a, uint32(b)+448))
	h = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if h != 0 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 0
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = p
	t = 1
m:
	al = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = am
	Fn9295(m, b+432, b+240)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = E
	an = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = an
	if base.I32_wrap_i64(E) != 7 {
		V = t
		W = 1
		goto n
	}
	bf = *(*float64)(unsafe.Add(a, uint32(b)+416))
	T = t
	U = base.I32_trunc_sat_f64_u(bf)
o:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(j+U)+4)))
	V = T
	W = (aY ^ -1) & 1
n:
	if Q&(V|W) == 0 {
		goto b
	}
	if h == 0 {
		goto g
	}
p:
	if h != 7 {
		goto q
	}
	if base.I32_trunc_sat_f64_u(p) == 0 {
		goto g
	}
q:
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(l)
	F = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = F
	ao = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = F
	aq = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aq
	Fn9236(m, b+448, b+80, b+64)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
g:
	if i < 1 {
		goto r
	}
	u = j
	k = 0
s:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = as
	a0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(a0) <= uint32(k) {
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(a1) <= uint32(k) {
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = *(*int64)(unsafe.Add(a, uint32(u+a2)))
	if e == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(e) {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = e
d:
	at = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = au
	v = l + k
	y = base.F64_convert_i32_s(v)
	bg = *(*float64)(unsafe.Add(a, uint32(b)+384))
	if -1 < v {
		n = v
		goto u
	}
	if base.F64_gt(y, float64(0)) != 0 {
		goto v
	}
	Y = 0
w:
	n = Y
u:
	if 2147483646 < uint32(n) {
		goto h
	}
	if base.F64_ne(y, base.F64_convert_i32_u(n)) != 0 {
		goto h
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b))) = aw
	Fn10112(m, base.I32_trunc_sat_f64_u(bg), n, b)
	a = m.M
	ax = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ay
x:
	Z = k + 1
	if i != Z {
		u = u + 8
		k = Z
		goto s
	}
r:
	af = base.F64_convert_i32_s(l + i)
y:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = af
	m.G0 = b + 464
	return
i:
	Fn10017(m, 42, 4816)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn10017(m, 42, 46104)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if q == 0 {
		goto i
	}
	if q != 7 {
		goto A
	}
	bh = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(bh) == 0 {
		goto i
	}
A:
	w = base.I32_wrap_i64(q)
	if uint32(w+-1) < 2 {
		goto j
	}
	if w == 195 {
		goto j
	}
	if w != 67 {
		goto B
	}
j:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	aE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aF
	Fn8968(m, b+416, b+224, b+208, b+192)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
C:
	I = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	Fn9188(m, b+448, b+176)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+448))
	if base.F64_gt(base.F64_add(z, base.F64_convert_i32_s(i)), float64(9.007199254740991e+15)) != 0 {
		goto z
	}
	if i < 1 {
		B = z
		goto D
	}
	o = 0
	x = j
	A = z
E:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = A
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(a6) <= uint32(o) {
		goto e
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(a7) <= uint32(o) {
		goto e
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	f = *(*int64)(unsafe.Add(a, uint32(x+a8)))
	if f == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(f) {
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = f
f:
	L = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = N
	aK = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = L
	ae = base.F64_add(A, float64(1))
	Fn9210(m, b+448, b+160, b+144, b+128)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ab = o + 1
	if i != ab {
		o = ab
		x = x + 8
		A = ae
		goto E
	}
	B = ae
D:
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = B
	O = 1
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = O
	aO = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = O
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aQ
	Fn9236(m, b+448, b+112, b+96)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	af = B
	goto y
l:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = p
	R = base.I32_trunc_sat_f64_u(p)
	r = base.B2i32(h == 7) & base.B2i32(R == 0)
	S = base.I32_wrap_i64(h)
	if S == 7 {
		T = r
		U = R
		goto o
	}
	if S != 33 {
		t = r
		goto m
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ai
	Fn8776(m, b+448, b+272)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if 1 < uint64(D+-1) {
		goto G
	}
	ac = *(*float64)(unsafe.Add(a, uint32(b)+448))
	ad = float64(0)
	s = base.F64_gt(ac, ad) | base.F64_lt(ac, ad) ^ 1
k:
	if Q&(r|(s^1)) == 0 {
		goto b
	}
	goto p
a:
	return
G:
	if base.B2i32(D == 0) != 0 {
		s = 1
		goto k
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ak
	aW = Fn10003(m, b+256)
	a = m.M
	s = base.B2i32(aW == 0)
	goto k
c:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = G
	goto d
t:
	if e&4398046511104 != 0 {
		X = b + 448
		*(*int64)(unsafe.Add(a, uint32(X)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(X))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto d
v:
	Y = -1
	goto w
h:
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = y
	H = 1
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = H
	az = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	aB = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aD
	Fn9292(m, b+352, b+48, b+32, b+16)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto x
B:
	aG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aH
	goto C
e:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = K
	goto f
F:
	if f&4398046511104 != 0 {
		aa = b + 448
		*(*int64)(unsafe.Add(a, uint32(aa)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aa))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto f
}
func Fn9614(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var a1, cR, cS, cT, cU, cV, cW, cX, cY, cZ, a2, c0, c1, c2, c3, a3 int64
	var c4, c5, a4, ag, a5, c6, c7, c8, c9, a6, da, db, dc, dd, a7, de int64
	var df, dg, dh, di, dj, dk, dl, dm, a8, dn, do, a9, dp, dq, dr, ds int64
	var ba, dt, du, bb, v, ah, h, bc, bd, be, bf, bg, bh, bi, bj, bk int64
	var bl, bm, ai, aj, ak, al, bn, bo, am, an, G, ao, bp, ap, bq int64
	var dv, b, aq, dw, dx, dy, br, bs, H, bt, bu, bv, dz, i, w, dA int32
	var dB, dC, ar, dD, bw, as, I, dE, dF, bx, dG, dH, dI, dJ, by, bz int32
	var at, J, dK, dL, dM, bA, dN, j, x, dO, dP, dQ, au, dR, bB, av int32
	var K, dS, dT, bC, dU, dV, dW, dX, L, bD, bE, aw, ax, bF, dY, bG int32
	var c, ay, f, dZ, bH, bI, k, bJ, bK, N, bL, d0, l, y, d1, d2 int32
	var d3, az, d4, bM, aA, O, d5, d6, bN, d7, d8, d9, ea, bO, bP, aB int32
	var P, eb, ec, ed, bQ, ee, n, z, ef, eg, eh, aC, ei, bR, aD, Q int32
	var ej, ek, bS, el, em, en, eo, o, bT, aE, bU, bV, bW, aF, bX, aG int32
	var aH, ep, bY, bZ, b0, aI, b1, aJ, eq, b2, er, b3, R, b4, b5, b6 int32
	var es, p, A, et, eu, ev, aK, ew, b7, aL, S, ex, ey, b8, ez, eA int32
	var eB, eC, b9, ca, aM, T, eD, eE, eF, cb, eG, q, B, eH, eI, eJ int32
	var aN, eK, cc, aO, U, eL, eM, cd, eN, eO, eP, eQ, V, ce, cf, cg int32
	var aP, aQ, eR, ch, ci, W, cj, eS, X, Y, C, ck, cl, D, aR, cm int32
	var cn, aS, co, cp, cq, E, cr, aT, aU, aV, cs, Z, aW, ct, cu, cv int32
	var aa, cw, cx, cy, cz, aX, ab, ac, cA, cB, aY, cC, cD, ad, eT, cE int32
	var cF, cG, cH, cI, cJ, cK, cL, eU, ae int32
	var eV, eW, eX, g, cM, r, aZ, s, cN, cO, af, t, d, u, e, cP float64
	var cQ, F, a0 float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = dB, dG, dJ, dP, dU, dX, d2, d7, ea, eg, el, eo, eu, ez, eC, eI
	_, _ = eN, eQ
	a1 = 0
	dv = m.G0
	b = dv - 64
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a1
	*(*int64)(unsafe.Add(a, uint32(l0))) = a1
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aq == 7 {
		goto K
	}
	if aq == 67 {
		goto f
	}
	if aq != 0 {
		goto k
	}
	Fn10017(m, 42, 58232)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(c+o))) = ae
	m.G0 = b + 64
	return
l:
	ae = base.I32_trunc_sat_f64_u(g)
	goto b
L:
	Fn10017(m, 42, 58232)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a4 = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	if a4 != 0 {
		a5 = a4
		goto M
	}
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = ag
	*(*int64)(unsafe.Add(a, uint32(l3))) = ag
	a5 = ag
M:
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	eX = *(*float64)(unsafe.Add(a, uint32(l1)))
	ay = base.I32_trunc_sat_f64_u(eX)
	f = *(*int32)(unsafe.Add(a, uint32(c+ay)))
	c6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c7
	Fn9570(m, b+48, b+16)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	g = *(*float64)(unsafe.Add(a, uint32(b)+48))
	cM = base.F64_convert_i32_s(f)
	r = base.F64_sub(g, cM)
	if base.F64_gt(r, float64(-2.147483649e+09)) == 0 {
		goto m
	}
	if base.F64_lt(r, float64(2.147483648e+09)) == 0 {
		goto m
	}
	k = base.I32_trunc_sat_f64_s(r)
N:
	if 0 < k {
		goto O
	}
	aZ = cM
P:
	s = base.F64_add(base.F64_add(aZ, aZ), float64(6))
	if base.F64_gt(s, float64(-2.147483649e+09)) == 0 {
		goto n
	}
	if base.F64_lt(s, float64(2.147483648e+09)) == 0 {
		goto n
	}
	N = base.I32_trunc_sat_f64_s(s)
Q:
	if uint32(N) < 8193 {
		goto R
	}
	bL = 67
	d0 = m.G0
	l = d0 - 32
	m.G0 = l
	y = N
o:
	d1 = *(*int32)(unsafe.Add(a, _consts[42]))
	if d1 != 0 {
		goto S
	}
	Fn10023(m)
	a = m.M
	goto o
k:
	cR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cR&4294967167 != 67 {
		goto T
	}
	cS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cT
U:
	cW = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l1))) = cX
	dy = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if dy != 195 {
		goto f
	}
	br = *(*int32)(unsafe.Add(a, _consts[0]))
	eW = *(*float64)(unsafe.Add(a, uint32(l1)))
	bs = br + base.I32_trunc_sat_f64_u(eW)
	H = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = H << 1
	bu = bt + 6
	if uint32(bu) < 8193 {
		goto V
	}
	bv = 67
	dz = m.G0
	i = dz - 32
	m.G0 = i
	w = bu
p:
	dA = *(*int32)(unsafe.Add(a, _consts[42]))
	if dA != 0 {
		goto W
	}
	Fn10023(m)
	a = m.M
	goto p
K:
	eV = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(eV) == 0 {
		goto L
	}
	goto k
a:
	return
T:
	cU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cV
	Fn9072(m, b+48, b+32)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	goto U
g:
	bD = br + L
	*(*int32)(unsafe.Add(a, uint32(bD))) = H
	if H == 0 {
		goto X
	}
	bE = 4
	aw = bD + bE
	ax = bs + bE
	bF = H
Y:
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	*(*uint16)(unsafe.Add(a, uint32(aw))) = uint16(dY)
	bG = bF + -1
	if bG != 0 {
		aw = aw + 2
		ax = ax + 1
		bF = bG
		goto Y
	}
X:
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_convert_i32_u(L)
	goto f
V:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bt+13)>>3))+uint32(_consts[62]))))
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(by<<1)+uint32(_consts[26]))))
	at = by * 12
	J = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[27])))
	dK = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[28])))
	if uint32(dK) <= uint32(J) {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[27]))) = J + bz
	dL = *(*int32)(unsafe.Add(a, _consts[29]))
	dM = 67
	*(*uint8)(unsafe.Add(a, uint32(dL+int32(uint32(J)>>4)))) = uint8(dM)
	L = J
	goto g
aa:
	L = bx
	goto g
ab:
	dG = 0
	dH = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(i+16))) = dH
	*(*int32)(unsafe.Add(a, uint32(i))) = w
	c1 = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = int64(uint64(c1) >> 20)
	dI = *(*int32)(unsafe.Add(a, _consts[45]))
	dJ = Fn9991(m, dI, 33555012, i)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	m.G0 = i + 32
	goto aa
ac:
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[27]))) = I + bw
	dF = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*uint8)(unsafe.Add(a, uint32(dF+int32(uint32(I)>>4)))) = uint8(bv)
	bx = I
	goto q
W:
	dB = 0
	cY = *(*int64)(unsafe.Add(a, _consts[65]))
	cZ = *(*int64)(unsafe.Add(a, _consts[66]))
	a2 = cY + cZ
	c0 = Fn10050(m)
	a = m.M
	if a2 < c0 {
		goto ad
	}
	*(*int64)(unsafe.Add(a, _consts[65])) = 0
	Fn10051(m, a2)
	a = m.M
ad:
	if !(uint32(w) < 8193) {
		dC = Fn10052(m, w, bv)
		a = m.M
		bx = dC
		goto q
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(w+7)>>3))+uint32(_consts[62]))))
	dD = Fn10048(m, ar)
	a = m.M
	if dD == 0 {
		goto ab
	}
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(ar<<1)+uint32(_consts[26]))))
	as = ar * 12
	I = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[27])))
	dE = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[28])))
	if uint32(dE) <= uint32(I) {
		w = bw
		goto p
	}
	goto ac
Z:
	bA = 67
	dN = m.G0
	j = dN - 32
	m.G0 = j
	x = bz
r:
	dO = *(*int32)(unsafe.Add(a, _consts[42]))
	if dO != 0 {
		goto ae
	}
	Fn10023(m)
	a = m.M
	goto r
af:
	L = bC
	goto g
ag:
	dU = 0
	dV = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(j+16))) = dV
	*(*int32)(unsafe.Add(a, uint32(j))) = x
	c5 = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = int64(uint64(c5) >> 20)
	dW = *(*int32)(unsafe.Add(a, _consts[45]))
	dX = Fn9991(m, dW, 33555012, j)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	m.G0 = j + 32
	goto af
ah:
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[27]))) = K + bB
	dT = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*uint8)(unsafe.Add(a, uint32(dT+int32(uint32(K)>>4)))) = uint8(bA)
	bC = K
	goto s
ae:
	dP = 0
	c2 = *(*int64)(unsafe.Add(a, _consts[65]))
	c3 = *(*int64)(unsafe.Add(a, _consts[66]))
	a3 = c2 + c3
	c4 = Fn10050(m)
	a = m.M
	if a3 < c4 {
		goto ai
	}
	*(*int64)(unsafe.Add(a, _consts[65])) = 0
	Fn10051(m, a3)
	a = m.M
ai:
	if !(uint32(x) < 8193) {
		dQ = Fn10052(m, x, bA)
		a = m.M
		bC = dQ
		goto s
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(x+7)>>3))+uint32(_consts[62]))))
	dR = Fn10048(m, au)
	a = m.M
	if dR == 0 {
		goto ag
	}
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(au<<1)+uint32(_consts[26]))))
	av = au * 12
	K = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[27])))
	dS = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[28])))
	if uint32(dS) <= uint32(K) {
		x = bB
		goto r
	}
	goto ah
m:
	if base.F64_lt(r, float64(0)) != 0 {
		goto aj
	}
	bH = 2147483647
ak:
	if base.F64_ne(r, r) != 0 {
		goto al
	}
	bI = bH
am:
	k = bI
	goto N
aj:
	bH = -2147483648
	goto ak
al:
	bI = 0
	goto am
n:
	if base.F64_lt(s, float64(0)) != 0 {
		goto an
	}
	bJ = 2147483647
ao:
	if base.F64_ne(s, s) != 0 {
		goto ap
	}
	bK = bJ
aq:
	N = bK
	goto Q
O:
	aZ = base.F64_convert_i32_s(k + f)
	goto P
an:
	bJ = -2147483648
	goto ao
ap:
	bK = 0
	goto aq
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(o)
	bT = 2147483647
	if uint32(o) < uint32(bT) {
		goto ar
	}
	aE = bT
as:
	bU = 1
	bV = f << (uint(bU) % 32)
	if bV < bU {
		aI = aE
		goto at
	}
	bW = 2147483647
	if uint32(ay) < uint32(bW) {
		goto au
	}
	aF = bW
av:
	bX = c + 4
	aG = aE
	aH = aF
aw:
	ep = int32(*(*uint16)(unsafe.Add(a, uint32(bX+aH))))
	*(*uint16)(unsafe.Add(a, uint32(bX+aG))) = uint16(ep)
	bY = 2
	bZ = aG + bY
	b0 = aH + bY
	if b0 < aF+bV {
		aG = bZ
		aH = b0
		goto aw
	}
	aI = bZ
at:
	if k < 1 {
		goto ax
	}
	if base.I32_wrap_i64(a5) != 0 {
		goto ay
	}
	b1 = k
	aJ = aI + c + 4
az:
	eq = 32
	*(*uint16)(unsafe.Add(a, uint32(aJ))) = uint16(eq)
	b2 = b1 + -1
	if b2 != 0 {
		b1 = b2
		aJ = aJ + 2
		goto az
	}
	if base.F64_gt(g, float64(-1)) == 0 {
		goto c
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto c
	}
	goto l
R:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(N+7)>>3))+uint32(_consts[62]))))
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(bO<<1)+uint32(_consts[26]))))
	aB = bO * 12
	P = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[27])))
	eb = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[28])))
	if uint32(eb) <= uint32(P) {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[27]))) = P + bP
	ec = *(*int32)(unsafe.Add(a, _consts[29]))
	ed = 67
	*(*uint8)(unsafe.Add(a, uint32(ec+int32(uint32(P)>>4)))) = uint8(ed)
	o = P
	goto h
aB:
	o = bN
	goto h
aC:
	d7 = 0
	d8 = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(l+16))) = d8
	*(*int32)(unsafe.Add(a, uint32(l))) = y
	db = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = int64(uint64(db) >> 20)
	d9 = *(*int32)(unsafe.Add(a, _consts[45]))
	ea = Fn9991(m, d9, 33555012, l)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	m.G0 = l + 32
	goto aB
aD:
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[27]))) = O + bM
	d6 = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*uint8)(unsafe.Add(a, uint32(d6+int32(uint32(O)>>4)))) = uint8(bL)
	bN = O
	goto t
S:
	d2 = 0
	c8 = *(*int64)(unsafe.Add(a, _consts[65]))
	c9 = *(*int64)(unsafe.Add(a, _consts[66]))
	a6 = c8 + c9
	da = Fn10050(m)
	a = m.M
	if a6 < da {
		goto aE
	}
	*(*int64)(unsafe.Add(a, _consts[65])) = 0
	Fn10051(m, a6)
	a = m.M
aE:
	if !(uint32(y) < 8193) {
		d3 = Fn10052(m, y, bL)
		a = m.M
		bN = d3
		goto t
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(y+7)>>3))+uint32(_consts[62]))))
	d4 = Fn10048(m, az)
	a = m.M
	if d4 == 0 {
		goto aC
	}
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(az<<1)+uint32(_consts[26]))))
	aA = az * 12
	O = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[27])))
	d5 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[28])))
	if uint32(d5) <= uint32(O) {
		y = bM
		goto o
	}
	goto aD
aA:
	bQ = 67
	ee = m.G0
	n = ee - 32
	m.G0 = n
	z = bP
u:
	ef = *(*int32)(unsafe.Add(a, _consts[42]))
	if ef != 0 {
		goto aF
	}
	Fn10023(m)
	a = m.M
	goto u
aG:
	o = bS
	goto h
aH:
	el = 0
	em = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(n+16))) = em
	*(*int32)(unsafe.Add(a, uint32(n))) = z
	df = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = int64(uint64(df) >> 20)
	en = *(*int32)(unsafe.Add(a, _consts[45]))
	eo = Fn9991(m, en, 33555012, n)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	m.G0 = n + 32
	goto aG
aI:
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[27]))) = Q + bR
	ek = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*uint8)(unsafe.Add(a, uint32(ek+int32(uint32(Q)>>4)))) = uint8(bQ)
	bS = Q
	goto v
aF:
	eg = 0
	dc = *(*int64)(unsafe.Add(a, _consts[65]))
	dd = *(*int64)(unsafe.Add(a, _consts[66]))
	a7 = dc + dd
	de = Fn10050(m)
	a = m.M
	if a7 < de {
		goto aJ
	}
	*(*int64)(unsafe.Add(a, _consts[65])) = 0
	Fn10051(m, a7)
	a = m.M
aJ:
	if !(uint32(z) < 8193) {
		eh = Fn10052(m, z, bQ)
		a = m.M
		bS = eh
		goto v
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(z+7)>>3))+uint32(_consts[62]))))
	ei = Fn10048(m, aC)
	a = m.M
	if ei == 0 {
		goto aH
	}
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(aC<<1)+uint32(_consts[26]))))
	aD = aC * 12
	Q = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[27])))
	ej = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[28])))
	if uint32(ej) <= uint32(Q) {
		z = bR
		goto u
	}
	goto aI
ar:
	aE = o
	goto as
au:
	aF = ay
	goto av
ax:
	cK = 0
	if cK < f {
		goto aK
	}
	cL = cK
aL:
	ae = cL
	goto b
aM:
	cI = 0
	if cI < f {
		goto aN
	}
	cJ = cI
aO:
	ae = cJ
	goto b
c:
	if base.F64_gt(g, float64(0)) != 0 {
		goto aP
	}
	cH = 0
aQ:
	ae = cH
	goto b
ay:
	dg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if dg&4294967167 != 67 {
		goto aR
	}
	dh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = di
aS:
	dl = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l3))) = dm
	cN = *(*float64)(unsafe.Add(a, uint32(l3)))
	a8 = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	if a8 != 195 {
		bb = a8
		cO = cN
		goto w
	}
	b3 = c + base.I32_trunc_sat_f64_u(cN)
	R = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = R << 1
	b5 = b4 + 6
	if uint32(b5) < 8193 {
		goto aT
	}
	b6 = 67
	es = m.G0
	p = es - 32
	m.G0 = p
	A = b5
x:
	et = *(*int32)(unsafe.Add(a, _consts[42]))
	if et != 0 {
		goto aU
	}
	Fn10023(m)
	a = m.M
	goto x
aR:
	dj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = dk
	Fn9072(m, b+48, b)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	goto aS
w:
	ci = base.I32_trunc_sat_f64_u(cO)
	W = c + ci
	cj = *(*int32)(unsafe.Add(a, uint32(W)))
	if cj != -1 {
		E = cj
		goto y
	}
	af = float64(0)
	eS = *(*int32)(unsafe.Add(a, uint32(W)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(c+(eS-X)+-4)))
	if Y < 0 {
		d = af
		goto d
	}
	C = base.I32_wrap_i64(bb)
	if 83 <= C {
		goto aV
	}
	D = 1
i:
	aR = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if -1 < aR {
		goto aW
	}
	if Y < X {
		d = af
		goto d
	}
	t = base.F64_floor(base.F64_div(base.F64_convert_i32_s(Y-X), base.F64_convert_i32_u(D)))
	if base.F64_gt(t, float64(-2.147483649e+09)) == 0 {
		goto z
	}
	if base.F64_lt(t, float64(2.147483648e+09)) == 0 {
		goto z
	}
	aS = base.I32_trunc_sat_f64_s(t)
aX:
	if aS < 0 {
		d = af
		goto d
	}
	co = aS
aY:
	d = base.F64_convert_i32_u(co)
d:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto A
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto A
	}
	E = base.I32_trunc_sat_f64_s(d)
y:
	if E < 1 {
		goto aM
	}
	u = base.F64_convert_i32_u(E)
	cr = 0
	aT = aI + c + 4
	aU = cr
	aV = cr
	e = float64(0)
aZ:
	if aU == 0 {
		goto B
	}
	if base.F64_ne(u, u) != 0 {
		goto B
	}
	a0 = base.F64_convert_i32_u(aV)
a0:
	eT = int32(*(*uint16)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(base.F64_add(base.F64_add(a0, a0), base.F64_convert_i32_u(ci))))+4)))
	*(*uint16)(unsafe.Add(a, uint32(aT))) = uint16(eT)
	cE = aV + 1
	if cE == E {
		goto a1
	}
	cF = cE
a2:
	cG = aU + 1
	if k != cG {
		aT = aT + 2
		aU = cG
		aV = cF
		e = base.F64_add(e, float64(1))
		goto aZ
	}
	if base.F64_gt(g, float64(-1)) == 0 {
		goto c
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto l
	}
	goto c
j:
	ce = c + V
	*(*int32)(unsafe.Add(a, uint32(ce))) = R
	if R == 0 {
		goto a3
	}
	cf = 4
	cg = R
	aP = ce + cf
	aQ = b3 + cf
a4:
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	*(*uint16)(unsafe.Add(a, uint32(aP))) = uint16(eR)
	ch = cg + -1
	if ch != 0 {
		cg = ch
		aP = aP + 2
		aQ = aQ + 1
		goto a4
	}
a3:
	bb = 67
	cO = base.F64_convert_i32_u(V)
	goto w
aT:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b4+13)>>3))+uint32(_consts[62]))))
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(b9<<1)+uint32(_consts[26]))))
	aM = b9 * 12
	T = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[27])))
	eD = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[28])))
	if uint32(eD) <= uint32(T) {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[27]))) = T + ca
	eE = *(*int32)(unsafe.Add(a, _consts[29]))
	eF = 67
	*(*uint8)(unsafe.Add(a, uint32(eE+int32(uint32(T)>>4)))) = uint8(eF)
	V = T
	goto j
a6:
	V = b8
	goto j
a7:
	ez = 0
	eA = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(p+16))) = eA
	*(*int32)(unsafe.Add(a, uint32(p))) = A
	dq = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = int64(uint64(dq) >> 20)
	eB = *(*int32)(unsafe.Add(a, _consts[45]))
	eC = Fn9991(m, eB, 33555012, p)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	m.G0 = p + 32
	goto a6
a8:
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[27]))) = S + b7
	ey = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*uint8)(unsafe.Add(a, uint32(ey+int32(uint32(S)>>4)))) = uint8(b6)
	b8 = S
	goto C
aU:
	eu = 0
	dn = *(*int64)(unsafe.Add(a, _consts[65]))
	do = *(*int64)(unsafe.Add(a, _consts[66]))
	a9 = dn + do
	dp = Fn10050(m)
	a = m.M
	if a9 < dp {
		goto a9
	}
	*(*int64)(unsafe.Add(a, _consts[65])) = 0
	Fn10051(m, a9)
	a = m.M
a9:
	if !(uint32(A) < 8193) {
		ev = Fn10052(m, A, b6)
		a = m.M
		b8 = ev
		goto C
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(A+7)>>3))+uint32(_consts[62]))))
	ew = Fn10048(m, aK)
	a = m.M
	if ew == 0 {
		goto a7
	}
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(aK<<1)+uint32(_consts[26]))))
	aL = aK * 12
	S = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[27])))
	ex = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[28])))
	if uint32(ex) <= uint32(S) {
		A = b7
		goto x
	}
	goto a8
a5:
	cb = 67
	eG = m.G0
	q = eG - 32
	m.G0 = q
	B = ca
D:
	eH = *(*int32)(unsafe.Add(a, _consts[42]))
	if eH != 0 {
		goto ba
	}
	Fn10023(m)
	a = m.M
	goto D
bb:
	V = cd
	goto j
bc:
	eN = 0
	eO = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(q+16))) = eO
	*(*int32)(unsafe.Add(a, uint32(q))) = B
	du = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = int64(uint64(du) >> 20)
	eP = *(*int32)(unsafe.Add(a, _consts[45]))
	eQ = Fn9991(m, eP, 33555012, q)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	m.G0 = q + 32
	goto bb
bd:
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[27]))) = U + cc
	eM = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*uint8)(unsafe.Add(a, uint32(eM+int32(uint32(U)>>4)))) = uint8(cb)
	cd = U
	goto E
ba:
	eI = 0
	dr = *(*int64)(unsafe.Add(a, _consts[65]))
	ds = *(*int64)(unsafe.Add(a, _consts[66]))
	ba = dr + ds
	dt = Fn10050(m)
	a = m.M
	if ba < dt {
		goto be
	}
	*(*int64)(unsafe.Add(a, _consts[65])) = 0
	Fn10051(m, ba)
	a = m.M
be:
	if !(uint32(B) < 8193) {
		eJ = Fn10052(m, B, cb)
		a = m.M
		cd = eJ
		goto E
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(B+7)>>3))+uint32(_consts[62]))))
	eK = Fn10048(m, aN)
	a = m.M
	if eK == 0 {
		goto bc
	}
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(aN<<1)+uint32(_consts[26]))))
	aO = aN * 12
	U = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[27])))
	eL = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[28])))
	if uint32(eL) <= uint32(U) {
		B = cc
		goto D
	}
	goto bd
aV:
	if !(85 <= uint32(C)) {
		D = 2
		goto i
	}
	if !(87 <= uint32(C)) {
		D = 4
		goto i
	}
	if C == 90 {
		goto bf
	}
	ck = 8
bg:
	if C == 89 {
		goto bh
	}
	cl = ck
bi:
	D = cl
	goto i
bf:
	ck = 4
	goto bg
bh:
	cl = 2
	goto bi
z:
	if base.F64_lt(t, float64(0)) != 0 {
		goto bj
	}
	cm = 2147483647
bk:
	if base.F64_ne(t, t) != 0 {
		goto bl
	}
	cn = cm
bm:
	aS = cn
	goto aX
aW:
	if aR*D+X <= Y {
		co = aR
		goto aY
	}
	d = af
	goto d
bj:
	cm = -2147483648
	goto bk
bl:
	cn = 0
	goto bm
A:
	if base.F64_lt(d, float64(0)) != 0 {
		goto bn
	}
	cp = 2147483647
bo:
	if base.F64_ne(d, d) != 0 {
		goto bp
	}
	cq = cp
bq:
	E = cq
	goto y
bn:
	cp = -2147483648
	goto bo
bp:
	cq = 0
	goto bq
B:
	v = base.I64_reinterpret_f64(u)
	ah = v << 1
	if ah == 0 {
		goto F
	}
	if base.F64_ne(u, u) != 0 {
		goto F
	}
	h = base.I64_reinterpret_f64(e)
	cs = 2047
	Z = base.I32_wrap_i64(int64(uint64(h)>>52)) & cs
	if Z != cs {
		goto br
	}
F:
	cP = base.F64_mul(e, u)
	F = base.F64_div(cP, cP)
e:
	a0 = F
	goto a0
br:
	bc = h << 1
	if uint64(ah) < uint64(bc) {
		goto bs
	}
	if bc == ah {
		goto bt
	}
	cQ = e
bu:
	F = cQ
	goto e
bs:
	aW = base.I32_wrap_i64(int64(uint64(v)>>52)) & 2047
	if Z != 0 {
		goto bv
	}
	ct = 0
	bd = h << 12
	if bd < 0 {
		aa = ct
		goto bw
	}
	be = bd
	cu = ct
bx:
	cv = cu + -1
	bf = be << 1
	if -1 < bf {
		be = bf
		cu = cv
		goto bx
	}
	aa = cv
bw:
	bg = h << (uint(base.I64_extend_i32_u(1-aa)) % 64)
	if aW != 0 {
		bi = bg
		cw = aa
		goto G
	}
	bj = bg
	cx = aa
by:
	bk = v << 12
	if 0 <= bk {
		goto bz
	}
	aX = 0
bA:
	ai = v << (uint(base.I64_extend_i32_u(1-aX)) % 64)
	aj = bj
	ab = cx
	ac = aX
bB:
	if ab <= ac {
		am = aj
		aY = ab
		goto H
	}
	ak = aj
	cA = ab
bC:
	al = ak - ai
	if al <= -1 {
		bn = ak
		goto I
	}
	if al != 0 {
		bn = al
		goto I
	}
	F = base.F64_mul(e, float64(0))
	goto e
bt:
	cQ = base.F64_mul(e, float64(0))
	goto bu
G:
	ai = v&4503599627370495 | 4503599627370496
	aj = bi
	ab = cw
	ac = aW
	goto bB
bv:
	bh = h&4503599627370495 | 4503599627370496
	if aW == 0 {
		bj = bh
		cx = Z
		goto by
	}
	bi = bh
	cw = Z
	goto G
bz:
	bl = bk
	cy = 0
bD:
	cz = cy + -1
	bm = bl << 1
	if -1 < bm {
		bl = bm
		cy = cz
		goto bD
	}
	aX = cz
	goto bA
H:
	an = am - ai
	if an <= -1 {
		G = am
		goto J
	}
	if an != 0 {
		G = an
		goto J
	}
	F = base.F64_mul(e, float64(0))
	goto e
bE:
	am = bo
	aY = ac
	goto H
I:
	bo = bn << 1
	cB = cA + -1
	if ac < cB {
		ak = bo
		cA = cB
		goto bC
	}
	goto bE
J:
	if 4503599627370495 < uint64(G) {
		ap = G
		ad = aY
		goto bF
	}
	ao = G
	cC = aY
bG:
	cD = cC + -1
	bp = ao << 1
	if uint64(ao) < 2251799813685248 {
		ao = bp
		cC = cD
		goto bG
	}
	ap = bp
	ad = cD
bF:
	if ad <= 0 {
		goto bH
	}
	bq = ap + -4503599627370496 | base.I64_extend_i32_u(ad)<<52
bI:
	F = base.F64_reinterpret_i64(bq | h&int64(-9223372036854775807-1))
	goto e
bH:
	bq = int64(uint64(ap) >> (uint(base.I64_extend_i32_u(1-ad)) % 64))
	goto bI
a1:
	cF = 0
	goto a2
aP:
	cH = -1
	goto aQ
aN:
	cJ = f
	goto aO
aK:
	cL = f
	goto aL
}
func Fn9615(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var a4, cU, cV, cW, cX, cY, cZ, c0, c1, c2, a5, c3, c4, c5, c6, a6 int64
	var c7, c8, a7, al, a8, c9, da, db, dc, a9, dd, de, df, dg, ba, dh int64
	var di, dj, dk, dl, dm, dn, do, dp, bb, dq, dr, bc, ds, dt, du, dv int64
	var bd, dw, dx, be, v, am, h, bf, bg, bh, bi, bj, bk, bl, bm, bn int64
	var bo, bp, an, ao, ap, aq, bq, br, ar, as, H, at, bs, au, bt int64
	var dy, b, av, dz, dA, dB, bu, bv, I, bw, bx, by, dC, i, w, dD int32
	var dE, dF, aw, dG, bz, ax, J, dH, dI, bA, dJ, dK, dL, dM, bB, bC int32
	var ay, K, dN, dO, dP, bD, dQ, j, x, dR, dS, dT, az, dU, bE, aA int32
	var L, dV, dW, bF, dX, dY, dZ, d0, N, bG, bH, aB, aC, bI, d1, bJ int32
	var c, aD, f, d2, bK, bL, k, bM, bN, O, bO, d3, l, y, d4, d5 int32
	var d6, aE, d7, bP, aF, P, d8, d9, bQ, ea, eb, ec, ed, bR, bS, aG int32
	var Q, ee, ef, eg, bT, eh, n, z, ei, ej, ek, aH, el, bU, aI, R int32
	var em, en, bV, eo, ep, eq, er, o, bW, A, aJ, bX, es, S, bY, et int32
	var bZ, T, b0, b1, b2, eu, p, B, ev, ew, ex, aK, ey, b3, aL, U int32
	var ez, eA, b4, eB, eC, eD, eE, b5, b6, aM, V, eF, eG, eH, b7, eI int32
	var q, C, eJ, eK, eL, aN, eM, b8, aO, W, eN, eO, b9, eP, eQ, eR int32
	var eS, X, ca, cb, aP, cc, aQ, eT, cd, ce, Y, cf, eU, Z, aa, D int32
	var cg, ch, E, aR, ci, cj, aS, ck, cl, cm, F, cn, aT, aU, aV, co int32
	var ab, aW, cp, cq, cr, ac, cs, ct, cu, cv, aX, ad, ae, cw, cx, aY int32
	var cy, cz, af, eV, cA, cB, ag, cC, ah, cD, cE, cF, cG, cH, eW, cI int32
	var ai, aj, cJ, cK, cL, aZ, cM, a0, a1, eX, cN, cO int32
	var eY, eZ, e0, g, cP, r, a2, s, cQ, cR, ak, t, d, u, e, cS float64
	var cT, G, a3 float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = dE, dJ, dM, dS, dX, d0, d5, ea, ed, ej, eo, er, ew, eB, eE, eK
	_, _ = eP, eS
	a4 = 0
	dy = m.G0
	b = dy - 64
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a4
	*(*int64)(unsafe.Add(a, uint32(l0))) = a4
	av = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if av == 7 {
		goto K
	}
	if av == 67 {
		goto f
	}
	if av != 0 {
		goto k
	}
	Fn10017(m, 42, 58944)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(c+o))) = aj
	cJ = 1
	cK = f << (uint(cJ) % 32)
	if cK < cJ {
		goto L
	}
	cL = 2147483647
	if uint32(aD) < uint32(cL) {
		goto M
	}
	aZ = cL
N:
	cM = c + 4
	a0 = ai
	a1 = aZ
O:
	eX = int32(*(*uint16)(unsafe.Add(a, uint32(cM+a1))))
	*(*uint16)(unsafe.Add(a, uint32(cM+a0))) = uint16(eX)
	cN = 2
	cO = a1 + cN
	if cO < aZ+cK {
		a0 = a0 + cN
		a1 = cO
		goto O
	}
L:
	m.G0 = b + 64
	return
l:
	ai = cI
	aj = base.I32_trunc_sat_f64_u(g)
	goto b
P:
	Fn10017(m, 42, 58944)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a7 = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	if a7 != 0 {
		a8 = a7
		goto Q
	}
	al = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = al
	*(*int64)(unsafe.Add(a, uint32(l3))) = al
	a8 = al
Q:
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	e0 = *(*float64)(unsafe.Add(a, uint32(l1)))
	aD = base.I32_trunc_sat_f64_u(e0)
	f = *(*int32)(unsafe.Add(a, uint32(c+aD)))
	c9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = da
	Fn9570(m, b+48, b+16)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	g = *(*float64)(unsafe.Add(a, uint32(b)+48))
	cP = base.F64_convert_i32_s(f)
	r = base.F64_sub(g, cP)
	if base.F64_gt(r, float64(-2.147483649e+09)) == 0 {
		goto m
	}
	if base.F64_lt(r, float64(2.147483648e+09)) == 0 {
		goto m
	}
	k = base.I32_trunc_sat_f64_s(r)
R:
	if 0 < k {
		goto S
	}
	a2 = cP
T:
	s = base.F64_add(base.F64_add(a2, a2), float64(6))
	if base.F64_gt(s, float64(-2.147483649e+09)) == 0 {
		goto n
	}
	if base.F64_lt(s, float64(2.147483648e+09)) == 0 {
		goto n
	}
	O = base.I32_trunc_sat_f64_s(s)
U:
	if uint32(O) < 8193 {
		goto V
	}
	bO = 67
	d3 = m.G0
	l = d3 - 32
	m.G0 = l
	y = O
o:
	d4 = *(*int32)(unsafe.Add(a, _consts[42]))
	if d4 != 0 {
		goto W
	}
	Fn10023(m)
	a = m.M
	goto o
k:
	cU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cU&4294967167 != 67 {
		goto X
	}
	cV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cW
Y:
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l1))) = c0
	dB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if dB != 195 {
		goto f
	}
	bu = *(*int32)(unsafe.Add(a, _consts[0]))
	eZ = *(*float64)(unsafe.Add(a, uint32(l1)))
	bv = bu + base.I32_trunc_sat_f64_u(eZ)
	I = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = I << 1
	bx = bw + 6
	if uint32(bx) < 8193 {
		goto Z
	}
	by = 67
	dC = m.G0
	i = dC - 32
	m.G0 = i
	w = bx
p:
	dD = *(*int32)(unsafe.Add(a, _consts[42]))
	if dD != 0 {
		goto aa
	}
	Fn10023(m)
	a = m.M
	goto p
K:
	eY = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(eY) == 0 {
		goto P
	}
	goto k
a:
	return
X:
	cX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cY
	Fn9072(m, b+48, b+32)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	goto Y
g:
	bG = bu + N
	*(*int32)(unsafe.Add(a, uint32(bG))) = I
	if I == 0 {
		goto ab
	}
	bH = 4
	aB = bG + bH
	aC = bv + bH
	bI = I
ac:
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	*(*uint16)(unsafe.Add(a, uint32(aB))) = uint16(d1)
	bJ = bI + -1
	if bJ != 0 {
		aB = aB + 2
		aC = aC + 1
		bI = bJ
		goto ac
	}
ab:
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_convert_i32_u(N)
	goto f
Z:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bw+13)>>3))+uint32(_consts[62]))))
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(bB<<1)+uint32(_consts[26]))))
	ay = bB * 12
	K = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[27])))
	dN = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[28])))
	if uint32(dN) <= uint32(K) {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[27]))) = K + bC
	dO = *(*int32)(unsafe.Add(a, _consts[29]))
	dP = 67
	*(*uint8)(unsafe.Add(a, uint32(dO+int32(uint32(K)>>4)))) = uint8(dP)
	N = K
	goto g
ae:
	N = bA
	goto g
af:
	dJ = 0
	dK = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(i+16))) = dK
	*(*int32)(unsafe.Add(a, uint32(i))) = w
	c4 = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = int64(uint64(c4) >> 20)
	dL = *(*int32)(unsafe.Add(a, _consts[45]))
	dM = Fn9991(m, dL, 33555012, i)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	m.G0 = i + 32
	goto ae
ag:
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[27]))) = J + bz
	dI = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*uint8)(unsafe.Add(a, uint32(dI+int32(uint32(J)>>4)))) = uint8(by)
	bA = J
	goto q
aa:
	dE = 0
	c1 = *(*int64)(unsafe.Add(a, _consts[65]))
	c2 = *(*int64)(unsafe.Add(a, _consts[66]))
	a5 = c1 + c2
	c3 = Fn10050(m)
	a = m.M
	if a5 < c3 {
		goto ah
	}
	*(*int64)(unsafe.Add(a, _consts[65])) = 0
	Fn10051(m, a5)
	a = m.M
ah:
	if !(uint32(w) < 8193) {
		dF = Fn10052(m, w, by)
		a = m.M
		bA = dF
		goto q
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(w+7)>>3))+uint32(_consts[62]))))
	dG = Fn10048(m, aw)
	a = m.M
	if dG == 0 {
		goto af
	}
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(aw<<1)+uint32(_consts[26]))))
	ax = aw * 12
	J = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[27])))
	dH = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[28])))
	if uint32(dH) <= uint32(J) {
		w = bz
		goto p
	}
	goto ag
ad:
	bD = 67
	dQ = m.G0
	j = dQ - 32
	m.G0 = j
	x = bC
r:
	dR = *(*int32)(unsafe.Add(a, _consts[42]))
	if dR != 0 {
		goto ai
	}
	Fn10023(m)
	a = m.M
	goto r
aj:
	N = bF
	goto g
ak:
	dX = 0
	dY = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(j+16))) = dY
	*(*int32)(unsafe.Add(a, uint32(j))) = x
	c8 = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = int64(uint64(c8) >> 20)
	dZ = *(*int32)(unsafe.Add(a, _consts[45]))
	d0 = Fn9991(m, dZ, 33555012, j)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	m.G0 = j + 32
	goto aj
al:
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[27]))) = L + bE
	dW = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*uint8)(unsafe.Add(a, uint32(dW+int32(uint32(L)>>4)))) = uint8(bD)
	bF = L
	goto s
ai:
	dS = 0
	c5 = *(*int64)(unsafe.Add(a, _consts[65]))
	c6 = *(*int64)(unsafe.Add(a, _consts[66]))
	a6 = c5 + c6
	c7 = Fn10050(m)
	a = m.M
	if a6 < c7 {
		goto am
	}
	*(*int64)(unsafe.Add(a, _consts[65])) = 0
	Fn10051(m, a6)
	a = m.M
am:
	if !(uint32(x) < 8193) {
		dT = Fn10052(m, x, bD)
		a = m.M
		bF = dT
		goto s
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(x+7)>>3))+uint32(_consts[62]))))
	dU = Fn10048(m, az)
	a = m.M
	if dU == 0 {
		goto ak
	}
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(az<<1)+uint32(_consts[26]))))
	aA = az * 12
	L = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[27])))
	dV = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[28])))
	if uint32(dV) <= uint32(L) {
		x = bE
		goto r
	}
	goto al
m:
	if base.F64_lt(r, float64(0)) != 0 {
		goto an
	}
	bK = 2147483647
ao:
	if base.F64_ne(r, r) != 0 {
		goto ap
	}
	bL = bK
aq:
	k = bL
	goto R
an:
	bK = -2147483648
	goto ao
ap:
	bL = 0
	goto aq
n:
	if base.F64_lt(s, float64(0)) != 0 {
		goto ar
	}
	bM = 2147483647
as:
	if base.F64_ne(s, s) != 0 {
		goto at
	}
	bN = bM
au:
	O = bN
	goto U
S:
	a2 = base.F64_convert_i32_s(k + f)
	goto T
ar:
	bM = -2147483648
	goto as
at:
	bN = 0
	goto au
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(o)
	bW = 2147483647
	if uint32(o) < uint32(bW) {
		goto av
	}
	A = bW
aw:
	if k < 1 {
		goto ax
	}
	if base.I32_wrap_i64(a8) != 0 {
		goto ay
	}
	aJ = A
	bX = k
az:
	es = 32
	*(*uint16)(unsafe.Add(a, uint32(c+4+aJ))) = uint16(es)
	S = aJ + 2
	bY = bX + -1
	if bY != 0 {
		aJ = S
		bX = bY
		goto az
	}
	if base.F64_gt(g, float64(-1)) == 0 {
		ah = S
		goto c
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		ah = S
		goto c
	}
	cI = S
	goto l
V:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(O+7)>>3))+uint32(_consts[62]))))
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(bR<<1)+uint32(_consts[26]))))
	aG = bR * 12
	Q = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[27])))
	ee = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[28])))
	if uint32(ee) <= uint32(Q) {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[27]))) = Q + bS
	ef = *(*int32)(unsafe.Add(a, _consts[29]))
	eg = 67
	*(*uint8)(unsafe.Add(a, uint32(ef+int32(uint32(Q)>>4)))) = uint8(eg)
	o = Q
	goto h
aB:
	o = bQ
	goto h
aC:
	ea = 0
	eb = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(l+16))) = eb
	*(*int32)(unsafe.Add(a, uint32(l))) = y
	de = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = int64(uint64(de) >> 20)
	ec = *(*int32)(unsafe.Add(a, _consts[45]))
	ed = Fn9991(m, ec, 33555012, l)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	m.G0 = l + 32
	goto aB
aD:
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[27]))) = P + bP
	d9 = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*uint8)(unsafe.Add(a, uint32(d9+int32(uint32(P)>>4)))) = uint8(bO)
	bQ = P
	goto t
W:
	d5 = 0
	db = *(*int64)(unsafe.Add(a, _consts[65]))
	dc = *(*int64)(unsafe.Add(a, _consts[66]))
	a9 = db + dc
	dd = Fn10050(m)
	a = m.M
	if a9 < dd {
		goto aE
	}
	*(*int64)(unsafe.Add(a, _consts[65])) = 0
	Fn10051(m, a9)
	a = m.M
aE:
	if !(uint32(y) < 8193) {
		d6 = Fn10052(m, y, bO)
		a = m.M
		bQ = d6
		goto t
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(y+7)>>3))+uint32(_consts[62]))))
	d7 = Fn10048(m, aE)
	a = m.M
	if d7 == 0 {
		goto aC
	}
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(aE<<1)+uint32(_consts[26]))))
	aF = aE * 12
	P = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[27])))
	d8 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[28])))
	if uint32(d8) <= uint32(P) {
		y = bP
		goto o
	}
	goto aD
aA:
	bT = 67
	eh = m.G0
	n = eh - 32
	m.G0 = n
	z = bS
u:
	ei = *(*int32)(unsafe.Add(a, _consts[42]))
	if ei != 0 {
		goto aF
	}
	Fn10023(m)
	a = m.M
	goto u
aG:
	o = bV
	goto h
aH:
	eo = 0
	ep = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(n+16))) = ep
	*(*int32)(unsafe.Add(a, uint32(n))) = z
	di = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = int64(uint64(di) >> 20)
	eq = *(*int32)(unsafe.Add(a, _consts[45]))
	er = Fn9991(m, eq, 33555012, n)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	m.G0 = n + 32
	goto aG
aI:
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[27]))) = R + bU
	en = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*uint8)(unsafe.Add(a, uint32(en+int32(uint32(R)>>4)))) = uint8(bT)
	bV = R
	goto v
aF:
	ej = 0
	df = *(*int64)(unsafe.Add(a, _consts[65]))
	dg = *(*int64)(unsafe.Add(a, _consts[66]))
	ba = df + dg
	dh = Fn10050(m)
	a = m.M
	if ba < dh {
		goto aJ
	}
	*(*int64)(unsafe.Add(a, _consts[65])) = 0
	Fn10051(m, ba)
	a = m.M
aJ:
	if !(uint32(z) < 8193) {
		ek = Fn10052(m, z, bT)
		a = m.M
		bV = ek
		goto v
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(z+7)>>3))+uint32(_consts[62]))))
	el = Fn10048(m, aH)
	a = m.M
	if el == 0 {
		goto aH
	}
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(aH<<1)+uint32(_consts[26]))))
	aI = aH * 12
	R = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[27])))
	em = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[28])))
	if uint32(em) <= uint32(R) {
		z = bU
		goto u
	}
	goto aI
av:
	A = o
	goto aw
ax:
	cG = 0
	if cG < f {
		goto aK
	}
	cH = cG
aL:
	ai = A
	aj = cH
	goto b
aM:
	cE = 0
	if cE < f {
		goto aN
	}
	cF = cE
aO:
	ai = A
	aj = cF
	goto b
c:
	if base.F64_gt(g, float64(0)) != 0 {
		goto aP
	}
	cD = 0
aQ:
	ai = ah
	aj = cD
	goto b
ay:
	dj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if dj&4294967167 != 67 {
		goto aR
	}
	dk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dl
aS:
	do = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l3))) = dp
	cQ = *(*float64)(unsafe.Add(a, uint32(l3)))
	bb = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	if bb != 195 {
		be = bb
		cR = cQ
		goto w
	}
	bZ = c + base.I32_trunc_sat_f64_u(cQ)
	T = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = T << 1
	b1 = b0 + 6
	if uint32(b1) < 8193 {
		goto aT
	}
	b2 = 67
	eu = m.G0
	p = eu - 32
	m.G0 = p
	B = b1
x:
	ev = *(*int32)(unsafe.Add(a, _consts[42]))
	if ev != 0 {
		goto aU
	}
	Fn10023(m)
	a = m.M
	goto x
aR:
	dm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = dn
	Fn9072(m, b+48, b)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	goto aS
w:
	ce = base.I32_trunc_sat_f64_u(cR)
	Y = c + ce
	cf = *(*int32)(unsafe.Add(a, uint32(Y)))
	if cf != -1 {
		F = cf
		goto y
	}
	ak = float64(0)
	eU = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(c+(eU-Z)+-4)))
	if aa < 0 {
		d = ak
		goto d
	}
	D = base.I32_wrap_i64(be)
	if 83 <= D {
		goto aV
	}
	E = 1
i:
	aR = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if -1 < aR {
		goto aW
	}
	if aa < Z {
		d = ak
		goto d
	}
	t = base.F64_floor(base.F64_div(base.F64_convert_i32_s(aa-Z), base.F64_convert_i32_u(E)))
	if base.F64_gt(t, float64(-2.147483649e+09)) == 0 {
		goto z
	}
	if base.F64_lt(t, float64(2.147483648e+09)) == 0 {
		goto z
	}
	aS = base.I32_trunc_sat_f64_s(t)
aX:
	if aS < 0 {
		d = ak
		goto d
	}
	ck = aS
aY:
	d = base.F64_convert_i32_u(ck)
d:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto A
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto A
	}
	F = base.I32_trunc_sat_f64_s(d)
y:
	if F < 1 {
		goto aM
	}
	u = base.F64_convert_i32_u(F)
	cn = 0
	aT = cn
	aU = A
	aV = cn
	e = float64(0)
aZ:
	if aV == 0 {
		goto B
	}
	if base.F64_ne(u, u) != 0 {
		goto B
	}
	a3 = base.F64_convert_i32_u(aT)
a0:
	eV = int32(*(*uint16)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(base.F64_add(base.F64_add(a3, a3), base.F64_convert_i32_u(ce))))+4)))
	*(*uint16)(unsafe.Add(a, uint32(c+4+aU))) = uint16(eV)
	cA = aT + 1
	if cA == F {
		goto a1
	}
	cB = cA
a2:
	ag = aU + 2
	cC = aV + 1
	if k != cC {
		aT = cB
		aU = ag
		aV = cC
		e = base.F64_add(e, float64(1))
		goto aZ
	}
	if base.F64_gt(g, float64(-1)) == 0 {
		ah = ag
		goto c
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		cI = ag
		goto l
	}
	ah = ag
	goto c
j:
	ca = c + X
	*(*int32)(unsafe.Add(a, uint32(ca))) = T
	if T == 0 {
		goto a3
	}
	cb = 4
	aP = bZ + cb
	cc = T
	aQ = ca + cb
a4:
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	*(*uint16)(unsafe.Add(a, uint32(aQ))) = uint16(eT)
	cd = cc + -1
	if cd != 0 {
		aP = aP + 1
		cc = cd
		aQ = aQ + 2
		goto a4
	}
a3:
	be = 67
	cR = base.F64_convert_i32_u(X)
	goto w
aT:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b0+13)>>3))+uint32(_consts[62]))))
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(b5<<1)+uint32(_consts[26]))))
	aM = b5 * 12
	V = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[27])))
	eF = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[28])))
	if uint32(eF) <= uint32(V) {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[27]))) = V + b6
	eG = *(*int32)(unsafe.Add(a, _consts[29]))
	eH = 67
	*(*uint8)(unsafe.Add(a, uint32(eG+int32(uint32(V)>>4)))) = uint8(eH)
	X = V
	goto j
a6:
	X = b4
	goto j
a7:
	eB = 0
	eC = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(p+16))) = eC
	*(*int32)(unsafe.Add(a, uint32(p))) = B
	dt = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = int64(uint64(dt) >> 20)
	eD = *(*int32)(unsafe.Add(a, _consts[45]))
	eE = Fn9991(m, eD, 33555012, p)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	m.G0 = p + 32
	goto a6
a8:
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[27]))) = U + b3
	eA = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*uint8)(unsafe.Add(a, uint32(eA+int32(uint32(U)>>4)))) = uint8(b2)
	b4 = U
	goto C
aU:
	ew = 0
	dq = *(*int64)(unsafe.Add(a, _consts[65]))
	dr = *(*int64)(unsafe.Add(a, _consts[66]))
	bc = dq + dr
	ds = Fn10050(m)
	a = m.M
	if bc < ds {
		goto a9
	}
	*(*int64)(unsafe.Add(a, _consts[65])) = 0
	Fn10051(m, bc)
	a = m.M
a9:
	if !(uint32(B) < 8193) {
		ex = Fn10052(m, B, b2)
		a = m.M
		b4 = ex
		goto C
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(B+7)>>3))+uint32(_consts[62]))))
	ey = Fn10048(m, aK)
	a = m.M
	if ey == 0 {
		goto a7
	}
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(aK<<1)+uint32(_consts[26]))))
	aL = aK * 12
	U = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[27])))
	ez = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[28])))
	if uint32(ez) <= uint32(U) {
		B = b3
		goto x
	}
	goto a8
a5:
	b7 = 67
	eI = m.G0
	q = eI - 32
	m.G0 = q
	C = b6
D:
	eJ = *(*int32)(unsafe.Add(a, _consts[42]))
	if eJ != 0 {
		goto ba
	}
	Fn10023(m)
	a = m.M
	goto D
bb:
	X = b9
	goto j
bc:
	eP = 0
	eQ = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(q+16))) = eQ
	*(*int32)(unsafe.Add(a, uint32(q))) = C
	dx = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = int64(uint64(dx) >> 20)
	eR = *(*int32)(unsafe.Add(a, _consts[45]))
	eS = Fn9991(m, eR, 33555012, q)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	m.G0 = q + 32
	goto bb
bd:
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[27]))) = W + b8
	eO = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*uint8)(unsafe.Add(a, uint32(eO+int32(uint32(W)>>4)))) = uint8(b7)
	b9 = W
	goto E
ba:
	eK = 0
	du = *(*int64)(unsafe.Add(a, _consts[65]))
	dv = *(*int64)(unsafe.Add(a, _consts[66]))
	bd = du + dv
	dw = Fn10050(m)
	a = m.M
	if bd < dw {
		goto be
	}
	*(*int64)(unsafe.Add(a, _consts[65])) = 0
	Fn10051(m, bd)
	a = m.M
be:
	if !(uint32(C) < 8193) {
		eL = Fn10052(m, C, b7)
		a = m.M
		b9 = eL
		goto E
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(C+7)>>3))+uint32(_consts[62]))))
	eM = Fn10048(m, aN)
	a = m.M
	if eM == 0 {
		goto bc
	}
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(aN<<1)+uint32(_consts[26]))))
	aO = aN * 12
	W = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[27])))
	eN = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[28])))
	if uint32(eN) <= uint32(W) {
		C = b8
		goto D
	}
	goto bd
aV:
	if !(85 <= uint32(D)) {
		E = 2
		goto i
	}
	if !(87 <= uint32(D)) {
		E = 4
		goto i
	}
	if D == 90 {
		goto bf
	}
	cg = 8
bg:
	if D == 89 {
		goto bh
	}
	ch = cg
bi:
	E = ch
	goto i
bf:
	cg = 4
	goto bg
bh:
	ch = 2
	goto bi
z:
	if base.F64_lt(t, float64(0)) != 0 {
		goto bj
	}
	ci = 2147483647
bk:
	if base.F64_ne(t, t) != 0 {
		goto bl
	}
	cj = ci
bm:
	aS = cj
	goto aX
aW:
	if aR*E+Z <= aa {
		ck = aR
		goto aY
	}
	d = ak
	goto d
bj:
	ci = -2147483648
	goto bk
bl:
	cj = 0
	goto bm
A:
	if base.F64_lt(d, float64(0)) != 0 {
		goto bn
	}
	cl = 2147483647
bo:
	if base.F64_ne(d, d) != 0 {
		goto bp
	}
	cm = cl
bq:
	F = cm
	goto y
bn:
	cl = -2147483648
	goto bo
bp:
	cm = 0
	goto bq
B:
	v = base.I64_reinterpret_f64(u)
	am = v << 1
	if am == 0 {
		goto F
	}
	if base.F64_ne(u, u) != 0 {
		goto F
	}
	h = base.I64_reinterpret_f64(e)
	co = 2047
	ab = base.I32_wrap_i64(int64(uint64(h)>>52)) & co
	if ab != co {
		goto br
	}
F:
	cS = base.F64_mul(e, u)
	G = base.F64_div(cS, cS)
e:
	a3 = G
	goto a0
br:
	bf = h << 1
	if uint64(am) < uint64(bf) {
		goto bs
	}
	if bf == am {
		goto bt
	}
	cT = e
bu:
	G = cT
	goto e
bs:
	aW = base.I32_wrap_i64(int64(uint64(v)>>52)) & 2047
	if ab != 0 {
		goto bv
	}
	cp = 0
	bg = h << 12
	if bg < 0 {
		ac = cp
		goto bw
	}
	bh = bg
	cq = cp
bx:
	cr = cq + -1
	bi = bh << 1
	if -1 < bi {
		bh = bi
		cq = cr
		goto bx
	}
	ac = cr
bw:
	bj = h << (uint(base.I64_extend_i32_u(1-ac)) % 64)
	if aW != 0 {
		bl = bj
		cs = ac
		goto G
	}
	bm = bj
	ct = ac
by:
	bn = v << 12
	if 0 <= bn {
		goto bz
	}
	aX = 0
bA:
	an = v << (uint(base.I64_extend_i32_u(1-aX)) % 64)
	ao = bm
	ad = ct
	ae = aX
bB:
	if ad <= ae {
		ar = ao
		aY = ad
		goto H
	}
	ap = ao
	cw = ad
bC:
	aq = ap - an
	if aq <= -1 {
		bq = ap
		goto I
	}
	if aq != 0 {
		bq = aq
		goto I
	}
	G = base.F64_mul(e, float64(0))
	goto e
bt:
	cT = base.F64_mul(e, float64(0))
	goto bu
G:
	an = v&4503599627370495 | 4503599627370496
	ao = bl
	ad = cs
	ae = aW
	goto bB
bv:
	bk = h&4503599627370495 | 4503599627370496
	if aW == 0 {
		bm = bk
		ct = ab
		goto by
	}
	bl = bk
	cs = ab
	goto G
bz:
	bo = bn
	cu = 0
bD:
	cv = cu + -1
	bp = bo << 1
	if -1 < bp {
		bo = bp
		cu = cv
		goto bD
	}
	aX = cv
	goto bA
H:
	as = ar - an
	if as <= -1 {
		H = ar
		goto J
	}
	if as != 0 {
		H = as
		goto J
	}
	G = base.F64_mul(e, float64(0))
	goto e
bE:
	ar = br
	aY = ae
	goto H
I:
	br = bq << 1
	cx = cw + -1
	if ae < cx {
		ap = br
		cw = cx
		goto bC
	}
	goto bE
J:
	if 4503599627370495 < uint64(H) {
		au = H
		af = aY
		goto bF
	}
	at = H
	cy = aY
bG:
	cz = cy + -1
	bs = at << 1
	if uint64(at) < 2251799813685248 {
		at = bs
		cy = cz
		goto bG
	}
	au = bs
	af = cz
bF:
	if af <= 0 {
		goto bH
	}
	bt = au + -4503599627370496 | base.I64_extend_i32_u(af)<<52
bI:
	G = base.F64_reinterpret_i64(bt | h&int64(-9223372036854775807-1))
	goto e
bH:
	bt = int64(uint64(au) >> (uint(base.I64_extend_i32_u(1-af)) % 64))
	goto bI
a1:
	cB = 0
	goto a2
aP:
	cD = -1
	goto aQ
aN:
	cF = f
	goto aO
aK:
	cH = f
	goto aL
M:
	aZ = aD
	goto N
}
func Fn9740(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var J, a, K, L, n, N, O, P, Q, R, S, T, U, o, p, q int32
	var c, r, h, V, W, X, s, Y, Z, aa, ab, ac, ad, ae, t, af int32
	var e, ag, ah, ai, aj, ak, al, u, am, an, ao, ap, v, aq, ar, w int64
	var i, as, x, y, at, au, av, aw, ax, f, z, ay, az, A, aA, aB int64
	var aC, d, aD, j, B, aE, aF, k, aG, aH, aI, aJ, aK, aL, aM, aN int64
	var aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, C, D, aZ, a0, a1 int64
	var a2, a3, a4, a5, a6, E, F, a7, a8, a9, ba, bb, bc int64
	var G, H, bd, be, bf, g, bg, bh, I, bi, l, bj float64
	_ = S
	J = m.G0
	a = J - 2608
	m.G0 = a
	if 33030144 <= uint32(a+544) {
		goto f
	}
	K = *(*int32)(unsafe.Add(b, _consts[3]))
	if uint32(K-(a+544)) < 131073 {
		goto f
	}
	Fn8678(m, a+544)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
f:
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = e
	ag = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = ah
	n = *(*int32)(unsafe.Add(b, _consts[0]))
o:
	ai = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = aj
	ak = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = al
	Fn9654(m, a+464, a+368, a+352)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(b, uint32(a)+472))
	if 1 < uint64(u+-1) {
		goto p
	}
	G = *(*float64)(unsafe.Add(b, uint32(a)+464))
	H = float64(0)
	if base.F64_gt(G, H)|base.F64_lt(G, H) == 1 {
		goto g
	}
h:
	v = 195
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = v
	aq = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = ar
	w = 4697520458801610752
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = v
	Fn9883(m, a+512, a+320, a+304)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = i
	as = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = as
	if i == 1 {
		goto q
	}
	if base.I32_wrap_i64(i) == 1 {
		goto i
	}
r:
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = 4611686018427387904
	y = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = y
	at = *(*int64)(unsafe.Add(b, uint32(a)+520))
	if at != y {
		goto s
	}
	be = *(*float64)(unsafe.Add(b, uint32(a)+512))
	if base.F64_ge(be, float64(2)) != 0 {
		goto j
	}
c:
	E = 0
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = E
	F = 1
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = F
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = F
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a))) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = ba
	Fn9874(m, a+2592, a+32, a+16, a)
	b = m.M
	af = m.ExcPending
	if af == 0 {
		bb = *(*int64)(unsafe.Add(b, uint32(a)+2600))
		*(*int64)(unsafe.Add(b, uint32(a)+536)) = bb
		bc = *(*int64)(unsafe.Add(b, uint32(a)+2592))
		*(*int64)(unsafe.Add(b, uint32(a)+528)) = bc
		goto o
	}
a:
	return
k:
	m.G0 = a + 2608
	return
g:
	ao = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(l0))) = ap
	goto k
p:
	if u == 0 {
		goto h
	}
	am = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = am
	an = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = an
	O = Fn10003(m, a+336)
	b = m.M
	if O == 0 {
		goto h
	}
	goto g
i:
	x = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = x
	*(*int64)(unsafe.Add(b, uint32(l0))) = x
	goto k
q:
	bd = *(*float64)(unsafe.Add(b, uint32(a)+496))
	if base.F64_ne(bd, float64(-1)) != 0 {
		goto r
	}
	goto i
j:
	f = *(*int64)(unsafe.Add(b, uint32(a)+520))
	S = base.B2i32(f&4294967295 != 4)
	if f&4294967295 != 4 {
		goto t
	}
	z = 1
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = z
	ay = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = az
	A = 4611686018427387904
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = z
	Fn9070(m, a+496, 1, a+240, a+224)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
u:
	p = *(*int32)(unsafe.Add(b, uint32(a)+536))
	if p != 72 {
		goto v
	}
	aC = *(*int64)(unsafe.Add(b, uint32(a)+504))
	if aC != 1 {
		goto d
	}
	g = *(*float64)(unsafe.Add(b, uint32(a)+496))
	if base.F64_gt(g, float64(-1)) == 0 {
		goto l
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto l
	}
	c = base.I32_trunc_sat_f64_u(g)
w:
	if 2147483646 < uint32(c) {
		goto m
	}
	if base.F64_ne(g, base.F64_convert_i32_u(c)) != 0 {
		goto m
	}
	bg = *(*float64)(unsafe.Add(b, uint32(a)+528))
	r = base.I32_trunc_sat_f64_u(bg)
	h = n + r
	V = *(*int32)(unsafe.Add(b, uint32(h)))
	if uint32(V) <= uint32(c) {
		goto b
	}
	W = *(*int32)(unsafe.Add(b, uint32(h)+8))
	if uint32(W) <= uint32(c) {
		goto b
	}
	X = *(*int32)(unsafe.Add(b, uint32(h)+4))
	d = *(*int64)(unsafe.Add(b, uint32(n+X+c<<3)))
	if d == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(d) {
		goto x
	}
	l = base.F64_reinterpret_i64(d)
	k = 1
n:
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = k
	*(*float64)(unsafe.Add(b, uint32(a)+480)) = l
e:
	aX = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = aY
	ac = Fn10129(m, a+96, 1110520, 1)
	b = m.M
	if ac == 0 {
		goto c
	}
	if f&4294967295 != 4 {
		goto y
	}
	C = 4611686018427387904
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = C
	D = 1
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = D
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = D
	Fn9070(m, a+2592, 1, a+64, a+48)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+2600))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+2592))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = a2
z:
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = a6
	goto c
s:
	au = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(a)+2592))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+2600))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = ax
	Q = Fn10149(m, a+288, a+272)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if 1 < uint32(Q) {
		goto c
	}
	goto j
t:
	if f == 1 {
		o = a + 512
		goto A
	}
	aA = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = aB
	Fn9067(m, a+2592, a+256)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	o = a + 2592
A:
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = 1
	bf = *(*float64)(unsafe.Add(b, uint32(o)))
	*(*float64)(unsafe.Add(b, uint32(a)+496)) = base.F64_add(bf, float64(-2))
	goto u
d:
	aR = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = aU
	Fn9878(m, a+2592, a+176, a+160)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(b, uint32(a)+2600))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(a)+2592))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = aW
	goto e
v:
	if p&-129 != 67 {
		goto d
	}
	aK = *(*int64)(unsafe.Add(b, uint32(a)+504))
	if aK != 1 {
		goto d
	}
	aL = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = aO
	Fn9060(m, a+2592, a+208, a+192)
	b = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(b, uint32(a)+2600))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+2592))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = aQ
	goto e
l:
	if base.F64_gt(g, float64(0)) != 0 {
		goto B
	}
	q = 0
C:
	c = q
	goto w
B:
	q = -1
	goto C
m:
	aG = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = aJ
	Fn9878(m, a+480, a+144, a+128)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto e
b:
	*(*float64)(unsafe.Add(b, uint32(a)+416)) = base.F64_convert_i32_u(r)
	B = 72
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = B
	aE = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = aE
	Fn9424(m, a+2592, a+112, c)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(b, uint32(a)+2600))
	bi = *(*float64)(unsafe.Add(b, uint32(a)+2592))
	l = bi
	k = aF
	goto n
x:
	if d&4398046511104 == 0 {
		goto D
	}
	s = a + 2592
	*(*int64)(unsafe.Add(b, uint32(s)+8)) = 4
	*(*float64)(unsafe.Add(b, uint32(s))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
	aD = *(*int64)(unsafe.Add(b, uint32(a)+2600))
	bh = *(*float64)(unsafe.Add(b, uint32(a)+2592))
	I = bh
	j = aD
E:
	if base.I32_wrap_i64(j) != 0 {
		l = I
		k = j
		goto n
	}
	goto b
D:
	I = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	j = int64(uint64(d)>>43) & 255
	goto E
y:
	if f == 1 {
		t = a + 512
		goto F
	}
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = a4
	Fn9067(m, a+2592, a+80)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	t = a + 2592
F:
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = 1
	bj = *(*float64)(unsafe.Add(b, uint32(t)))
	*(*float64)(unsafe.Add(b, uint32(a)+496)) = base.F64_add(bj, float64(-2))
	goto z
}
