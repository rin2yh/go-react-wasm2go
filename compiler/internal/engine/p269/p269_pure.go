package p269

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p268"
	"math"
	"unsafe"
)

func Fn180(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var B, b, C, D, j, f, d, h, E, k, F, G, H, I, J, K int32
	var L, N, g, l, n, O, P, Q, R, S, T, U, V, W, X, o int32
	var c, Y, p, Z, aa, ab int32
	var e, ac, ad, q, ae, af, ag, r, s, ah, ai, aj, ak, al, am, an int64
	var ao, t, i, ap, u, aq, ar, v, w, as, at, au, av, aw, ax, ay int64
	var az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, x, aL, aM, aN int64
	var y, z int64
	var aO, aP, aQ, aR, aS, aT, aU, aV, aW, A, aX float64
	B = m.G0
	b = B - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(C-(b+448)) < 131073 {
		goto b
	}
	Fn8678(m, b+448)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = e
	j = 2
	f = Fn10114(m, l1, j)
	a = m.M
	ac = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ad
	Fn9120(m, b+416, j)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	aO = *(*float64)(unsafe.Add(a, uint32(b)+416))
	h = d + base.I32_trunc_sat_f64_u(aO)
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4607182418800017408
	E = 1
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(E)
	k = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[1])))
	if k != 0 {
		goto c
	}
	F = Fn10115(m, 515528)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(F)
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = q
	ae = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ag
	Fn9394(m, b+336, b+272, 2312952, b+256)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
d:
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = r
	s = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = s
	ah = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = r
	aj = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ak
	Fn9304(m, b+336, b+240, b+224, b+208)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[2]))
	K = Fn10113(m, J+4544, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(K)
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L == I {
		goto e
	}
	al = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ao
	Fn9166(m, b+432, b+192, 515552, b+176, 4422696, 1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 37
	g = d + f
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(l)
	n = d + l
	t = int64(*(*uint8)(unsafe.Add(a, uint32(n)+3456)))
	aP = *(*float64)(unsafe.Add(a, uint32(n)+3448))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = aP
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = i
	ap = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ap
	Fn9881(m, b+384, b+160, b+144)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+384))
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = aQ
	u = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(u)
	if uint32(base.I32_wrap_i64(u)) < 3 {
		goto f
	}
	Fn10056(m, f)
	a = m.M
f:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ar
	Fn10157(m, b+336, b+128, 509208, 4422768)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = v
	as = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = at
	Fn10157(m, b+336, b+112, 200056, 4422840)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = av
	aR = *(*float64)(unsafe.Add(a, uint32(b)+336))
	aw = *(*int64)(unsafe.Add(a, uint32(b)+344))
	Fn10157(m, b+336, b+96, 200056, 4422912)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ay
	aS = *(*float64)(unsafe.Add(a, uint32(b)+336))
	az = *(*int64)(unsafe.Add(a, uint32(b)+344))
	Fn10157(m, b+336, b+80, 200056, 4422984)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aB
	aT = *(*float64)(unsafe.Add(a, uint32(b)+336))
	aC = *(*int64)(unsafe.Add(a, uint32(b)+344))
	Fn10157(m, b+336, b+64, 200056, 4423056)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	aU = *(*float64)(unsafe.Add(a, uint32(b)+336))
	aD = *(*int64)(unsafe.Add(a, uint32(b)+344))
	U = *(*int32)(unsafe.Add(a, _consts[2]))
	V = Fn10113(m, U+4540, f)
	a = m.M
	aE = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aF
	Fn10157(m, b+336, b+48, 200056, 4423560)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aH
	aV = *(*float64)(unsafe.Add(a, uint32(b)+336))
	aI = *(*int64)(unsafe.Add(a, uint32(b)+344))
	Fn10157(m, b+336, b+32, 200056, 4423632)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aW = *(*float64)(unsafe.Add(a, uint32(b)+336))
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+344))
	o = 8
	Fn9120(m, b+368, o)
	a = m.M
	A = *(*float64)(unsafe.Add(a, uint32(b)+368))
	c = d + base.I32_trunc_sat_f64_u(A)
	aX = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = aX
	aK = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*uint8)(unsafe.Add(a, uint32(c)+22)) = uint8(aI)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(aK)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(aw)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(az)
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(aC)
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(aD)
	Y = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+21)) = uint8(Y)
	*(*uint8)(unsafe.Add(a, uint32(c)+23)) = uint8(aJ)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = aR
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = aS
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = aT
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = aU
	*(*float64)(unsafe.Add(a, uint32(c)+64)) = base.F64_convert_i32_u(V)
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = aV
	*(*float64)(unsafe.Add(a, uint32(c)+80)) = aW
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[4])))
	if p != 0 {
		goto g
	}
	Z = Fn10115(m, 515928)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(Z)
	x = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	aL = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b))) = aN
	Fn9394(m, b+336, b+16, 2313168, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
h:
	y = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*uint8)(unsafe.Add(a, uint32(g)+32)) = uint8(y)
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = A
	if uint32(base.I32_wrap_i64(y)) < 3 {
		goto i
	}
	Fn10056(m, f)
	a = m.M
i:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	m.G0 = b + 2496
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(k)
	goto d
e:
	Fn10017(m, 42, 96824)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(p)
	goto h
}
func Fn463(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var x, b, y, z, A, B, C, D, E, F, G, H, I, J, K, d int32
	var L, N, O, P, Q, R, S, T, U, V int32
	var c, W, X, Y, Z, aa, ab, e, ac, ad, ae, af, f, g, ag, ah int64
	var ai, aj, h, i, ak, al, j, am, an, ao, ap, k, aq, ar, l, as int64
	var at, au, n, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH int64
	var aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, o int64
	var p, q, r, s, t, u, aX, v, w float64
	x = m.G0
	b = x - 2688
	m.G0 = b
	if 33030144 <= uint32(b+640) {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(y-(b+640)) < 131073 {
		goto f
	}
	Fn8678(m, b+640)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
f:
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
	W = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = X
	Fn10157(m, b+624, b+448, 97816, 3686568)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ab
	Fn9881(m, b+512, b+432, b+416)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if 1 < uint64(e+-1) {
		goto i
	}
	p = *(*float64)(unsafe.Add(a, uint32(b)+512))
	q = float64(0)
	if base.F64_gt(p, q)|base.F64_lt(p, q) != 1 {
		goto c
	}
b:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
	m.G0 = b + 2688
	return
a:
	return
c:
	ae = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = af
	Fn10157(m, b+496, b+384, 211104, 3686640)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = f
	g = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = f
	ag = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ah
	Fn9881(m, b+496, b+368, b+352)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aj
	Fn10157(m, b+496, b+336, 105664, 3686712)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = h
	i = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = h
	ak = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = al
	Fn9881(m, b+480, b+320, b+304)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if 1 < uint64(j+-1) {
		goto j
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+480))
	s = float64(0)
	if base.F64_gt(r, s)|base.F64_lt(r, s) == 1 {
		goto g
	}
	goto b
i:
	if e == 0 {
		goto c
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ad
	C = Fn10003(m, b+400)
	a = m.M
	if C != 0 {
		goto b
	}
	goto c
g:
	ao = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ap
	Fn10157(m, b+608, b+272, 429968, 3686784)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if 1 < uint64(k+-1) {
		goto k
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+608))
	u = float64(0)
	if base.F64_gt(t, u)|base.F64_lt(t, u) != 1 {
		goto d
	}
l:
	aR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aS
	Fn10157(m, b+592, b+240, 429968, 3687000)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aW
	Fn9881(m, b+496, b+224, b+208)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
j:
	if j == 0 {
		goto b
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = an
	H = Fn10003(m, b+288)
	a = m.M
	if H == 0 {
		goto b
	}
	goto g
d:
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	d = K + l1
	aX = *(*float64)(unsafe.Add(a, uint32(d)+168))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = aX
	l = int64(*(*uint8)(unsafe.Add(a, uint32(d)+176)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = l
	as = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = as
	Fn10157(m, b+560, b+192, 429968, 3686856)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+568))
	if N != 6 {
		goto m
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = au
	Fn8778(m, b+464, b+112)
	a = m.M
	n = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if 1 < uint64(n+-1) {
		goto n
	}
	v = *(*float64)(unsafe.Add(a, uint32(b)+464))
	w = float64(0)
	if base.F64_gt(v, w)|base.F64_lt(v, w) == 1 {
		goto e
	}
h:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aQ
	Fn9881(m, b+496, b+16, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
k:
	if k == 0 {
		goto d
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ar
	J = Fn10003(m, b+256)
	a = m.M
	if J != 0 {
		goto l
	}
	goto d
m:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aG
	Fn10157(m, b+528, b+176, 96720, 6212760)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aM
	Fn9870(m, b+496, b+160, b+144, b+128)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
e:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ay
	Fn10157(m, b+544, b+80, 96720, 3686928)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aE
	Fn9870(m, b+496, b+64, b+48, b+32)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
n:
	if n == 0 {
		goto h
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aw
	O = Fn10003(m, b+96)
	a = m.M
	if O == 0 {
		goto h
	}
	goto e
	goto e
}
func Fn667(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var W, b, X, Y, r, c, e, Z, f, n, aa, s, t, u, ab, ac int32
	var v, g, ad, h, o, ae, w, x, y, af, ag, ah, z, i, ai, j int32
	var p, aj, A, B, C, ak, al, D, k, am, l, q, an, E, F, G int32
	var ao, ap, aq, ar int32
	var d, as, at, au, av, H, I, aw, ax, ay, az, J, K, L, N, aA int64
	var aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, O, P, aM, aN, aO int64
	var aP, Q, R, S, T, aQ, aR, aS, aT, aU, aV, aW, aX, U, V, aY int64
	var aZ int64
	var a0, a1, a2, a3, a4, a5, a6, a7 float64
	W = m.G0
	b = W - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, _consts[3]))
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
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	a0 = *(*float64)(unsafe.Add(a, uint32(l2)))
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if as == 7 {
		goto h
	}
	e = r
i:
	if e == 0 {
		f = r
		goto j
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = Z
j:
	if f == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[5])))
	if int32(uint32(n)>>16) != f {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	s = c + aa
	t = n & 65535
	u = t << 3
	at = int64(*(*uint8)(unsafe.Add(a, uint32(s+t+u&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = at
	a1 = *(*float64)(unsafe.Add(a, uint32(s+u+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = a1
k:
	H = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = H
	ac = Fn10129(m, b+256, 127160, 4)
	a = m.M
	if ac == 0 {
		goto l
	}
	v = 0
	a2 = *(*float64)(unsafe.Add(a, uint32(l2)))
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aw == 7 {
		goto m
	}
	g = v
n:
	if g == 0 {
		h = v
		goto o
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = ad
o:
	if h == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[6])))
	if int32(uint32(o)>>16) != h {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	w = c + ae
	x = o & 65535
	y = x << 3
	ax = int64(*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ax
	a3 = *(*float64)(unsafe.Add(a, uint32(w+y+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = a3
p:
	J = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = K
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = L
	N = 4683747185878106112
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = J
	aA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aA
	Fn9870(m, b+368, b+224, b+208, b+192)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ah == 0 {
		goto q
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aF
	Fn10004(m, l0, b+176, b+160)
	a = m.M
b:
	m.G0 = b + 2496
	return
a:
	return
h:
	e = base.I32_trunc_sat_f64_u(a0)
	goto i
d:
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = av
	Fn9162(m, b+336, b+272, 130592, 4163496)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto k
l:
	z = 0
	a4 = *(*float64)(unsafe.Add(a, uint32(l2)))
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aI == 7 {
		goto r
	}
	i = z
s:
	if i == 0 {
		j = z
		goto t
	}
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = ai
t:
	if j == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[7])))
	if int32(uint32(p)>>16) != j {
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	A = c + aj
	B = p & 65535
	C = B << 3
	aJ = int64(*(*uint8)(unsafe.Add(a, uint32(A+B+C&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aJ
	a5 = *(*float64)(unsafe.Add(a, uint32(A+C+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = a5
u:
	O = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = O
	al = Fn10129(m, b+128, 131176, 5)
	a = m.M
	if al == 0 {
		goto v
	}
	D = 0
	a6 = *(*float64)(unsafe.Add(a, uint32(l2)))
	aM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aM == 7 {
		goto w
	}
	k = D
x:
	if k == 0 {
		l = D
		goto y
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = am
y:
	if l == 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[8])))
	if int32(uint32(q)>>16) != l {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	E = c + an
	F = q & 65535
	G = F << 3
	aN = int64(*(*uint8)(unsafe.Add(a, uint32(E+F+G&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aN
	a7 = *(*float64)(unsafe.Add(a, uint32(E+G+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = a7
z:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = R
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = S
	T = 4683474781872324608
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Q
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aQ
	Fn9870(m, b+352, b+96, b+80, b+64)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aq == 0 {
		goto A
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aV
	Fn10004(m, l0, b+48, b+32)
	a = m.M
	goto b
m:
	g = base.I32_trunc_sat_f64_u(a2)
	goto n
e:
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = az
	Fn9162(m, b+336, b+240, 455704, 4163568)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto p
q:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aH
	goto b
r:
	i = base.I32_trunc_sat_f64_u(a4)
	goto s
f:
	aK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aL
	Fn9162(m, b+336, b+144, 130592, 4163640)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto u
v:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ar == 0 {
		goto B
	}
	U = 7
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = U
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = U
	aY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aZ
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto b
w:
	k = base.I32_trunc_sat_f64_u(a6)
	goto x
g:
	aO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aP
	Fn9162(m, b+336, b+112, 455704, 4163712)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto z
A:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aX
	goto b
B:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
}
func Fn1090(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var K, b, L, N, O, P, Q, d, i, c, h, R, S, j, T, U int32
	var V, k, W, X, Y, l, Z, aa, ab, n, ac, ad, ae, o, af, ag int32
	var p, ah, ai, aj int32
	var e, q, ak, al, r, s, am, an, ao, ap, t, aq, ar, u, v, as int64
	var at, w, x, au, av, y, z, aw, ax, A, B, ay, az, C, D, E int64
	var aA, aB, F, G, aC, f, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM int64
	var aN, aO, aP, aQ int64
	var H, I, aR, aS, g, J, aT float64
	K = m.G0
	b = K - 2608
	m.G0 = b
	if 33030144 <= uint32(b+560) {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(L-(b+560)) < 131073 {
		goto f
	}
	Fn8678(m, b+560)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto d
	}
f:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = e
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(q+-1) {
		goto g
	}
	H = *(*float64)(unsafe.Add(a, uint32(l4)))
	I = float64(0)
	if base.F64_gt(H, I)|base.F64_lt(H, I) != 1 {
		goto e
	}
h:
	ao = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ap
	Fn10157(m, b+544, b+336, 97528, 2680512)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+552))
	if d|128 != 195 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	aR = *(*float64)(unsafe.Add(a, uint32(b)+544))
	c = i + base.I32_trunc_sat_f64_u(aR)
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	switch h + -16 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto a
	case 3:
		goto k
	default:
	}
	if h == 31 {
		goto l
	}
	if h != 26 {
		goto a
	}
	if d != 195 {
		goto m
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	j = R
n:
	if j != 84 {
		goto a
	}
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = t
	aq = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ar
	u = 4682170761081782272
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = t
	T = Fn10130(m, b+192, b+176)
	a = m.M
	if T != 0 {
		goto b
	}
a:
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ag == 0 {
		goto o
	}
	D = 2
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = D
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = D
	aA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aB
	Fn10004(m, l0, b+48, b+32)
	a = m.M
c:
	m.G0 = b + 2608
	return
d:
	return
e:
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if P == 0 {
		goto p
	}
	r = 2
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = r
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	am = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = am
	an = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = an
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto c
g:
	if q == 0 {
		goto e
	}
	ak = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = al
	O = Fn10003(m, b+352)
	a = m.M
	if O != 0 {
		goto h
	}
	goto e
p:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
b:
	F = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(F == 0) == 0 {
		goto q
	}
	g = float64(1)
r:
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = g
	J = float64(0)
	if base.F64_gt(g, J)|base.F64_lt(g, J) != 0 {
		goto s
	}
	p = i + l1
	aT = *(*float64)(unsafe.Add(a, uint32(p)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = aT
	G = int64(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = G
	aC = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aC
	Fn10157(m, b+512, b+160, 6328, 2680584)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto d
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	aD = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aI
	Fn9876(m, b+384, b+144, b+128, b+112, b+96)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto d
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aK
s:
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aj == 0 {
		goto t
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aO
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto c
i:
	if d != 195 {
		goto u
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	o = ad
v:
	if o != 84 {
		goto a
	}
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = B
	ay = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = az
	C = 4682221338616659968
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = B
	af = Fn10130(m, b+320, b+304)
	a = m.M
	if af != 0 {
		goto b
	}
	goto a
j:
	if d != 195 {
		goto w
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	n = aa
x:
	if n != 84 {
		goto a
	}
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = z
	aw = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ax
	A = 4682248276651540480
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = z
	ac = Fn10130(m, b+288, b+272)
	a = m.M
	if ac == 0 {
		goto a
	}
	goto b
k:
	if d != 195 {
		goto y
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	l = X
z:
	if l != 84 {
		goto a
	}
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = x
	au = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = av
	y = 4682280162488745984
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = x
	Z = Fn10130(m, b+256, b+240)
	a = m.M
	if Z != 0 {
		goto b
	}
	goto a
l:
	if d != 195 {
		goto A
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	k = U
B:
	if k != 84 {
		goto a
	}
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = v
	as = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = at
	w = 4682179007418990592
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = v
	W = Fn10130(m, b+224, b+208)
	a = m.M
	if W != 0 {
		goto b
	}
	goto a
m:
	S = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	j = S
	goto n
A:
	V = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	k = V
	goto B
y:
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	l = Y
	goto z
w:
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	n = ab
	goto x
u:
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	o = ae
	goto v
o:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
q:
	aS = *(*float64)(unsafe.Add(a, uint32(l5)))
	g = base.F64_convert_i32_u(base.B2i32(F == 7) & base.B2i32(base.I32_trunc_sat_f64_u(aS) == 0))
	goto r
t:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aQ
	goto c
}
func Fn1852(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var V, b, W, X, t, c, e, Y, f, n, Z, u, v, w, aa, ab int32
	var x, g, ac, h, o, ad, y, z, A, ae, af, ag, ah, B, i, ai int32
	var j, p, aj, C, D, E, ak, al, am, an, F, k, ao, l, q, ap int32
	var G, H, I, aq, ar, as int32
	var d, at, au, av, aw, J, K, ax, ay, az, aA, aB, aC, L, N, aD int64
	var aE, O, P, aF, aG, Q, aH, aI, aJ, aK, aL, aM, aN, aO, R, S int64
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, r, s, aZ, a0, a1, a2 int64
	var a3, a4 int64
	var a5, a6, a7, a8, T, U, a9, ba, bb, bc float64
	V = m.G0
	b = V - 2480
	m.G0 = b
	if 33030144 <= uint32(b+432) {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(W-(b+432)) < 131073 {
		goto c
	}
	Fn8678(m, b+432)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	t = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	a5 = *(*float64)(unsafe.Add(a, uint32(l1)))
	at = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if at == 7 {
		goto j
	}
	e = t
k:
	if e == 0 {
		f = t
		goto l
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = Y
l:
	if f == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[9])))
	if int32(uint32(n)>>16) != f {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	u = c + Z
	v = n & 65535
	w = v << 3
	au = int64(*(*uint8)(unsafe.Add(a, uint32(u+v+w&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = au
	a6 = *(*float64)(unsafe.Add(a, uint32(u+w+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = a6
m:
	J = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = J
	ax = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ay
	Fn9881(m, b+416, b+272, b+256)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	x = 0
	a7 = *(*float64)(unsafe.Add(a, uint32(l1)))
	az = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if az == 7 {
		goto n
	}
	g = x
o:
	if g == 0 {
		h = x
		goto p
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = ac
p:
	if h == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[10])))
	if int32(uint32(o)>>16) != h {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	y = c + ad
	z = o & 65535
	A = z << 3
	aA = int64(*(*uint8)(unsafe.Add(a, uint32(y+z+A&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aA
	a8 = *(*float64)(unsafe.Add(a, uint32(y+A+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = a8
q:
	L = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = L
	aD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aE
	Fn9881(m, b+384, b+224, b+208)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	O = 1
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = O
	P = 4624070917402656768
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = P
	aF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = O
	Fn9906(m, b+320, b+192, b+176)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if 1 < uint64(Q+-1) {
		goto r
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+320))
	U = float64(0)
	if base.F64_gt(T, U)|base.F64_lt(T, U) == 1 {
		goto f
	}
b:
	F = 0
	bb = *(*float64)(unsafe.Add(a, uint32(l1)))
	aV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aV == 7 {
		goto s
	}
	k = F
t:
	if k == 0 {
		l = F
		goto u
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = ao
u:
	if l == 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[11])))
	if int32(uint32(q)>>16) != l {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	G = c + ap
	H = q & 65535
	I = H << 3
	aW = int64(*(*uint8)(unsafe.Add(a, uint32(G+H+I&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aW
	bc = *(*float64)(unsafe.Add(a, uint32(G+I+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = bc
h:
	r = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b))) = a4
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	ar = m.ExcPending
	if ar == 0 {
		m.G0 = b + 2480
		return
	}
a:
	return
j:
	e = base.I32_trunc_sat_f64_u(a5)
	goto k
d:
	av = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aw
	Fn9162(m, b+336, b+288, 244960, 3179832)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto m
n:
	g = base.I32_trunc_sat_f64_u(a7)
	goto o
e:
	aB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aC
	Fn9162(m, b+336, b+240, 278232, 3179904)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto q
v:
	Fn10017(m, 42, 96824)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aK
	B = 0
	a9 = *(*float64)(unsafe.Add(a, uint32(l1)))
	aL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aL == 7 {
		goto w
	}
	i = B
x:
	if i == 0 {
		j = B
		goto y
	}
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = ai
y:
	if j == 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[12])))
	if int32(uint32(p)>>16) != j {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	C = c + aj
	D = p & 65535
	E = D << 3
	aM = int64(*(*uint8)(unsafe.Add(a, uint32(C+D+E&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aM
	ba = *(*float64)(unsafe.Add(a, uint32(C+E+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = ba
z:
	R = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = R
	aP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aQ
	Fn9881(m, b+352, b+128, b+112)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+408))
	if am == 0 {
		goto v
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aU
	Fn9166(m, b+336, b+96, 127912, b+80, 3180048, 1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
r:
	if Q == 0 {
		goto b
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aI
	ah = Fn10003(m, b+160)
	a = m.M
	if ah == 0 {
		goto b
	}
	goto f
w:
	i = base.I32_trunc_sat_f64_u(a9)
	goto x
i:
	aN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aO
	Fn9162(m, b+336, b+144, 277704, 3179976)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto z
s:
	k = base.I32_trunc_sat_f64_u(bb)
	goto t
g:
	aX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aY
	Fn9162(m, b+336, b+64, 278256, 3180120)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn2067(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var F, b, G, H, I, J, K, L, N, O, P, d, Q, R, S, T int32
	var U, V, W, X, Y, Z, aa, ab, ac, ad, ae int32
	var e, k, af, ag, ah, ai, aj, ak, f, al, am, an, g, ao, ap, l int64
	var aq, ar, as, at, n, au, av, o, aw, ax, ay, az, aA, aB, aC, aD int64
	var aE, p, aF, aG, aH, aI, aJ, aK, q, aL, aM, aN, aO, aP, aQ, r int64
	var aR, aS, aT, s, aU, aV, t, aW, aX int64
	var aY, aZ, h, i, u, v, a0, j, w, x, y, z, A, a1, B, C float64
	var D, E, c float64
	F = m.G0
	b = F - 2432
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto j
	}
	G = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(G-(b+368)) < 131073 {
		goto j
	}
	Fn8678(m, b+368)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
j:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = e
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if k == e {
		goto k
	}
	if k != 7 {
		goto o
	}
	aY = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(aY) == 0 {
		goto k
	}
o:
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ag
	Fn10157(m, b+336, b+304, 97528, 3572376)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ak
	Fn10157(m, b+2416, b+288, 207456, 3572448)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f
	al = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = al
	if f == 0 {
		goto d
	}
	if f != 7 {
		goto p
	}
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+336))
	if base.I32_trunc_sat_f64_u(aZ) == 0 {
		goto d
	}
p:
	am = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = an
	Fn10157(m, b+2416, b+272, 244688, 3572520)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	g = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = h
	if 1 < uint64(g+-1) {
		goto q
	}
	i = float64(0)
	if base.F64_gt(h, i)|base.F64_lt(h, i) != 1 {
		goto d
	}
	c = i
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	m.G0 = b + 2432
	return
a:
	return
b:
	c = float64(1)
	goto c
e:
	c = float64(0)
	goto c
f:
	aB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aE
	Fn2068(m, b+2416, b+160, b+144)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	if 1 < uint64(p+-1) {
		goto r
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	y = float64(0)
	if base.F64_gt(x, y)|base.F64_lt(x, y) != 1 {
		goto g
	}
	goto b
h:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ay
	w = float64(1)
	S = Fn10129(m, b+192, 102240, 13)
	a = m.M
	if S != 0 {
		c = w
		goto c
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aA
	T = Fn10129(m, b+176, 98672, 14)
	a = m.M
	if T != 0 {
		c = w
		goto c
	}
	goto f
l:
	Fn10017(m, 42, 96968)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn10017(m, 42, 96968)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	l = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(l+-1) {
		goto s
	}
	u = *(*float64)(unsafe.Add(a, uint32(l3)))
	v = float64(0)
	if base.F64_gt(u, v)|base.F64_lt(u, v) == 1 {
		goto m
	}
	goto h
q:
	if g == 0 {
		goto d
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ap
	L = Fn10003(m, b+256)
	a = m.M
	if L != 0 {
		goto e
	}
	goto d
m:
	as = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = at
	O = Fn10129(m, b+224, 137248, 7)
	a = m.M
	if O == 0 {
		goto f
	}
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if n == 0 {
		goto l
	}
	if n != 7 {
		goto t
	}
	a0 = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(a0) == 0 {
		goto l
	}
t:
	au = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = av
	Fn10157(m, b+2416, b+208, 3152, 3572592)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = o
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aw
	j = float64(1)
	d = base.I32_wrap_i64(o)
	if d == 2 {
		c = j
		goto c
	}
	if d == 67 {
		c = j
		goto c
	}
	if d == 195 {
		c = j
		goto c
	}
	goto f
s:
	if l == 0 {
		goto h
	}
	aq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ar
	N = Fn10003(m, b+240)
	a = m.M
	if N == 0 {
		goto h
	}
	goto m
g:
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aK
	Fn2069(m, b+2416, b, b+112, b+96)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	if 1 < uint64(q+-1) {
		goto u
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) == 1 {
		goto b
	}
n:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aO
	Y = Fn10129(m, b+64, 101768, 15)
	a = m.M
	if Y == 0 {
		goto i
	}
	aP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aQ
	Fn10157(m, b+2416, b+48, 127112, 3573168)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = r
	aR = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aR
	if base.I32_wrap_i64(r) != 72 {
		goto v
	}
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+336))
	ab = *(*int32)(unsafe.Add(a, uint32(aa+base.I32_trunc_sat_f64_u(a1))))
	C = base.F64_convert_i32_u(ab)
w:
	if base.F64_eq(C, float64(0)) != 0 {
		goto b
	}
i:
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aV
	Fn2070(m, b+320, l1, b+16)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if 1 < uint64(t+-1) {
		goto x
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+320))
	E = float64(0)
	if base.F64_gt(D, E)|base.F64_lt(D, E) == 1 {
		goto b
	}
	goto e
r:
	if p == 0 {
		goto g
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aG
	V = Fn10003(m, b+128)
	a = m.M
	if V != 0 {
		goto b
	}
	goto g
u:
	if q == 0 {
		goto n
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aM
	X = Fn10003(m, b+80)
	a = m.M
	if X != 0 {
		goto b
	}
	goto n
y:
	if base.I32_wrap_i64(s) != 1 {
		goto i
	}
	if base.I32_trunc_sat_f64_u(B) == 0 {
		goto b
	}
	goto i
v:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aT
	Fn9872(m, b+2416, b+32)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	s = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	if s != 1 {
		goto y
	}
	C = B
	goto w
x:
	if t == 0 {
		goto e
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b))) = aX
	ae = Fn10003(m, b)
	a = m.M
	if ae != 0 {
		goto b
	}
	goto e
	goto e
}
func Fn2286(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var G, b, H, I, c, e, d, f, g, J, K, L, N, h, O, P int32
	var Q, i, j, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai int32
	var k, l, n, aj, o, p, ak, al, am, an, ao, ap, aq, ar, as, at int64
	var au, av, aw, ax, ay, q, r, s, t, u, v, w, az, aA, aB, aC int64
	var aD, aE, aF, aG, aH, x, aI, y, aJ, aK, z, aL, aM, A, aN, B int64
	var C, aO, aP, aQ, aR, aS, aT, D, E, aU, aV, aW, aX, F int64
	var aY, aZ, a0 float64
	G = m.G0
	b = G - 2560
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(H-(b+512)) < 131073 {
		goto b
	}
	Fn8678(m, b+512)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = k
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	e = Fn10114(m, l1, 1)
	a = m.M
	d = c + e
	aY = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = aY
	l = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(l)
	if uint32(base.I32_wrap_i64(l)) < 3 {
		goto c
	}
	Fn10056(m, e)
	a = m.M
c:
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 37
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(f)
	g = c + f
	n = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[13]))))
	aZ = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[14])))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = n
	aj = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aj
	Fn10157(m, b+464, b+352, 127168, 5585280)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = o
	ak = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ap
	Fn9876(m, b+432, b+336, b+320, b+304, b+288)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ar
	Fn10157(m, b+496, b+272, 721928, 5585352)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	h = c + N
	as = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[15]))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = as
	a0 = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[16])))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = a0
	O = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if O == 0 {
		goto d
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aw
	Fn9166(m, b+448, b+256, 137896, b+240, 5585424, 1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ay
	Fn10157(m, b+432, b+224, 721928, 5585496)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = q
	i = Fn10106(m, 0, 2)
	a = m.M
	j = c + i
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = -2251799813685248
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	s = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = s
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(i)
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = u
	v = 6
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = v
	w = 7
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = t
	az = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = az
	Fn8869(m, b+432, b+208, b+192, b+176)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aB
	S = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if S == 0 {
		goto e
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aF
	Fn9166(m, b+432, b+160, 473728, b+144, 5585568, 1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aH
	Fn10157(m, b+432, b+128, 721928, 5585640)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = x
	aI = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aI
	if base.I32_wrap_i64(x) == 0 {
		goto f
	}
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = y
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aK
	z = 4683538553546735616
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = y
	Fn9166(m, b+480, b+112, 740440, b+96, 5585712, 1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aM
	Fn10157(m, b+432, b+80, 721928, 5585784)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = A
	aN = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aN
	if base.I32_wrap_i64(A) == 0 {
		goto g
	}
	B = 4683538553546735616
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = B
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = C
	aO = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = C
	Fn9166(m, b+432, b+64, 740456, b+48, 5585856, 1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aT
	Fn10157(m, b+432, b+32, 721928, 5585928)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = D
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[2]))
	ab = Fn10113(m, aa+6222, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(ab)
	ac = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if ac == Z {
		goto h
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b))) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aX
	Fn9166(m, b+432, b+16, 244040, b, 5586288, 1)
	a = m.M
	ad = m.ExcPending
	if ad == 0 {
		F = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
		*(*int64)(unsafe.Add(a, uint32(l0))) = F
		m.G0 = b + 2560
		return
	}
a:
	return
h:
	Fn10017(m, 42, 96824)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn10017(m, 42, 96824)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn10017(m, 42, 96824)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn10017(m, 42, 96824)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn10017(m, 42, 96824)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2427(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var O, b, P, Q, n, k, o, e, f, p, R, S, T, U, l, q int32
	var r, V, W, X, Y, Z, aa, ab, d, g, ac, c, s, ad, ae, af int32
	var ag, ah, t, u, ai, aj, ak, al, am, an, ao, ap, aq, ar int32
	var h, v, as, at, au, w, x, av, aw, ax, ay, y, az, i, aA, aB int64
	var aC, aD, z, j, aE, A, B, aF, C, aG, aH, aI, aJ, aK, D, aL int64
	var aM, aN, aO, aP, aQ, E, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int64
	var F, G, a1, a2, a3, a4, a5, a6, a7, a8, H int64
	var a9, ba, bb, I, bc, J, K, L, N float64
	O = m.G0
	b = O - 2624
	m.G0 = b
	if 33030144 <= uint32(b+576) {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(P-(b+576)) < 131073 {
		goto d
	}
	Fn8678(m, b+576)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
d:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = h
	n = 1
	k = Fn10114(m, l1, n)
	a = m.M
	o = 2
	Fn9120(m, b+544, o)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+544))
	f = e + base.I32_trunc_sat_f64_u(a9)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(o)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(n)
	p = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[17])))
	if p != 0 {
		goto h
	}
	R = Fn10115(m, 510240)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(R)
	v = 72
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = v
	as = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = au
	Fn9394(m, b+560, b+368, 2309568, b+352)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
i:
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = w
	x = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = x
	av = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = w
	ax = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ay
	Fn9304(m, b+560, b+336, b+320, b+304)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = y
	az = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = az
	if base.I32_wrap_i64(y) == 0 {
		goto j
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = i
	aA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = i
	Fn9166(m, b+464, b+288, 6328, b+272, 4393320, 1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 37
	l = e + k
	q = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(q)
	r = e + q
	z = int64(*(*uint8)(unsafe.Add(a, uint32(r)+3424)))
	ba = *(*float64)(unsafe.Add(a, uint32(r)+3416))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = z
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = z
	aE = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	Fn9881(m, b+464, b+256, b+240)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	bb = *(*float64)(unsafe.Add(a, uint32(b)+464))
	A = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(A)
	*(*float64)(unsafe.Add(a, uint32(l)+8)) = bb
	if uint32(base.I32_wrap_i64(A)) < 3 {
		goto k
	}
	Fn10056(m, k)
	a = m.M
k:
	W = *(*int32)(unsafe.Add(a, _consts[2]))
	X = Fn10113(m, W+4428, k)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(X)
	B = 6
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = B
	aF = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aF
	Fn10157(m, b+560, b+224, 376, 4393608)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, _consts[18]))
	if Z != 0 {
		I = float64(87784)
		goto l
	}
	aa = Fn9337(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	I = base.F64_convert_i32_u(aa)
l:
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = I
	C = 6
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = C
	aG = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aG
	d = b + 416
	g = b + 208
	ac = m.G0
	c = ac - 48
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if s == 6 {
		goto m
	}
	if s != 33 {
		goto n
	}
	aH = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aI
	Fn8721(m, c+32, c+16)
	a = m.M
	aJ = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = aK
	Fn8779(m, d, c)
	a = m.M
e:
	m.G0 = c + 48
	D = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if 1 < uint64(D+-1) {
		goto o
	}
	J = *(*float64)(unsafe.Add(a, uint32(b)+416))
	K = float64(0)
	if base.F64_gt(J, K)|base.F64_lt(J, K) == 1 {
		goto f
	}
g:
	Fn10017(m, 42, 243928)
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
h:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(p)
	goto i
b:
	Fn10017(m, 42, 243984)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn10017(m, 42, 96824)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn10017(m, 42, 96824)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 2
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	bc = *(*float64)(unsafe.Add(a, uint32(g)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad+base.I32_trunc_sat_f64_u(bc))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+uint32(_consts[19]))))
	*(*float64)(unsafe.Add(a, uint32(d))) = base.F64_convert_i32_u(int32(uint32(af)>>4) & 1)
	goto e
n:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	goto e
f:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aO
	Fn10157(m, b+512, b+176, 376, 4393680)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aQ
	t = b + 400
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 2
	u = *(*int32)(unsafe.Add(a, uint32(b+160)+8))
	*(*float64)(unsafe.Add(a, uint32(t))) = base.F64_convert_i32_u(base.B2i32(5 < u) & base.B2i32(u&-129 != 67))
	E = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if 1 < uint64(E+-1) {
		goto q
	}
	L = *(*float64)(unsafe.Add(a, uint32(b)+400))
	N = float64(0)
	if base.F64_gt(L, N)|base.F64_lt(L, N) == 1 {
		goto c
	}
	goto b
o:
	if D == 0 {
		goto g
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aM
	ag = Fn10003(m, b+192)
	a = m.M
	if ag == 0 {
		goto g
	}
	goto f
c:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aW
	Fn9306(m, b+464, b+128, b+112)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a0
	Fn9306(m, b+464, b+96, b+80)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	F = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = F
	G = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = G
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a4
	Fn9136(m, b+464, b+64, b+48, b+32, 0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if am == 0 {
		goto p
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b))) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a8
	Fn9166(m, b+464, b+16, 6328, b, 4393752, 1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	H = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
	m.G0 = b + 2624
	return
q:
	if E == 0 {
		goto b
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aS
	ai = Fn10003(m, b+144)
	a = m.M
	if ai == 0 {
		goto b
	}
	goto c
	goto c
}
func Fn2715(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var L, b, N, O, P, g, f, h, k, Q, c, p, R, S, T, U int32
	var V, W, X, i, l, Y, d, q, Z, aa, ab, ac, r, ad, ae, af int32
	var j, n, ag, e, s, ah, ai, aj, ak, t, al, am, an, ao, ap, aq int32
	var ar, as int32
	var o, u, at, au, av, aw, ax, ay, v, az, aA, aB, aC, aD, aE, aF int64
	var aG, aH, aI, aJ, aK, aL, aM, w, aN, aO, aP, aQ, aR, aS, x, aT int64
	var aU, aV, aW, aX, aY, y, z, aZ, a0, a1, a2, a3, a4, a5, a6, A int64
	var a7, a8, a9, ba, bb, bc, B, bd, be, bf, bg, bh, bi, C, D, bj int64
	var bk, bl, bm, bn, bo, bp, bq, E int64
	var br, bs, F, G, bt, bu, H, I, bv, bw, J, K, bx float64
	L = m.G0
	b = L - 2560
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(N-(b+512)) < 131073 {
		goto c
	}
	Fn8678(m, b+512)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
c:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = o
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	g = Fn10114(m, l1, 4)
	a = m.M
	f = P + g
	br = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(f)+56)) = br
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+64)) = uint8(u)
	if uint32(base.I32_wrap_i64(u)) < 3 {
		goto l
	}
	Fn10056(m, g)
	a = m.M
l:
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = au
	h = b + 464
	k = b + 376
	Q = m.G0
	c = Q - 48
	m.G0 = c
	p = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if p == 6 {
		goto m
	}
	if p != 33 {
		goto n
	}
	av = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aw
	Fn8721(m, c+32, c+16)
	a = m.M
	ax = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = ay
	Fn8779(m, h, c)
	a = m.M
d:
	m.G0 = c + 48
	v = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if 1 < uint64(v+-1) {
		goto o
	}
	F = *(*float64)(unsafe.Add(a, uint32(b)+464))
	G = float64(0)
	if base.F64_gt(F, G)|base.F64_lt(F, G) == 1 {
		goto e
	}
f:
	Fn10017(m, 42, 243456)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
m:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	bs = *(*float64)(unsafe.Add(a, uint32(k)))
	S = *(*int32)(unsafe.Add(a, uint32(R+base.I32_trunc_sat_f64_u(bs))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[19]))))
	*(*float64)(unsafe.Add(a, uint32(h))) = base.F64_convert_i32_u(int32(uint32(T)>>4) & 1)
	goto d
n:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	goto d
e:
	Fn9120(m, b+496, 4)
	a = m.M
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aC
	Fn10157(m, b+480, b+344, 376, 4341264)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aG
	Fn9306(m, b+448, b+328, b+312)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = -2251799813685248
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aM
	Fn9895(m, b+448, b+296, b+280, b+264, 0, b+440)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	bt = *(*float64)(unsafe.Add(a, uint32(b)+448))
	w = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*uint8)(unsafe.Add(a, uint32(f)+32)) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = bt
	if uint32(base.I32_wrap_i64(w)) < 3 {
		goto p
	}
	Fn10056(m, g)
	a = m.M
p:
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aO
	i = b + 424
	l = b + 248
	Y = m.G0
	d = Y - 48
	m.G0 = d
	q = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if q == 6 {
		goto q
	}
	if q != 33 {
		goto r
	}
	aP = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aQ
	Fn8721(m, d+32, d+16)
	a = m.M
	aR = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = aS
	Fn8779(m, i, d)
	a = m.M
g:
	m.G0 = d + 48
	x = *(*int64)(unsafe.Add(a, uint32(b)+432))
	if 1 < uint64(x+-1) {
		goto s
	}
	H = *(*float64)(unsafe.Add(a, uint32(b)+424))
	I = float64(0)
	if base.F64_gt(H, I)|base.F64_lt(H, I) == 1 {
		goto h
	}
i:
	Fn10017(m, 42, 243456)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	if v == 0 {
		goto f
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aA
	U = Fn10003(m, b+360)
	a = m.M
	if U == 0 {
		goto f
	}
	goto e
q:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	bu = *(*float64)(unsafe.Add(a, uint32(l)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+base.I32_trunc_sat_f64_u(bu))))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+uint32(_consts[19]))))
	*(*float64)(unsafe.Add(a, uint32(i))) = base.F64_convert_i32_u(int32(uint32(ab)>>4) & 1)
	goto g
r:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
	goto g
h:
	r = b + 448
	Fn9120(m, r, 4)
	a = m.M
	aV = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aY
	Fn10157(m, r, b+216, 376, 4341336)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = z
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = y
	Fn9306(m, b+448, b+200, b+184)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = -2251799813685248
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a6
	Fn9895(m, b+448, b+168, b+152, b+136, 0, b+416)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	bv = *(*float64)(unsafe.Add(a, uint32(b)+448))
	A = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(A)
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = bv
	if uint32(base.I32_wrap_i64(A)) < 3 {
		goto t
	}
	Fn10056(m, g)
	a = m.M
t:
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a8
	j = b + 400
	n = b + 120
	ag = m.G0
	e = ag - 48
	m.G0 = e
	s = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if s == 6 {
		goto u
	}
	if s != 33 {
		goto v
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ba
	Fn8721(m, e+32, e+16)
	a = m.M
	bb = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e))) = bc
	Fn8779(m, j, e)
	a = m.M
j:
	m.G0 = e + 48
	B = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if 1 < uint64(B+-1) {
		goto w
	}
	J = *(*float64)(unsafe.Add(a, uint32(b)+400))
	K = float64(0)
	if base.F64_gt(J, K)|base.F64_lt(J, K) == 1 {
		goto b
	}
k:
	Fn10017(m, 42, 243456)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	if x == 0 {
		goto i
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aU
	ac = Fn10003(m, b+232)
	a = m.M
	if ac == 0 {
		goto i
	}
	goto h
u:
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	bw = *(*float64)(unsafe.Add(a, uint32(n)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+base.I32_trunc_sat_f64_u(bw))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[19]))))
	*(*float64)(unsafe.Add(a, uint32(j))) = base.F64_convert_i32_u(int32(uint32(aj)>>4) & 1)
	goto j
v:
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(j))) = 0
	goto j
b:
	t = b + 448
	Fn9120(m, t, 4)
	a = m.M
	bf = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bi
	Fn10157(m, t, b+88, 376, 4341408)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = D
	bj = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	Fn9306(m, b+448, b+72, b+56)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = -2251799813685248
	bl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bq
	Fn9895(m, b+448, b+40, b+24, b+8, 0, b+392)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	bx = *(*float64)(unsafe.Add(a, uint32(b)+448))
	E = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*uint8)(unsafe.Add(a, uint32(f)+48)) = uint8(E)
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = bx
	if uint32(base.I32_wrap_i64(E)) < 3 {
		goto x
	}
	Fn10056(m, g)
	a = m.M
x:
	ao = *(*int32)(unsafe.Add(a, _consts[2]))
	ap = Fn10113(m, ao+4156, g)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(ap)
	m.G0 = b + 2560
	return
w:
	if B == 0 {
		goto k
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = be
	ak = Fn10003(m, b+104)
	a = m.M
	if ak == 0 {
		goto k
	}
	goto b
	goto b
}
func Fn3065(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var U, b, V, W, t, c, d, X, e, l, Y, u, v, w, Z, aa int32
	var x, f, ab, g, n, ac, y, z, A, ad, ae, B, h, af, i, o int32
	var ag, C, D, E, ah, ai, aj, F, ak, al, am, an int32
	var j, ao, ap, aq, ar, p, q, as, at, au, av, aw, ax, ay, az, G int64
	var H, I, J, aA, aB, aC, aD, aE, aF, aG, aH, r, s, aI, aJ, aK int64
	var aL, K, aM, aN, L, N, aO, aP, aQ, O, P, aR, aS, aT, aU, Q int64
	var k, R, aV, aW, aX, aY, aZ, a0 int64
	var a1, a2, a3, a4, a5, a6, S, T, a7 float64
	U = m.G0
	b = U - 2608
	m.G0 = b
	if 33030144 <= uint32(b+560) {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(V-(b+560)) < 131073 {
		goto c
	}
	Fn8678(m, b+560)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
c:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = j
	t = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	a1 = *(*float64)(unsafe.Add(a, uint32(l2)))
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ao == 7 {
		goto g
	}
	d = t
h:
	if d == 0 {
		e = t
		goto i
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = X
i:
	if e == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[20])))
	if int32(uint32(l)>>16) != e {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	u = c + Y
	v = l & 65535
	w = v << 3
	ap = int64(*(*uint8)(unsafe.Add(a, uint32(u+v+w&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ap
	a2 = *(*float64)(unsafe.Add(a, uint32(u+w+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = a2
j:
	p = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = q
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = av
	Fn9870(m, b+544, b+352, b+336, b+320)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	x = 0
	a3 = *(*float64)(unsafe.Add(a, uint32(l2)))
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aw == 7 {
		goto k
	}
	f = x
l:
	if f == 0 {
		g = x
		goto m
	}
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = ab
m:
	if g == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[21])))
	if int32(uint32(n)>>16) != g {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	y = c + ac
	z = n & 65535
	A = z << 3
	ax = int64(*(*uint8)(unsafe.Add(a, uint32(y+z+A&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ax
	a4 = *(*float64)(unsafe.Add(a, uint32(y+A+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = a4
n:
	G = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = H
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = I
	J = 2
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = H
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = J
	Fn9876(m, b+480, b+288, b+272, b+256, b+240)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	B = 0
	a5 = *(*float64)(unsafe.Add(a, uint32(l2)))
	aE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aE == 7 {
		goto o
	}
	h = B
p:
	if h == 0 {
		i = B
		goto q
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = af
q:
	if i == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[22])))
	if int32(uint32(o)>>16) != i {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	C = c + ag
	D = o & 65535
	E = D << 3
	aF = int64(*(*uint8)(unsafe.Add(a, uint32(C+D+E&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aF
	a6 = *(*float64)(unsafe.Add(a, uint32(C+E+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = a6
r:
	r = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = r
	aI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aL
	Fn9870(m, b+448, b+208, b+192, b+176)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if 1 < uint64(K+-1) {
		goto s
	}
	S = *(*float64)(unsafe.Add(a, uint32(b)+448))
	T = float64(0)
	if base.F64_gt(S, T)|base.F64_lt(S, T) != 1 {
		goto b
	}
t:
	F = c + l1
	a7 = *(*float64)(unsafe.Add(a, uint32(F)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = a7
	N = int64(*(*uint8)(unsafe.Add(a, uint32(F)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = N
	aO = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aO
	Fn10157(m, b+512, b+144, 376, 3229008)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aQ
	Fn8763(m, b+432, b+128)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	O = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = O
	P = 4688576103508344832
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = O
	aR = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aU
	Fn9218(m, b+496, b+112, b+96, b+80)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	Q = 2
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = Q
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = k
	R = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = R
	aV = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aY = *(*int64)(unsafe.Add(a, uint32(l2)))
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aX
	Fn9933(m, l0, b+64, b+48, b+32, b+16, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
u:
	m.G0 = b + 2608
	return
a:
	return
g:
	d = base.I32_trunc_sat_f64_u(a1)
	goto h
d:
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ar
	Fn9162(m, b+480, b+368, 269176, 3228792)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto j
k:
	f = base.I32_trunc_sat_f64_u(a3)
	goto l
e:
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = az
	Fn9162(m, b+480, b+304, 280832, 3228864)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto n
o:
	h = base.I32_trunc_sat_f64_u(a5)
	goto p
f:
	aG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aH
	Fn9162(m, b+480, b+224, 280984, 3228936)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto r
b:
	L = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(l0))) = L
	goto u
s:
	if K == 0 {
		goto b
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aN
	aj = Fn10003(m, b+160)
	a = m.M
	if aj != 0 {
		goto t
	}
	goto b
	goto b
}
func Fn3126(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Z, b, aa, ab, v, c, e, ac, f, q, ad, w, x, y, ae, af int32
	var ag, z, g, ah, h, r, ai, A, B, C, aj, ak, D, i, al, j int32
	var s, am, E, F, G, an, ao, ap, H, k, aq, l, t, ar, I, J int32
	var K, as, L, N, d, at, O, au, av, aw, ax int32
	var n, ay, az, aA, aB, u, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL int64
	var aM, aN, P, Q, o, aO, aP, aQ, aR, aS, aT, aU, R, S, aV, aW int64
	var aX, T, U, aY, aZ, a0, a1, a2, a3, V int64
	var a4, a5, W, X, a6, a7, a8, p, Y, a9, ba, bb float64
	Z = m.G0
	b = Z - 2384
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(aa-(b+304)) < 131073 {
		goto d
	}
	Fn8678(m, b+304)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
d:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = n
	v = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	a4 = *(*float64)(unsafe.Add(a, uint32(l1)))
	ay = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ay == 7 {
		goto j
	}
	e = v
k:
	if e == 0 {
		f = v
		goto l
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = ac
l:
	if f == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[23])))
	if int32(uint32(q)>>16) != f {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	w = c + ad
	x = q & 65535
	y = x << 3
	az = int64(*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = az
	a5 = *(*float64)(unsafe.Add(a, uint32(w+y+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = a5
m:
	u = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = u
	aC = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aC
	if 1 < uint64(u+-1) {
		goto n
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+288))
	X = float64(0)
	if base.F64_gt(W, X)|base.F64_lt(W, X) != 1 {
		goto c
	}
b:
	V = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(l0))) = V
	m.G0 = b + 2384
	return
a:
	return
j:
	e = base.I32_trunc_sat_f64_u(a4)
	goto k
e:
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aB
	Fn9162(m, b+2368, b+208, 450744, 4016184)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto m
o:
	Fn10017(m, 42, 96824)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ag == 0 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = 4607182418800017408
	z = 0
	a6 = *(*float64)(unsafe.Add(a, uint32(l1)))
	aF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aF == 7 {
		goto p
	}
	g = z
q:
	if g == 0 {
		h = z
		goto r
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = ah
r:
	if h == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[24])))
	if int32(uint32(r)>>16) != h {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	A = c + ai
	B = r & 65535
	C = B << 3
	*(*int64)(unsafe.Add(a, uint32(A+C+r&65528)+8)) = 4607182418800017408
	aj = 2
	*(*uint8)(unsafe.Add(a, uint32(A+B+C&524224))) = uint8(aj)
s:
	D = 0
	a7 = *(*float64)(unsafe.Add(a, uint32(l1)))
	aK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aK == 7 {
		goto t
	}
	i = D
u:
	if i == 0 {
		j = D
		goto v
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = al
v:
	if j == 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[25])))
	if int32(uint32(s)>>16) != j {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	E = c + am
	F = s & 65535
	G = F << 3
	aL = int64(*(*uint8)(unsafe.Add(a, uint32(E+F+G&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = aL
	a8 = *(*float64)(unsafe.Add(a, uint32(E+G+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = a8
w:
	P = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = P
	Fn10157(m, b+2368, b+128, 451008, 4016400)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	p = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	o = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = p
	if 1 < uint64(o+-1) {
		goto x
	}
	Y = float64(0)
	if base.F64_gt(p, Y)|base.F64_lt(p, Y) == 1 {
		goto h
	}
	goto b
n:
	if u == 0 {
		goto c
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aE
	af = Fn10003(m, b+192)
	a = m.M
	if af != 0 {
		goto b
	}
	goto c
p:
	g = base.I32_trunc_sat_f64_u(a6)
	goto q
f:
	aG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aJ
	Fn9166(m, b+2368, b+176, 450744, b+160, 4016256, 1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto s
t:
	i = base.I32_trunc_sat_f64_u(a7)
	goto u
g:
	aM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aN
	Fn9162(m, b+2368, b+144, 444352, 4016328)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto w
h:
	H = 0
	a9 = *(*float64)(unsafe.Add(a, uint32(l1)))
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aQ == 7 {
		goto y
	}
	k = H
z:
	if k == 0 {
		l = H
		goto A
	}
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = aq
A:
	if l == 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[26])))
	if int32(uint32(t)>>16) != l {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	I = c + ar
	J = t & 65535
	K = J << 3
	aR = int64(*(*uint8)(unsafe.Add(a, uint32(I+J+K&524224))))
	L = I + K + t&65528 + 8
	R = aR
B:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = R
	ba = *(*float64)(unsafe.Add(a, uint32(L)))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ba
	N = 2
	Fn9120(m, b+256, N)
	a = m.M
	bb = *(*float64)(unsafe.Add(a, uint32(b)+256))
	d = c + base.I32_trunc_sat_f64_u(bb)
	at = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(at)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(o)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4683851089726930944
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(N)
	O = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[27])))
	if O != 0 {
		goto C
	}
	au = Fn10115(m, 451600)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(au)
	S = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = S
	aV = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aX
	Fn9394(m, b+2368, b+80, 2266008, b+64)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
D:
	T = 1
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = T
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = U
	aY = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a3
	*(*int64)(unsafe.Add(a, uint32(b))) = U
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a0
	Fn9876(m, b+2368, b+48, b+32, b+16, b)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto b
x:
	if o == 0 {
		goto b
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aP
	ap = Fn10003(m, b+112)
	a = m.M
	if ap == 0 {
		goto b
	}
	goto h
y:
	k = base.I32_trunc_sat_f64_u(a9)
	goto z
i:
	aS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aT
	Fn9162(m, b+2368, b+96, 451576, 4016472)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	L = b + 2368
	R = aU
	goto B
C:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(O)
	goto D
}
func Fn3321(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var W, b, X, Y, p, c, k, q, e, Z, f, l, aa, r, s, t int32
	var ab, ac, ad, u, g, ae, h, n, af, v, w, x, ag, ah, ai, aj int32
	var ak, i, al, j, o, am, y, z, A, an, ao, ap, aq, ar int32
	var d, B, as, at, au, av, C, D, E, F, aw, ax, G, ay, az, aA int64
	var aB, aC, aD, aE, aF, aG, aH, H, aI, aJ, aK, aL, aM, aN, aO, aP int64
	var aQ, I, J, K, aR, aS, L, N, aT, aU, O, aV, aW, aX, aY, P int64
	var aZ, a0, a1, Q, R, a2, a3, a4, a5, S, T, U, V float64
	W = m.G0
	b = W - 2448
	m.G0 = b
	if 33030144 <= uint32(b+400) {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(X-(b+400)) < 131073 {
		goto e
	}
	Fn8678(m, b+400)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
e:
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
	p = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	k = Fn10114(m, p, 1)
	a = m.M
	q = c + k
	aZ = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(q)+8)) = aZ
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*uint8)(unsafe.Add(a, uint32(q)+16)) = uint8(B)
	if uint32(base.I32_wrap_i64(B)) < 3 {
		goto j
	}
	Fn10056(m, k)
	a = m.M
j:
	a0 = *(*float64)(unsafe.Add(a, uint32(l1)))
	as = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if as == 7 {
		goto k
	}
	e = 0
l:
	if e == 0 {
		f = p
		goto m
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = Z
m:
	if f == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[28])))
	if int32(uint32(l)>>16) != f {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	r = c + aa
	s = l & 65535
	t = s << 3
	at = int64(*(*uint8)(unsafe.Add(a, uint32(r+s+t&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = at
	a1 = *(*float64)(unsafe.Add(a, uint32(r+t+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = a1
n:
	C = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = D
	E = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = E
	F = 4635400285215260672
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = C
	aw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ax = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aw
	Fn9870(m, b+288, b+208, b+192, b+176)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+296))
	if 1 < uint64(G+-1) {
		goto o
	}
	Q = *(*float64)(unsafe.Add(a, uint32(b)+288))
	R = float64(0)
	if base.F64_gt(Q, R)|base.F64_lt(Q, R) == 1 {
		goto g
	}
c:
	P = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
p:
	m.G0 = b + 2448
	return
a:
	return
k:
	e = base.I32_trunc_sat_f64_u(a0)
	goto l
f:
	au = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = av
	Fn9162(m, b+304, b+224, 264544, 3522120)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto n
g:
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aB
	u = 0
	a2 = *(*float64)(unsafe.Add(a, uint32(l1)))
	aC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aC == 7 {
		goto q
	}
	g = u
r:
	if g == 0 {
		h = u
		goto s
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = ae
s:
	if h == 0 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[29])))
	if int32(uint32(n)>>16) != h {
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	v = c + af
	w = n & 65535
	x = w << 3
	aD = int64(*(*uint8)(unsafe.Add(a, uint32(v+w+x&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aD
	a3 = *(*float64)(unsafe.Add(a, uint32(v+x+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = a3
t:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aH
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[2]))
	aj = Fn10113(m, ai+2271, k)
	a = m.M
	H = 6
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = H
	aI = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aI
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(aj)
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = H
	aM = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aK
	Fn9870(m, b+368, b+128, b+112, b+96)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(l1)))
	aN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aN == 7 {
		goto u
	}
	i = 0
v:
	if i == 0 {
		j = ah
		goto w
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = al
w:
	if j == 0 {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[30])))
	if int32(uint32(o)>>16) != j {
		goto i
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	y = c + am
	z = o & 65535
	A = z << 3
	aO = int64(*(*uint8)(unsafe.Add(a, uint32(y+z+A&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aO
	a5 = *(*float64)(unsafe.Add(a, uint32(y+A+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = a5
x:
	I = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = I
	Fn10157(m, b+336, b+64, 263512, 3522408)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+344))
	if 1 < uint64(K+-1) {
		goto y
	}
	S = *(*float64)(unsafe.Add(a, uint32(b)+336))
	T = float64(0)
	if base.F64_gt(S, T)|base.F64_lt(S, T) != 1 {
		goto d
	}
b:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aY
	goto p
o:
	if G == 0 {
		goto c
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = az
	ad = Fn10003(m, b+160)
	a = m.M
	if ad == 0 {
		goto c
	}
	goto g
q:
	g = base.I32_trunc_sat_f64_u(a2)
	goto r
h:
	aE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aF
	Fn9162(m, b+304, b+144, 307200, 3522192)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto t
u:
	i = base.I32_trunc_sat_f64_u(a4)
	goto v
i:
	aP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aQ
	Fn9162(m, b+304, b+80, 245536, 3522336)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto x
d:
	L = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = L
	N = 4625478292286210048
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = N
	aT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	Fn9906(m, b+256, b+32, b+16)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+264))
	if 1 < uint64(O+-1) {
		goto z
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+256))
	V = float64(0)
	if base.F64_gt(U, V)|base.F64_lt(U, V) == 1 {
		goto c
	}
	goto b
y:
	if K == 0 {
		goto d
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aS
	ap = Fn10003(m, b+48)
	a = m.M
	if ap != 0 {
		goto b
	}
	goto d
z:
	if O == 0 {
		goto b
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b))) = aW
	ar = Fn10003(m, b)
	a = m.M
	if ar != 0 {
		goto c
	}
	goto b
	goto b
}
func Fn3359(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var R, b, S, T, k, c, e, U, f, i, V, l, n, o, W, X int32
	var Y, Z, aa, ab, ac, p, g, ad, h, j, ae, q, r, s, af, ag int32
	var ah, ai, t, aj, ak, al, am, an int32
	var d, ao, ap, aq, ar, u, v, as, at, w, au, av, x, y, aw, ax int64
	var z, ay, az, A, B, aA, aB, C, aC, aD, aE, aF, aG, aH, aI, aJ int64
	var D, E, aK, aL, aM, aN, aO, aP, F, aQ, aR, aS, G, H, aT, aU int64
	var aV, aW, I, J, aX, aY, aZ, a0 int64
	var a1, a2, K, L, N, O, P, Q, a3, a4, a5 float64
	R = m.G0
	b = R - 2608
	m.G0 = b
	if 33030144 <= uint32(b+560) {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(S-(b+560)) < 131073 {
		goto e
	}
	Fn8678(m, b+560)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
e:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	k = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	a1 = *(*float64)(unsafe.Add(a, uint32(l2)))
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ao == 7 {
		goto j
	}
	e = k
k:
	if e == 0 {
		f = k
		goto l
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = U
l:
	if f == 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[31])))
	if int32(uint32(i)>>16) != f {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	l = c + V
	n = i & 65535
	o = n << 3
	ap = int64(*(*uint8)(unsafe.Add(a, uint32(l+n+o&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ap
	a2 = *(*float64)(unsafe.Add(a, uint32(l+o+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = a2
m:
	u = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = u
	as = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = at
	Fn9881(m, b+464, b+336, b+320)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if 1 < uint64(w+-1) {
		goto n
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+464))
	L = float64(0)
	if base.F64_gt(K, L)|base.F64_lt(K, L) == 1 {
		goto g
	}
b:
	t = c + l1
	a5 = *(*float64)(unsafe.Add(a, uint32(t)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = a5
	F = int64(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = F
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aQ
	Fn10157(m, b+512, b+112, 376, 3245496)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aS
	Fn8763(m, b+384, b+96)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	G = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = G
	H = 4688602216909504512
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = G
	aT = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aW
	Fn9218(m, b+480, b+80, b+64, b+48)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
	aX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a0
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	am = m.ExcPending
	if am == 0 {
		m.G0 = b + 2608
		return
	}
a:
	return
j:
	e = base.I32_trunc_sat_f64_u(a1)
	goto k
f:
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ar
	Fn9162(m, b+480, b+352, 276936, 3245280)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto m
o:
	Fn10017(m, 42, 96824)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	x = 1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = x
	y = 4631811479262199808
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = y
	aw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = x
	Fn9906(m, b+448, b+288, b+272)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if 1 < uint64(z+-1) {
		goto p
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+448))
	O = float64(0)
	if base.F64_gt(N, O)|base.F64_lt(N, O) != 1 {
		goto c
	}
d:
	aE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aF
	p = 0
	a3 = *(*float64)(unsafe.Add(a, uint32(l2)))
	aG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aG == 7 {
		goto q
	}
	g = p
r:
	if g == 0 {
		h = p
		goto s
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = ad
s:
	if h == 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[32])))
	if int32(uint32(j)>>16) != h {
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	q = c + ae
	r = j & 65535
	s = r << 3
	aH = int64(*(*uint8)(unsafe.Add(a, uint32(q+r+s&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aH
	a4 = *(*float64)(unsafe.Add(a, uint32(q+s+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = a4
i:
	D = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = D
	aK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aL
	Fn9881(m, b+496, b+176, b+160)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+536))
	if ah == 0 {
		goto o
	}
	aM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aP
	Fn9166(m, b+480, b+144, 132536, b+128, 3245424, 1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
n:
	if w == 0 {
		goto b
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = av
	Y = Fn10003(m, b+304)
	a = m.M
	if Y == 0 {
		goto b
	}
	goto g
c:
	A = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = A
	B = 4632374429215621120
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = B
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = A
	Fn9906(m, b+416, b+240, b+224)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if 1 < uint64(C+-1) {
		goto t
	}
	P = *(*float64)(unsafe.Add(a, uint32(b)+416))
	Q = float64(0)
	if base.F64_gt(P, Q)|base.F64_lt(P, Q) == 1 {
		goto d
	}
	goto b
p:
	if z == 0 {
		goto c
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = az
	aa = Fn10003(m, b+256)
	a = m.M
	if aa != 0 {
		goto d
	}
	goto c
t:
	if C == 0 {
		goto b
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aD
	ac = Fn10003(m, b+208)
	a = m.M
	if ac == 0 {
		goto b
	}
	goto d
q:
	g = base.I32_trunc_sat_f64_u(a3)
	goto r
h:
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aJ
	Fn9162(m, b+480, b+192, 278400, 3245352)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn3471(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var K, b, L, N, O, f, d, P, g, c, j, Q, k, h, R, l int32
	var S, T, U, V, W, X, Y, Z, aa, n, o, ab, ac, ad, ae, af int32
	var ag, ah, ai int32
	var e, aj, ak, p, al, am, an, q, r, ao, ap, aq, ar, as, at, au int64
	var av, s, aw, ax, ay, az, aA, t, aB, aC, aD, u, i, aE, v, w int64
	var x, y, z, aF, A, B, C, D, aG, aH, E, F, G, aI, aJ, H int64
	var I, J int64
	var aK, aL, aM, aN, aO, aP float64
	_ = O
	K = m.G0
	b = K - 2576
	m.G0 = b
	if 33030144 <= uint32(b+528) {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(L-(b+528)) < 131073 {
		goto b
	}
	Fn8678(m, b+528)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = e
	O = 0
	f = *(*int32)(unsafe.Add(a, _consts[2]))
	d = Fn10114(m, l1, 5)
	a = m.M
	P = Fn10113(m, f+4365, d)
	a = m.M
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	c = d + g
	j = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_convert_i32_u(P)
	Fn10056(m, d)
	a = m.M
	Q = Fn10113(m, f+4367, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = base.F64_convert_i32_u(Q)
	Fn10056(m, d)
	a = m.M
	aj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ak
	k = 2
	Fn9120(m, b+496, k)
	a = m.M
	aK = *(*float64)(unsafe.Add(a, uint32(b)+496))
	h = g + base.I32_trunc_sat_f64_u(aK)
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4607182418800017408
	R = 1
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(R)
	l = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[33])))
	if l != 0 {
		goto c
	}
	S = Fn10115(m, 504592)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(S)
	p = 72
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = p
	al = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = an
	Fn9394(m, b+416, b+320, 2306904, b+304)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
d:
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = q
	r = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = r
	ao = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = q
	aq = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ar
	Fn9304(m, b+416, b+288, b+272, b+256)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = Fn10113(m, f+4368, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(V)
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if W == 0 {
		goto e
	}
	as = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = av
	Fn9166(m, b+512, b+240, 504616, b+224, 4386840, 1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	s = int64(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = s
	aL = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = aL
	aw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = s
	Fn9166(m, b+416, b+208, 504696, b+192, 4386912, 1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aA
	Z = Fn10113(m, f+4369, d)
	a = m.M
	t = 6
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(Z)
	aB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = t
	Fn9166(m, b+416, b+176, 503616, b+160, 4387056, 1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 37
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(n)
	o = g + n
	u = int64(*(*uint8)(unsafe.Add(a, uint32(o)+3392)))
	aM = *(*float64)(unsafe.Add(a, uint32(o)+3384))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = u
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i
	aE = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aE
	Fn9881(m, b+416, b+144, b+128)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	aN = *(*float64)(unsafe.Add(a, uint32(b)+416))
	v = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(v)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = aN
	if uint32(base.I32_wrap_i64(v)) < 3 {
		goto f
	}
	Fn10056(m, d)
	a = m.M
f:
	w = 4692415048356724736
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = w
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = x
	Fn8806(m, b+416, b+112)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aO = *(*float64)(unsafe.Add(a, uint32(b)+416))
	y = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(y)
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = aO
	if uint32(base.I32_wrap_i64(y)) < 3 {
		goto g
	}
	Fn10056(m, d)
	a = m.M
g:
	ad = Fn10113(m, f+4370, d)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(ad)
	z = 6
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	aF = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aF
	Fn10157(m, b+416, b+96, 376, 4389144)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = B
	C = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = C
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = D
	aG = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	Fn9136(m, b+416, b+80, b+64, b+48, 0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(E)
	aP = *(*float64)(unsafe.Add(a, uint32(b)+448))
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = aP
	if uint32(base.I32_wrap_i64(E)) < 3 {
		goto h
	}
	Fn10056(m, d)
	a = m.M
h:
	F = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = F
	G = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = G
	aI = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	Fn9303(m, b+416, b+32, b+16, 132808088)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = I
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	Fn9552(m, b+416, b)
	a = m.M
	ah = m.ExcPending
	if ah == 0 {
		J = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
		*(*int64)(unsafe.Add(a, uint32(l0))) = J
		m.G0 = b + 2576
		return
	}
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(l)
	goto d
e:
	Fn10017(m, 42, 96824)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3534(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var O, b, P, Q, R, S, k, c, e, T, f, i, U, l, n, o int32
	var V, W, p, g, X, h, j, Y, q, r, s, Z, aa, ab, ac, ad int32
	var t, ae, af, ag, ah, ai int32
	var d, u, aj, ak, v, al, am, an, ao, ap, aq, w, x, y, z, ar int64
	var as, at, au, av, aw, ax, ay, az, aA, A, B, C, D, aB, aC, aD int64
	var aE, E, F, aF, aG, G, aH, aI, aJ, H, I, aK, aL, aM, aN, aO int64
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int64
	var J, K, L, N, a0, a1, a2, a3, a4 float64
	O = m.G0
	b = O - 2624
	m.G0 = b
	if 33030144 <= uint32(b+576) {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(P-(b+576)) < 131073 {
		goto d
	}
	Fn8678(m, b+576)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d
	u = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(u+-1) {
		goto h
	}
	J = *(*float64)(unsafe.Add(a, uint32(l4)))
	K = float64(0)
	if base.F64_gt(J, K)|base.F64_lt(J, K) != 1 {
		goto c
	}
b:
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ab == 0 {
		goto i
	}
	E = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = E
	F = 4659149736375222272
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = F
	aF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = E
	Fn9166(m, b+560, b+192, 146680, b+176, 3623280, 1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 37
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	t = ad + l1
	a4 = *(*float64)(unsafe.Add(a, uint32(t)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = a4
	G = int64(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = G
	aH = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aH
	Fn10157(m, b+528, b+160, 376, 3623352)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aJ
	Fn8763(m, b+432, b+144)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = H
	I = 4688829540938547200
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = H
	aK = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aN
	Fn9218(m, b+512, b+128, b+112, b+96)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aZ
	Fn9924(m, l0, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
j:
	m.G0 = b + 2624
	return
a:
	return
i:
	Fn10017(m, 42, 96824)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	v = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if 1 < uint64(v+-1) {
		goto k
	}
	L = *(*float64)(unsafe.Add(a, uint32(l6)))
	N = float64(0)
	if base.F64_gt(L, N)|base.F64_lt(L, N) != 1 {
		goto b
	}
l:
	k = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	a0 = *(*float64)(unsafe.Add(a, uint32(l2)))
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if an == 7 {
		goto m
	}
	e = k
n:
	if e == 0 {
		f = k
		goto o
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = T
o:
	if f == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[34])))
	if int32(uint32(i)>>16) != f {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	l = c + U
	n = i & 65535
	o = n << 3
	ao = int64(*(*uint8)(unsafe.Add(a, uint32(l+n+o&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ao
	a1 = *(*float64)(unsafe.Add(a, uint32(l+o+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = a1
p:
	w = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = x
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = y
	z = 2
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = x
	ar = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = y
	av = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aw
	Fn9933(m, b+496, b+352, b+336, b+320, b+304, b+288)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	p = 0
	a2 = *(*float64)(unsafe.Add(a, uint32(l2)))
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ax == 7 {
		goto q
	}
	g = p
r:
	if g == 0 {
		h = p
		goto s
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = X
s:
	if h == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[35])))
	if int32(uint32(j)>>16) != h {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	q = c + Y
	r = j & 65535
	s = r << 3
	ay = int64(*(*uint8)(unsafe.Add(a, uint32(q+r+s&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ay
	a3 = *(*float64)(unsafe.Add(a, uint32(q+s+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = a3
g:
	A = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = B
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = C
	D = 4681725458872532992
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = D
	aB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = D
	Fn9876(m, l0, b+256, b+240, b+224, b+208)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto j
h:
	if u == 0 {
		goto c
	}
	aj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ak
	R = Fn10003(m, b+400)
	a = m.M
	if R != 0 {
		goto b
	}
	goto c
k:
	if v == 0 {
		goto b
	}
	al = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = am
	S = Fn10003(m, b+384)
	a = m.M
	if S == 0 {
		goto b
	}
	goto l
m:
	e = base.I32_trunc_sat_f64_u(a0)
	goto n
e:
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aq
	Fn9162(m, b+496, b+368, 309816, 3623136)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto p
q:
	g = base.I32_trunc_sat_f64_u(a2)
	goto r
f:
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aA
	Fn9162(m, b+496, b+272, 245008, 3623208)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn3833(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var aa, b, ab, ac, ad, ae, u, c, d, af, k, q, ag, v, w, x int32
	var y, ah, z, e, ai, l, r, aj, A, B, C, D, ak, E, al, am int32
	var an, ao, F, f, ap, n, s, aq, G, H, I, J, ar, as, K, g int32
	var at, o, t, au, L, N, O, P, av, aw, ax int32
	var Q, ay, az, aA, R, aB, aC, aD, aE, aF, S, aG, aH, aI, aJ, aK int64
	var aL, aM, aN, T, U, V, aO, aP, aQ, aR, W, aS, aT, aU, aV, aW int64
	var h, aX, aY, i, aZ, a0, a1, a2, a3, a4, a5 int64
	var X, Y, a6, a7, a8, a9, ba, bb, bc, j, Z, p, bd float64
	aa = m.G0
	b = aa - 2352
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(ab-(b+272)) < 131073 {
		goto d
	}
	Fn8678(m, b+272)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
d:
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(Q+-1) {
		goto o
	}
	X = *(*float64)(unsafe.Add(a, uint32(l1)))
	Y = float64(0)
	if base.F64_gt(X, Y)|base.F64_lt(X, Y) == 1 {
		goto e
	}
f:
	Fn10017(m, 42, 488768)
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
e:
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ae == 0 {
		goto p
	}
	u = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	a6 = *(*float64)(unsafe.Add(a, uint32(l2)))
	aA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aA == 7 {
		goto q
	}
	d = u
r:
	if d == 0 {
		k = u
		goto s
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	k = af
s:
	if k == 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[36])))
	if int32(uint32(q)>>16) != k {
		goto g
	}
	R = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	v = c + ag
	w = q & 65535
	x = 3
	y = w << (uint(x) % 32)
	a7 = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(v+y+q&65528)+8)) = a7
	*(*uint8)(unsafe.Add(a, uint32(v+w+y&524224))) = uint8(R)
	if uint32(base.I32_wrap_i64(R)) < uint32(x) {
		goto h
	}
	Fn10056(m, d)
	a = m.M
h:
	z = 0
	a8 = *(*float64)(unsafe.Add(a, uint32(l2)))
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aF == 7 {
		goto t
	}
	e = z
u:
	if e == 0 {
		l = z
		goto v
	}
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	l = ai
v:
	if l == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[37])))
	if int32(uint32(r)>>16) != l {
		goto i
	}
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	A = c + aj
	B = r & 65535
	C = 3
	D = B << (uint(C) % 32)
	a9 = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(A+D+r&65528)+8)) = a9
	*(*uint8)(unsafe.Add(a, uint32(A+B+D&524224))) = uint8(S)
	if uint32(base.I32_wrap_i64(S)) < uint32(C) {
		goto j
	}
	Fn10056(m, e)
	a = m.M
j:
	E = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if E == 72 {
		goto w
	}
	if E == 0 {
		goto x
	}
	aK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aN
	Fn9166(m, b+2336, b+96, 352, b+80, 4371000, 1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
y:
	F = 0
	bb = *(*float64)(unsafe.Add(a, uint32(l2)))
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aR == 7 {
		goto z
	}
	f = F
A:
	if f == 0 {
		n = F
		goto B
	}
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	n = ap
B:
	if n == 0 {
		goto k
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[38])))
	if int32(uint32(s)>>16) != n {
		goto k
	}
	W = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	G = c + aq
	H = s & 65535
	I = 3
	J = H << (uint(I) % 32)
	bc = *(*float64)(unsafe.Add(a, uint32(l6)))
	*(*float64)(unsafe.Add(a, uint32(G+J+s&65528)+8)) = bc
	*(*uint8)(unsafe.Add(a, uint32(G+H+J&524224))) = uint8(W)
	if uint32(base.I32_wrap_i64(W)) < uint32(I) {
		goto l
	}
	Fn10056(m, f)
	a = m.M
l:
	aW = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	j = *(*float64)(unsafe.Add(a, uint32(l7)))
	h = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = j
	if 1 < uint64(h+-1) {
		goto C
	}
	Z = float64(0)
	if base.F64_gt(j, Z)|base.F64_lt(j, Z) != 1 {
		goto b
	}
	i = h
	p = j
m:
	if aW == 0 {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = p
	K = 0
	bd = *(*float64)(unsafe.Add(a, uint32(l2)))
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aZ == 7 {
		goto E
	}
	g = K
F:
	if g == 0 {
		o = K
		goto G
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	o = at
G:
	if o == 0 {
		goto n
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[39])))
	if int32(uint32(t)>>16) != o {
		goto n
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	L = c + au
	N = t & 65535
	O = 3
	P = N << (uint(O) % 32)
	*(*float64)(unsafe.Add(a, uint32(L+P+t&65528)+8)) = p
	*(*uint8)(unsafe.Add(a, uint32(L+N+P&524224))) = uint8(i)
	if uint32(base.I32_wrap_i64(i)) < uint32(O) {
		goto c
	}
	Fn10056(m, g)
	a = m.M
c:
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a5
	m.G0 = b + 2352
	return
o:
	if Q == 0 {
		goto f
	}
	ay = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = az
	ad = Fn10003(m, b+224)
	a = m.M
	if ad == 0 {
		goto f
	}
	goto e
x:
	Fn10017(m, 42, 96824)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	ba = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(ba))
	T = 72
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = T
	U = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = U
	V = 2
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = T
	aO = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	aQ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aP
	Fn9083(m, b+2336, b+144, b+128, b+112)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto y
p:
	Fn10017(m, 42, 96824)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	d = base.I32_trunc_sat_f64_u(a6)
	goto r
g:
	aB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aE
	Fn9166(m, b+2336, b+208, 130592, b+192, 4370856, 1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto h
t:
	e = base.I32_trunc_sat_f64_u(a8)
	goto u
i:
	aG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aJ
	Fn9166(m, b+2336, b+176, 3152, b+160, 4370928, 1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto j
z:
	f = base.I32_trunc_sat_f64_u(bb)
	goto A
k:
	aS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aV
	Fn9166(m, b+2336, b+64, 488616, b+48, 4371072, 1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto l
b:
	i = 1
	p = float64(0)
	goto m
C:
	if h == 0 {
		goto b
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aY
	as = Fn10003(m, b+32)
	a = m.M
	if as != 0 {
		i = h
		p = j
		goto m
	}
	goto b
D:
	Fn10017(m, 42, 96824)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	g = base.I32_trunc_sat_f64_u(bd)
	goto F
n:
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b))) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a3
	Fn9166(m, b+2336, b+16, 488352, b, 4371144, 1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn4213(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var O, b, P, Q, R, S, e, g, T, c, o, U, V, W, X, Y int32
	var h, p, q, k, Z, aa, ab, r, ac, s, l, ad, ae, af, ag, ah int32
	var t, i, f, ai, j, n, aj, u, v, w, x, ak, al, am, an int32
	var d, y, ao, ap, aq, ar, as, at, au, av, aw, ax, z, ay, az, aA int64
	var aB, aC, aD, aE, aF, aG, aH, A, B, aI, aJ, aK, aL, aM, aN, aO int64
	var aP, aQ, aR, aS, aT, C, D, aU, aV, aW, aX, aY, aZ, a0, a1, a2 int64
	var a3, a4, a5, a6, a7, a8, E, a9, ba, bb, bc int64
	var F, G, bd, H, I, be, J, K, L, N, bf, bg float64
	O = m.G0
	b = O - 2528
	m.G0 = b
	if 33030144 <= uint32(b+464) {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(P-(b+464)) < 131073 {
		goto f
	}
	Fn8678(m, b+464)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(y+-1) {
		goto m
	}
	F = *(*float64)(unsafe.Add(a, uint32(l2)))
	G = float64(0)
	if base.F64_gt(F, G)|base.F64_lt(F, G) == 1 {
		goto g
	}
h:
	Fn10017(m, 42, 886912)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
g:
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ar
	Fn8752(m, b+448, b+328)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = at
	e = b + 400
	g = b + 312
	T = m.G0
	c = T - 48
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if o == 6 {
		goto n
	}
	if o != 33 {
		goto o
	}
	au = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = au
	av = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = av
	Fn8721(m, c+32, c+16)
	a = m.M
	aw = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = ax
	Fn8779(m, e, c)
	a = m.M
i:
	m.G0 = c + 48
	z = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if 1 < uint64(z+-1) {
		goto p
	}
	H = *(*float64)(unsafe.Add(a, uint32(b)+400))
	I = float64(0)
	if base.F64_gt(H, I)|base.F64_lt(H, I) == 1 {
		goto j
	}
k:
	Fn10017(m, 42, 243880)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	if y == 0 {
		goto h
	}
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ap
	R = Fn10003(m, b+344)
	a = m.M
	if R == 0 {
		goto h
	}
	goto g
n:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	bd = *(*float64)(unsafe.Add(a, uint32(g)))
	V = *(*int32)(unsafe.Add(a, uint32(U+base.I32_trunc_sat_f64_u(bd))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[19]))))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(int32(uint32(W)>>4) & 1)
	goto i
o:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	goto i
j:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = -2251799813685248
	aB = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aF
	Fn9895(m, b+432, b+280, b+264, b+248, 0, b+392)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aH
	h = *(*int32)(unsafe.Add(a, uint32(b)+440))
	if h < 6 {
		goto a
	}
	if h&2147483519 == 67 {
		goto a
	}
	be = *(*float64)(unsafe.Add(a, uint32(b)+432))
	p = 0
	if base.B2i32(h != 7)|base.B2i32(base.I32_trunc_sat_f64_u(be) != p) == p {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	J = *(*float64)(unsafe.Add(a, uint32(l3)))
	K = *(*float64)(unsafe.Add(a, uint32(b)+432))
	B = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if B != 1 {
		goto q
	}
	if A != 1 {
		goto c
	}
	if base.F64_ne(K, J) != 0 {
		goto c
	}
a:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ah == 0 {
		goto r
	}
	t = 0
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	bf = *(*float64)(unsafe.Add(a, uint32(b)+432))
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if a8 == 7 {
		goto s
	}
	f = t
t:
	if f == 0 {
		j = t
		goto u
	}
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(i+f)+6)))
	j = ai
u:
	if j == 0 {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(i+j<<2&28)+uint32(_consts[40])))
	if int32(uint32(n)>>16) != j {
		goto l
	}
	E = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(i+f)+12))
	u = i + aj
	v = n & 65535
	w = 3
	x = v << (uint(w) % 32)
	bg = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(u+x+n&65528)+8)) = bg
	*(*uint8)(unsafe.Add(a, uint32(u+v+x&524224))) = uint8(E)
	if uint32(base.I32_wrap_i64(E)) < uint32(w) {
		goto e
	}
	Fn10056(m, f)
	a = m.M
e:
	m.G0 = b + 2528
	return
p:
	if z == 0 {
		goto k
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = az
	X = Fn10003(m, b+296)
	a = m.M
	if X == 0 {
		goto k
	}
	goto j
c:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aR
	Fn10157(m, b+416, b+168, 376, 6042336)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	r = h + -6
	if 27 < uint32(r) {
		goto d
	}
	if int32(1)<<(uint(r)%32)&134217731 == 0 {
		goto d
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aT
	Fn8763(m, b+376, b+152)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	L = *(*float64)(unsafe.Add(a, uint32(b)+376))
	C = *(*int64)(unsafe.Add(a, uint32(b)+424))
	N = *(*float64)(unsafe.Add(a, uint32(b)+416))
	D = *(*int64)(unsafe.Add(a, uint32(b)+384))
	if D != 1 {
		goto v
	}
	if C != 1 {
		goto a
	}
	if base.F64_eq(L, N) != 0 {
		goto d
	}
	goto a
q:
	q = base.I32_wrap_i64(A)
	k = base.I32_wrap_i64(B)
	if k&-129 != 67 {
		goto w
	}
	if q&-129 == 67 {
		goto x
	}
w:
	if k != q {
		goto c
	}
	if k != 4 {
		goto y
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aL
	Z = Fn10146(m, b+232, b+216)
	a = m.M
	if Z != 0 {
		goto c
	}
	goto a
x:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aP
	aa = Fn10130(m, b+200, b+184)
	a = m.M
	if aa != 0 {
		goto a
	}
	goto c
y:
	if base.I32_trunc_sat_f64_u(K) != base.I32_trunc_sat_f64_u(J) {
		goto c
	}
	goto a
d:
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a3
	Fn8763(m, b+360, b+72)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a7
	Fn9299(m, b+2512, b+56, b+40)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	goto a
v:
	s = base.I32_wrap_i64(C)
	l = base.I32_wrap_i64(D)
	if l&-129 != 67 {
		goto z
	}
	if s&-129 == 67 {
		goto A
	}
z:
	if l != s {
		goto a
	}
	if l != 4 {
		goto B
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aX
	ad = Fn10146(m, b+136, b+120)
	a = m.M
	if ad == 0 {
		goto d
	}
	goto a
A:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a1
	ae = Fn10130(m, b+104, b+88)
	a = m.M
	if ae == 0 {
		goto a
	}
	goto d
B:
	if base.I32_trunc_sat_f64_u(L) == base.I32_trunc_sat_f64_u(N) {
		goto d
	}
	goto a
r:
	Fn10017(m, 43, 262008)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	f = base.I32_trunc_sat_f64_u(bf)
	goto t
l:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bc
	Fn9166(m, b+2512, b+24, 316048, b+8, 6042408, 1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	goto e
	goto e
}
func Fn4234(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var A, b, B, C, h, j, D, E, F, G, H, k, l, n, I, J int32
	var o, K, L, N, O, P, Q, R, S, T, U, V, d int32
	var c, i, W, X, p, Y, Z, q, r, s, t, aa, ab, u, e, ac int64
	var ad, ae, af, ag, ah, ai, aj, ak, f, al, am, an, ao, ap, aq, ar int64
	var as, v, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG int64
	var aH, aI, aJ, aK, g, aL, aM, aN, aO, aP, aQ, aR, aS int64
	var aT, w, x, aU, aV, y, z float64
	A = m.G0
	b = A - 2640
	m.G0 = b
	if 33030144 <= uint32(b+592) {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(B-(b+592)) < 131073 {
		goto e
	}
	Fn8678(m, b+592)
	a = m.M
	C = m.ExcPending
	if C != 0 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	h = Fn10114(m, 0, 1)
	a = m.M
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if i == c {
		d = l1
		goto b
	}
	aT = *(*float64)(unsafe.Add(a, uint32(l2)))
	j = base.I32_trunc_sat_f64_u(aT)
	if i != 7 {
		goto i
	}
	if j == 0 {
		d = l1
		goto b
	}
i:
	if base.I32_wrap_i64(i) != 72 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 1
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	E = *(*int32)(unsafe.Add(a, uint32(D+j)))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(E)
k:
	p = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if 1 < uint64(p+-1) {
		goto l
	}
	w = *(*float64)(unsafe.Add(a, uint32(b)+576))
	x = float64(0)
	if base.F64_gt(w, x)|base.F64_lt(w, x) == 1 {
		goto f
	}
	d = l1
b:
	aR = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aS
	m.G0 = b + 2640
	return
a:
	return
j:
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = X
	Fn9872(m, b+576, b+384)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto k
f:
	q = 7
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = q
	r = 6
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = r
	s = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = s
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = q
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ab
	Fn8869(m, b+480, b+352, b+336, b+320)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	aU = *(*float64)(unsafe.Add(a, uint32(b)+480))
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	l = k + h
	u = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(u)
	*(*float64)(unsafe.Add(a, uint32(l)+8)) = aU
	if uint32(base.I32_wrap_i64(u)) < 3 {
		goto m
	}
	Fn10056(m, h)
	a = m.M
m:
	e = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = e
	ac = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ac
	if e == 0 {
		goto g
	}
	aV = *(*float64)(unsafe.Add(a, uint32(b)+576))
	n = base.I32_trunc_sat_f64_u(aV)
	if e != 7 {
		goto n
	}
	if n == 0 {
		goto g
	}
n:
	I = *(*int32)(unsafe.Add(a, _consts[2]))
	J = Fn10113(m, I+3668, h)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(J)
	o = base.I32_wrap_i64(e)
	if o == 81 {
		goto o
	}
	if o != 72 {
		goto p
	}
	K = *(*int32)(unsafe.Add(a, uint32(k+n)+12))
	if K == 0 {
		goto q
	}
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ae
	Fn10157(m, b+512, b+160, 129848, 4166376)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ai = *(*int64)(unsafe.Add(a, uint32(l1)))
	aj = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ah
	Fn9870(m, b+528, b+144, b+128, b+112)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
r:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aq
	d = b + 544
	goto b
l:
	if p == 0 {
		d = l1
		goto b
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = Z
	G = Fn10003(m, b+368)
	a = m.M
	if G == 0 {
		d = l1
		goto b
	}
	goto f
h:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aQ
	d = b + 544
	goto b
c:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = g
	aL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	Fn9052(m, b+528, b+208, b+192, b+176)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto h
g:
	Fn10017(m, 42, 97192)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aE
	Fn10157(m, b+496, b+48, 129848, 6235656)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aI = *(*int64)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b))) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aH
	Fn9870(m, b+544, b+32, b+16, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	d = b + 544
	goto b
o:
	ar = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = as
	Fn8778(m, b+416, b+304)
	a = m.M
	v = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if 1 < uint64(v+-1) {
		goto s
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+416))
	z = float64(0)
	if base.F64_gt(y, z)|base.F64_lt(y, z) == 1 {
		goto d
	}
	goto c
q:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = f
	al = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	Fn8724(m, b+528, b+96, b+80, b+64)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto r
d:
	av = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aw
	Fn10157(m, b+512, b+272, 129848, 4166448)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aA = *(*int64)(unsafe.Add(a, uint32(l1)))
	aB = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = az
	Fn9870(m, b+528, b+256, b+240, b+224)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto h
s:
	if v == 0 {
		goto c
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = au
	P = Fn10003(m, b+288)
	a = m.M
	if P == 0 {
		goto c
	}
	goto d
	goto d
}
func Fn4333(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Z, b, aa, ab, v, c, e, ac, f, q, ad, w, x, y, ae, af int32
	var ag, z, g, ah, h, r, ai, A, B, C, aj, ak, D, i, al, j int32
	var s, am, E, F, G, an, ao, ap, H, k, aq, l, t, ar, I, J int32
	var K, as, L, N, d, at, O, au, av, aw, ax int32
	var n, ay, az, aA, aB, u, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL int64
	var aM, aN, P, Q, o, aO, aP, aQ, aR, aS, aT, aU, R, S, aV, aW int64
	var aX, T, U, aY, aZ, a0, a1, a2, a3, V int64
	var a4, a5, W, X, a6, a7, a8, p, Y, a9, ba, bb float64
	Z = m.G0
	b = Z - 2384
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(aa-(b+304)) < 131073 {
		goto c
	}
	Fn8678(m, b+304)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
c:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = n
	v = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	a4 = *(*float64)(unsafe.Add(a, uint32(l1)))
	ay = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ay == 7 {
		goto j
	}
	e = v
k:
	if e == 0 {
		f = v
		goto l
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = ac
l:
	if f == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[41])))
	if int32(uint32(q)>>16) != f {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	w = c + ad
	x = q & 65535
	y = x << 3
	az = int64(*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = az
	a5 = *(*float64)(unsafe.Add(a, uint32(w+y+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = a5
m:
	u = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = u
	aC = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aC
	if 1 < uint64(u+-1) {
		goto n
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+288))
	X = float64(0)
	if base.F64_gt(W, X)|base.F64_lt(W, X) == 1 {
		goto e
	}
b:
	V = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(l0))) = V
	m.G0 = b + 2384
	return
a:
	return
j:
	e = base.I32_trunc_sat_f64_u(a4)
	goto k
d:
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aB
	Fn9162(m, b+2368, b+208, 450744, 4016544)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto m
o:
	Fn10017(m, 42, 96824)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ag == 0 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = 0
	z = 0
	a6 = *(*float64)(unsafe.Add(a, uint32(l1)))
	aF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aF == 7 {
		goto p
	}
	g = z
q:
	if g == 0 {
		h = z
		goto r
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = ah
r:
	if h == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[42])))
	if int32(uint32(r)>>16) != h {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	A = c + ai
	B = r & 65535
	C = B << 3
	*(*int64)(unsafe.Add(a, uint32(A+C+r&65528)+8)) = 0
	aj = 2
	*(*uint8)(unsafe.Add(a, uint32(A+B+C&524224))) = uint8(aj)
s:
	D = 0
	a7 = *(*float64)(unsafe.Add(a, uint32(l1)))
	aK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aK == 7 {
		goto t
	}
	i = D
u:
	if i == 0 {
		j = D
		goto v
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = al
v:
	if j == 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[43])))
	if int32(uint32(s)>>16) != j {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	E = c + am
	F = s & 65535
	G = F << 3
	aL = int64(*(*uint8)(unsafe.Add(a, uint32(E+F+G&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = aL
	a8 = *(*float64)(unsafe.Add(a, uint32(E+G+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = a8
w:
	P = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = P
	Fn10157(m, b+2368, b+128, 451040, 4016760)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	p = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	o = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = p
	if 1 < uint64(o+-1) {
		goto x
	}
	Y = float64(0)
	if base.F64_gt(p, Y)|base.F64_lt(p, Y) == 1 {
		goto h
	}
	goto b
n:
	if u == 0 {
		goto b
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aE
	af = Fn10003(m, b+192)
	a = m.M
	if af == 0 {
		goto b
	}
	goto e
p:
	g = base.I32_trunc_sat_f64_u(a6)
	goto q
f:
	aG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aJ
	Fn9166(m, b+2368, b+176, 450744, b+160, 4016616, 1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto s
t:
	i = base.I32_trunc_sat_f64_u(a7)
	goto u
g:
	aM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aN
	Fn9162(m, b+2368, b+144, 444352, 4016688)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto w
h:
	H = 0
	a9 = *(*float64)(unsafe.Add(a, uint32(l1)))
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aQ == 7 {
		goto y
	}
	k = H
z:
	if k == 0 {
		l = H
		goto A
	}
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = aq
A:
	if l == 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[44])))
	if int32(uint32(t)>>16) != l {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	I = c + ar
	J = t & 65535
	K = J << 3
	aR = int64(*(*uint8)(unsafe.Add(a, uint32(I+J+K&524224))))
	L = I + K + t&65528 + 8
	R = aR
B:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = R
	ba = *(*float64)(unsafe.Add(a, uint32(L)))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ba
	N = 2
	Fn9120(m, b+256, N)
	a = m.M
	bb = *(*float64)(unsafe.Add(a, uint32(b)+256))
	d = c + base.I32_trunc_sat_f64_u(bb)
	at = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(at)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(o)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4683851089726930944
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(N)
	O = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[45])))
	if O != 0 {
		goto C
	}
	au = Fn10115(m, 451632)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(au)
	S = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = S
	aV = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aX
	Fn9394(m, b+2368, b+80, 2266080, b+64)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
D:
	T = 1
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = T
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = U
	aY = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a3
	*(*int64)(unsafe.Add(a, uint32(b))) = U
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a0
	Fn9876(m, b+2368, b+48, b+32, b+16, b)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto b
x:
	if o == 0 {
		goto b
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aP
	ap = Fn10003(m, b+112)
	a = m.M
	if ap == 0 {
		goto b
	}
	goto h
y:
	k = base.I32_trunc_sat_f64_u(a9)
	goto z
i:
	aS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aT
	Fn9162(m, b+2368, b+96, 451576, 4016832)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	L = b + 2368
	R = aU
	goto B
C:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(O)
	goto D
}
func Fn4387(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var B, a, C, D, E, F, G, H, I, J, K, L, N, i, O, P int32
	var Q, R, l, S, T, U int32
	var e, n, f, o, p, q, V, W, X, Y, g, r, s, t, u, Z int64
	var aa, ab, ac, v, ad, ae, j, af, w, x, ag, ah, ai, aj, ak, al int64
	var y, am, an, ao, ap, aq, ar, as, at, au, av, aw, h, ax, ay, az int64
	var aA, aB, aC, aD, aE, aF, aG int64
	var aH, aI, c, k, z, d, A, aJ, aK, aL float64
	B = m.G0
	a = B - 2656
	m.G0 = a
	if 33030144 <= uint32(a+608) {
		goto d
	}
	C = *(*int32)(unsafe.Add(b, _consts[3]))
	if uint32(C-(a+608)) < 131073 {
		goto d
	}
	Fn8678(m, a+608)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
d:
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = e
	n = 4663697316467703808
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = n
	f = 195
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = f
	o = 4686004483249930240
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = e
	Fn9329(m, a+576, a+352, a+336)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	p = 195
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = p
	q = 4663706112560726016
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = q
	V = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = V
	W = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = p
	Fn9898(m, a+560, a+320, a+304, a+288)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = g
	r = 4686004483249930240
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = g
	s = 4686476173738246144
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = g
	Fn9329(m, a+544, a+272, a+256)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	t = 195
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = t
	u = 4683504468686274560
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = t
	Z = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = ac
	Fn9898(m, a+592, a+240, a+224, a+208)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = 4683517662825807872
	v = *(*int64)(unsafe.Add(b, uint32(a)+600))
	if base.I32_wrap_i64(v) != 72 {
		goto g
	}
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = 1
	I = *(*int32)(unsafe.Add(b, _consts[0]))
	aH = *(*float64)(unsafe.Add(b, uint32(a)+592))
	J = *(*int32)(unsafe.Add(b, uint32(I+base.I32_trunc_sat_f64_u(aH))))
	*(*float64)(unsafe.Add(b, uint32(a)+560)) = base.F64_convert_i32_u(J)
	i = a + 560
e:
	c = *(*float64)(unsafe.Add(b, uint32(i)))
	if base.F64_gt(c, float64(0)) == 0 {
		goto b
	}
	if base.F64_le(c, float64(2.147483647e+09)) == 0 {
		goto b
	}
	if base.F64_ne(c, base.F64_trunc(c)) != 0 {
		goto b
	}
	O = base.I32_rem_s(base.I32_trunc_sat_f64_s(c), int32(4))
	k = base.F64_convert_i32_s(O)
h:
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+544)) = k
	z = k
i:
	d = base.F64_sub(float64(4), z)
	if base.F64_gt(d, float64(0)) == 0 {
		goto c
	}
	if base.F64_le(d, float64(2.147483647e+09)) == 0 {
		goto c
	}
	if base.F64_ne(d, base.F64_trunc(d)) != 0 {
		goto c
	}
	P = base.I32_rem_s(base.I32_trunc_sat_f64_s(d), int32(4))
	A = base.F64_convert_i32_s(P)
j:
	*(*float64)(unsafe.Add(b, uint32(a)+512)) = A
	y = 1
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = y
	am = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = am
	an = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = y
	ao = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = ao
	Fn8883(m, a+528, a+128, a+112)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+576)) = base.F64_convert_i32_u(l1)
	R = *(*int32)(unsafe.Add(b, _consts[0]))
	l = R + l1
	ap = int64(*(*uint8)(unsafe.Add(b, uint32(l)+uint32(_consts[46]))))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = ap
	aJ = *(*float64)(unsafe.Add(b, uint32(l)+uint32(_consts[47])))
	*(*float64)(unsafe.Add(b, uint32(a)+560)) = aJ
	if v != 1 {
		goto f
	}
	aq = *(*int64)(unsafe.Add(b, uint32(a)+536))
	if aq != 1 {
		goto f
	}
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = 1
	aK = *(*float64)(unsafe.Add(b, uint32(a)+592))
	aL = *(*float64)(unsafe.Add(b, uint32(a)+528))
	*(*float64)(unsafe.Add(b, uint32(a)+544)) = base.F64_add(aK, aL)
k:
	h = 0
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = h
	ax = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = h
	az = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = aA
	Fn9870(m, a+512, a+64, a+48, a+32)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if U == 0 {
		goto l
	}
	aB = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aE
	Fn10004(m, l0, a+16, a)
	b = m.M
m:
	m.G0 = a + 2656
	return
a:
	return
g:
	ad = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = ae
	Fn9872(m, a+400, a+192)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = j
	af = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = af
	if base.I32_wrap_i64(j) != 4 {
		goto n
	}
	w = 4616189618054758400
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = w
	x = 1
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = x
	ag = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = x
	Fn9070(m, a+400, 4, a+160, a+144)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = aj
	aI = *(*float64)(unsafe.Add(b, uint32(a)+544))
	z = aI
	goto i
n:
	if j == 1 {
		i = a + 560
		goto e
	}
	ak = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = al
	Fn9067(m, a+400, a+176)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	i = a + 400
	goto e
b:
	k = base.F64_copysign(base.F64_add(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(0.25))), float64(-4))), c)
	goto h
c:
	A = base.F64_copysign(base.F64_add(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(0.25))), float64(-4))), d)
	goto j
f:
	ar = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = at
	au = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = au
	Fn9558(m, a+400, a+96, a+80)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = aw
	goto k
l:
	aF = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(l0))) = aG
	goto m
}
func Fn4472(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var Q, b, R, S, T, U, V, W, p, e, h, X, i, k, Y, q int32
	var r, s, Z, t, aa, l, n, u, o, c, v, ab, ac, w, ad, ae int32
	var af, ag, x, ah, ai, aj, ak, j, al, am int32
	var d, an, ao, ap, aq, y, ar, as, at, au, z, av, aw, ax, ay, A int64
	var az, B, C, aA, aB, aC, aD, f, aE, aF, aG, aH, g, D, E, aI int64
	var aJ, aK, aL, aM, aN, aO, F, G, H, aP, I, aQ, J, K, aR, aS int64
	var aT, aU, aV, aW int64
	var L, N, aX, aY, aZ, a0, O, P float64
	Q = m.G0
	b = Q - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto i
	}
	R = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(R-(b+336)) < 131073 {
		goto i
	}
	Fn8678(m, b+336)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
i:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	T = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if T != 0 {
		goto m
	}
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = ao
m:
	ap = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aq
	Fn10157(m, b+320, b+192, 454784, 4193520)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if 1 < uint64(y+-1) {
		goto n
	}
	L = *(*float64)(unsafe.Add(a, uint32(b)+320))
	N = float64(0)
	if base.F64_gt(L, N)|base.F64_lt(L, N) == 1 {
		goto j
	}
k:
	p = 0
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	aX = *(*float64)(unsafe.Add(a, uint32(l2)))
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if av == 7 {
		goto o
	}
	h = p
p:
	if h == 0 {
		i = p
		goto q
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(e+h)+6)))
	i = X
q:
	if i == 0 {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(e+i<<2&28)+uint32(_consts[48])))
	if int32(uint32(k)>>16) != i {
		goto l
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e+h)+12))
	q = e + Y
	r = k & 65535
	s = r << 3
	aw = int64(*(*uint8)(unsafe.Add(a, uint32(q+r+s&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aw
	aY = *(*float64)(unsafe.Add(a, uint32(q+s+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = aY
r:
	A = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = A
	az = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = az
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = B
	t = 0
	C = A & 4294967295
	if C == 72 {
		l = t
		goto s
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aB
	Fn9115(m, b+304, b+144)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aD
	Fn10116(m, b+128)
	a = m.M
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+304))
	l = base.I32_trunc_sat_f64_u(aZ)
s:
	n = e + l
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+320))
	u = base.I32_trunc_sat_f64_u(a0)
	o = e + u
	c = t
t:
	if C != 72 {
		goto u
	}
	v = *(*int32)(unsafe.Add(a, uint32(o)))
	if v <= c {
		goto c
	}
	if uint32(v) <= uint32(c) {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if uint32(ab) <= uint32(c) {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(o)+4))
	f = *(*int64)(unsafe.Add(a, uint32(e+ac+c<<3)))
	if f == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(f) {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = f
e:
	H = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = H
	aP = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aP
	if base.I32_wrap_i64(H) != 0 {
		goto w
	}
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(u)
	I = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = I
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aQ
	Fn9424(m, b+272, b+64, c)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
w:
	j = c + 1
f:
	J = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = J
	Fn10157(m, b+256, b+48, 430240, 4193664)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aW
	Fn9870(m, b+240, b+32, b+16, b)
	a = m.M
	am = m.ExcPending
	if am == 0 {
		c = j
		goto t
	}
a:
	return
b:
	m.G0 = b + 2384
	return
j:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if W == 0 {
		goto x
	}
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = au
	goto b
n:
	if y == 0 {
		goto k
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = as
	V = Fn10003(m, b+176)
	a = m.M
	if V == 0 {
		goto k
	}
	goto j
x:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	goto b
o:
	h = base.I32_trunc_sat_f64_u(aX)
	goto p
l:
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ay
	Fn9162(m, b+240, b+160, 463288, 4193592)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto r
d:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = G
	goto e
c:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if aK != 0 {
		goto y
	}
	if l == 0 {
		goto z
	}
y:
	Fn10117(m)
	a = m.M
	aL = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aM
	Fn9116(m, b+240, b+80)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
z:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aj == 0 {
		goto A
	}
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aO
	goto b
u:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aF
	Fn9207(m, b+240, b+112)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aH
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(ae) < 3 {
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(af) <= 2 {
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(n)+4))
	g = *(*int64)(unsafe.Add(a, uint32(e+ag)+16))
	if g == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(g) {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = g
h:
	E = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if 1 < uint64(E+-1) {
		goto C
	}
	O = *(*float64)(unsafe.Add(a, uint32(b)+208))
	P = float64(0)
	if base.F64_gt(O, P)|base.F64_lt(O, P) != 1 {
		j = c
		goto f
	}
	goto c
v:
	if f&4398046511104 != 0 {
		w = b + 240
		*(*int64)(unsafe.Add(a, uint32(w)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(w))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto e
g:
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = D
	goto h
B:
	if g&4398046511104 != 0 {
		x = b + 208
		*(*int64)(unsafe.Add(a, uint32(x)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(x))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto h
C:
	if E == 0 {
		j = c
		goto f
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aJ
	ah = Fn10003(m, b+96)
	a = m.M
	if ah == 0 {
		j = c
		goto f
	}
	goto c
A:
	F = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	goto b
}
func Fn4486(m *base.Module, l0 int32) {
	a := m.M
	var q, Y, b, r, h, s, Z, aa, ab, e, ac, ad, ae, af, ag, ah int32
	var ai, t, u, aj, ak, v, k, l, f, w, al, am, x, an, y, ao int32
	var z, A, d, B, ap, aq, ar, g, i, as, c, C, at, au, av, aw int32
	var ax, ay, az, aA, aB, aC, aD, D, E, n, F, G, aE, o, aF, aG int32
	var aH, aI int32
	var j, aJ, aK, aL, aM, H, aN, aO, aP, aQ, p, I, J, K, aR, aS int64
	var aT, aU, L, aV, aW, aX, aY, aZ, a0, a1, a2, N, a3, a4, a5, a6 int64
	var O, P, a7, a8, a9, ba, bb, bc, Q, R, bd, be, bf int64
	var bg, S, T, U, V, bh, W, X float64
	_, _, _, _, _ = ai, ak, al, ay, aH
	q = 0
	Y = m.G0
	b = Y - 2544
	m.G0 = b
	r = -1
	h = q
	s = q
m:
	if r == 1 {
		d = h
		B = s
		goto f
	}
	if 33030144 <= uint32(b+480) {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(Z-(b+480)) < 131073 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2540)) = h
	Fn8678(m, b+480)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
g:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2540)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = j
	aJ = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aJ
	aK = *(*int64)(unsafe.Add(a, _consts[50]))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aK
	Fn10157(m, b+448, b+240, 742200, 5517744)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	e = b + 456
	ac = *(*int32)(unsafe.Add(a, uint32(b)+456))
	if ac == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2540)) = e
	aL = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aL
	aM = *(*int64)(unsafe.Add(a, _consts[50]))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aM
	Fn10157(m, b+432, b+224, 742200, 5517816)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if H == 0 {
		goto c
	}
	if H != 7 {
		goto n
	}
	bg = *(*float64)(unsafe.Add(a, uint32(b)+432))
	if base.I32_trunc_sat_f64_u(bg) == 0 {
		goto c
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b)+2540)) = e
	aN = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aN
	aO = *(*int64)(unsafe.Add(a, _consts[50]))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aO
	Fn10157(m, b+416, b+208, 742200, 5517888)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2540)) = e
	aP = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aQ
	Fn10157(m, b+400, b+192, 742216, 5517960)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = p
	S = *(*float64)(unsafe.Add(a, uint32(b)+400))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = S
	if p == 0 {
		goto c
	}
	if p != 7 {
		goto h
	}
	if base.I32_trunc_sat_f64_u(S) != 0 {
		goto h
	}
c:
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = I
o:
	L = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if 1 < uint64(L+-1) {
		goto p
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+416))
	U = float64(0)
	if base.F64_gt(T, U)|base.F64_lt(T, U) == 1 {
		goto i
	}
b:
	ai = 0
	t = *(*int32)(unsafe.Add(a, _consts[51]))
	u = t + 1
	*(*int32)(unsafe.Add(a, _consts[51])) = u
	aj = *(*int32)(unsafe.Add(a, _consts[52]))
	if t < aj {
		y = u
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2540)) = e
	ak = 0
	v = *(*int32)(unsafe.Add(a, _consts[51]))
	k = *(*int32)(unsafe.Add(a, _consts[52]))
	if v <= k {
		w = k
		goto q
	}
	l = k
r:
	if l != 0 {
		goto s
	}
	f = 8
t:
	if f < v {
		l = f
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[52])) = f
	w = f
q:
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[53]))
	x = Fn8674(m, am, w*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[53])) = x
	if x != 0 {
		goto u
	}
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = b + 2544
	return
v:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	aH = 0
	aI = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, _consts[51])) = aI + -1
	goto d
a:
	aD = int32(m.ExcTag)
	bf = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aD == 0 {
		goto w
	}
	m.ExcPending = 1
x:
	return
f:
	if B != 0 {
		goto y
	}
	ap = *(*int32)(unsafe.Add(a, _consts[54]))
	if ap != 0 {
		V = float64(87792)
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2540)) = d
	aq = Fn9354(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	V = base.F64_convert_i32_u(aq)
z:
	*(*int64)(unsafe.Add(a, uint32(d))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+2540)) = d
	aX = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aY
	g = b + 352
	i = b + 128
	as = m.G0
	c = as - 48
	m.G0 = c
	C = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if C == 6 {
		goto A
	}
	if C != 33 {
		goto B
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = a0
	Fn8721(m, c+32, c+16)
	a = m.M
	a1 = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = a2
	Fn8779(m, g, c)
	a = m.M
k:
	m.G0 = c + 48
	N = *(*int64)(unsafe.Add(a, uint32(b)+360))
	if 1 < uint64(N+-1) {
		goto C
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+352))
	X = float64(0)
	if base.F64_gt(W, X)|base.F64_lt(W, X) != 1 {
		goto e
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b)+2540)) = d
	Fn9120(m, b+336, 4)
	a = m.M
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a6
	O = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = O
	P = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+2540)) = d
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = O
	Fn9303(m, b+320, b+96, b+80, 132808088)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2540)) = d
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bc
	Fn9306(m, b+288, b+64, b+48)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = -536561674354688
	*(*int32)(unsafe.Add(a, uint32(b)+2540)) = d
	Q = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = R
	bd = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = be
	*(*int64)(unsafe.Add(a, uint32(b))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Q
	Fn9895(m, b+264, b+32, b+16, b, 1, b+280)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto v
h:
	J = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = J
	K = 4694622936424775680
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+2540)) = e
	aR = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = J
	Fn9889(m, b+384, b+176, b+160)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aU
	goto o
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto d
p:
	if L == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2540)) = e
	aV = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aW
	ah = Fn10003(m, b+144)
	a = m.M
	if ah == 0 {
		goto b
	}
	goto i
j:
	ao = *(*int32)(unsafe.Add(a, _consts[53]))
	z = ao + y*164 + -164
	A = b + 260
	if A == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	d = e
	B = 0
	goto f
u:
	an = *(*int32)(unsafe.Add(a, _consts[51]))
	y = an
	goto j
s:
	f = l << 1
	goto t
E:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	ay = 0
	az = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, _consts[51])) = az + -1
	goto d
A:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	at = *(*int32)(unsafe.Add(a, _consts[0]))
	bh = *(*float64)(unsafe.Add(a, uint32(i)))
	au = *(*int32)(unsafe.Add(a, uint32(at+base.I32_trunc_sat_f64_u(bh))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au)+uint32(_consts[19]))))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(int32(uint32(av)>>4) & 1)
	goto k
B:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	goto k
e:
	*(*int32)(unsafe.Add(a, uint32(b)+2540)) = d
	Fn10017(m, 42, 243456)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	if N == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2540)) = d
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a4
	aw = Fn10003(m, b+112)
	a = m.M
	if aw != 0 {
		goto D
	}
	goto e
w:
	D = int32(bf)
	m.G0 = b
	E = *(*int32)(unsafe.Add(a, uint32(D+4)))
	n = *(*int32)(unsafe.Add(a, uint32(D)))
	F = b + 260
	G = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if G == 0 {
		goto l
	}
	if F == 0 {
		goto l
	}
	aE = *(*int32)(unsafe.Add(a, uint32(n)))
	if aE == F {
		goto F
	}
	o = 0
G:
	if o != 0 {
		aF = *(*int32)(unsafe.Add(a, uint32(b)+2540))
		r = o
		h = aF
		s = E
		goto m
	}
	Fn66(m, n, E)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	o = G
	goto G
}
func Fn4599(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var V, b, W, X, q, c, d, Y, e, l, Z, r, s, t, aa, ab int32
	var ac, u, f, ad, g, n, ae, v, w, x, af, ag, y, h, ah, i int32
	var o, ai, z, A, B, aj, ak, al, C, j, am, k, p, an, D, E int32
	var F, ao, ap, aq int32
	var G, ar, as, at, au, av, aw, ax, ay, H, I, az, aA, aB, aC, aD int64
	var aE, aF, aG, aH, aI, J, K, L, N, aJ, aK, aL, aM, aN, aO, aP int64
	var aQ, aR, aS, O, P, aT, aU, aV, aW, aX, aY, aZ, a0, Q, R, S int64
	var T, a1, a2, a3, a4, U int64
	var a5, a6, a7, a8, a9, ba, bb, bc float64
	V = m.G0
	b = V - 2448
	m.G0 = b
	if 33030144 <= uint32(b+400) {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(W-(b+400)) < 131073 {
		goto b
	}
	Fn8678(m, b+400)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
b:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = G
	q = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	a5 = *(*float64)(unsafe.Add(a, uint32(l2)))
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ar == 7 {
		goto g
	}
	d = q
h:
	if d == 0 {
		e = q
		goto i
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = Y
i:
	if e == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[55])))
	if int32(uint32(l)>>16) != e {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	r = c + Z
	s = l & 65535
	t = s << 3
	as = int64(*(*uint8)(unsafe.Add(a, uint32(r+s+t&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = as
	a6 = *(*float64)(unsafe.Add(a, uint32(r+t+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = a6
j:
	av = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ay
	Fn10157(m, b+368, b+272, 163968, 3859008)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	H = 2
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = H
	I = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = I
	az = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	aD = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aB
	Fn9876(m, b+352, b+256, b+240, b+224, b+208)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	u = 0
	a7 = *(*float64)(unsafe.Add(a, uint32(l2)))
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aF == 7 {
		goto k
	}
	f = u
l:
	if f == 0 {
		g = u
		goto m
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = ad
m:
	if g == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[56])))
	if int32(uint32(n)>>16) != g {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	v = c + ae
	w = n & 65535
	x = w << 3
	aG = int64(*(*uint8)(unsafe.Add(a, uint32(v+w+x&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aG
	a8 = *(*float64)(unsafe.Add(a, uint32(v+x+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = a8
n:
	J = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = K
	L = 4636103972657037312
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = L
	N = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aJ
	Fn9870(m, b+352, b+176, b+160, b+144)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	y = 0
	a9 = *(*float64)(unsafe.Add(a, uint32(l2)))
	aL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aL == 7 {
		goto o
	}
	h = y
p:
	if h == 0 {
		i = y
		goto q
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = ah
q:
	if i == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[57])))
	if int32(uint32(o)>>16) != i {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	z = c + ai
	A = o & 65535
	B = A << 3
	aM = int64(*(*uint8)(unsafe.Add(a, uint32(z+A+B&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aM
	ba = *(*float64)(unsafe.Add(a, uint32(z+B+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = ba
r:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aS
	Fn10157(m, b+352, b+112, 163984, 3859224)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = P
	aT = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aV
	Fn9870(m, b+352, b+96, b+80, b+64)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	C = 0
	bb = *(*float64)(unsafe.Add(a, uint32(l2)))
	aX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aX == 7 {
		goto s
	}
	j = C
t:
	if j == 0 {
		k = C
		goto u
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = am
u:
	if k == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[58])))
	if int32(uint32(p)>>16) != k {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	D = c + an
	E = p & 65535
	F = E << 3
	aY = int64(*(*uint8)(unsafe.Add(a, uint32(D+E+F&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aY
	bc = *(*float64)(unsafe.Add(a, uint32(D+F+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = bc
v:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = R
	S = 4636244710145392640
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = S
	T = 1
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Q
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a1
	Fn9870(m, b+352, b+32, b+16, b)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aq == 0 {
		goto w
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a4
x:
	m.G0 = b + 2448
	return
a:
	return
g:
	d = base.I32_trunc_sat_f64_u(a5)
	goto h
c:
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = au
	Fn9162(m, b+352, b+288, 443768, 3858936)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto j
k:
	f = base.I32_trunc_sat_f64_u(a7)
	goto l
d:
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aI
	Fn9162(m, b+352, b+192, 444056, 3859080)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto n
o:
	h = base.I32_trunc_sat_f64_u(a9)
	goto p
e:
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aO
	Fn9162(m, b+352, b+128, 443768, 3859152)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto r
s:
	j = base.I32_trunc_sat_f64_u(bb)
	goto t
f:
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a0
	Fn9162(m, b+352, b+48, 444056, 3859296)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto v
w:
	U = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(l0))) = U
	goto x
}
func Fn4813(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var L, b, N, O, P, t, k, c, Q, u, R, S, d, T, U, V int32
	var W, X, Y int32
	var e, Z, aa, l, ab, v, ac, ad, ae, af, ag, w, ah, n, o, ai int64
	var p, aj, i, x, y, z, ak, q, A, B, C, D, al, r, E, F int64
	var G, am, s, an, ao, ap, aq, ar, as, at, au, av, H, I, j, J int64
	var K, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH int64
	var f, aI, aJ, aK, aL, g, h, aM float64
	L = m.G0
	b = L - 2512
	m.G0 = b
	if 33030144 <= uint32(b+464) {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(N-(b+464)) < 131073 {
		goto e
	}
	Fn8678(m, b+464)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
e:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = e
	P = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if P != 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l5))) = 0
i:
	Z = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aa
	f = *(*float64)(unsafe.Add(a, uint32(l4)))
	l = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	t = 3
	Fn9120(m, b+416, t)
	a = m.M
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	aI = *(*float64)(unsafe.Add(a, uint32(b)+416))
	c = k + base.I32_trunc_sat_f64_u(aI)
	Q = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(Q)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(l)
	ab = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(ab)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681662236953935872
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+432))
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = aJ
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(t)
	u = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[59])))
	if u != 0 {
		goto j
	}
	R = Fn10115(m, 181552)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(R)
	v = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = v
	ac = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ae
	Fn9394(m, b+368, b+248, 2167728, b+232)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
k:
	d = k + l1
	aK = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = aK
	af = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ag
	w = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = w
	ah = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ah
	Fn10157(m, b+368, b+216, 100784, 2776272)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = n
	ai = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ai
	aL = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = n
	Fn10157(m, b+368, b+200, 127048, 2776344)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = p
	aj = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aj
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = i
	g = *(*float64)(unsafe.Add(a, uint32(b)+416))
	x = p + -1
	if 3 < uint64(x) {
		goto b
	}
	switch base.I32_wrap_i64(x) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto l
	}
	y = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(y) {
		goto m
	}
	z = y
n:
	q = z
f:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	h = *(*float64)(unsafe.Add(a, uint32(b)+448))
	A = *(*int64)(unsafe.Add(a, uint32(b)+456))
	B = A + -1
	if 3 < uint64(B) {
		goto c
	}
	switch base.I32_wrap_i64(B) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto o
	}
	C = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(C) {
		goto p
	}
	D = C
q:
	r = D
g:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = -536561674227640
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = r
	E = l + -1
	if 3 < uint64(E) {
		goto d
	}
	switch base.I32_wrap_i64(E) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto r
	}
	F = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(F) {
		goto s
	}
	G = F
t:
	s = G
h:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = s
	an = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = as
	Fn9895(m, b+368, b+184, b+168, b+152, 5, b+296)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	at = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = at
	aM = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = aM
	au = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = av
	Fn10157(m, b+368, b+136, 135208, 2776416)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = I
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = j
	J = 195
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = J
	K = 4683885724343205888
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = j
	aw = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = H
	ay = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = K
	aA = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aB
	Fn9924(m, b+368, b+120, b+104, b+88, b+72, b+56, b+40)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Y == 0 {
		goto u
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aF
	Fn10004(m, l0, b+24, b+8)
	a = m.M
v:
	m.G0 = b + 2512
	return
a:
	return
j:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(u)
	goto k
b:
	q = p<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto f
l:
	if base.F64_ge(g, float64(0)) == 0 {
		goto w
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto b
	}
w:
	ak = Fn9997(m, g)
	a = m.M
	q = ak
	goto f
m:
	z = 9221120237041090560
	goto n
c:
	r = A<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto g
o:
	if base.F64_ge(h, float64(0)) == 0 {
		goto x
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto c
	}
x:
	al = Fn9997(m, h)
	a = m.M
	r = al
	goto g
p:
	D = 9221120237041090560
	goto q
d:
	s = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto h
r:
	if base.F64_ge(f, float64(0)) == 0 {
		goto y
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto d
	}
y:
	am = Fn9997(m, f)
	a = m.M
	s = am
	goto h
s:
	G = 9221120237041090560
	goto t
u:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aH
	goto v
}
func Fn4893(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var s, a, t, u, v, h, i, w, j, x, y, z, A, k, B, l int32
	var C, D, E, F, G, H, I, J, K, L, N, O int32
	var c, P, Q, R, S, n, o, T, U, V, W, d, X, Y, Z, aa int64
	var g, ab, ac, ad, ae, af, ag, ah, ai, e, aj, ak, al, am, an, ao int64
	var ap, aq, p, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD int64
	var aE, aF, aG, aH, aI, f, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS int64
	var aT, aU int64
	var aV, aW, q, r float64
	s = m.G0
	a = s - 2720
	m.G0 = a
	if 33030144 <= uint32(a+672) {
		goto c
	}
	t = *(*int32)(unsafe.Add(b, _consts[3]))
	if uint32(t-(a+672)) < 131073 {
		goto c
	}
	Fn8678(m, a+672)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
c:
	c = 0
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
	P = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = Q
	Fn9550(m, a+656, a+464)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = 0
	i = *(*int32)(unsafe.Add(b, _consts[2]))
	w = Fn10113(m, i+5956, h)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+640)) = base.F64_convert_i32_u(w)
	j = *(*int32)(unsafe.Add(b, _consts[0]))
	aV = *(*float64)(unsafe.Add(b, uint32(a)+656))
	x = *(*int32)(unsafe.Add(b, uint32(j+base.I32_trunc_sat_f64_u(aV))+12))
	if x == h {
		goto h
	}
	R = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = S
	Fn10157(m, a+608, a+448, 129848, 5509968)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = n
	o = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = n
	T = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = W
	Fn9870(m, a+624, a+432, a+416, a+400)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
i:
	g = *(*int64)(unsafe.Add(b, uint32(a)+632))
	if g == 0 {
		goto d
	}
	aW = *(*float64)(unsafe.Add(b, uint32(a)+624))
	k = base.I32_trunc_sat_f64_u(aW)
	if g != 7 {
		goto j
	}
	if k == 0 {
		goto d
	}
j:
	B = Fn10113(m, i+5957, 0)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+608)) = base.F64_convert_i32_u(B)
	l = base.I32_wrap_i64(g)
	if l == 81 {
		goto k
	}
	if l != 72 {
		goto l
	}
	C = *(*int32)(unsafe.Add(b, uint32(j+k)+12))
	if C == 0 {
		goto m
	}
	ab = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = ac
	Fn10157(m, a+560, a+192, 97256, 5510040)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = af
	ag = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = ai
	Fn9870(m, a+576, a+176, a+160, a+144)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
n:
	an = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = an
	ao = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = ao
e:
	O = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if O == 0 {
		goto o
	}
	aP = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aS
	Fn10004(m, l0, a+16, a)
	b = m.M
p:
	m.G0 = a + 2720
	return
a:
	return
h:
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = d
	X = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = d
	Fn8724(m, a+624, a+384, a+368, a+352)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto i
f:
	aN = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = aO
	goto e
b:
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = f
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = f
	Fn9106(m, a+576, a+240, a+224, a+208)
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
l:
	aB = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aC
	Fn10157(m, a+544, a+80, 97256, 6292680)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = aI
	Fn9870(m, a+592, a+64, a+48, a+32)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto e
k:
	ap = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = aq
	Fn8778(m, a+496, a+336)
	b = m.M
	p = *(*int64)(unsafe.Add(b, uint32(a)+504))
	if 1 < uint64(p+-1) {
		goto q
	}
	q = *(*float64)(unsafe.Add(b, uint32(a)+496))
	r = float64(0)
	if base.F64_gt(q, r)|base.F64_lt(q, r) == 1 {
		goto g
	}
	goto b
m:
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = e
	aj = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = aj
	ak = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = al
	am = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = e
	Fn8733(m, a+576, a+128, a+112, a+96)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto n
g:
	at = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = at
	au = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = au
	Fn10157(m, a+560, a+304, 97256, 5510112)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = aA
	Fn9870(m, a+576, a+288, a+272, a+256)
	b = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto f
q:
	if p == 0 {
		goto b
	}
	ar = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = as
	G = Fn10003(m, a+320)
	b = m.M
	if G == 0 {
		goto b
	}
	goto g
o:
	aT = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(l0))) = aU
	goto p
}
func Fn4971(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var V, b, W, X, q, c, d, Y, e, l, Z, r, s, t, aa, ab int32
	var ac, u, f, ad, g, n, ae, v, w, x, af, ag, y, h, ah, i int32
	var o, ai, z, A, B, aj, ak, al, C, j, am, k, p, an, D, E int32
	var F, ao, ap, aq int32
	var G, ar, as, at, au, av, aw, ax, ay, H, I, az, aA, aB, aC, aD int64
	var aE, aF, aG, aH, aI, J, K, L, N, aJ, aK, aL, aM, aN, aO, aP int64
	var aQ, aR, aS, O, P, aT, aU, aV, aW, aX, aY, aZ, a0, Q, R, S int64
	var T, a1, a2, a3, a4, U int64
	var a5, a6, a7, a8, a9, ba, bb, bc float64
	V = m.G0
	b = V - 2448
	m.G0 = b
	if 33030144 <= uint32(b+400) {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(W-(b+400)) < 131073 {
		goto b
	}
	Fn8678(m, b+400)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
b:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = G
	q = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	a5 = *(*float64)(unsafe.Add(a, uint32(l2)))
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ar == 7 {
		goto g
	}
	d = q
h:
	if d == 0 {
		e = q
		goto i
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = Y
i:
	if e == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[60])))
	if int32(uint32(l)>>16) != e {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	r = c + Z
	s = l & 65535
	t = s << 3
	as = int64(*(*uint8)(unsafe.Add(a, uint32(r+s+t&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = as
	a6 = *(*float64)(unsafe.Add(a, uint32(r+t+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = a6
j:
	av = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ay
	Fn10157(m, b+368, b+272, 163968, 3937344)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	H = 2
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = H
	I = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = I
	az = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	aD = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aB
	Fn9876(m, b+352, b+256, b+240, b+224, b+208)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	u = 0
	a7 = *(*float64)(unsafe.Add(a, uint32(l2)))
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aF == 7 {
		goto k
	}
	f = u
l:
	if f == 0 {
		g = u
		goto m
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = ad
m:
	if g == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[61])))
	if int32(uint32(n)>>16) != g {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	v = c + ae
	w = n & 65535
	x = w << 3
	aG = int64(*(*uint8)(unsafe.Add(a, uint32(v+w+x&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aG
	a8 = *(*float64)(unsafe.Add(a, uint32(v+x+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = a8
n:
	J = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = K
	L = 4636103972657037312
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = L
	N = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aJ
	Fn9870(m, b+352, b+176, b+160, b+144)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	y = 0
	a9 = *(*float64)(unsafe.Add(a, uint32(l2)))
	aL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aL == 7 {
		goto o
	}
	h = y
p:
	if h == 0 {
		i = y
		goto q
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = ah
q:
	if i == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[62])))
	if int32(uint32(o)>>16) != i {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	z = c + ai
	A = o & 65535
	B = A << 3
	aM = int64(*(*uint8)(unsafe.Add(a, uint32(z+A+B&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aM
	ba = *(*float64)(unsafe.Add(a, uint32(z+B+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = ba
r:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aS
	Fn10157(m, b+352, b+112, 163984, 3937560)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = P
	aT = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aV
	Fn9870(m, b+352, b+96, b+80, b+64)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	C = 0
	bb = *(*float64)(unsafe.Add(a, uint32(l2)))
	aX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aX == 7 {
		goto s
	}
	j = C
t:
	if j == 0 {
		k = C
		goto u
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = am
u:
	if k == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[63])))
	if int32(uint32(p)>>16) != k {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	D = c + an
	E = p & 65535
	F = E << 3
	aY = int64(*(*uint8)(unsafe.Add(a, uint32(D+E+F&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aY
	bc = *(*float64)(unsafe.Add(a, uint32(D+F+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = bc
v:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = R
	S = 4636244710145392640
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = S
	T = 1
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Q
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a1
	Fn9870(m, b+352, b+32, b+16, b)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aq == 0 {
		goto w
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a4
x:
	m.G0 = b + 2448
	return
a:
	return
g:
	d = base.I32_trunc_sat_f64_u(a5)
	goto h
c:
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = au
	Fn9162(m, b+352, b+288, 443768, 3937272)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto j
k:
	f = base.I32_trunc_sat_f64_u(a7)
	goto l
d:
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aI
	Fn9162(m, b+352, b+192, 444056, 3937416)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto n
o:
	h = base.I32_trunc_sat_f64_u(a9)
	goto p
e:
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aO
	Fn9162(m, b+352, b+128, 443768, 3937488)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto r
s:
	j = base.I32_trunc_sat_f64_u(bb)
	goto t
f:
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a0
	Fn9162(m, b+352, b+48, 444056, 3937632)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto v
w:
	U = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(l0))) = U
	goto x
}
func Fn5047(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var K, b, L, N, e, c, p, O, P, Q, R, S, T, U, V, W int32
	var q, X, Y, Z, aa, r, s, l, i, ab, ac, ad, ae, f, t, af int32
	var j, ag, u, g, ah, v, ai, aj, w, k, ak, x, al, am, h int32
	var d, y, an, ao, ap, aq, n, ar, as, at, au, z, av, A, aw, B int64
	var C, D, ax, ay, az, aA, aB, E, aC, aD, aE, aF, aG, aH, F, aI int64
	var aJ, aK, aL, aM, aN, aO, G, aP, aQ, aR, H, aS, aT, aU, aV, aW int64
	var I, aX, aY, aZ, o, a0, a1, a2, a3, a4, a5, J, a6, a7 float64
	K = m.G0
	b = K - 2592
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(L-(b+512)) < 131073 {
		goto c
	}
	Fn8678(m, b+512)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
c:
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
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 37
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	c = e + l1
	I = *(*float64)(unsafe.Add(a, uint32(c)+8))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	y = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	aX = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = y
	an = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = an
	Fn10157(m, b+464, b+288, 588048, 4521552)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+472))
	if P != 72 {
		goto h
	}
	aY = *(*float64)(unsafe.Add(a, uint32(b)+464))
	Q = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(aY))))
	n = 1
	o = base.F64_convert_i32_u(Q)
i:
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = base.I64_extend_i32_u(p) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = o
	if p&255 != 1 {
		goto d
	}
	if n != 1 {
		goto d
	}
	if base.F64_lt(I, o) != 0 {
		goto e
	}
j:
	w = 2
	Fn9120(m, b+496, w)
	a = m.M
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+496))
	k = e + base.I32_trunc_sat_f64_u(a7)
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(w)
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 4607182418800017408
	ak = 1
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(ak)
	x = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[64])))
	if x != 0 {
		goto k
	}
	al = Fn10115(m, 588096)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(al)
	H = 72
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = H
	aS = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aU
	Fn9394(m, b+2576, b+224, 2344416, b+208)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	h = b + 496
b:
	aV = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aW
	m.G0 = b + 2592
	return
a:
	return
h:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ap
	Fn9872(m, b+2576, b+272)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	n = aq
	o = aZ
	goto i
e:
	a0 = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = a0
	z = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = z
	av = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = av
	Fn10157(m, b+416, b+192, 588048, 4521624)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	a1 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = a1
	A = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = A
	aw = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aw
	Fn9067(m, b+400, b+176)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+400))
	B = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if base.I32_wrap_i64(B) != 4 {
		goto l
	}
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = C
	D = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = C
	Fn9085(m, b+368, b+160)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+376))
	q = base.B2i32(ax == 1)
m:
	if B != 1 {
		goto f
	}
	if q == 0 {
		goto f
	}
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+368))
	X = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(X)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_add(a2, a3)
g:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aF
	Fn9878(m, b+448, b+112, b+96)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = 2
	r = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	s = int32(*(*uint16)(unsafe.Add(a, uint32(r<<1)+uint32(_consts[66]))))
	l = r * 12
	i = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[67])))
	ab = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[68])))
	if uint32(ab) <= uint32(i) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[67]))) = i + s
	ac = *(*int32)(unsafe.Add(a, _consts[69]))
	ad = 72
	*(*uint8)(unsafe.Add(a, uint32(ac+int32(uint32(i)>>4)))) = uint8(ad)
	f = i
o:
	t = 0
	af = *(*int32)(unsafe.Add(a, _consts[0]))
	j = af + f
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = f + 16
	*(*int32)(unsafe.Add(a, uint32(j))) = t
	aG = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aH
	Fn10109(m, f, 0, b+80)
	a = m.M
	a5 = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = a5
	F = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = F
	aI = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aK
	Fn9900(m, b+336, b+64, b+48)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aM
	Fn10112(m, f, 1, b+32)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 72
	J = base.F64_convert_i32_u(f)
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = J
	u = 2
	Fn9120(m, b+2576, u)
	a = m.M
	aN = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aO
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+400))
	g = e + base.I32_trunc_sat_f64_u(a6)
	ah = 18434
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(ah)
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = J
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 0
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(u)
	v = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[70])))
	if v != 0 {
		goto p
	}
	ai = Fn10115(m, 588064)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(ai)
	G = 72
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	aP = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b))) = aR
	Fn9394(m, b+2576, b+16, 2344344, b)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	h = b + 400
	goto b
d:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = au
	S = Fn10149(m, b+256, b+240)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != -1 {
		goto j
	}
	goto e
l:
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = 4607182418800017408
	q = 1
	goto m
f:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aB
	Fn9558(m, b+2576, b+144, b+128)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	E = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(E)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = a4
	if uint32(base.I32_wrap_i64(E)) < 3 {
		goto g
	}
	Fn10056(m, l1)
	a = m.M
	goto g
n:
	ae = Fn10019(m, s, 72)
	a = m.M
	f = ae
	goto o
p:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(v)
	h = b + 400
	goto b
k:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(x)
	h = b + 496
	goto b
}
func Fn5113(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var I, b, J, K, L, f, g, N, O, P, Q, i, j, e, R, S int32
	var l, T, U, n, d, V, W, o, X, Y, Z, aa, ab int32
	var c, p, q, ac, ad, r, h, s, t, ae, af, ag, ah, ai, aj, ak int64
	var al, u, am, an, ao, v, ap, aq, ar, as, at, w, x, y, k, au int64
	var z, av, aw, ax, ay, az, A, B, aA, aB, aC, aD, aE, aF, aG, aH int64
	var aI, aJ, aK, aL, aM, aN, C int64
	var aO, D, aP, aQ, aR, aS, E, aT, F, G, aU, aV, aW, aX, H float64
	I = m.G0
	b = I - 2608
	m.G0 = b
	if 33030144 <= uint32(b+560) {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(J-(b+560)) < 131073 {
		goto b
	}
	Fn8678(m, b+560)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	p = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if p == c {
		goto c
	}
	q = 7
	if p != q {
		goto d
	}
	aO = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(aO) == 0 {
		goto c
	}
d:
	ac = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ad
	Fn10157(m, b+496, b+288, 607976, 5905896)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = r
	D = *(*float64)(unsafe.Add(a, uint32(b)+496))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = D
	if base.I32_wrap_i64(r) != 7 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(D) == 0 {
		C = q
		H = float64(0)
		goto f
	}
e:
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	g = f + l1
	aP = *(*float64)(unsafe.Add(a, uint32(g)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = aP
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = h
	s = int64(*(*uint8)(unsafe.Add(a, uint32(g)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = s
	aQ = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[71])))
	t = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[72]))))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = aQ
	ae = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ah = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = t
	Fn9876(m, b+480, b+272, b+256, b+240, b+224)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = al
	Fn9900(m, b+528, b+208, b+192)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	aR = *(*float64)(unsafe.Add(a, uint32(g)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = aR
	u = int64(*(*uint8)(unsafe.Add(a, uint32(g)+1120)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = u
	am = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = am
	Fn10157(m, b+448, b+176, 487464, 5905968)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 2
	ao = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ao
	aS = *(*float64)(unsafe.Add(a, uint32(b)+448))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = aS
	v = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = v
	E = float64(1)
	aT = *(*float64)(unsafe.Add(a, uint32(b)+480))
	if base.I32_trunc_sat_f64_u(aT) != 0 {
		goto g
	}
	F = float64(0)
h:
	if base.I32_wrap_i64(v) != 0 {
		goto i
	}
	G = F
j:
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = G
	ap = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if ap&4294967167 != 67 {
		goto k
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ar
l:
	w = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = x
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = 4695707467206623232
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = y
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = k
	i = 3
	Fn10143(m, b+384, i, b+336)
	a = m.M
	au = *(*int64)(unsafe.Add(a, uint32(b)+392))
	aU = *(*float64)(unsafe.Add(a, uint32(b)+384))
	j = Fn10106(m, 0, 2)
	a = m.M
	Fn9120(m, b+432, i)
	a = m.M
	aV = *(*float64)(unsafe.Add(a, uint32(b)+432))
	e = f + base.I32_trunc_sat_f64_u(aV)
	R = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(R)
	S = 1799
	*(*uint16)(unsafe.Add(a, uint32(e)+17)) = uint16(S)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4688354277037441024
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = k
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(i)
	l = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[73])))
	if l != 0 {
		goto m
	}
	T = Fn10115(m, 868720)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(T)
	z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = z
	av = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ax
	Fn9394(m, b+384, b+144, 2581296, b+128)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
n:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = az
	Fn10112(m, j, 0, b+112)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+j))) = 1
	n = 4
	Fn9120(m, b+416, n)
	a = m.M
	aW = *(*float64)(unsafe.Add(a, uint32(b)+416))
	d = f + base.I32_trunc_sat_f64_u(aW)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(au)
	V = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(V)
	W = 1864
	*(*uint16)(unsafe.Add(a, uint32(d)+18)) = uint16(W)
	A = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = A
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = aU
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = base.F64_convert_i32_u(j)
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = A
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(n)
	o = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[74])))
	if o != 0 {
		goto o
	}
	X = Fn10115(m, 868760)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(X)
	B = 72
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	aA = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aC
	Fn9394(m, b+384, b+96, 2581368, b+80)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
p:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aK
	Fn9876(m, b+384, b+64, b+48, b+32, b+16)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b))) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aM
	Fn10157(m, b+384, b, 843928, 5906040)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+392))
	aX = *(*float64)(unsafe.Add(a, uint32(b)+384))
	C = aN
	H = aX
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*float64)(unsafe.Add(a, uint32(l0))) = H
	m.G0 = b + 2608
	return
a:
	return
c:
	Fn10017(m, 42, 96968)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	F = E
	goto h
i:
	G = E
	goto j
k:
	as = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = at
	Fn9072(m, b+384, b+160)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto l
m:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(l)
	goto n
o:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(o)
	goto p
}
func Fn5133(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var G, b, H, I, J, i, l, K, L, N, O, P, j, Q, R, S int32
	var T, U, V, W, X, Y, e, Z, aa, ab, ac, ad int32
	var c, n, f, ae, af, ag, ah, ai, aj, o, ak, p, al, q, r, am int64
	var an, s, ao, ap, t, u, v, w, g, aq, ar, k, as, at, au, x int64
	var y, h, z, A, av, aw, ax, ay, az, aA, aB, aC, B int64
	var aD, d, C, D, E, F float64
	G = m.G0
	b = G - 2592
	m.G0 = b
	if 33030144 <= uint32(b+544) {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(H-(b+544)) < 131073 {
		goto f
	}
	Fn8678(m, b+544)
	a = m.M
	I = m.ExcPending
	if I != 0 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	i = J + l1
	l = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if uint32(l&251) < 3 {
		goto c
	}
	if l&127 == 67 {
		goto c
	}
	n = int64(*(*uint8)(unsafe.Add(a, uint32(i)+32)))
	if n == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = n
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = f
	aD = *(*float64)(unsafe.Add(a, uint32(i)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = aD
	ae = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f
	Fn9881(m, b+496, b+288, b+272)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aj
	Fn9166(m, b+480, b+256, 96504, b+240, 3751152, 1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
g:
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ac == 0 {
		goto k
	}
	aB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aC
l:
	m.G0 = b + 2592
	return
a:
	return
m:
	Fn10017(m, 42, 96824)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	N = Fn9404(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(N)
	o = 7
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = o
	ak = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ak
	Fn10157(m, b+512, b+224, 435776, 2257152)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+520))
	switch j {
	case 0:
		goto n
	case 1:
		d = float64(216)
		goto b
	case 2:
		goto o
	case 3:
		goto h
	case 4:
		goto p
	case 5:
		goto q
	case 6:
		goto r
	default:
	}
	if j == 67 {
		goto s
	}
	if j != 195 {
		goto h
	}
s:
	d = float64(2856)
b:
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = d
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = p
	al = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = al
	Q = Fn10129(m, b+208, 96600, 8)
	a = m.M
	if Q == 0 {
		goto d
	}
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = q
	r = 4691230187138842624
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = q
	Fn9239(m, b+480, b+192, 1230987464)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = an
	Fn10157(m, b+464, b+176, 435792, 3751224)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if 1 < uint64(s+-1) {
		goto t
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+464))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) == 1 {
		goto i
	}
d:
	W = *(*int32)(unsafe.Add(a, _consts[49]))
	if W == 0 {
		goto u
	}
	e = 35130656
e:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = h
	z = *(*int64)(unsafe.Add(a, uint32(e)+8))
	A = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = z
	av = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	aw = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = av
	Fn9881(m, b+432, b+48, b+32)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+456))
	if aa == 0 {
		goto m
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b))) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aA
	Fn9166(m, b+416, b+16, 436832, b, 3751296, 1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto g
o:
	d = float64(96584)
	goto b
h:
	d = float64(111656)
	goto b
p:
	d = float64(96632)
	goto b
q:
	d = float64(96616)
	goto b
r:
	d = float64(96600)
	goto b
n:
	d = float64(536)
	goto b
i:
	t = 4691230187138842624
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = t
	u = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = u
	Fn9239(m, b+368, b+144, 1230987464)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = w
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	aq = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ar
	Fn9870(m, b+368, b+128, b+112, b+96)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto g
t:
	if s == 0 {
		goto d
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ap
	T = Fn10003(m, b+160)
	a = m.M
	if T == 0 {
		goto d
	}
	goto i
u:
	k = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = k
	as = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = as
	if 1 < uint64(k+-1) {
		goto v
	}
	E = *(*float64)(unsafe.Add(a, uint32(l4)))
	F = float64(0)
	if base.F64_gt(E, F)|base.F64_lt(E, F) == 1 {
		e = b + 448
		goto e
	}
j:
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = x
	y = 4691231424089423872
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x
	Fn9239(m, b+448, b+64, -1368812677)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	e = b + 448
	goto e
v:
	if k == 0 {
		goto j
	}
	at = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = au
	X = Fn10003(m, b+80)
	a = m.M
	if X == 0 {
		goto j
	}
	e = b + 448
	goto e
k:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	goto l
}
func Fn5942(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var B, b, C, D, E, c, F, G, H, I, J, K, L, N, O, P int32
	var Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac int32
	var d, g, ad, ae, af, ag, ah, ai, aj, ak, al, h, am, an, i, ao int64
	var ap, aq, ar, j, as, at, k, l, au, av, n, aw, ax, e, ay, az int64
	var o, p, f, q, r, s, aA, t, u, aB, aC, aD, aE, v, aF, aG int64
	var w, x, y, aH, aI, aJ, aK, aL, aM int64
	var aN, aO, aP, aQ, z, A, aR, aS float64
	B = m.G0
	b = B - 2688
	m.G0 = b
	if 33030144 <= uint32(b+640) {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(C-(b+640)) < 131073 {
		goto e
	}
	Fn8678(m, b+640)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
e:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = d
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	c = E + l1
	aN = *(*float64)(unsafe.Add(a, uint32(c)+472))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = d
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+480)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = g
	ad = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ad
	F = Fn10129(m, b+416, 125968, 1)
	a = m.M
	if F != 0 {
		goto b
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = af
	G = Fn10129(m, b+400, 125984, 1)
	a = m.M
	if G != 0 {
		goto b
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ah
	H = Fn10129(m, b+384, 125992, 1)
	a = m.M
	if H != 0 {
		goto b
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aj
	I = Fn10129(m, b+368, 46576, 1)
	a = m.M
	if I != 0 {
		goto b
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = al
	J = Fn10129(m, b+352, 282936, 1)
	a = m.M
	if J != 0 {
		goto b
	}
	h = 67
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = h
	am = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = an
	i = 4693142237859545088
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = h
	K = Fn10154(m, b+336, b+320)
	a = m.M
	if K != 0 {
		goto b
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ap
	L = Fn10129(m, b+304, 97272, 1)
	a = m.M
	if L != 0 {
		goto b
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ar
	N = Fn10129(m, b+288, 125960, 1)
	a = m.M
	if N != 0 {
		goto b
	}
	j = 67
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = j
	as = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = at
	k = 4693142306579021824
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	O = Fn10154(m, b+272, b+256)
	a = m.M
	if O != 0 {
		goto b
	}
	l = 67
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = l
	au = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = av
	n = 4693142375298498560
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = l
	P = Fn10154(m, b+240, b+224)
	a = m.M
	if P != 0 {
		goto b
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ax
	Q = Fn10129(m, b+208, 127592, 1)
	a = m.M
	if Q != 0 {
		goto g
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = e
	ay = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	R = Fn10154(m, b+192, b+176)
	a = m.M
	if R == 0 {
		goto h
	}
	Fn5927(m, b+480, l1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	o = 4687814554267156480
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = o
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = p
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	Fn5928(m, l0, l1, b+160, b+144)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
c:
	m.G0 = b + 2688
	return
a:
	return
h:
	aO = *(*float64)(unsafe.Add(a, uint32(c)+568))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = aO
	s = int64(*(*uint8)(unsafe.Add(a, uint32(c)+576)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = s
	aA = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aA
	Fn10157(m, b+480, b+128, 569600, 4488864)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 37
	aP = *(*float64)(unsafe.Add(a, uint32(b)+480))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = aP
	t = *(*int64)(unsafe.Add(a, uint32(b)+488))
	aQ = *(*float64)(unsafe.Add(a, uint32(c)+472))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = t
	u = int64(*(*uint8)(unsafe.Add(a, uint32(c)+480)))
	aB = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = t
	aC = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = u
	aE = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aE
	Fn9870(m, b+432, b+112, b+96, b+80)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if 1 < uint64(v+-1) {
		goto i
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+432))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) == 1 {
		goto d
	}
f:
	aR = *(*float64)(unsafe.Add(a, uint32(c)+488))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = aR
	aS = *(*float64)(unsafe.Add(a, uint32(c)+648))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = aS
	x = int64(*(*uint8)(unsafe.Add(a, uint32(c)+496)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = x
	y = int64(*(*uint8)(unsafe.Add(a, uint32(c)+656)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = y
	aH = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aI
	Fn9878(m, b+576, b+48, b+32)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b))) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aM
	Fn9881(m, l0, b+16, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto c
g:
	Fn5927(m, b+480, l1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+416)) = uint8(W)
	*(*int64)(unsafe.Add(a, uint32(c)+408)) = 4689163655034437632
	Fn10056(m, l1)
	a = m.M
	r = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
	goto c
b:
	Fn5927(m, b+480, l1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	goto c
d:
	Fn5927(m, b+480, l1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	w = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	goto c
i:
	if v == 0 {
		goto f
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aG
	Z = Fn10003(m, b+64)
	a = m.M
	if Z == 0 {
		goto f
	}
	goto d
	goto d
}
func Fn6147(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var G, b, H, I, J, e, i, d, K, L, N, j, O, P, Q, R int32
	var k, l, S, T, U, V, n, W, X, Y, Z, aa, ab, ac, ad, f int32
	var g, o, ae int32
	var h, af, ag, p, ah, ai, q, aj, ak, al, am, r, an, ao, s, ap int64
	var aq, ar, as, at, t, au, av, u, aw, ax, ay, az, aA, aB, aC, aD int64
	var aE, v, w, x, y, aF, aG, z, A, B, C, aH, aI, D, E, aJ int64
	var aK, aL, aM, c, F, aN, aO, aP int64
	var aQ float64
	G = m.G0
	b = G - 2672
	m.G0 = b
	if 33030144 <= uint32(b+624) {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(H-(b+624)) < 131073 {
		goto d
	}
	Fn8678(m, b+624)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
d:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = h
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ag
	Fn10157(m, b+608, b+320, 139696, 4656120)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+616))
	if e|128 != 195 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+608))
	d = i + base.I32_trunc_sat_f64_u(aQ)
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	switch K + -6 {
	case 0:
		goto g
	default:
	case 2:
		goto h
	case 4:
		goto i
	}
b:
	E = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
c:
	m.G0 = b + 2672
	return
a:
	return
j:
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aK
	Fn10157(m, b+592, b+192, 368, 4656408)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	f = Fn10049(m, ad, 72)
	a = m.M
	g = i + f
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = f + 16
	o = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = o
	aL = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aM
	Fn10109(m, f, o, b+176)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(f)
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	aN = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aP
	Fn9185(m, l0, b+160, b+144, b+128, b+112)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto c
k:
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = C
	aH = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aI
	D = 4641803840935428096
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = C
	ab = Fn10130(m, b+224, b+208)
	a = m.M
	if ab != 0 {
		goto j
	}
	goto b
e:
	z = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = A
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = 4672772685443366912
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = 4672774884466622464
	Fn10143(m, l0, 3, b+384)
	a = m.M
	goto c
l:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aG
	Fn9072(m, b+432, b+240)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto e
f:
	v = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = w
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = x
	y = 4683926956029247488
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = y
	Fn10143(m, l0, 3, b+448)
	a = m.M
	goto c
m:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aE
	Fn9072(m, b+560, b+48)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto f
h:
	if e != 195 {
		goto n
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	n = U
o:
	if n != 99 {
		goto b
	}
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = t
	au = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = av
	u = 4683706229069971456
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = t
	W = Fn10130(m, b+304, b+288)
	a = m.M
	if W == 0 {
		goto b
	}
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ax
	Fn10157(m, b+592, b+272, 368, 4656336)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = az
	Fn1976(m, b+576, l1, b+256)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if aA&4294967167 != 67 {
		goto l
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aC
	goto e
g:
	if e != 195 {
		goto p
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	k = Q
q:
	l = k & 65535
	if l == 110 {
		goto k
	}
	if l != 115 {
		goto b
	}
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = r
	an = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ao
	s = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = r
	S = Fn10130(m, b+96, b+80)
	a = m.M
	if S == 0 {
		goto b
	}
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aq
	Fn10157(m, b+592, b+64, 368, 4656264)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if ar&4294967167 != 67 {
		goto m
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = at
	goto f
i:
	if e != 195 {
		goto r
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	j = L
s:
	if j != 105 {
		goto b
	}
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = p
	ah = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ai
	q = 4685546261779054592
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	O = Fn10130(m, b+32, b+16)
	a = m.M
	if O == 0 {
		goto b
	}
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ak
	Fn10157(m, b+592, b, 368, 4656192)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	goto c
r:
	N = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	j = N
	goto s
p:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	k = R
	goto q
n:
	V = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	n = V
	goto o
}
func Fn6629(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var ae, b, af, ag, ah, l, d, v, ai, aj, n, w, ak, x, i, al int32
	var j, o, am, y, z, A, an, ao, ap, aq, ar int32
	var B, as, at, au, av, C, aw, ax, ay, az, p, aA, aB, aC, aD, aE int64
	var D, E, F, aF, aG, k, G, H, I, J, aH, q, K, L, N, aI int64
	var r, O, P, Q, R, aJ, s, S, T, U, V, aK, t, W, X, Y int64
	var Z, aL, u, aM, aN, aO, aP, aQ, aR, aa int64
	var e, aS, ab, aT, ac, ad, c, f, g, h float64
	ae = m.G0
	b = ae - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto h
	}
	af = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(af-(b+256)) < 131073 {
		goto h
	}
	Fn8678(m, b+256)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
h:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = B
	ah = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	l = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	v = Fn10106(m, l, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+v))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(v)
	if ah == l {
		goto p
	}
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = av
	Fn9166(m, b+224, b+136, 127048, b+120, 3415776, 1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	C = *(*int64)(unsafe.Add(a, uint32(b)+232))
	e = *(*float64)(unsafe.Add(a, uint32(b)+224))
	n = 0
	w = Fn10106(m, n, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+w))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(w)
	if aj == n {
		goto q
	}
	aw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = az
	Fn9166(m, b+208, b+104, 132024, b+88, 3415848, 1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = p
	aA = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aA
	x = 0
	aS = *(*float64)(unsafe.Add(a, uint32(l1)))
	aB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aB == 7 {
		goto r
	}
	i = x
s:
	if i == 0 {
		j = x
		goto t
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(d+i)+6)))
	j = al
t:
	ab = *(*float64)(unsafe.Add(a, uint32(b)+224))
	if j == 0 {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(d+j<<2&28)+uint32(_consts[75])))
	if int32(uint32(o)>>16) != j {
		goto i
	}
	am = *(*int32)(unsafe.Add(a, uint32(d+i)+12))
	y = d + am
	z = o & 65535
	A = z << 3
	aC = int64(*(*uint8)(unsafe.Add(a, uint32(y+z+A&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aC
	aT = *(*float64)(unsafe.Add(a, uint32(y+A+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = aT
u:
	D = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = D
	F = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(F+-1) {
		goto v
	}
	ac = *(*float64)(unsafe.Add(a, uint32(l3)))
	ad = float64(0)
	if base.F64_gt(ac, ad)|base.F64_lt(ac, ad) != 1 {
		goto b
	}
	k = p
	c = ab
j:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = G
	H = C + -1
	if 3 < uint64(H) {
		goto c
	}
	switch base.I32_wrap_i64(H) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto w
	}
	I = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(I) {
		goto x
	}
	J = I
y:
	q = J
k:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = q
	K = k + -1
	if 3 < uint64(K) {
		goto d
	}
	switch base.I32_wrap_i64(K) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto z
	}
	L = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(L) {
		goto A
	}
	N = L
B:
	r = N
l:
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = r
	f = *(*float64)(unsafe.Add(a, uint32(l4)))
	O = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	P = O + -1
	if 3 < uint64(P) {
		goto e
	}
	switch base.I32_wrap_i64(P) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto C
	}
	Q = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(Q) {
		goto D
	}
	R = Q
E:
	s = R
m:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = s
	g = *(*float64)(unsafe.Add(a, uint32(l5)))
	S = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	T = S + -1
	if 3 < uint64(T) {
		goto f
	}
	switch base.I32_wrap_i64(T) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto F
	}
	U = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(U) {
		goto G
	}
	V = U
H:
	t = V
n:
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = t
	h = *(*float64)(unsafe.Add(a, uint32(l6)))
	W = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	X = W + -1
	if 3 < uint64(X) {
		goto g
	}
	switch base.I32_wrap_i64(X) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto I
	}
	Y = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(Y) {
		goto J
	}
	Z = Y
K:
	u = Z
o:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = u
	aM = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aP = *(*int64)(unsafe.Add(a, uint32(l1)))
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aO
	Fn9895(m, b+208, b+40, b+24, b+8, 5, b+152)
	a = m.M
	ap = m.ExcPending
	if ap == 0 {
		aa = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
		*(*int64)(unsafe.Add(a, uint32(l0))) = aa
		m.G0 = b + 2304
		return
	}
a:
	return
q:
	Fn10017(m, 42, 96824)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn10017(m, 42, 96824)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	i = base.I32_trunc_sat_f64_u(aS)
	goto s
i:
	aD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aE
	Fn9162(m, b+208, b+72, 294824, 3415920)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto u
b:
	k = 0
	c = float64(0)
	goto j
v:
	if F == 0 {
		goto b
	}
	aF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aG
	ao = Fn10003(m, b+56)
	a = m.M
	if ao != 0 {
		k = p
		c = ab
		goto j
	}
	goto b
c:
	q = C<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto k
w:
	if base.F64_ge(e, float64(0)) == 0 {
		goto L
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto c
	}
L:
	aH = Fn9997(m, e)
	a = m.M
	q = aH
	goto k
x:
	J = 9221120237041090560
	goto y
d:
	r = k<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto l
z:
	if base.F64_ge(c, float64(0)) == 0 {
		goto M
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto d
	}
M:
	aI = Fn9997(m, c)
	a = m.M
	r = aI
	goto l
A:
	N = 9221120237041090560
	goto B
e:
	s = O<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto m
C:
	if base.F64_ge(f, float64(0)) == 0 {
		goto N
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto e
	}
N:
	aJ = Fn9997(m, f)
	a = m.M
	s = aJ
	goto m
D:
	R = 9221120237041090560
	goto E
f:
	t = S<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto n
F:
	if base.F64_ge(g, float64(0)) == 0 {
		goto O
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto f
	}
O:
	aK = Fn9997(m, g)
	a = m.M
	t = aK
	goto n
G:
	V = 9221120237041090560
	goto H
g:
	u = W<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto o
I:
	if base.F64_ge(h, float64(0)) == 0 {
		goto P
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto g
	}
P:
	aL = Fn9997(m, h)
	a = m.M
	u = aL
	goto o
J:
	Z = 9221120237041090560
	goto K
}
func Fn6987(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	a := m.M
	var D, b, E, F, G, e, H, I, J, K, L, N, O, P, Q, h int32
	var i, j, c, k, R, S int32
	var l, T, U, n, o, V, W, p, X, Y, d, q, r, s, Z, aa int64
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, t, ao, ap int64
	var aq, ar, f, as, u, at, au, av, aw, ax, ay, az, aA, aB, aC, aD int64
	var aE, aF, aG, aH, aI, aJ, aK, v, w, aL, aM, x, aN, aO, aP, aQ int64
	var aR, aS, aT, y, aU, aV, aW int64
	var z, A, aX, g, aY, B, C, aZ, a0, a1 float64
	D = m.G0
	b = D - 2608
	m.G0 = b
	if 33030144 <= uint32(b+560) {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(E-(b+560)) < 131073 {
		goto c
	}
	Fn8678(m, b+560)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
c:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = l
	T = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
	U = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = U
	n = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = o
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	if 1 < uint64(p+-1) {
		goto h
	}
	z = *(*float64)(unsafe.Add(a, uint32(l8)))
	A = float64(0)
	e = base.F64_gt(z, A) | base.F64_lt(z, A) ^ 1
d:
	d = 2
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = q
	r = 4625196817309499392
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(e)
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = r
	ah = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = s
	al = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	an = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = an
	Fn6990(m, b+528, l1, b+368, b+352, b+336, b+320, b+304, b+288, b+272, b+256, b+240, b+224)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if t == 0 {
		goto e
	}
	if t != 7 {
		goto i
	}
	aX = *(*float64)(unsafe.Add(a, uint32(b)+528))
	if base.I32_trunc_sat_f64_u(aX) == 0 {
		goto e
	}
i:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ap
	Fn10157(m, b+432, b+208, 125408, 3058008)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ar
	g = *(*float64)(unsafe.Add(a, uint32(b)+432))
	f = *(*int64)(unsafe.Add(a, uint32(b)+440))
	Fn10157(m, b+432, b+192, 125312, 3058080)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	aY = *(*float64)(unsafe.Add(a, uint32(b)+432))
	as = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = as
	*(*float64)(unsafe.Add(a, uint32(l3))) = aY
	if base.I32_wrap_i64(f) != 7 {
		goto b
	}
	if base.I32_trunc_sat_f64_u(g) != 0 {
		goto b
	}
	u = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	if 1 < uint64(u+-1) {
		goto j
	}
	B = *(*float64)(unsafe.Add(a, uint32(l8)))
	C = float64(0)
	if base.F64_gt(B, C)|base.F64_lt(B, C) == 1 {
		goto f
	}
g:
	v = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if base.I32_wrap_i64(v) != 4 {
		goto k
	}
	w = 1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = w
	aL = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aM
	x = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	Fn9070(m, b+512, 1, b+48, b+32)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
l:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(l3))) = aQ
b:
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = g
	aR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aS
	i = 2
	Fn9120(m, l0, i)
	a = m.M
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	a0 = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = j + base.I32_trunc_sat_f64_u(a0)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(f)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = g
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+496))
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = a1
	aT = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(aT)
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(i)
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[76])))
	if k != 0 {
		goto m
	}
	R = Fn10115(m, 266240)
	a = m.M
	y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(R)
	aU = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b))) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	Fn9394(m, b+432, b+16, 2212512, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
n:
	m.G0 = b + 2608
	return
a:
	return
h:
	if base.B2i32(p == 0) != 0 {
		e = 1
		goto d
	}
	X = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = Y
	G = Fn10003(m, b+384)
	a = m.M
	e = base.B2i32(G == 0)
	goto d
e:
	Fn10017(m, 42, 96968)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	av = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ay
	Fn10157(m, b+496, b+160, 125272, 3058152)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	aE = *(*int64)(unsafe.Add(a, uint32(l9)))
	aF = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aD
	aH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aK
	Fn9933(m, b+432, b+144, b+128, b+112, b+96, b+80)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
j:
	if u == 0 {
		goto g
	}
	at = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = au
	K = Fn10003(m, b+176)
	a = m.M
	if K == 0 {
		goto g
	}
	goto f
k:
	if v == 1 {
		h = b + 544
		goto o
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aO
	Fn9067(m, b+432, b+64)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	h = b + 432
o:
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 1
	aZ = *(*float64)(unsafe.Add(a, uint32(h)))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_add(aZ, float64(-1))
	goto l
m:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(k)
	goto n
}
func Fn7311(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var C, b, D, E, l, n, g, h, F, G, H, I, J, K, o, c int32
	var L, N, O, p, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var i, aa, ab, d, ac, ad, ae, j, af, ag, ah, ai, e, aj, ak, al int64
	var am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, q, r, az int64
	var s, aA, aB, aC, aD, aE, t, aF, aG, aH, aI, aJ, aK, u, aL, v int64
	var aM, aN, w, x, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, y int64
	var aZ, f, a0, k, z, A, a1, a2, B float64
	_, _ = F, I
	C = m.G0
	b = C - 2448
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(D-(b+368)) < 131073 {
		goto g
	}
	Fn8678(m, b+368)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
g:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = i
	aa = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ab
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	aZ = *(*float64)(unsafe.Add(a, uint32(l2)))
	n = base.I32_trunc_sat_f64_u(aZ)
	g = l + n
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	F = base.B2i32(h != 72)
l:
	d = *(*int64)(unsafe.Add(a, uint32(b)+360))
	f = *(*float64)(unsafe.Add(a, uint32(b)+352))
	if h != 72 {
		goto m
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	k = base.F64_convert_i32_u(G)
	j = 1
n:
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = d
	I = base.B2i32(d != 1)
	if d != 1 {
		goto h
	}
	if j != 1 {
		goto h
	}
	if base.F64_lt(f, k) != 0 {
		goto i
	}
o:
	if h != 72 {
		goto p
	}
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	y = 1
	B = base.F64_convert_i32_u(Y)
q:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	*(*float64)(unsafe.Add(a, uint32(l0))) = B
r:
	m.G0 = b + 2448
	return
a:
	return
m:
	ac = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ad
	Fn9872(m, b+2432, b+256)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	k = a0
	j = ae
	goto n
i:
	if h != 72 {
		goto s
	}
	if d != 1 {
		goto b
	}
	if base.F64_gt(f, float64(-1)) == 0 {
		goto j
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto j
	}
	c = base.I32_trunc_sat_f64_u(f)
t:
	if 2147483646 < uint32(c) {
		goto k
	}
	if base.F64_ne(f, base.F64_convert_i32_u(c)) != 0 {
		goto k
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(L) <= uint32(c) {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(N) <= uint32(c) {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = *(*int64)(unsafe.Add(a, uint32(l+O+c<<3)))
	if e == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(e) {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = e
d:
	r = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = r
	az = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = az
	if base.I32_wrap_i64(r) != 0 {
		goto v
	}
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(n)
	s = 72
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = s
	aA = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aA
	Fn9424(m, b+320, b+96, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
v:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aC
e:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aE
	Fn7313(m, b+2432, l1, b+80)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	if 1 < uint64(t+-1) {
		goto w
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) != 1 {
		goto f
	}
x:
	if base.I32_wrap_i64(d) == 1 {
		v = d
		goto y
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aK
	Fn9067(m, b+2432, b+48)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = u
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aL
	v = u & 4294967295
y:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aN
	if base.I32_wrap_i64(v) != 4 {
		goto z
	}
	w = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = w
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = x
	Fn9085(m, b+288, b+32)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b))) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aR
	Fn9070(m, b+2432, 0, b+16, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aT
A:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aV
	goto l
h:
	af = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ai
	J = Fn10149(m, b+240, b+224)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != -1 {
		goto o
	}
	goto i
c:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = q
	goto d
b:
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aw
	Fn9878(m, b+2432, b+160, b+144)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ay
	goto e
s:
	if d != 1 {
		goto b
	}
	if h&-129 != 67 {
		goto b
	}
	an = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aq
	Fn9060(m, b+2432, b+192, b+176)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = as
	goto e
j:
	if base.F64_gt(f, float64(0)) != 0 {
		goto B
	}
	o = 0
C:
	c = o
	goto t
B:
	o = -1
	goto C
k:
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = am
	Fn9878(m, b+336, b+128, b+112)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto e
u:
	if e&4398046511104 != 0 {
		p = b + 2432
		*(*int64)(unsafe.Add(a, uint32(p)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(p))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto d
f:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aI
	goto r
w:
	if t == 0 {
		goto f
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aG
	U = Fn10003(m, b+64)
	a = m.M
	if U != 0 {
		goto x
	}
	goto f
z:
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 1
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+320))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_add(a1, float64(1))
	goto A
p:
	aW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aX
	Fn9872(m, b+2432, b+208)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	y = aY
	B = a2
	goto q
}
func Fn8396(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var F, b, G, H, k, e, I, J, n, o, f, K, p, L, N, O int32
	var P, Q, g, i, R, d, q, S, T, U, V, W, X, Y, Z, aa int32
	var c, r, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, s, al, am, an int64
	var t, ao, ap, aq, ar, as, at, au, j, av, aw, ax, ay, az, aA, aB int64
	var aC, u, aD, aE, aF, aG, v, aH, aI, aJ, aK, aL, aM, aN, aO, w int64
	var x, y, aP, l, z, A, aQ, aR, aS, aT, aU, aV, aW, aX int64
	var aY, B, aZ, a0, C, a1, a2, a3, a4, a5, h, a6, D, E float64
	F = m.G0
	b = F - 2656
	m.G0 = b
	if 33030144 <= uint32(b+608) {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(G-(b+608)) < 131073 {
		goto c
	}
	Fn8678(m, b+608)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
c:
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
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	e = k + l1
	r = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[13]))))
	aY = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[14])))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = r
	ab = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = r
	Fn9164(m, b+432, b+344, b+328)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	B = float64(0)
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+432))
	if base.F64_eq(aZ, B) != 0 {
		goto h
	}
	ae = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = af
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+8)))
	a0 = *(*float64)(unsafe.Add(a, uint32(l5)))
	n = J
	C = a0
i:
	ai = int64(*(*uint8)(unsafe.Add(a, uint32(e)+2800)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ai
	a1 = *(*float64)(unsafe.Add(a, uint32(e)+2792))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = a1
	aj = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aj
	a2 = *(*float64)(unsafe.Add(a, uint32(e)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = a2
	a3 = *(*float64)(unsafe.Add(a, uint32(l4)))
	ak = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	o = 3
	Fn9120(m, b+544, o)
	a = m.M
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+544))
	f = k + base.I32_trunc_sat_f64_u(a4)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(ak)
	K = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(K)
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(n)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4694443372432064512
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = a3
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = C
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[77])))
	if p != 0 {
		goto j
	}
	L = Fn10115(m, 721344)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(L)
	s = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = s
	al = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = an
	Fn9394(m, b+432, b+312, 2475672, b+296)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
k:
	a5 = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[78])))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = a5
	t = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[79]))))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = t
	ao = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ao
	Fn10157(m, b+512, b+280, 721384, 5483544)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = au
	Fn9870(m, b+496, b+264, b+248, b+232)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = j
	av = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aA
	Fn9876(m, b+432, b+216, b+200, b+184, b+168)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aC
	u = *(*int64)(unsafe.Add(a, uint32(b)+440))
	h = *(*float64)(unsafe.Add(a, uint32(b)+432))
	g = b + 368
	i = b + 152
	R = m.G0
	d = R - 48
	m.G0 = d
	q = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if q == 6 {
		goto l
	}
	if q != 33 {
		goto m
	}
	aD = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aE
	Fn8721(m, d+32, d+16)
	a = m.M
	aF = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = aG
	Fn8779(m, g, d)
	a = m.M
d:
	m.G0 = d + 48
	v = *(*int64)(unsafe.Add(a, uint32(b)+376))
	if 1 < uint64(v+-1) {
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
	ag = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ah
	n = 7
	C = B
	goto i
j:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(p)
	goto k
l:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	a6 = *(*float64)(unsafe.Add(a, uint32(i)))
	T = *(*int32)(unsafe.Add(a, uint32(S+base.I32_trunc_sat_f64_u(a6))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[19]))))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(int32(uint32(U)>>4) & 1)
	goto d
m:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	goto d
e:
	Fn9120(m, b+480, 4)
	a = m.M
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aK
	Fn10157(m, b+464, b+120, 376, 5483616)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aO
	Fn9306(m, b+432, b+104, b+88)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	w = u + -1
	if 3 < uint64(w) {
		goto b
	}
	switch base.I32_wrap_i64(w) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto o
	}
	x = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(x) {
		goto p
	}
	y = x
q:
	l = y
g:
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = l
	z = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
	Fn9895(m, b+448, b+72, b+56, b+40, 1, b+360)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Z == 0 {
		goto r
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aV
	Fn10004(m, l0, b+24, b+8)
	a = m.M
s:
	m.G0 = b + 2656
	return
n:
	if v == 0 {
		goto f
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aI
	V = Fn10003(m, b+136)
	a = m.M
	if V == 0 {
		goto f
	}
	goto e
b:
	l = u<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto g
o:
	if base.F64_ge(h, float64(0)) == 0 {
		goto t
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto b
	}
t:
	aP = Fn9997(m, h)
	a = m.M
	l = aP
	goto g
p:
	y = 9221120237041090560
	goto q
r:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aX
	goto s
}
func Fn9102(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, am, an, ao, ap, aq, ar, E, F, as, at, au, av, aw, ax, G int64
	var v, H, I, J, ay, az, aA, aB, aC, aD, aE, aF, f, K, n, aG int64
	var aH, aI, L, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV int64
	var aW, aX, N, aY, aZ, a0, a1, a2 int64
	var a3, b, h, o, a4, c, O, a5, a6, a7, a8, d, p, q, a9, ba int32
	var w, x, P, Q, R, bb, bc, bd, be, bf, bg, S, e, y, bh, bi int32
	var bj, T, bk, z, bl, bm, bn, U, V, W, bo, bp, bq, X, br, Y int32
	var r, bs, s, t, Z, i, aa, ab, j, ac, A, bt, ad, B, k, ae int32
	var af, C, bu, ag, ah, bv, ai, bw, bx int32
	var by, bz, bA, aj, bB, bC, bD, g, bE, bF, bG, u, ak, D, al float64
	l = 0
	a3 = m.G0
	b = a3 - 384
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(l0))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = l
	by = *(*float64)(unsafe.Add(a, uint32(l2)))
	am = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = an
	h = b + 368
	o = b + 256
	a4 = m.G0
	c = a4 - 48
	m.G0 = c
	O = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if O == 6 {
		goto m
	}
	if O != 33 {
		goto n
	}
	ao = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ap
	Fn8721(m, c+32, c+16)
	a = m.M
	aq = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = ar
	Fn8779(m, h, c)
	a = m.M
h:
	m.G0 = c + 48
	bA = *(*float64)(unsafe.Add(a, uint32(b)+368))
	if base.F64_eq(bA, float64(0)) != 0 {
		goto o
	}
	a8 = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	p = d + base.I32_trunc_sat_f64_u(by)
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	a9 = 7
	ba = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	w = Fn10049(m, ba, a9)
	a = m.M
	x = d + w
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = a8
	*(*int64)(unsafe.Add(a, uint32(x))) = 281474976972800
	P = w + 16
	Q = 2147483647
	if uint32(P) < uint32(Q) {
		goto p
	}
	R = Q
q:
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 7
	E = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = E
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(w)
	as = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	at = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = as
	Fn9303(m, b+336, b+240, b+224, 132808088)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ax
	Fn9306(m, b+368, b+208, b+192)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	G = base.I64_reinterpret_f64(base.F64_convert_i32_s(q))
	if 18444492273895866367 < uint64(G) {
		goto r
	}
	v = G
s:
	if v == 0 {
		goto t
	}
	H = v
u:
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[81]))) = H
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[82]))) = 2
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[83]))) = 9012215776542721
	I = 4701760484875960320
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = I
	J = 72
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = J
	ay = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	az = *(*int64)(unsafe.Add(a, uint32(l1)))
	aA = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ay
	aC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
	Fn9894(m, l0, b+176, b+160, b+144, b+128)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aF
	be = Fn9099(m, b+112)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be < q {
		goto v
	}
	if q < 1 {
		goto i
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	S = 0
	e = S
	y = S
w:
	bh = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(bh) <= uint32(e) {
		goto c
	}
	bi = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(bi) <= uint32(e) {
		goto c
	}
	bj = *(*int32)(unsafe.Add(a, uint32(p)+4))
	f = *(*int64)(unsafe.Add(a, uint32(d+(y+bj))))
	if f == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(f) {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = f
d:
	n = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = n
	aG = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aG
	aj = *(*float64)(unsafe.Add(a, uint32(b)+352))
	aH = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aI
	L = n & 4294967295
	if 4294967293 < uint32(bg+-89) {
		goto j
	}
	if L != 1 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = aj
y:
	z = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if z == 72 {
		goto z
	}
	if z == 81 {
		goto A
	}
	if z != 0 {
		goto B
	}
	Fn10017(m, 42, 68304)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	a5 = *(*int32)(unsafe.Add(a, _consts[0]))
	bz = *(*float64)(unsafe.Add(a, uint32(o)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5+base.I32_trunc_sat_f64_u(bz))))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+uint32(_consts[19]))))
	*(*float64)(unsafe.Add(a, uint32(h))) = base.F64_convert_i32_u(int32(uint32(a7)>>4) & 1)
	goto h
n:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	goto h
o:
	Fn10017(m, 42, 60376)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	R = P
	goto q
a:
	return
r:
	v = 9221120237041090560
	goto s
t:
	H = -2243003720663040
	goto u
v:
	Fn10017(m, 42, 60424)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.G0 = b + 384
	return
c:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = K
	goto d
x:
	if f&4398046511104 != 0 {
		T = b + 368
		*(*int64)(unsafe.Add(a, uint32(T)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(T))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto d
j:
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = aj
	if L != 1 {
		goto C
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aK
D:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aO
	goto y
C:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aM
	Fn9062(m, b+288, b+96)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto D
b:
	ai = e + 1
	if q != ai {
		e = ai
		y = y + 8
		goto w
	}
	goto i
B:
	N = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = N
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(e)
	aY = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	aZ = *(*int64)(unsafe.Add(a, uint32(l0)))
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = N
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b))) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aY
	Fn9292(m, b+368, b+32, b+16, b)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto b
A:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+344))
	if aR != 1 {
		goto E
	}
	bC = *(*float64)(unsafe.Add(a, uint32(b)+336))
	g = bC
F:
	bE = *(*float64)(unsafe.Add(a, uint32(b)+352))
	U = d + base.I32_trunc_sat_f64_u(bE)
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	if V != -1 {
		C = V
		goto k
	}
	bF = *(*float64)(unsafe.Add(a, uint32(l0)))
	W = d + base.I32_trunc_sat_f64_u(bF)
	bo = *(*int32)(unsafe.Add(a, uint32(W)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(W)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(bo-bp+d)))
	if bq&2147483647 == 2147483646 {
		C = 0
		goto k
	}
	aW = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aX
	X = b + 64
	br = 0
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	bG = *(*float64)(unsafe.Add(a, uint32(X)))
	r = Y + base.I32_trunc_sat_f64_u(bG)
	bs = *(*int32)(unsafe.Add(a, uint32(r)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	t = *(*int32)(unsafe.Add(a, uint32(Y+(bs-s)+-4)))
	if br <= t {
		goto G
	}
	k = -1
e:
	ae = 0
	if ae < k {
		goto H
	}
	af = ae
I:
	C = af
k:
	if uint32(C) <= uint32(e) {
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto J
	}
	ah = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
K:
	*(*uint8)(unsafe.Add(a, uint32(d+(e+bu)+4))) = uint8(ah)
	goto b
z:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aQ
	bB = *(*float64)(unsafe.Add(a, uint32(b)+352))
	Fn10112(m, base.I32_trunc_sat_f64_u(bB), e, b+48)
	a = m.M
	goto b
E:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if bm != 1 {
		goto L
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aT
M:
	bD = *(*float64)(unsafe.Add(a, uint32(b)+368))
	g = bD
	goto F
L:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aV
	Fn9062(m, b+368, b+80)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto M
G:
	Z = *(*int32)(unsafe.Add(a, uint32(r)))
	if -1 < Z {
		B = Z
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if 83 <= i {
		goto N
	}
	j = 1
g:
	ac = -1
	A = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if ac < A {
		goto O
	}
	if t < s {
		B = ac
		goto f
	}
	u = base.F64_floor(base.F64_div(base.F64_convert_i32_s(t-s), base.F64_convert_i32_u(j)))
	if base.F64_gt(u, float64(-2.147483649e+09)) == 0 {
		goto l
	}
	if base.F64_lt(u, float64(2.147483648e+09)) == 0 {
		goto l
	}
	k = base.I32_trunc_sat_f64_s(u)
	goto e
f:
	k = B
	goto e
N:
	if !(85 <= uint32(i)) {
		j = 2
		goto g
	}
	if !(87 <= uint32(i)) {
		j = 4
		goto g
	}
	if i == 90 {
		goto P
	}
	aa = 8
Q:
	if i == 89 {
		goto R
	}
	ab = aa
S:
	j = ab
	goto g
P:
	aa = 4
	goto Q
R:
	ab = 2
	goto S
O:
	if t < A*j+s {
		goto T
	}
	ad = A
U:
	B = ad
	goto f
l:
	bt = Fn10005(m, u)
	a = m.M
	k = bt
	goto e
T:
	ad = -1
	goto U
H:
	af = k
	goto I
J:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		ag = 0
		goto V
	}
	ak = float64(4.294967296e+09)
	D = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), ak)), g)
	if base.F64_lt(D, float64(0)) != 0 {
		goto W
	}
	al = D
X:
	ag = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(al))
V:
	ah = ag
	goto K
W:
	al = base.F64_add(D, ak)
	goto X
}
func Fn9214(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bC, b, c, P, aV, aW, bD, aX, Q, bE, R, S, aY, z, aZ, a0 int32
	var A, ao, bF, ap, aq, bG, a1, f, T, U, V, ar, bH, a2, a3, a4 int32
	var bI, g, B, bJ, bK, bL, as, bM, W, at, h, bN, bO, bP, bQ, bR int32
	var au, bS, bT, bU, bV, a5, X, av, i, bW, bX, bY, bZ, b0, j, C int32
	var b1, b2, b3, aw, b4, Y, ax, k, b5, b6, b7, b8, b9, ay, ca, cb int32
	var cc, cd, D, a6, Z, aa, a7, a8, l, az, a9, ab, E, ce, cf, cg int32
	var ba, bb, ac, aA, aB, d, bc, bd, be, ch, n, F, ci, cj, ck, aC int32
	var cl, ad, aD, o, cm, cn, co, cp, cq, aE, cr, cs, ct, cu, bf, ae int32
	var aF, p, cv, cw, cx, cy, cz, q, G, cA, cB, cC, aG, cD, af, aH int32
	var r, cE, cF, cG, cH, cI, aI, cJ, cK, cL, cM, H, bg, I, aJ, bh int32
	var aK, aL, bi, cN, bj, bk, cO, s, ag, bl, bm, bn, cP, t, J, cQ int32
	var cR, cS, aM, cT, ah, aN, u, cU, cV, cW, cX, cY, aO, cZ, c0, c1 int32
	var c2, bo, ai, aP, v, c3, c4, c5, c6, c7, w, K, c8, c9, da, aQ int32
	var db, aj, aR, x, dc, dd, de, df, dg, aS, dh, di, dj, dk, L, bp int32
	var ak, al, bq, br, N, aT, bs, bt, bu, aU int32
	var dl, am, dm, an, e, dn, y, O float64
	var do, dp, dq, dr, ds, bv, dt, du, dv, dw, bw, dx, dy, bx, dz, dA int64
	var dB, dC, dD, by, dE, dF, dG, dH, bz, dI, dJ, dK, dL, bA, dM, dN int64
	var dO, dP, bB, dQ, dR int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bK, bS, bV, b2, ca, cd, cj, cr, cu, cB, cJ, cM, cR, cZ, c2, c9
	_, _ = dh, dk
	bC = m.G0
	b = bC - 80
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	dl = *(*float64)(unsafe.Add(a, uint32(l1)))
	P = c + base.I32_trunc_sat_f64_u(dl)
	aV = *(*int32)(unsafe.Add(a, uint32(P)))
	if aV != -1 {
		f = aV
		goto A
	}
	do = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dp
	aW = b + 32
	am = float64(0)
	bD = 0
	aX = *(*int32)(unsafe.Add(a, _consts[0]))
	dm = *(*float64)(unsafe.Add(a, uint32(aW)))
	Q = aX + base.I32_trunc_sat_f64_u(dm)
	bE = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	S = *(*int32)(unsafe.Add(a, uint32(aX+(bE-R)+-4)))
	if S < bD {
		e = am
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(Q)))
	if -1 < aY {
		aq = aY
		goto p
	}
	dq = *(*int64)(unsafe.Add(a, uint32(aW)+8))
	z = base.I32_wrap_i64(dq)
	if 83 <= z {
		goto B
	}
	A = 1
e:
	ao = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if -1 < ao {
		goto C
	}
	if S < R {
		e = am
		goto a
	}
	an = base.F64_floor(base.F64_div(base.F64_convert_i32_s(S-R), base.F64_convert_i32_u(A)))
	if base.F64_gt(an, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(an, float64(2.147483648e+09)) == 0 {
		goto q
	}
	ap = base.I32_trunc_sat_f64_s(an)
D:
	if ap < 0 {
		e = am
		goto a
	}
	aq = ap
p:
	e = base.F64_convert_i32_u(aq)
a:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto r
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto r
	}
	a1 = base.I32_trunc_sat_f64_s(e)
E:
	f = a1
A:
	T = c + l0
	U = *(*int32)(unsafe.Add(a, uint32(T)+8))
	V = *(*int32)(unsafe.Add(a, uint32(T)))
	ar = V + f
	bH = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if ar <= bH {
		l = l0
		goto f
	}
	a2 = ar << 1
	a3 = a2 << (uint(U) % 32)
	a4 = int32(int64(a3) + int64(int32(12)))
	if uint32(a4) < 8193 {
		goto F
	}
	bI = m.G0
	g = bI - 32
	m.G0 = g
	B = a4
s:
	bJ = *(*int32)(unsafe.Add(a, _consts[84]))
	if bJ != 0 {
		goto G
	}
	Fn10023(m)
	a = m.M
	goto s
B:
	if !(85 <= uint32(z)) {
		A = 2
		goto e
	}
	if !(87 <= uint32(z)) {
		A = 4
		goto e
	}
	if z == 90 {
		goto H
	}
	aZ = 8
I:
	if z == 89 {
		goto J
	}
	a0 = aZ
K:
	A = a0
	goto e
H:
	aZ = 4
	goto I
J:
	a0 = 2
	goto K
q:
	bF = Fn10005(m, an)
	a = m.M
	ap = bF
	goto D
C:
	if ao*A+R <= S {
		aq = ao
		goto p
	}
	e = am
	goto a
r:
	bG = Fn10005(m, e)
	a = m.M
	a1 = bG
	goto E
f:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if az != 195 {
		goto L
	}
	if U == 0 {
		goto M
	}
L:
	if f < 1 {
		aU = l
		goto g
	}
	a9 = c + 12
	ab = l
	E = 0
N:
	if az != 195 {
		goto O
	}
	ce = *(*int32)(unsafe.Add(a, uint32(P)))
	if ce <= E {
		O = math.Float64frombits(uint64(0x7ff8000000000000))
		goto h
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(P+E)+4)))
	y = base.F64_convert_i32_u(cf)
P:
	if base.F64_gt(y, float64(-2.147483649e+09)) == 0 {
		O = y
		goto h
	}
	if base.F64_lt(y, float64(2.147483648e+09)) == 0 {
		O = y
		goto h
	}
	ac = base.I32_trunc_sat_f64_s(y)
Q:
	aA = c + ab
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	d = *(*int32)(unsafe.Add(a, uint32(aA)))
	bc = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	if ac < 256 {
		goto t
	}
	if bc != 0 {
		goto t
	}
	bd = aB << 1
	be = bd + 12
	if uint32(be) < 8193 {
		goto R
	}
	ch = m.G0
	n = ch - 32
	m.G0 = n
	F = be
u:
	ci = *(*int32)(unsafe.Add(a, _consts[84]))
	if ci != 0 {
		goto S
	}
	Fn10023(m)
	a = m.M
	goto u
b:
	a6 = 2147483647
	if uint32(D) < uint32(a6) {
		goto T
	}
	Z = a6
U:
	aa = c + Z
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(aa))) = V
	a7 = V << (uint(U&31) % 32)
	if a7 == 0 {
		l = Z
		goto f
	}
	a8 = 12
	base.MemoryCopy(m, aa+a8, T+a8, a7)
	l = Z
	goto f
F:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(int32(int64(a3)+int64(int32(19))))>>3))+uint32(_consts[85]))))
	X = int32(*(*uint16)(unsafe.Add(a, uint32(a5<<1)+uint32(_consts[66]))))
	av = a5 * 12
	i = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[67])))
	bW = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[68])))
	if uint32(bW) <= uint32(i) {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[67]))) = i + X
	bX = 0
	bY = *(*int32)(unsafe.Add(a, _consts[69]))
	bZ = 254
	*(*uint8)(unsafe.Add(a, uint32(bY+int32(uint32(i)>>4)))) = uint8(bZ)
	if X == bX {
		D = i
		goto b
	}
	base.MemoryFill(m, c+i, int32(0), X)
	D = i
	goto b
W:
	D = au
	goto b
X:
	bS = 0
	bT = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, uint32(g+16))) = bT
	*(*int32)(unsafe.Add(a, uint32(g))) = B
	du = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = int64(uint64(du) >> 20)
	bU = *(*int32)(unsafe.Add(a, _consts[88]))
	bV = Fn9991(m, bU, 33555012, g)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.G0 = g + 32
	goto W
Y:
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[67]))) = h + W
	bO = *(*int32)(unsafe.Add(a, _consts[69]))
	bP = -2
	*(*uint8)(unsafe.Add(a, uint32(bO+int32(uint32(h)>>4)))) = uint8(bP)
	if W == 0 {
		au = h
		goto i
	}
	bQ = 0
	bR = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, bR+h, bQ, W)
	au = h
	goto i
G:
	bK = 0
	dr = *(*int64)(unsafe.Add(a, _consts[89]))
	ds = *(*int64)(unsafe.Add(a, _consts[90]))
	bv = dr + ds
	dt = Fn10050(m)
	a = m.M
	if bv < dt {
		goto Z
	}
	*(*int64)(unsafe.Add(a, _consts[89])) = 0
	Fn10051(m, bv)
	a = m.M
Z:
	if !(uint32(B) < 8193) {
		bL = Fn10052(m, B, 0)
		a = m.M
		au = bL
		goto i
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(B+7)>>3))+uint32(_consts[85]))))
	bM = Fn10048(m, as)
	a = m.M
	if bM == 0 {
		goto X
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint32(as<<1)+uint32(_consts[66]))))
	at = as * 12
	h = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[67])))
	bN = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[68])))
	if uint32(bN) <= uint32(h) {
		B = W
		goto s
	}
	goto Y
V:
	b0 = m.G0
	j = b0 - 32
	m.G0 = j
	C = X
v:
	b1 = *(*int32)(unsafe.Add(a, _consts[84]))
	if b1 != 0 {
		goto aa
	}
	Fn10023(m)
	a = m.M
	goto v
ab:
	D = ay
	goto b
ac:
	ca = 0
	cb = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, uint32(j+16))) = cb
	*(*int32)(unsafe.Add(a, uint32(j))) = C
	dy = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = int64(uint64(dy) >> 20)
	cc = *(*int32)(unsafe.Add(a, _consts[88]))
	cd = Fn9991(m, cc, 33555012, j)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.G0 = j + 32
	goto ab
ad:
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[67]))) = k + Y
	b6 = *(*int32)(unsafe.Add(a, _consts[69]))
	b7 = -2
	*(*uint8)(unsafe.Add(a, uint32(b6+int32(uint32(k)>>4)))) = uint8(b7)
	if Y == 0 {
		ay = k
		goto j
	}
	b8 = 0
	b9 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, b9+k, b8, Y)
	ay = k
	goto j
aa:
	b2 = 0
	dv = *(*int64)(unsafe.Add(a, _consts[89]))
	dw = *(*int64)(unsafe.Add(a, _consts[90]))
	bw = dv + dw
	dx = Fn10050(m)
	a = m.M
	if bw < dx {
		goto ae
	}
	*(*int64)(unsafe.Add(a, _consts[89])) = 0
	Fn10051(m, bw)
	a = m.M
ae:
	if !(uint32(C) < 8193) {
		b3 = Fn10052(m, C, 0)
		a = m.M
		ay = b3
		goto j
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(C+7)>>3))+uint32(_consts[85]))))
	b4 = Fn10048(m, aw)
	a = m.M
	if b4 == 0 {
		goto ac
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(aw<<1)+uint32(_consts[66]))))
	ax = aw * 12
	k = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[67])))
	b5 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[68])))
	if uint32(b5) <= uint32(k) {
		C = Y
		goto v
	}
	goto ad
T:
	Z = D
	goto U
g:
	m.G0 = b + 80
	return aU
M:
	bu = c + l
	if f == 0 {
		goto af
	}
	base.MemoryCopy(m, bu+V+12, P+4, f)
af:
	*(*int32)(unsafe.Add(a, uint32(bu))) = ar
	aU = l
	goto g
k:
	if aB <= d {
		goto ag
	}
	N = ag
w:
	aT = c + N
	if s == 0 {
		goto ah
	}
	*(*uint16)(unsafe.Add(a, uint32(aT+d<<1)+12)) = uint16(ac)
ai:
	bs = 1
	*(*int32)(unsafe.Add(a, uint32(aT))) = d + bs
	bt = E + bs
	if bt != f {
		ab = N
		E = bt
		goto N
	}
	aU = N
	goto g
t:
	s = bc
	ag = ab
	goto k
aj:
	Fn10017(m, 42, 46888)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if base.F64_lt(O, float64(0)) != 0 {
		goto al
	}
	ba = 2147483647
am:
	if base.F64_ne(O, O) != 0 {
		goto an
	}
	bb = ba
ao:
	ac = bb
	goto Q
O:
	if az != 67 {
		goto aj
	}
	bx = 1
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bx
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = base.F64_convert_i32_u(E)
	dz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	dA = *(*int64)(unsafe.Add(a, uint32(l1)))
	dB = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dz
	Fn8877(m, b+64, b+16, b)
	a = m.M
	cg = m.ExcPending
	if cg == 0 {
		dn = *(*float64)(unsafe.Add(a, uint32(b)+64))
		y = dn
		goto P
	}
ak:
	return 0
al:
	ba = -2147483648
	goto am
an:
	bb = 0
	goto ao
c:
	bg = 2147483647
	if uint32(H) < uint32(bg) {
		goto ap
	}
	I = bg
aq:
	aJ = c + I
	bh = 1
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(aJ))) = d
	if d < bh {
		s = 1
		ag = I
		goto k
	}
	aK = a9 + ab
	aL = a9 + I
	bi = d
ar:
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	*(*uint16)(unsafe.Add(a, uint32(aL))) = uint16(cN)
	bj = 1
	bk = bi + -1
	if bk != 0 {
		aK = aK + bj
		aL = aL + 2
		bi = bk
		goto ar
	}
	s = bj
	ag = I
	goto k
R:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bd+19)>>3))+uint32(_consts[85]))))
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(bf<<1)+uint32(_consts[66]))))
	aF = bf * 12
	p = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[67])))
	cv = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[68])))
	if uint32(cv) <= uint32(p) {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[67]))) = p + ae
	cw = 0
	cx = *(*int32)(unsafe.Add(a, _consts[69]))
	cy = 254
	*(*uint8)(unsafe.Add(a, uint32(cx+int32(uint32(p)>>4)))) = uint8(cy)
	if ae == cw {
		H = p
		goto c
	}
	base.MemoryFill(m, c+p, int32(0), ae)
	H = p
	goto c
at:
	H = aE
	goto c
au:
	cr = 0
	cs = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, uint32(n+16))) = cs
	*(*int32)(unsafe.Add(a, uint32(n))) = F
	dF = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = int64(uint64(dF) >> 20)
	ct = *(*int32)(unsafe.Add(a, _consts[88]))
	cu = Fn9991(m, ct, 33555012, n)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	m.G0 = n + 32
	goto at
av:
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[67]))) = o + ad
	cn = *(*int32)(unsafe.Add(a, _consts[69]))
	co = -2
	*(*uint8)(unsafe.Add(a, uint32(cn+int32(uint32(o)>>4)))) = uint8(co)
	if ad == 0 {
		aE = o
		goto l
	}
	cp = 0
	cq = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, cq+o, cp, ad)
	aE = o
	goto l
S:
	cj = 0
	dC = *(*int64)(unsafe.Add(a, _consts[89]))
	dD = *(*int64)(unsafe.Add(a, _consts[90]))
	by = dC + dD
	dE = Fn10050(m)
	a = m.M
	if by < dE {
		goto aw
	}
	*(*int64)(unsafe.Add(a, _consts[89])) = 0
	Fn10051(m, by)
	a = m.M
aw:
	if !(uint32(F) < 8193) {
		ck = Fn10052(m, F, 0)
		a = m.M
		aE = ck
		goto l
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(F+7)>>3))+uint32(_consts[85]))))
	cl = Fn10048(m, aC)
	a = m.M
	if cl == 0 {
		goto au
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(aC<<1)+uint32(_consts[66]))))
	aD = aC * 12
	o = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[67])))
	cm = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[68])))
	if uint32(cm) <= uint32(o) {
		F = ad
		goto u
	}
	goto av
as:
	cz = m.G0
	q = cz - 32
	m.G0 = q
	G = ae
x:
	cA = *(*int32)(unsafe.Add(a, _consts[84]))
	if cA != 0 {
		goto ax
	}
	Fn10023(m)
	a = m.M
	goto x
ay:
	H = aI
	goto c
az:
	cJ = 0
	cK = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, uint32(q+16))) = cK
	*(*int32)(unsafe.Add(a, uint32(q))) = G
	dJ = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = int64(uint64(dJ) >> 20)
	cL = *(*int32)(unsafe.Add(a, _consts[88]))
	cM = Fn9991(m, cL, 33555012, q)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	m.G0 = q + 32
	goto ay
aA:
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[67]))) = r + af
	cF = *(*int32)(unsafe.Add(a, _consts[69]))
	cG = -2
	*(*uint8)(unsafe.Add(a, uint32(cF+int32(uint32(r)>>4)))) = uint8(cG)
	if af == 0 {
		aI = r
		goto m
	}
	cH = 0
	cI = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, cI+r, cH, af)
	aI = r
	goto m
ax:
	cB = 0
	dG = *(*int64)(unsafe.Add(a, _consts[89]))
	dH = *(*int64)(unsafe.Add(a, _consts[90]))
	bz = dG + dH
	dI = Fn10050(m)
	a = m.M
	if bz < dI {
		goto aB
	}
	*(*int64)(unsafe.Add(a, _consts[89])) = 0
	Fn10051(m, bz)
	a = m.M
aB:
	if !(uint32(G) < 8193) {
		cC = Fn10052(m, G, 0)
		a = m.M
		aI = cC
		goto m
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(G+7)>>3))+uint32(_consts[85]))))
	cD = Fn10048(m, aG)
	a = m.M
	if cD == 0 {
		goto az
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(aG<<1)+uint32(_consts[66]))))
	aH = aG * 12
	r = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[67])))
	cE = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[68])))
	if uint32(cE) <= uint32(r) {
		G = af
		goto x
	}
	goto aA
ap:
	I = H
	goto aq
ag:
	bl = d<<1 + 2
	bm = bl << (uint(s) % 32)
	bn = int32(int64(bm) + int64(int32(12)))
	if uint32(bn) < 8193 {
		goto aC
	}
	cP = m.G0
	t = cP - 32
	m.G0 = t
	J = bn
y:
	cQ = *(*int32)(unsafe.Add(a, _consts[84]))
	if cQ != 0 {
		goto aD
	}
	Fn10023(m)
	a = m.M
	goto y
d:
	bp = 2147483647
	if uint32(L) < uint32(bp) {
		goto aE
	}
	ak = bp
aF:
	al = c + ak
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(al))) = d
	bq = d << (uint(s&31) % 32)
	if bq == 0 {
		N = ak
		goto w
	}
	br = 12
	base.MemoryCopy(m, al+br, c+ag+br, bq)
	N = ak
	goto w
aC:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(int32(int64(bm)+int64(int32(19))))>>3))+uint32(_consts[85]))))
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(bo<<1)+uint32(_consts[66]))))
	aP = bo * 12
	v = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[67])))
	c3 = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[68])))
	if uint32(c3) <= uint32(v) {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[67]))) = v + ai
	c4 = 0
	c5 = *(*int32)(unsafe.Add(a, _consts[69]))
	c6 = 254
	*(*uint8)(unsafe.Add(a, uint32(c5+int32(uint32(v)>>4)))) = uint8(c6)
	if ai == c4 {
		L = v
		goto d
	}
	base.MemoryFill(m, c+v, int32(0), ai)
	L = v
	goto d
aH:
	L = aO
	goto d
aI:
	cZ = 0
	c0 = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, uint32(t+16))) = c0
	*(*int32)(unsafe.Add(a, uint32(t))) = J
	dN = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = int64(uint64(dN) >> 20)
	c1 = *(*int32)(unsafe.Add(a, _consts[88]))
	c2 = Fn9991(m, c1, 33555012, t)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.G0 = t + 32
	goto aH
aJ:
	*(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[67]))) = u + ah
	cV = *(*int32)(unsafe.Add(a, _consts[69]))
	cW = -2
	*(*uint8)(unsafe.Add(a, uint32(cV+int32(uint32(u)>>4)))) = uint8(cW)
	if ah == 0 {
		aO = u
		goto n
	}
	cX = 0
	cY = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, cY+u, cX, ah)
	aO = u
	goto n
aD:
	cR = 0
	dK = *(*int64)(unsafe.Add(a, _consts[89]))
	dL = *(*int64)(unsafe.Add(a, _consts[90]))
	bA = dK + dL
	dM = Fn10050(m)
	a = m.M
	if bA < dM {
		goto aK
	}
	*(*int64)(unsafe.Add(a, _consts[89])) = 0
	Fn10051(m, bA)
	a = m.M
aK:
	if !(uint32(J) < 8193) {
		cS = Fn10052(m, J, 0)
		a = m.M
		aO = cS
		goto n
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(J+7)>>3))+uint32(_consts[85]))))
	cT = Fn10048(m, aM)
	a = m.M
	if cT == 0 {
		goto aI
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(aM<<1)+uint32(_consts[66]))))
	aN = aM * 12
	u = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[67])))
	cU = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[68])))
	if uint32(cU) <= uint32(u) {
		J = ah
		goto y
	}
	goto aJ
aG:
	c7 = m.G0
	w = c7 - 32
	m.G0 = w
	K = ai
z:
	c8 = *(*int32)(unsafe.Add(a, _consts[84]))
	if c8 != 0 {
		goto aL
	}
	Fn10023(m)
	a = m.M
	goto z
aM:
	L = aS
	goto d
aN:
	dh = 0
	di = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, uint32(w+16))) = di
	*(*int32)(unsafe.Add(a, uint32(w))) = K
	dR = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = int64(uint64(dR) >> 20)
	dj = *(*int32)(unsafe.Add(a, _consts[88]))
	dk = Fn9991(m, dj, 33555012, w)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	m.G0 = w + 32
	goto aM
aO:
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[67]))) = x + aj
	dd = *(*int32)(unsafe.Add(a, _consts[69]))
	de = -2
	*(*uint8)(unsafe.Add(a, uint32(dd+int32(uint32(x)>>4)))) = uint8(de)
	if aj == 0 {
		aS = x
		goto o
	}
	df = 0
	dg = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, dg+x, df, aj)
	aS = x
	goto o
aL:
	c9 = 0
	dO = *(*int64)(unsafe.Add(a, _consts[89]))
	dP = *(*int64)(unsafe.Add(a, _consts[90]))
	bB = dO + dP
	dQ = Fn10050(m)
	a = m.M
	if bB < dQ {
		goto aP
	}
	*(*int64)(unsafe.Add(a, _consts[89])) = 0
	Fn10051(m, bB)
	a = m.M
aP:
	if !(uint32(K) < 8193) {
		da = Fn10052(m, K, 0)
		a = m.M
		aS = da
		goto o
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(K+7)>>3))+uint32(_consts[85]))))
	db = Fn10048(m, aQ)
	a = m.M
	if db == 0 {
		goto aN
	}
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(aQ<<1)+uint32(_consts[66]))))
	aR = aQ * 12
	x = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[67])))
	dc = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[68])))
	if uint32(dc) <= uint32(x) {
		K = aj
		goto z
	}
	goto aO
aE:
	ak = L
	goto aF
ah:
	*(*uint8)(unsafe.Add(a, uint32(aT+d)+12)) = uint8(ac)
	goto ai
}
func Fn9626(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var p, J, an, z, f, K, ao, ap, aq, L, ar, as, at, au, h, N int64
	var A, O, av, aw, ax, ay, az, P, Q, R, aA, aB, aC, aD, aE, aF int64
	var aG, aH, aI, S, aJ, aK, aL, aM, T int64
	var aN, b, aO, g, aP, l, c, aQ, q, r, U, V, W, n, B, X int32
	var Y, C, s, aR, o, d, Z, i, aS, aT, aU, aV, aa, aW, ab, t int32
	var ac, aX, u, v, D, ad, ae, af, ag, E, aY, aZ, a0, a1, a2, ah int32
	var F, a3, a4, a5 int32
	var a6, j, w, G, ai, a7, k, H, aj, x, e, I, ak, y, al, am float64
	p = 0
	aN = m.G0
	b = aN - 320
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = p
	aO = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aO != 0 {
		goto s
	}
	J = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(l3))) = J
s:
	an = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	g = base.I32_wrap_i64(an)
	if uint32(g+-92) <= 4294967283 {
		goto t
	}
	aP = 0
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	a6 = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = l + base.I32_trunc_sat_f64_u(a6)
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l+(aQ-q)+-4)))
	if r < aP {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if -1 < U {
		s = U
		goto e
	}
	if 83 <= uint32(g) {
		goto u
	}
	n = 1
f:
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if -1 < B {
		goto v
	}
	if r < q {
		goto d
	}
	j = base.F64_floor(base.F64_div(base.F64_convert_i32_s(r-q), base.F64_convert_i32_u(n)))
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto h
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto h
	}
	C = base.I32_trunc_sat_f64_s(j)
w:
	if -1 < C {
		s = C
		goto e
	}
d:
	Fn10017(m, 42, 52488)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn10017(m, 42, 52456)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aR = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aR != 6 {
		goto x
	}
	if s == 0 {
		goto y
	}
	o = g & 255
	d = 0
z:
	if 80 < o {
		goto A
	}
	if o == 67 {
		goto i
	}
	if base.B2i32(o == 72) == 0 {
		goto j
	}
	w = base.F64_convert_i32_s(d)
	if -1 < d {
		i = d
		goto B
	}
	if base.F64_gt(w, float64(0)) != 0 {
		goto C
	}
	Z = 0
D:
	i = Z
B:
	if 2147483646 < uint32(i) {
		goto k
	}
	if base.F64_ne(w, base.F64_convert_i32_u(i)) != 0 {
		goto k
	}
	G = float64(0)
	z = 0
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(aS) <= uint32(i) {
		k = G
		h = z
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(aT) <= uint32(i) {
		k = G
		h = z
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = *(*int64)(unsafe.Add(a, uint32(l+aU+i<<3)))
	if f == 0 {
		k = G
		h = z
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
	y = w
g:
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = Q
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = y
	R = 1
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = R
	aA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = R
	aG = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aI
	Fn9933(m, b+208, b+80, b+64, b+48, b+32, b+16)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if 1 < uint64(S+-1) {
		goto F
	}
	al = *(*float64)(unsafe.Add(a, uint32(b)+208))
	am = float64(0)
	if base.F64_gt(al, am)|base.F64_lt(al, am) == 1 {
		goto l
	}
m:
	ah = d + 1
	if ah < d {
		goto G
	}
	F = ah
H:
	if F < s {
		d = F
		goto z
	}
y:
	T = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
I:
	m.G0 = b + 320
	return
u:
	if !(85 <= uint32(g)) {
		n = 2
		goto f
	}
	if !(87 <= uint32(g)) {
		n = 4
		goto f
	}
	if g == 90 {
		goto J
	}
	V = 8
K:
	if g == 89 {
		goto L
	}
	W = V
M:
	n = W
	goto f
J:
	V = 4
	goto K
L:
	W = 2
	goto M
v:
	if r < B*n+q {
		goto d
	}
	s = B
	goto e
h:
	if base.F64_lt(j, float64(0)) != 0 {
		goto N
	}
	X = 2147483647
O:
	if base.F64_ne(j, j) != 0 {
		goto P
	}
	Y = X
Q:
	C = Y
	goto w
N:
	X = -2147483648
	goto O
P:
	Y = 0
	goto Q
x:
	Fn10017(m, 42, 54192)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	O = 1
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = O
	ak = base.F64_convert_i32_s(d)
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = ak
	av = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aw = *(*int64)(unsafe.Add(a, uint32(l1)))
	ax = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = av
	Fn9290(m, b+272, b+112, b+96)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = az
	y = ak
	goto g
R:
	H = base.F64_convert_i32_s(d)
	if -1 < d {
		t = d
		goto S
	}
	if base.F64_gt(H, float64(0)) != 0 {
		goto T
	}
	ab = 0
U:
	t = ab
S:
	aj = float64(0)
	N = 0
	if base.F64_ne(H, base.F64_convert_i32_u(t)) != 0 {
		I = aj
		A = N
		goto n
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if ac != -1 {
		E = ac
		goto o
	}
	x = float64(0)
	aX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = *(*int32)(unsafe.Add(a, uint32(l+(aX-u)+-4)))
	if v < 0 {
		e = x
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if -1 < D {
		goto V
	}
	if v < u {
		e = x
		goto c
	}
	ad = v - u
	if 0 <= ad {
		ae = ad
		goto p
	}
	e = x
c:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto q
	}
	E = base.I32_trunc_sat_f64_s(e)
o:
	if uint32(E) <= uint32(t) {
		I = aj
		A = N
		goto n
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l+aY+t)+4)))
	I = base.F64_convert_i32_u(aZ)
	A = 1
n:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = I
	y = H
	goto g
r:
	au = *(*int64)(unsafe.Add(a, uint32(b)+280))
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+272))
	k = a7
	h = au
	goto b
k:
	L = 1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = w
	ar = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	as = *(*int64)(unsafe.Add(a, uint32(l1)))
	at = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ar
	Fn9290(m, b+272, b+144, b+128)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto r
E:
	if f&4398046511104 == 0 {
		goto W
	}
	aa = b + 272
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(aa))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
	goto r
i:
	K = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = K
	ai = base.F64_convert_i32_s(d)
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = ai
	ao = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = K
	Fn9060(m, b+288, b+176, b+160)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	y = ai
	goto g
A:
	if o == 81 {
		goto R
	}
	if base.B2i32(o == 195) == 0 {
		goto j
	}
	goto i
C:
	Z = -1
	goto D
a:
	return
W:
	k = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	h = int64(uint64(f)>>43) & 255
	goto b
T:
	ab = -1
	goto U
p:
	e = base.F64_convert_i32_u(ae)
	goto c
V:
	if v < D+u {
		e = x
		goto c
	}
	ae = D
	goto p
q:
	if base.F64_lt(e, float64(0)) != 0 {
		goto X
	}
	af = 2147483647
Y:
	if base.F64_ne(e, e) != 0 {
		goto Z
	}
	ag = af
aa:
	E = ag
	goto o
X:
	af = -2147483648
	goto Y
Z:
	ag = 0
	goto aa
l:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aM
	goto I
F:
	if S == 0 {
		goto m
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = aK
	a2 = Fn10003(m, b)
	a = m.M
	if a2 == 0 {
		goto m
	}
	goto l
G:
	F = 2147483647
	goto H
}
func Fn10133(m *base.Module, l0 float64, l1 int32, l2 int32) int32 {
	a := m.M
	var aw, eG, b, k, ax, bs, f, bt, bu, bv, bw, c, bx, by, bz, bA int32
	var bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, r, ay, az, bN int32
	var bO, bP, bQ, d, bR, bS, bT, bU, bV, bW, bX, bY, aA, s, t, u int32
	var S, P, aB, bZ, b0, aC, b1, aD, b2, aE, b3, aF, T, aG, aH, aI int32
	var v, aJ, aK, aL, b4, b5, b6, aM, b7, b8, b9, w, U, V, W, ca int32
	var cb, cc, cd, aN, ce, cf, cg, ch, ci, cj, ck, X int32
	var aO, cl, Y, Q, e, g, cm, x, cn, co, Z, cp, cq, cr, cs, ct int64
	var h, cu, y, cv, cw, aa, cx, cy, cz, cA, cB, cC, eH, aP, eI, ab int64
	var cD, aQ, aR, cE, l, z, cF, cG, ac, cH, cI, cJ, cK, cL, cM, A int64
	var cN, cO, ad, cP, cQ, cR, cS, cT, cU, eJ, aS, eK, ae, cV, aT, aU int64
	var cW, n, B, cX, cY, af, cZ, c0, c1, c2, c3, c4, C, c5, c6, ag int64
	var c7, c8, c9, da, db, dc, eL, aV, eM, ah, dd, aW, aX, ai, de, df int64
	var eN, dg, dh, di, eO, eP, dj, dk, dl, eQ, eR, dm, dn, do, eS, i int64
	var dp, D, dq, dr, aj, ds, dt, du, dv, dw, j, dx, E, dy, dz, ak int64
	var dA, dB, dC, dD, dE, dF, eT, aY, eU, al, dG, aZ, a0, dH, F, G int64
	var dI, dJ, am, dK, dL, dM, dN, dO, dP, H, dQ, dR, an, dS, dT, dU int64
	var dV, dW, dX, eV, a1, eW, ao, dY, a2, a3, dZ, I, J, d0, d1, ap int64
	var d2, d3, d4, d5, d6, d7, K, d8, d9, aq, ea, eb, ec, ed, ee, ef int64
	var eX, a4, eY, ar, eg, a5, a6, a7, a8, a9, eh, ba, p, o, q, L int64
	var R, bb, ei, ej, ek, el, bc, bd, be, em, bf, N, bg, bh, as, en int64
	var eo, at, bi, ep, bj, au, eq, bk, er, es, av, O, et, eu, ev, ew int64
	var bl, ex, bm, ey, ez, eA, bn, eB, bo, bp, bq, eC, eD, br, eE, eF int64
	aw = 0
	eG = m.G0
	b = eG - 288
	m.G0 = b
	aO = base.I64_reinterpret_f64(l0)
	k = base.I32_wrap_i64(int64(uint64(aO)>>52)) & 2047
	if 2045 < uint32(k+-1) {
		X = aw
		goto a
	}
	cl = aO & 4503599627370495
	ax = base.B2i32(cl != 0) | base.B2i32(uint32(k) < 2)
	Y = aO & 1
	bs = k + -1077
	Q = cl << 2
	e = Q | 18014398509481984
	if uint32(k) < 1077 {
		goto l
	}
	f = int32(uint32(bs*78913)>>18) - base.B2i32(1080 < uint32(k))
	if 31 < uint32(f) {
		X = aw
		goto a
	}
	bt = b + 128
	bu = f << 4
	g = *(*int64)(unsafe.Add(a, uint32(bu)+uint32(_consts[93])))
	cm = 0
	x = 32
	cn = int64(uint64(e) >> (uint(x) % 64))
	co = int64(uint64(g) >> (uint(x) % 64))
	Z = 4294967295
	cp = e & Z
	cq = g & Z
	cr = cp * cq
	cs = int64(uint64(cr)>>(uint(x)%64)) + cp*co
	ct = cs&Z + cn*cq
	*(*int64)(unsafe.Add(a, uint32(bt)+8)) = cm*g + cm*e + cn*co + int64(uint64(cs)>>(uint(x)%64)) + int64(uint64(ct)>>(uint(x)%64))
	*(*int64)(unsafe.Add(a, uint32(bt))) = ct<<(uint(x)%64) | cr&Z
	bv = b + 112
	h = *(*int64)(unsafe.Add(a, uint32(bu)+uint32(_consts[94])))
	cu = 0
	y = 32
	cv = int64(uint64(e) >> (uint(y) % 64))
	cw = int64(uint64(h) >> (uint(y) % 64))
	aa = 4294967295
	cx = e & aa
	cy = h & aa
	cz = cx * cy
	cA = int64(uint64(cz)>>(uint(y)%64)) + cx*cw
	cB = cA&aa + cv*cy
	*(*int64)(unsafe.Add(a, uint32(bv)+8)) = cu*h + cu*e + cv*cw + int64(uint64(cA)>>(uint(y)%64)) + int64(uint64(cB)>>(uint(y)%64))
	*(*int64)(unsafe.Add(a, uint32(bv))) = cB<<(uint(y)%64) | cz&aa
	bw = b + 96
	cC = *(*int64)(unsafe.Add(a, uint32(b)+136))
	eH = *(*int64)(unsafe.Add(a, uint32(b)+112))
	aP = cC + eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+120))
	ab = eI + base.I64_extend_i32_u(base.B2i32(uint64(aP) < uint64(cC)))
	c = f - k + int32(uint32(f*1217359)>>19) + 1138
	if c <= 63 {
		goto m
	}
	aQ = int64(uint64(ab) >> (uint(base.I64_extend_i32_u(c)) % 64))
	aR = 0
d:
	*(*int64)(unsafe.Add(a, uint32(bw))) = aQ
	*(*int64)(unsafe.Add(a, uint32(bw)+8)) = aR
	bx = b + 80
	cE = 0
	l = Q | 18014398509481986
	z = 32
	cF = int64(uint64(l) >> (uint(z) % 64))
	cG = int64(uint64(g) >> (uint(z) % 64))
	ac = 4294967295
	cH = l & ac
	cI = g & ac
	cJ = cH * cI
	cK = int64(uint64(cJ)>>(uint(z)%64)) + cH*cG
	cL = cK&ac + cF*cI
	*(*int64)(unsafe.Add(a, uint32(bx)+8)) = cE*g + cE*l + cF*cG + int64(uint64(cK)>>(uint(z)%64)) + int64(uint64(cL)>>(uint(z)%64))
	*(*int64)(unsafe.Add(a, uint32(bx))) = cL<<(uint(z)%64) | cJ&ac
	by = b + 64
	cM = 0
	A = 32
	cN = int64(uint64(l) >> (uint(A) % 64))
	cO = int64(uint64(h) >> (uint(A) % 64))
	ad = 4294967295
	cP = l & ad
	cQ = h & ad
	cR = cP * cQ
	cS = int64(uint64(cR)>>(uint(A)%64)) + cP*cO
	cT = cS&ad + cN*cQ
	*(*int64)(unsafe.Add(a, uint32(by)+8)) = cM*h + cM*l + cN*cO + int64(uint64(cS)>>(uint(A)%64)) + int64(uint64(cT)>>(uint(A)%64))
	*(*int64)(unsafe.Add(a, uint32(by))) = cT<<(uint(A)%64) | cR&ad
	bz = b + 48
	cU = *(*int64)(unsafe.Add(a, uint32(b)+88))
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+64))
	aS = cU + eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+72))
	ae = eK + base.I64_extend_i32_u(base.B2i32(uint64(aS) < uint64(cU)))
	if c <= 63 {
		goto n
	}
	aT = int64(uint64(ae) >> (uint(base.I64_extend_i32_u(c)) % 64))
	aU = 0
e:
	*(*int64)(unsafe.Add(a, uint32(bz))) = aT
	*(*int64)(unsafe.Add(a, uint32(bz)+8)) = aU
	bA = b + 32
	cW = 0
	n = Q - base.I64_extend_i32_u(ax) + 18014398509481983
	B = 32
	cX = int64(uint64(n) >> (uint(B) % 64))
	cY = int64(uint64(g) >> (uint(B) % 64))
	af = 4294967295
	cZ = n & af
	c0 = g & af
	c1 = cZ * c0
	c2 = int64(uint64(c1)>>(uint(B)%64)) + cZ*cY
	c3 = c2&af + cX*c0
	*(*int64)(unsafe.Add(a, uint32(bA)+8)) = cW*g + cW*n + cX*cY + int64(uint64(c2)>>(uint(B)%64)) + int64(uint64(c3)>>(uint(B)%64))
	*(*int64)(unsafe.Add(a, uint32(bA))) = c3<<(uint(B)%64) | c1&af
	bB = b + 16
	c4 = 0
	C = 32
	c5 = int64(uint64(n) >> (uint(C) % 64))
	c6 = int64(uint64(h) >> (uint(C) % 64))
	ag = 4294967295
	c7 = n & ag
	c8 = h & ag
	c9 = c7 * c8
	da = int64(uint64(c9)>>(uint(C)%64)) + c7*c6
	db = da&ag + c5*c8
	*(*int64)(unsafe.Add(a, uint32(bB)+8)) = c4*h + c4*n + c5*c6 + int64(uint64(da)>>(uint(C)%64)) + int64(uint64(db)>>(uint(C)%64))
	*(*int64)(unsafe.Add(a, uint32(bB))) = db<<(uint(C)%64) | c9&ag
	dc = *(*int64)(unsafe.Add(a, uint32(b)+40))
	eL = *(*int64)(unsafe.Add(a, uint32(b)+16))
	aV = dc + eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+24))
	ah = eM + base.I64_extend_i32_u(base.B2i32(uint64(aV) < uint64(dc)))
	if c <= 63 {
		goto o
	}
	aW = int64(uint64(ah) >> (uint(base.I64_extend_i32_u(c)) % 64))
	aX = 0
f:
	*(*int64)(unsafe.Add(a, uint32(b))) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aX
	ai = *(*int64)(unsafe.Add(a, uint32(b)+48))
	de = *(*int64)(unsafe.Add(a, uint32(b)+96))
	df = *(*int64)(unsafe.Add(a, uint32(b)))
	if 21 < uint32(f) {
		aA = 0
		ba = ai
		goto g
	}
	eN = base.I64_rem_u_s(e, int64(5))
	if eN != 0 {
		goto p
	}
	bC = 0
	dg = e
q:
	bD = bC + 1
	dh = 5
	di = base.I64_div_u_s(dg, dh)
	eO = base.I64_rem_u_s(di, dh)
	if eO == 0 {
		bC = bD
		dg = di
		goto q
	}
	aA = base.B2i32(uint32(f) <= uint32(bD))
	ba = ai
g:
	p = df
	o = de
	s = 0
	t = aA
	u = f
	q = ba
b:
	if s != 0 {
		L = p
		R = o
		S = s
		P = t
		aB = u
		bb = q
		goto h
	}
	if t == 0 {
		goto r
	}
	L = p
	R = o
	S = s
	P = t
	aB = u
	bb = q
h:
	ei = 10
	ej = base.I64_div_u_s(bb, ei)
	ek = base.I64_div_u_s(L, ei)
	if uint64(ej) <= uint64(ek) {
		goto s
	}
	bZ = 0
	aC = bZ
	bc = L
	aD = bZ
	be = R
	aE = S
	aF = P
	bf = ej
	bg = ek
	b0 = aC
	el = bc
	b1 = aD
	bd = be
	b2 = aE
	b3 = aF
	em = bf
	N = bg
t:
	if b0 != 0 {
		goto u
	}
	T = b3
v:
	if base.I32_wrap_i64(el+N*4294967286) != 0 {
		goto w
	}
	aG = b2
x:
	aH = b1 + 1
	bh = 10
	as = base.I64_div_u_s(bd, bh)
	aI = base.I32_wrap_i64(bd + as*4294967286)
	en = base.I64_div_u_s(em, bh)
	eo = base.I64_div_u_s(N, bh)
	if uint64(eo) < uint64(en) {
		aC = aI
		bc = N
		aD = aH
		be = as
		aE = aG
		aF = T
		bf = en
		bg = eo
		b0 = aC
		el = bc
		b1 = aD
		bd = be
		b2 = aE
		b3 = aF
		em = bf
		N = bg
		goto t
	}
	if aG == 0 {
		goto y
	}
	at = N
	aJ = aH
	bi = as
	aK = T
	aL = aI
z:
	ep = base.I64_div_u_s(at, int64(10))
	if base.I32_wrap_i64(ep*4294967286+at) == 0 {
		goto A
	}
	w = aL
	av = at
	U = aJ
	O = bi
	V = aK
	W = 1
c:
	if O&1 == 0 {
		goto B
	}
	ca = 5
C:
	if w == 5 {
		goto D
	}
	cb = w
E:
	if V != 0 {
		goto F
	}
	cc = w
G:
	ci = (base.I32_wrap_i64(Y)|(W^-1))&base.B2i32(O == av) | base.B2i32(4 < uint32(cc))
	cj = U
	eF = O
	ck = aB
H:
	*(*int32)(unsafe.Add(a, uint32(l2))) = cj + ck
	*(*int64)(unsafe.Add(a, uint32(l1))) = eF + base.I64_extend_i32_u(ci)&1
	X = 1
a:
	m.G0 = b + 288
	return X
r:
	et = 100
	eu = base.I64_div_u_s(q, et)
	ev = base.I64_div_u_s(p, et)
	if uint64(ev) < uint64(eu) {
		goto I
	}
	cd = 0
	bl = o
	aN = 0
	ex = q
	bm = p
J:
	ey = 10
	ez = base.I64_div_u_s(ex, ey)
	eA = base.I64_div_u_s(bm, ey)
	if uint64(ez) <= uint64(eA) {
		cg = cd
		br = bl
		ch = aN
		eE = bm
		goto K
	}
	bn = bl
	ce = aN
	eB = ez
	bo = eA
L:
	cf = ce + 1
	bp = 10
	bq = base.I64_div_u_s(bn, bp)
	eC = base.I64_div_u_s(eB, bp)
	eD = base.I64_div_u_s(bo, bp)
	if uint64(eD) < uint64(eC) {
		bn = bq
		ce = cf
		eB = eC
		bo = eD
		goto L
	}
	cg = base.B2i32(4 < uint64(bq*-10+bn))
	br = bq
	ch = cf
	eE = bo
K:
	ci = base.B2i32(br == eE) | cg
	cj = ch
	eF = br
	ck = u
	goto H
l:
	bM = 1077 - k
	r = int32(uint32(bM*732923)>>20) - base.B2i32(k != 1076)
	ay = bM - r
	if 63 < ay {
		X = aw
		goto a
	}
	az = r + bs
	bN = b + 272
	bO = ay << 4
	i = *(*int64)(unsafe.Add(a, uint32(bO)+uint32(_consts[91])))
	dp = 0
	D = 32
	dq = int64(uint64(e) >> (uint(D) % 64))
	dr = int64(uint64(i) >> (uint(D) % 64))
	aj = 4294967295
	ds = e & aj
	dt = i & aj
	du = ds * dt
	dv = int64(uint64(du)>>(uint(D)%64)) + ds*dr
	dw = dv&aj + dq*dt
	*(*int64)(unsafe.Add(a, uint32(bN)+8)) = dp*i + dp*e + dq*dr + int64(uint64(dv)>>(uint(D)%64)) + int64(uint64(dw)>>(uint(D)%64))
	*(*int64)(unsafe.Add(a, uint32(bN))) = dw<<(uint(D)%64) | du&aj
	bP = b + 256
	j = *(*int64)(unsafe.Add(a, uint32(bO)+uint32(_consts[92])))
	dx = 0
	E = 32
	dy = int64(uint64(e) >> (uint(E) % 64))
	dz = int64(uint64(j) >> (uint(E) % 64))
	ak = 4294967295
	dA = e & ak
	dB = j & ak
	dC = dA * dB
	dD = int64(uint64(dC)>>(uint(E)%64)) + dA*dz
	dE = dD&ak + dy*dB
	*(*int64)(unsafe.Add(a, uint32(bP)+8)) = dx*j + dx*e + dy*dz + int64(uint64(dD)>>(uint(E)%64)) + int64(uint64(dE)>>(uint(E)%64))
	*(*int64)(unsafe.Add(a, uint32(bP))) = dE<<(uint(E)%64) | dC&ak
	bQ = b + 240
	dF = *(*int64)(unsafe.Add(a, uint32(b)+280))
	eT = *(*int64)(unsafe.Add(a, uint32(b)+256))
	aY = dF + eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+264))
	al = eU + base.I64_extend_i32_u(base.B2i32(uint64(aY) < uint64(dF)))
	d = r - ay*1217359>>19 + 60
	if d <= 63 {
		goto M
	}
	aZ = int64(uint64(al) >> (uint(base.I64_extend_i32_u(d)) % 64))
	a0 = 0
i:
	*(*int64)(unsafe.Add(a, uint32(bQ))) = aZ
	*(*int64)(unsafe.Add(a, uint32(bQ)+8)) = a0
	bR = b + 224
	dH = 0
	F = Q | 18014398509481986
	G = 32
	dI = int64(uint64(F) >> (uint(G) % 64))
	dJ = int64(uint64(i) >> (uint(G) % 64))
	am = 4294967295
	dK = F & am
	dL = i & am
	dM = dK * dL
	dN = int64(uint64(dM)>>(uint(G)%64)) + dK*dJ
	dO = dN&am + dI*dL
	*(*int64)(unsafe.Add(a, uint32(bR)+8)) = dH*i + dH*F + dI*dJ + int64(uint64(dN)>>(uint(G)%64)) + int64(uint64(dO)>>(uint(G)%64))
	*(*int64)(unsafe.Add(a, uint32(bR))) = dO<<(uint(G)%64) | dM&am
	bS = b + 208
	dP = 0
	H = 32
	dQ = int64(uint64(F) >> (uint(H) % 64))
	dR = int64(uint64(j) >> (uint(H) % 64))
	an = 4294967295
	dS = F & an
	dT = j & an
	dU = dS * dT
	dV = int64(uint64(dU)>>(uint(H)%64)) + dS*dR
	dW = dV&an + dQ*dT
	*(*int64)(unsafe.Add(a, uint32(bS)+8)) = dP*j + dP*F + dQ*dR + int64(uint64(dV)>>(uint(H)%64)) + int64(uint64(dW)>>(uint(H)%64))
	*(*int64)(unsafe.Add(a, uint32(bS))) = dW<<(uint(H)%64) | dU&an
	bT = b + 192
	dX = *(*int64)(unsafe.Add(a, uint32(b)+232))
	eV = *(*int64)(unsafe.Add(a, uint32(b)+208))
	a1 = dX + eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+216))
	ao = eW + base.I64_extend_i32_u(base.B2i32(uint64(a1) < uint64(dX)))
	if d <= 63 {
		goto N
	}
	a2 = int64(uint64(ao) >> (uint(base.I64_extend_i32_u(d)) % 64))
	a3 = 0
j:
	*(*int64)(unsafe.Add(a, uint32(bT))) = a2
	*(*int64)(unsafe.Add(a, uint32(bT)+8)) = a3
	bU = b + 176
	dZ = 0
	I = Q - base.I64_extend_i32_u(ax) + 18014398509481983
	J = 32
	d0 = int64(uint64(I) >> (uint(J) % 64))
	d1 = int64(uint64(i) >> (uint(J) % 64))
	ap = 4294967295
	d2 = I & ap
	d3 = i & ap
	d4 = d2 * d3
	d5 = int64(uint64(d4)>>(uint(J)%64)) + d2*d1
	d6 = d5&ap + d0*d3
	*(*int64)(unsafe.Add(a, uint32(bU)+8)) = dZ*i + dZ*I + d0*d1 + int64(uint64(d5)>>(uint(J)%64)) + int64(uint64(d6)>>(uint(J)%64))
	*(*int64)(unsafe.Add(a, uint32(bU))) = d6<<(uint(J)%64) | d4&ap
	bV = b + 160
	d7 = 0
	K = 32
	d8 = int64(uint64(I) >> (uint(K) % 64))
	d9 = int64(uint64(j) >> (uint(K) % 64))
	aq = 4294967295
	ea = I & aq
	eb = j & aq
	ec = ea * eb
	ed = int64(uint64(ec)>>(uint(K)%64)) + ea*d9
	ee = ed&aq + d8*eb
	*(*int64)(unsafe.Add(a, uint32(bV)+8)) = d7*j + d7*I + d8*d9 + int64(uint64(ed)>>(uint(K)%64)) + int64(uint64(ee)>>(uint(K)%64))
	*(*int64)(unsafe.Add(a, uint32(bV))) = ee<<(uint(K)%64) | ec&aq
	bW = b + 144
	ef = *(*int64)(unsafe.Add(a, uint32(b)+184))
	eX = *(*int64)(unsafe.Add(a, uint32(b)+160))
	a4 = ef + eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+168))
	ar = eY + base.I64_extend_i32_u(base.B2i32(uint64(a4) < uint64(ef)))
	if d <= 63 {
		goto O
	}
	a5 = int64(uint64(ar) >> (uint(base.I64_extend_i32_u(d)) % 64))
	a6 = 0
k:
	*(*int64)(unsafe.Add(a, uint32(bW))) = a5
	*(*int64)(unsafe.Add(a, uint32(bW)+8)) = a6
	bX = 1
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+240))
	if uint32(bX) < uint32(r) {
		goto P
	}
	L = a7
	R = a9
	S = base.B2i32(Y == 0) & ax
	P = bX
	aB = az
	bb = a8 - Y
	goto h
m:
	if c == 0 {
		aQ = aP
		aR = ab
		goto d
	}
	cD = base.I64_extend_i32_u(c)
	aQ = ab<<(uint(base.I64_extend_i32_u(0-c))%64) | int64(uint64(aP)>>(uint(cD)%64))
	aR = int64(uint64(ab) >> (uint(cD) % 64))
	goto d
n:
	if c == 0 {
		aT = aS
		aU = ae
		goto e
	}
	cV = base.I64_extend_i32_u(c)
	aT = ae<<(uint(base.I64_extend_i32_u(0-c))%64) | int64(uint64(aS)>>(uint(cV)%64))
	aU = int64(uint64(ae) >> (uint(cV) % 64))
	goto e
o:
	if c == 0 {
		aW = aV
		aX = ah
		goto f
	}
	dd = base.I64_extend_i32_u(c)
	aW = ah<<(uint(base.I64_extend_i32_u(0-c))%64) | int64(uint64(aV)>>(uint(dd)%64))
	aX = int64(uint64(ah) >> (uint(dd) % 64))
	goto f
p:
	if base.I32_wrap_i64(Y) != 0 {
		goto Q
	}
	bE = 0
	eP = base.I64_rem_u_s(n, int64(5))
	if eP != 0 {
		bH = bE
		goto R
	}
	bF = 0
	dj = n
S:
	bG = bF + 1
	dk = 5
	dl = base.I64_div_u_s(dj, dk)
	eQ = base.I64_rem_u_s(dl, dk)
	if eQ == 0 {
		bF = bG
		dj = dl
		goto S
	}
	bH = bG
R:
	p = df
	o = de
	s = base.B2i32(uint32(f) <= uint32(bH))
	t = bE
	u = f
	q = ai
	goto b
Q:
	bI = 0
	eR = base.I64_rem_u_s(l, int64(5))
	if eR != 0 {
		bL = bI
		goto T
	}
	bJ = 0
	dm = l
U:
	bK = bJ + 1
	dn = 5
	do = base.I64_div_u_s(dm, dn)
	eS = base.I64_rem_u_s(do, dn)
	if eS == 0 {
		bJ = bK
		dm = do
		goto U
	}
	bL = bK
T:
	aA = bI
	ba = ai - base.I64_extend_i32_u(base.B2i32(uint32(f) <= uint32(bL)))
	goto g
M:
	if d == 0 {
		aZ = aY
		a0 = al
		goto i
	}
	dG = base.I64_extend_i32_u(d)
	aZ = al<<(uint(base.I64_extend_i32_u(0-d))%64) | int64(uint64(aY)>>(uint(dG)%64))
	a0 = int64(uint64(al) >> (uint(dG) % 64))
	goto i
N:
	if d == 0 {
		a2 = a1
		a3 = ao
		goto j
	}
	dY = base.I64_extend_i32_u(d)
	a2 = ao<<(uint(base.I64_extend_i32_u(0-d))%64) | int64(uint64(a1)>>(uint(dY)%64))
	a3 = int64(uint64(ao) >> (uint(dY) % 64))
	goto j
O:
	if d == 0 {
		a5 = a4
		a6 = ar
		goto k
	}
	eg = base.I64_extend_i32_u(d)
	a5 = ar<<(uint(base.I64_extend_i32_u(0-d))%64) | int64(uint64(a4)>>(uint(eg)%64))
	a6 = int64(uint64(ar) >> (uint(eg) % 64))
	goto k
P:
	bY = 0
	if !(uint32(r) <= 62) {
		p = a7
		o = a9
		s = bY
		t = 0
		u = az
		q = a8
		goto b
	}
	eh = -1
	p = a7
	o = a9
	s = bY
	t = base.B2i32(e&(eh<<(uint(base.I64_extend_i32_u(r))%64)^eh) == 0)
	u = az
	q = a8
	goto b
s:
	v = 0
	if S == v {
		w = v
		av = L
		U = v
		O = R
		V = P
		W = v
		goto c
	}
	at = L
	aJ = v
	bi = R
	aK = P
	aL = v
	goto z
u:
	T = 0
	goto v
w:
	aG = 0
	goto x
y:
	w = aI
	av = N
	U = aH
	O = as
	V = T
	W = 0
	goto c
A:
	b4 = aL
	b5 = aJ
	bj = bi
	b6 = aK
	au = ep
V:
	if b4 != 0 {
		goto W
	}
	aM = b6
X:
	b7 = 1
	b8 = b5 + b7
	eq = 10
	bk = base.I64_div_u_s(bj, eq)
	er = 4294967286
	b9 = base.I32_wrap_i64(bj + bk*er)
	es = base.I64_div_u_s(au, eq)
	if base.I32_wrap_i64(au+es*er) == 0 {
		b4 = b9
		b5 = b8
		bj = bk
		b6 = aM
		au = es
		goto V
	}
	w = b9
	av = au
	U = b8
	O = bk
	V = aM
	W = b7
	goto c
W:
	aM = 0
	goto X
B:
	ca = 4
	goto C
D:
	cb = ca
	goto E
F:
	cc = cb
	goto G
I:
	ew = base.I64_div_u_s(o, int64(100))
	cd = base.B2i32(49 < uint64(ew*-100+o))
	bl = ew
	aN = 2
	ex = eu
	bm = ev
	goto J
}
