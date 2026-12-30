package p72

import (
	base "github.com/rin2yh/go-react-wasm2go/internal/enginedev/base"
	_ "github.com/rin2yh/go-react-wasm2go/internal/enginedev/p71"
	"math"
	"unsafe"
)

func Fn31(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var E, b, F, G, H, I, J, K, L, N, O, g, P, Q, R, S int32
	var T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af int32
	var i, ag, h, ah, ai, aj, ak, al, am, an, ao, ap, aq, j, ar, as int64
	var at, au, av, aw, ax, ay, az, aA, aB, aC, aD, c, k, l, aE, aF int64
	var aG, aH, n, aI, aJ, d, o, p, aK, aL, aM, aN, q, aO, aP, e int64
	var r, s, aQ, aR, aS, aT, t, aU, aV, f, u, v, aW, aX, aY, aZ int64
	var w, x, a0, y, z, A, B, C, D float64
	E = m.G0
	b = E - 5056
	m.G0 = b
	if 33030144 <= uint32(b+912) {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(F-(b+912)) < 131073 {
		goto e
	}
	Fn1427(m, b+912)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
e:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = i
	ag = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ag
	h = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = h
	if 1 < uint64(h+-1) {
		goto j
	}
	w = *(*float64)(unsafe.Add(a, uint32(l6)))
	x = float64(0)
	if base.F64_gt(w, x)|base.F64_lt(w, x) == 1 {
		goto f
	}
c:
	ap = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = aq
	if 33030144 <= uint32(b+3008) {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(K-(b+3008)) < 131073 {
		goto g
	}
	Fn1427(m, b+3008)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
g:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = j
	ar = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = as
	Fn3806(m, b+2976, b+480, 96928, 1256624)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	if at != 1 {
		goto k
	}
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	if base.F64_eq(a0, float64(9)) != 0 {
		g = b + 2960
		goto l
	}
k:
	au = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = av
	Fn3806(m, b+2992, b+464, 156784, 1256696)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	g = b + 2992
l:
	aw = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = az
	P = Fn3786(m, b+448, 149728, 4)
	a = m.M
	if P != 0 {
		goto m
	}
	aA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aB
	Q = Fn3786(m, b+320, 148928, 4)
	a = m.M
	if Q != 0 {
		goto n
	}
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aD
	R = Fn3786(m, b+192, 149896, 4)
	a = m.M
	if R != 0 {
		goto o
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c
	k = 4686612788057997312
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = k
	l = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1509(m, b+624, b+64, b+48, b+32, b+16)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b))) = aF
	Fn3692(m, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
f:
	aj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ak
	Fn3806(m, b+880, b+528, 180120, 1548800)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ao
	Fn233(m, b+3008, l1, b+512, b+496)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto c
j:
	if h == 0 {
		goto c
	}
	ah = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ai
	H = Fn3680(m, b+544)
	a = m.M
	if H == 0 {
		goto c
	}
	goto f
b:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aZ
	m.G0 = b + 5056
	return
o:
	aS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aT
	Fn3806(m, b+896, b+176, 149896, 1549016)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+904))
	if 1 < uint64(t+-1) {
		goto p
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+896))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) == 1 {
		goto b
	}
d:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = f
	u = 4686604816598695936
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = u
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	Fn1509(m, b+704, b+144, b+128, b+112, b+96)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aX
	Fn3692(m, b+80)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aN
	Fn3806(m, b+896, b+304, 148928, 1548944)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+904))
	if 1 < uint64(q+-1) {
		goto q
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+896))
	B = float64(0)
	if base.F64_gt(A, B)|base.F64_lt(A, B) == 1 {
		goto b
	}
h:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = e
	r = 4686596845139394560
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = r
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e
	Fn1509(m, b+784, b+272, b+256, b+240, b+224)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aR
	Fn3692(m, b+208)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aH
	Fn3806(m, b+896, b+432, 162056, 1548872)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+904))
	if 1 < uint64(n+-1) {
		goto r
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+896))
	z = float64(0)
	if base.F64_gt(y, z)|base.F64_lt(y, z) == 1 {
		goto b
	}
i:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = d
	o = 4686588049046372352
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = o
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	Fn1509(m, b+864, b+400, b+384, b+368, b+352)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aL
	Fn3692(m, b+336)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	if n == 0 {
		goto i
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aJ
	V = Fn3680(m, b+416)
	a = m.M
	if V != 0 {
		goto b
	}
	goto i
q:
	if q == 0 {
		goto h
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aP
	Z = Fn3680(m, b+288)
	a = m.M
	if Z != 0 {
		goto b
	}
	goto h
p:
	if t == 0 {
		goto d
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aV
	ad = Fn3680(m, b+160)
	a = m.M
	if ad != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn40(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var U, b, V, W, X, Y, i, Z, aa, ab, ac, p, ad, ae, af, ag int32
	var q, ah, r, ai, aj, ak, s, j, al, am, an, t, ao, ap, aq, ar int32
	var as, u, v, at, w, au, av, aw, ax, ay, x, az, aA int32
	var c, aB, aC, y, aD, aE, aF, aG, aH, aI, aJ, aK, z, aL, k, aM int64
	var aN, A, aO, aP, aQ, aR, aS, aT, aU, aV, aW, B, C, f, D, aX int64
	var aY, aZ, a0, a1, a2, E, F, a3, a4, a5, a6, a7, l, a8, a9, G int64
	var H, ba, d, bb, bc, bd, be, I, bf, J, K, L, bg, bh, bi, N int64
	var bj, O, bk, bl, P, bm, e, Q, g, h, R, bn, n, bo, bp, o float64
	var S, T, bq, br float64
	_ = am
	U = m.G0
	b = U - 2592
	m.G0 = b
	if 33030144 <= uint32(b+528) {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(V-(b+528)) < 131073 {
		goto e
	}
	Fn1427(m, b+528)
	a = m.M
	W = m.ExcPending
	if W != 0 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	aB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aC
	Fn3806(m, b+2576, b+368, 3152, 1266848)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	if y == 0 {
		goto k
	}
	if y != 7 {
		goto c
	}
	bj = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	if base.I32_trunc_sat_f64_u(bj) != 0 {
		goto c
	}
k:
	aD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aE
	Fn3806(m, b+512, b+352, 90728, 1266920)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+520))
	if i != 33 {
		goto l
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aG
	Fn1896(m, b+416, b+336)
	a = m.M
	aH = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aI
	Z = Fn3786(m, b+320, 26712, 6)
	a = m.M
	O = base.F64_convert_i32_s(Z)
m:
	if base.F64_eq(O, float64(0)) != 0 {
		goto f
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aK
	Fn3806(m, b+496, b+304, 90728, 1266992)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if ab != 7 {
		goto n
	}
	bk = *(*float64)(unsafe.Add(a, uint32(b)+496))
	if base.I32_trunc_sat_f64_u(bk) == 0 {
		goto f
	}
n:
	ac = *(*int32)(unsafe.Add(a, _consts[1]))
	p = ac + l1
	bl = *(*float64)(unsafe.Add(a, uint32(p)+1528))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = bl
	z = int64(*(*uint8)(unsafe.Add(a, uint32(p)+1536)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = z
	aL = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aL
	Fn3806(m, b+2576, b+288, 89176, 1267064)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = k
	P = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = P
	if k == 0 {
		goto g
	}
	if k != 7 {
		goto o
	}
	if base.I32_trunc_sat_f64_u(P) == 0 {
		goto g
	}
o:
	aM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aN
	Fn3806(m, b+448, b+272, 90728, 1267136)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[2]))
	q = Fn3674(m, af, 6)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, _consts[1]))
	r = q + ah
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(r))) = ag + 322
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(q)
	A = 6
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = A
	aO = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aS
	Fn2502(m, b+2576, b+256, b+240, b+224)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aU
c:
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a9
	Fn3806(m, b+2576, b+96, 121784, 1267568)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	G = 2
	H = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	if base.B2i32(H == 0) == 0 {
		goto p
	}
	d = G
	o = float64(1)
h:
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d
	if 1 < uint64(d+-1) {
		goto q
	}
	S = *(*float64)(unsafe.Add(a, uint32(b)+512))
	T = float64(0)
	if base.F64_gt(S, T)|base.F64_lt(S, T) != 1 {
		goto b
	}
i:
	N = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
	m.G0 = b + 2592
	return
a:
	return
g:
	Fn3694(m, 42, 87936)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	O = base.F64_convert_i32_u(base.B2i32(2 < uint32(i&-5)) & base.B2i32(i&-129 != 67))
	goto m
f:
	aV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aW
	Fn3806(m, b+2576, b+208, 120688, 1267352)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	if base.B2i32(B == 0) == 0 {
		goto r
	}
	e = float64(1)
s:
	C = 2
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = e
	Q = float64(0)
	if base.F64_gt(e, Q)|base.F64_lt(e, Q) == 1 {
		D = C
		h = e
		goto t
	}
	ak = *(*int32)(unsafe.Add(a, _consts[1]))
	s = ak + l1
	g = *(*float64)(unsafe.Add(a, uint32(s)+1560))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = g
	j = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1568)))
	f = base.I64_extend_i32_u(j) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = g
	if 1 < uint32((j+-1)&255) {
		goto u
	}
	D = f
	h = g
t:
	R = float64(0)
	if base.F64_gt(h, R)|base.F64_lt(h, R) != 1 {
		goto d
	}
	l = D
	n = h
j:
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = n
	goto c
r:
	bm = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	e = base.F64_convert_i32_u(base.B2i32(B == 7) & base.B2i32(base.I32_trunc_sat_f64_u(bm) == 0))
	goto s
d:
	am = 0
	an = *(*int32)(unsafe.Add(a, _consts[1]))
	t = an + l1
	ao = 2
	*(*uint8)(unsafe.Add(a, uint32(t)+1568)) = uint8(ao)
	*(*int64)(unsafe.Add(a, uint32(t)+1560)) = 4607182418800017408
	aZ = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aZ
	a0 = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a0
	Fn3806(m, b+448, b+176, 84560, 1267424)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a2
	Fn3806(m, b+432, b+160, 84576, 1267496)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	E = 4685098760546549760
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = E
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = F
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a6
	Fn2464(m, b+2576, b+144, b+128, b+112)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	bn = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	l = a7
	n = bn
	goto j
u:
	if j&255 == 0 {
		goto d
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aY
	al = Fn3680(m, b+192)
	a = m.M
	if al != 0 {
		l = f
		n = g
		goto j
	}
	goto d
p:
	bo = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	u = 0
	v = base.B2i32(H == 7) & base.B2i32(base.I32_trunc_sat_f64_u(bo) == u)
	if v != u {
		d = G
		o = base.F64_convert_i32_u(v)
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(l1)
	at = *(*int32)(unsafe.Add(a, _consts[1]))
	w = at + l1
	ba = int64(*(*uint8)(unsafe.Add(a, uint32(w)+1584)))
	bp = *(*float64)(unsafe.Add(a, uint32(w)+1576))
	d = ba
	o = bp
	goto h
b:
	bd = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bd
	be = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = be
	Fn3806(m, b+2576, b+64, 84560, 1267640)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	bq = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = bq
	I = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = I
	bf = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bf
	Fn3806(m, b+2576, b+48, 84576, 1267712)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	br = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = br
	J = 4685102333959340032
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = J
	K = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = L
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = L
	bg = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bi
	Fn2464(m, b+2576, b+32, b+16, b)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, _consts[1]))
	x = ay + l1
	az = 2
	*(*uint8)(unsafe.Add(a, uint32(x)+1584)) = uint8(az)
	*(*int64)(unsafe.Add(a, uint32(x)+1576)) = 4607182418800017408
	goto i
q:
	if d == 0 {
		goto b
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bc
	au = Fn3680(m, b+80)
	a = m.M
	if au != 0 {
		goto i
	}
	goto b
	goto b
}
func Fn213(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, aa, b, y, z, d, e, f, q, A, ab, ac, ad, ae, c, af int32
	var ag, ah, ai, aj, ak, al, l, n, o, am, an, ao, ap, B, C, aq int32
	var ar, D, r, s, p, E, as, at, F, au, G, av, H, I, i, g int32
	var j, h, J, aw, ax, ay, az, K, aA, aB, aC, aD, aE, t, u, v int32
	var aF, L, N, w, O, P, aG, x, aH, aI, aJ, aK, aL int32
	var Q, aM, aN, aO, aP, R, S, aQ, aR, aS, aT, T, aU, aV, U, aW int64
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, V, W, X, a6, a7, a8, a9 int64
	var ba, bb, Y, bc, bd, be, bf, bg, bh, bi, bj, bk, Z, bl, bm int64
	var bn, bo, bp, bq, br, bs, bt float64
	_, _, _ = ar, as, ay
	k = 0
	aa = m.G0
	b = aa - 4576
	m.G0 = b
	y = 33030144
	z = -1
	d = k
	e = k
	f = k
	q = k
	A = k
j:
	if z == 1 {
		i = d
		g = e
		j = f
		h = q
		J = A
		goto c
	}
	if uint32(y) <= uint32(b+400) {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ab-(b+400)) < 131073 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = q
	Fn1427(m, b+400)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
d:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = ad
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = Q
	ae = *(*int32)(unsafe.Add(a, _consts[1]))
	c = ae + l1
	af = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[9]))) = uint8(af)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[10]))) = 4681198243047014400
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = c
	Fn3723(m, l1)
	a = m.M
	if uint32(y) <= uint32(b+2512) {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ag-(b+2512)) < 131073 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = c
	Fn1427(m, b+2512)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = c
	aM = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aM
	aN = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aN
	Fn3806(m, b+2496, b+208, 84560, 1422368)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = c
	aO = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aP
	Fn3806(m, b+2480, b+192, 84576, 1422440)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	R = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = R
	S = 4685895081842966528
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = c
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = R
	Fn2464(m, b+2448, b+176, b+160, b+144)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = c
	Fn913(m, b+312, l1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = c
	T = int64(*(*uint8)(unsafe.Add(a, uint32(c)+912)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = T
	bn = *(*float64)(unsafe.Add(a, uint32(c)+904))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = bn
	l = b + 376
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	n = c + 912
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = n
	o = c + 904
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = T
	aU = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aU
	Fn3806(m, b+296, b+128, 85736, 1424528)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	bo = *(*float64)(unsafe.Add(a, uint32(b)+296))
	aV = *(*int64)(unsafe.Add(a, uint32(b)+304))
	U = int64(*(*uint8)(unsafe.Add(a, uint32(c)+912)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = U
	bp = *(*float64)(unsafe.Add(a, uint32(c)+904))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aV
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = bo
	aW = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[11]))))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aW
	bq = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[12])))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = bq
	if U != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = c
	Fn3694(m, 42, 85048)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
f:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 4576
	return
l:
	bl = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bm
	goto b
m:
	if Y == 0 {
		goto n
	}
	bj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bk
	goto b
a:
	aF = int32(m.ExcTag)
	bi = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aF == 0 {
		goto o
	}
	m.ExcPending = 1
p:
	return
c:
	if J != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	a1 = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[13]))))
	*(*int64)(unsafe.Add(a, uint32(g))) = a1
	br = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[14])))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = j
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a3
	Fn915(m, b+264, l1, b+80)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = 2
	ax = *(*int32)(unsafe.Add(a, _consts[15]))
	K = ax
r:
	*(*int32)(unsafe.Add(a, _consts[15])) = K + -1
	X = int64(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*int64)(unsafe.Add(a, uint32(g))) = X
	bs = *(*float64)(unsafe.Add(a, uint32(j)))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = bs
	if X != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	Fn3694(m, 42, 85048)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto f
k:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = c
	aX = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a0
	Fn1559(m, b+280, b+112, 85736, b+96, 1424600, 1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = 0
	B = *(*int32)(unsafe.Add(a, _consts[15]))
	C = B + 1
	*(*int32)(unsafe.Add(a, _consts[15])) = C
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = ap
	aq = *(*int32)(unsafe.Add(a, _consts[16]))
	if B < aq {
		G = C
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = c
	ar = 0
	D = *(*int32)(unsafe.Add(a, _consts[15]))
	r = *(*int32)(unsafe.Add(a, _consts[16]))
	if D <= r {
		E = r
		goto t
	}
	s = r
u:
	if s != 0 {
		goto v
	}
	p = 8
w:
	if p < D {
		s = p
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = p
	E = p
t:
	as = 0
	at = *(*int32)(unsafe.Add(a, _consts[17]))
	F = Fn1423(m, at, E*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[17])) = F
	if F != 0 {
		goto x
	}
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	av = *(*int32)(unsafe.Add(a, _consts[17]))
	H = av + G*164 + -164
	I = b + 228
	if I == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	i = n
	g = l
	j = o
	h = c
	J = 0
	goto c
x:
	au = *(*int32)(unsafe.Add(a, _consts[15]))
	G = au
	goto g
v:
	p = s << 1
	goto w
y:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ay = 0
	az = *(*int32)(unsafe.Add(a, _consts[15]))
	V = *(*int64)(unsafe.Add(a, _consts[18]))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = V
	W = *(*int64)(unsafe.Add(a, _consts[19]))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = 1
	K = az
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a9
	Fn1559(m, b+232, b+64, 85736, b+48, 1424672, 1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if aC != 1 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	ba = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b))) = bb
	Fn3692(m, b)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto f
z:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+348))
	Y = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if aE != 2 {
		goto m
	}
	if Y == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h
	bc = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bf
	t = b + 32
	u = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if u < 6 {
		goto h
	}
	if u&2147483519 == 67 {
		goto h
	}
	bt = *(*float64)(unsafe.Add(a, uint32(t)))
	if base.B2i32(u != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bt) != 0) != 0 {
		v = t
		goto A
	}
h:
	v = b + 16
A:
	bg = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bh
	goto b
o:
	L = int32(bi)
	m.G0 = b
	N = *(*int32)(unsafe.Add(a, uint32(L+4)))
	w = *(*int32)(unsafe.Add(a, uint32(L)))
	O = b + 228
	P = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if P == 0 {
		goto i
	}
	if O == 0 {
		goto i
	}
	aG = *(*int32)(unsafe.Add(a, uint32(w)))
	if aG == O {
		goto B
	}
	x = 0
C:
	if x != 0 {
		aH = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
		aI = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
		aJ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
		aK = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
		z = x
		d = aJ
		e = aK
		f = aI
		q = aH
		A = N
		goto j
	}
	Fn21(m, w, N)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	x = P
	goto C
n:
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Z
	*(*int64)(unsafe.Add(a, uint32(l0))) = Z
	goto b
}
func Fn248(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var al, b, am, an, ao, ap, aq, ar, as, c, q, at, r, s, t, au int32
	var u, v, av, aw, ax, ay, w, x, y, az, aA, aB, aC, z, A, B int32
	var aD, aE, aF, aG, aH, aI, aJ, C, D, E, aK, aL, aM, F, aN int32
	var e, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, G, H int64
	var a1, a2, a3, a4, a5, I, a6, a7, a8, J, K, a9, ba, bb, bc, bd int64
	var L, be, bf, bg, bh, bi, bj, bk, N, bl, bm, O, bn, bo, P, Q int64
	var bp, bq, R, br, bs, bt, S, bu, bv, bw, T, U, V, bx int64
	var j, W, f, X, k, Y, by, d, Z, l, aa, bz, g, ab, n, ac float64
	var h, ad, o, ae, af, ag, ah, ai, i, aj, p, ak, bA, bB float64
	al = m.G0
	b = al - 2672
	m.G0 = b
	if 33030144 <= uint32(b+608) {
		goto e
	}
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(am-(b+608)) < 131073 {
		goto e
	}
	Fn1427(m, b+608)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
e:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = e
	aO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aP
	Fn3806(m, b+592, b+384, 86568, 1543112)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aR
	ap = Fn3786(m, b+368, 162120, 10)
	a = m.M
	if ap == 0 {
		goto f
	}
	aS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aT
	Fn3806(m, b+576, b+352, 162200, 1543184)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aV
	Fn3806(m, b+560, b+336, 171160, 1543256)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	j = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = 37
	as = *(*int32)(unsafe.Add(a, _consts[1]))
	c = as + l1
	W = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[20])))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = W
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[21]))))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = base.I64_extend_i32_u(q) & 255
	aW = *(*int64)(unsafe.Add(a, uint32(b)+568))
	if aW == 1 {
		r = b + 560
		goto h
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aY
	Fn1523(m, b+2656, b+320)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	r = b + 2656
h:
	f = *(*float64)(unsafe.Add(a, uint32(r)))
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto i
	}
	t = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
j:
	if q&255 == 1 {
		d = W
		goto k
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a0
	Fn1523(m, b+512, b+304)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	by = *(*float64)(unsafe.Add(a, uint32(b)+512))
	d = by
k:
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto l
	}
	v = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
m:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[22]))))
	if av != 1 {
		goto f
	}
	bz = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[23])))
	if base.F64_eq(bz, base.F64_convert_i32_s(v&t)) != 0 {
		goto n
	}
f:
	aw = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aw == 0 {
		goto o
	}
	G = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = G
	H = 4676900252094038016
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = H
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = G
	Fn1777(m, b+544, b+64, b+48, -1554927784)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if a3 == 1 {
		w = b + 544
		goto p
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a5
	Fn1523(m, b+512, b+32)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	w = b + 512
p:
	g = *(*float64)(unsafe.Add(a, uint32(w)))
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto q
	}
	y = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
r:
	I = 1
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_s(y & -16777217)
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b))) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	Fn1559(m, b+2656, b+16, 48512, b, 1543328, 1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
b:
	T = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
	m.G0 = b + 2672
	return
a:
	return
c:
	U = 37
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = U
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = j
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[24]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[25]))) = uint8(F)
	bA = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[26])))
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[27]))) = bA
	if uint32(F) < 3 {
		goto s
	}
	Fn3723(m, l1)
	a = m.M
s:
	bB = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[28])))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = bB
	V = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[29]))))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = V
	bx = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bx
	Fn3692(m, b+80)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn3694(m, 42, 85048)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn3694(m, 42, 85048)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aA = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aA == 0 {
		goto t
	}
	J = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = J
	K = 4676900252094038016
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = K
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = J
	Fn1777(m, b+544, b+288, b+272, -1554927784)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if bb == 1 {
		z = b + 544
		goto u
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bd
	Fn1523(m, b+512, b+256)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	z = b + 512
u:
	h = *(*float64)(unsafe.Add(a, uint32(z)))
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto v
	}
	B = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
w:
	L = 1
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_s(B | 16777216)
	be = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = L
	Fn1559(m, b+2656, b+240, 48512, b+224, 1543400, 1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bk
	Fn249(m, b+2656, l1, b+208)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	if 1 < uint64(N+-1) {
		goto x
	}
	af = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	ag = float64(0)
	if base.F64_gt(af, ag)|base.F64_lt(af, ag) != 1 {
		goto d
	}
	goto b
i:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		s = 0
		goto y
	}
	X = float64(4.294967296e+09)
	k = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), X)), f)
	if base.F64_lt(k, float64(0)) != 0 {
		goto z
	}
	Y = k
A:
	s = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(Y))
y:
	t = s
	goto j
z:
	Y = base.F64_add(k, X)
	goto A
l:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		u = 0
		goto B
	}
	Z = float64(4.294967296e+09)
	l = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), Z)), d)
	if base.F64_lt(l, float64(0)) != 0 {
		goto C
	}
	aa = l
D:
	u = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aa))
B:
	v = u
	goto m
C:
	aa = base.F64_add(l, Z)
	goto D
q:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		x = 0
		goto E
	}
	ab = float64(4.294967296e+09)
	n = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), ab)), g)
	if base.F64_lt(n, float64(0)) != 0 {
		goto F
	}
	ac = n
G:
	x = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ac))
E:
	y = x
	goto r
F:
	ac = base.F64_add(n, ab)
	goto G
v:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		A = 0
		goto H
	}
	ad = float64(4.294967296e+09)
	o = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), ad)), h)
	if base.F64_lt(o, float64(0)) != 0 {
		goto I
	}
	ae = o
J:
	A = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ae))
H:
	B = A
	goto w
I:
	ae = base.F64_add(o, ad)
	goto J
d:
	Fn247(m, b+2656, l1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	if 1 < uint64(O+-1) {
		goto K
	}
	ah = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	ai = float64(0)
	if base.F64_gt(ah, ai)|base.F64_lt(ah, ai) == 1 {
		goto g
	}
	goto c
x:
	if N == 0 {
		goto d
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bm
	aF = Fn3680(m, b+192)
	a = m.M
	if aF != 0 {
		goto b
	}
	goto d
g:
	P = 4676900252094038016
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = P
	Q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = Q
	bp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Q
	Fn1777(m, b+2656, b+160, b+144, -1554927784)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = R
	br = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = br
	if R == 1 {
		C = b + 544
		goto L
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bt
	Fn1523(m, b+512, b+128)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	C = b + 512
L:
	i = *(*float64)(unsafe.Add(a, uint32(C)))
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto M
	}
	E = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
N:
	S = 1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = S
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_s(E | 8192)
	bu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = S
	Fn1559(m, b+2656, b+112, 48512, b+96, 1543760, 1)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto b
K:
	if O == 0 {
		goto c
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bo
	aH = Fn3680(m, b+176)
	a = m.M
	if aH == 0 {
		goto c
	}
	goto g
M:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		D = 0
		goto O
	}
	aj = float64(4.294967296e+09)
	p = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), aj)), i)
	if base.F64_lt(p, float64(0)) != 0 {
		goto P
	}
	ak = p
Q:
	D = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ak))
O:
	E = D
	goto N
P:
	ak = base.F64_add(p, aj)
	goto Q
}
func Fn268(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ai, b, u, v, aj, ak, al, f, g, w, am, k, an, ao, h, x int32
	var ap, aq, y, z, ar, as, A, l, n, e, B, at, au, C, av, D int32
	var aw, E, F, G, ax, ay, H, az, I, aA, aB, o, aC, aD, p, aE int32
	var aF, aG, J, K, q, L, N, aH, r, aI, aJ, aK, aL, aM int32
	var c, O, aN, aO, aP, aQ, P, aR, aS, aT, aU, aV, aW, Q, aX, aY int64
	var aZ, a0, R, d, a1, a2, a3, S, T, a4, a5, U, V, a6, a7, a8 int64
	var a9, ba, bb, W, X, bc, bd, Y, Z, be, bf, bg, bh, aa, ab, bi int64
	var bj, bk, bl, i int64
	var s, ac, ad, bm, t, ae, af, ag, ah, bn, bo, bp, j float64
	_, _, _, _, _ = aq, as, at, aJ, aL
	ai = m.G0
	b = ai - 2640
	m.G0 = b
	u = -1
	v = 0
o:
	if u == 1 {
		G = v
		goto h
	}
	if 33030144 <= uint32(b+560) {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aj-(b+560)) < 131073 {
		goto i
	}
	Fn1427(m, b+560)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
i:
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
	al = *(*int32)(unsafe.Add(a, _consts[1]))
	f = al + l1
	s = *(*float64)(unsafe.Add(a, uint32(f)+104))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = base.I64_extend_i32_u(g)
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = s
	ac = *(*float64)(unsafe.Add(a, uint32(l2)))
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if O != 1 {
		goto p
	}
	if g != 1 {
		goto c
	}
	if base.F64_ne(ac, s) != 0 {
		goto c
	}
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4680657833081962496
e:
	m.G0 = b + 2640
	return
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*float64)(unsafe.Add(a, uint32(l0))) = j
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, _consts[15])) = aM + -1
	goto e
q:
	bl = *(*int64)(unsafe.Add(a, uint32(b)+360))
	bp = *(*float64)(unsafe.Add(a, uint32(b)+352))
	j = bp
	i = bl
	goto d
r:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4680659482349404160
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, _consts[15])) = aK + -1
	goto e
a:
	aG = int32(m.ExcTag)
	bk = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aG == 0 {
		goto s
	}
	m.ExcPending = 1
t:
	return
h:
	if G != 0 {
		goto r
	}
	ax = 0
	ay = *(*int32)(unsafe.Add(a, _consts[2]))
	H = Fn3674(m, ax, 6)
	a = m.M
	az = *(*int32)(unsafe.Add(a, _consts[1]))
	I = H + az
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(I))) = ay + 19
	R = 6
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = R
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(H)
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = R
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a3
	Fn1119(m, b+512, b+200, l1, b+184, b+168, b+152)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if 1 < uint64(S+-1) {
		goto u
	}
	af = *(*float64)(unsafe.Add(a, uint32(b)+512))
	ag = float64(0)
	if base.F64_gt(af, ag)|base.F64_lt(af, ag) == 1 {
		goto k
	}
	j = float64(86192)
	i = 195
	goto d
c:
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	k = base.I32_wrap_i64(P)
	if k != 33 {
		goto v
	}
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aS
	Fn1896(m, b+464, b+280)
	a = m.M
	aT = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aU
	an = Fn3786(m, b+264, 26712, 6)
	a = m.M
	ad = base.F64_convert_i32_s(an)
w:
	if base.F64_eq(ad, float64(0)) != 0 {
		goto b
	}
	if P&4294967295 != 7 {
		goto x
	}
	bm = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(bm) == 0 {
		goto b
	}
x:
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aW
	Fn3806(m, b+544, b+248, 86176, 1089440)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 37
	t = *(*float64)(unsafe.Add(a, uint32(f)+312))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(f)+320)))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = base.I64_extend_i32_u(h)
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = t
	ae = *(*float64)(unsafe.Add(a, uint32(b)+544))
	Q = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if Q != 1 {
		goto y
	}
	if h != 1 {
		goto b
	}
	if base.F64_ne(ae, t) != 0 {
		goto b
	}
l:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4680659482349404160
	goto e
p:
	w = base.I32_wrap_i64(O)
	if w&-129 != 67 {
		goto z
	}
	if g&127 == 67 {
		goto A
	}
z:
	if w != g {
		goto c
	}
	if base.I32_trunc_sat_f64_u(ac) == base.I32_trunc_sat_f64_u(s) {
		goto j
	}
	goto c
A:
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aQ
	am = Fn3787(m, b+312, b+296)
	a = m.M
	if am == 0 {
		goto c
	}
	goto j
v:
	ad = base.F64_convert_i32_u(base.B2i32(2 < uint32(k&-5)) & base.B2i32(k&-129 != 67))
	goto w
b:
	aq = 0
	y = *(*int32)(unsafe.Add(a, _consts[15]))
	z = y + 1
	*(*int32)(unsafe.Add(a, _consts[15])) = z
	ar = *(*int32)(unsafe.Add(a, _consts[16]))
	if y < ar {
		D = z
		goto m
	}
	as = 0
	A = *(*int32)(unsafe.Add(a, _consts[15]))
	l = *(*int32)(unsafe.Add(a, _consts[16]))
	if A <= l {
		B = l
		goto B
	}
	n = l
C:
	if n != 0 {
		goto D
	}
	e = 8
E:
	if e < A {
		n = e
		goto C
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = e
	B = e
B:
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[17]))
	C = Fn1423(m, au, B*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[17])) = C
	if C != 0 {
		goto F
	}
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	x = base.I32_wrap_i64(Q)
	if x&-129 != 67 {
		goto G
	}
	if h&127 == 67 {
		goto H
	}
G:
	if x != h {
		goto b
	}
	if base.I32_trunc_sat_f64_u(ae) == base.I32_trunc_sat_f64_u(t) {
		goto l
	}
	goto b
H:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a0
	ap = Fn3787(m, b+232, b+216)
	a = m.M
	if ap == 0 {
		goto b
	}
	goto l
m:
	aw = *(*int32)(unsafe.Add(a, _consts[17]))
	E = aw + D*164 + -164
	F = b + 332
	if F == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	G = 0
	goto h
F:
	av = *(*int32)(unsafe.Add(a, _consts[15]))
	D = av
	goto m
D:
	e = n << 1
	goto E
I:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	o = *(*int32)(unsafe.Add(a, uint32(b)+520))
	if o < 6 {
		goto f
	}
	bn = *(*float64)(unsafe.Add(a, uint32(b)+512))
	if base.B2i32(o == 7)&base.B2i32(base.I32_trunc_sat_f64_u(bn) == 0) != 0 {
		goto f
	}
	if o|128 == 195 {
		goto f
	}
	U = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = U
	V = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = V
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = U
	Fn1765(m, b+416, b+120, b+104)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a9
J:
	W = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = W
	X = 4680688619407540224
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	bc = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bd
	Fn1710(m, b+528, b+88, b+72)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+536))
	if p < 6 {
		goto g
	}
	bo = *(*float64)(unsafe.Add(a, uint32(b)+528))
	if base.B2i32(p == 7)&base.B2i32(base.I32_trunc_sat_f64_u(bo) == 0) != 0 {
		goto g
	}
	if p|128 == 195 {
		goto g
	}
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = Y
	Z = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = Z
	be = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Y
	Fn1765(m, b+480, b+56, b+40)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
K:
	aa = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aa
	ab = 4680689169163354112
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ab
	bi = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aa
	Fn1710(m, b+352, b+24, b+8)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto q
u:
	T = 195
	ah = float64(86192)
	if S == 0 {
		j = ah
		i = T
		goto d
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a5
	aB = Fn3680(m, b+136)
	a = m.M
	if aB == 0 {
		j = ah
		i = T
		goto d
	}
	goto k
f:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bb
	goto J
g:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bh
	goto K
s:
	J = int32(bk)
	m.G0 = b
	K = *(*int32)(unsafe.Add(a, uint32(J+4)))
	q = *(*int32)(unsafe.Add(a, uint32(J)))
	L = b + 332
	N = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if N == 0 {
		goto n
	}
	if L == 0 {
		goto n
	}
	aH = *(*int32)(unsafe.Add(a, uint32(q)))
	if aH == L {
		goto L
	}
	r = 0
M:
	if r != 0 {
		goto N
	}
	Fn21(m, q, K)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	u = r
	v = K
	goto o
n:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	r = N
	goto M
}
func Fn279(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var J, b, K, L, j, o, p, k, e, N, O, P, Q, d, R, q int32
	var S, r, T, f, l, U, V, W, X, s, t, Y, Z, u, v, aa int32
	var ab, ac, w, x, ad, y, ae, z, af, A, ag, ah, ai, aj, ak, al int32
	var am, an, ao, ap, aq, ar, as, at, au, n int32
	var c, B, av, aw, ax, ay, az, aA, aB, aC, aD, g, aE, aF, aG, aH int64
	var aI, aJ, aK, aL, h, aM, aN, aO, aP, aQ, aR, C, D, aS, aT, i int64
	var aU, aV, aW, aX, aY, aZ, a0, a1, a2, E, a3, a4, a5, a6, a7, a8 int64
	var a9, ba, bb, F, G, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm int64
	var bn, bo, bp, bq, br, bs, bt int64
	var bu, H, I, bv, bw float64
	J = m.G0
	b = J - 2736
	m.G0 = b
	if 33030144 <= uint32(b+688) {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(K-(b+688)) < 131073 {
		goto c
	}
	Fn1427(m, b+688)
	a = m.M
	L = m.ExcPending
	if L != 0 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	o = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(o<<1)+uint32(_consts[31]))))
	k = o * 12
	e = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[32])))
	N = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[33])))
	if uint32(N) <= uint32(e) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[32]))) = e + p
	O = *(*int32)(unsafe.Add(a, _consts[34]))
	P = 37
	*(*uint8)(unsafe.Add(a, uint32(O+int32(uint32(e)>>4)))) = uint8(P)
	d = e
g:
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(R+d))) = l1
	q = 0
	S = *(*int32)(unsafe.Add(a, _consts[1]))
	r = S + d + q
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+16)) = uint8(q)
	T = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(T+d)+4)) = 1
	f = j + d
	bu = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = bu
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(B)
	l = base.I32_wrap_i64(B)
	if uint32(l) < 3 {
		goto h
	}
	Fn3723(m, d)
	a = m.M
h:
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aw
	Fn3806(m, b+672, b+496, 88696, 1096784)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ay
	V = Fn3786(m, b+480, 88712, 9)
	a = m.M
	if V != 0 {
		goto i
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aA
	W = Fn3786(m, b+448, 88728, 8)
	a = m.M
	if W != 0 {
		goto j
	}
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aC
	Fn3806(m, b+656, b+400, 88696, 1097000)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+664))
	if aD&4294967167 != 67 {
		goto k
	}
	if l != 32 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 37
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(s)
	t = j + s
	g = int64(*(*uint8)(unsafe.Add(a, uint32(t)+448)))
	H = *(*float64)(unsafe.Add(a, uint32(t)+440))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = H
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = g
	aE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	aH = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	Fn1899(m, b+640, b+144, b+128, b+112)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
b:
	ba = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bb
	Fn3806(m, b+512, b+96, 88696, 1097576)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = F
	ak = Fn3786(m, b+80, 88712, 9)
	a = m.M
	if ak != 0 {
		goto m
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bd
	al = Fn3786(m, b+48, 88728, 8)
	a = m.M
	if al != 0 {
		goto n
	}
	be = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bf
	Fn3692(m, b)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
f:
	Q = Fn3696(m, p, 37)
	a = m.M
	d = Q
	goto g
d:
	bs = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bt
	m.G0 = b + 2736
	return
n:
	bo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bp
	Fn3806(m, b+624, b+32, 88744, 1097720)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = br
	Fn3692(m, b+16)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bn
	Fn3806(m, b+624, b+64, 3152, 1097648)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	n = b + 624
	goto d
e:
	Fn3694(m, 42, 87936)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn3694(m, 42, 85048)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bj
	Fn3806(m, b+656, b+432, 88744, 1096928)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bl
	Fn3692(m, b+416)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bh
	Fn3806(m, b+656, b+464, 3152, 1096856)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	n = b + 656
	goto d
k:
	if l == 0 {
		goto o
	}
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = C
	D = 4680835953965662208
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = D
	aS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = C
	Fn1559(m, b+640, b+384, 88696, b+368, 1097072, 1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = i
	aU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aU
	if i == 0 {
		goto e
	}
	if i != 7 {
		goto p
	}
	bv = *(*float64)(unsafe.Add(a, uint32(b)+624))
	if base.I32_trunc_sat_f64_u(bv) == 0 {
		goto e
	}
p:
	ac = 0
	w = *(*int32)(unsafe.Add(a, _consts[2]))
	x = Fn3674(m, ac, 6)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, _consts[1]))
	y = x + ad
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(y))) = w + 35
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(x)
	ae = 0
	z = Fn3674(m, ae, 6)
	a = m.M
	af = *(*int32)(unsafe.Add(a, _consts[1]))
	A = z + af
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(A))) = w + 36
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(z)
	if base.I32_wrap_i64(i) != 32 {
		goto q
	}
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a0
	Fn1899(m, b+576, b+272, b+256, b+240)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
l:
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aL
	Fn3806(m, b+608, b+224, 47120, 1669184)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(u)
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 37
	v = j + u
	I = *(*float64)(unsafe.Add(a, uint32(v)+440))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = I
	h = int64(*(*uint8)(unsafe.Add(a, uint32(v)+448)))
	aM = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = h
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = h
	aR = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	Fn2469(m, b+640, b+208, b+192, b+176, b+160)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
q:
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a2
	Fn3806(m, b+560, b+352, 47120, 1669256)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	bw = *(*float64)(unsafe.Add(a, uint32(b)+560))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = bw
	E = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = E
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a4
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a9
	Fn2469(m, b+576, b+336, b+320, b+304, b+288)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn287(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var S, b, T, U, e, c, V, W, X, Y, Z, aa, ab, ac, ad, ae int32
	var af, ag, ah, ai, aj, ak, al, am, an, ao int32
	var d float64
	var f, g, h, ap, aq, i, j, ar, as, k, l, at, au, n, o, av int64
	var aw, p, q, ax, ay, r, s, az, aA, t, u, aB, aC, v, w, aD int64
	var aE, x, y, aF, aG, z, A, aH, aI, B, C, aJ, aK, D, E, aL int64
	var aM, F, G, aN, aO, H, I, aP, aQ, J, K, aR, aS, L, N, aT int64
	var aU, O, P, aV, aW, Q, R, aX, aY, aZ, a0 int64
	_, _ = V, W
	S = m.G0
	b = S - 2912
	m.G0 = b
	if 33030144 <= uint32(b+864) {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(T-(b+864)) < 131073 {
		goto d
	}
	Fn1427(m, b+864)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto h
	}
d:
	d = *(*float64)(unsafe.Add(a, uint32(l1)))
	f = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if f != 1 {
		goto i
	}
	if base.F64_eq(d, float64(2)) != 0 {
		goto e
	}
	if base.F64_eq(d, float64(8)) != 0 {
		goto f
	}
	if base.F64_eq(d, float64(32)) != 0 {
		goto g
	}
	if base.F64_ne(d, float64(256)) != 0 {
		goto c
	}
a:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l1))) = 4638707616191610880
b:
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a0
	m.G0 = b + 2912
	return
h:
	return
j:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l1))) = 0
	goto b
g:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l1))) = 4625196817309499392
	goto b
f:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l1))) = 4616189618054758400
	goto b
e:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l1))) = 4607182418800017408
	goto b
c:
	g = 1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = g
	h = 4647714815446351872
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = h
	ap = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = g
	X = Fn3804(m, b+560, b+544)
	a = m.M
	if X != 0 {
		goto a
	}
	i = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = i
	j = 4652218415073722368
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = j
	ar = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = i
	Y = Fn3804(m, b+528, b+512)
	a = m.M
	if Y != 0 {
		goto a
	}
	k = 1
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = k
	l = 4656722014701092864
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = l
	at = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = k
	Z = Fn3804(m, b+496, b+480)
	a = m.M
	if Z != 0 {
		goto a
	}
	n = 1
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = n
	o = 4661225614328463360
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = o
	av = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = n
	aa = Fn3804(m, b+464, b+448)
	a = m.M
	if aa != 0 {
		goto a
	}
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = p
	q = 4665729213955833856
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = q
	ax = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = p
	ab = Fn3804(m, b+432, b+416)
	a = m.M
	if ab != 0 {
		goto a
	}
	r = 1
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = r
	s = 4670232813583204352
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = s
	az = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = r
	ac = Fn3804(m, b+400, b+384)
	a = m.M
	if ac != 0 {
		goto a
	}
	t = 1
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = t
	u = 4674736413210574848
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = u
	aB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = t
	ad = Fn3804(m, b+368, b+352)
	a = m.M
	if ad != 0 {
		goto a
	}
	v = 1
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = v
	w = 4679240012837945344
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = w
	aD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = v
	ae = Fn3804(m, b+336, b+320)
	a = m.M
	if ae != 0 {
		goto a
	}
	x = 1
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = x
	y = 4683743612465315840
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = y
	aF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = x
	af = Fn3804(m, b+304, b+288)
	a = m.M
	if af != 0 {
		goto a
	}
	z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = z
	A = 4688247212092686336
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = A
	aH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = z
	ag = Fn3804(m, b+272, b+256)
	a = m.M
	if ag != 0 {
		goto a
	}
	B = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = B
	C = 4692750811720056832
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = C
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = B
	ah = Fn3804(m, b+240, b+224)
	a = m.M
	if ah != 0 {
		goto a
	}
	D = 1
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = D
	E = 4697254411347427328
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = E
	aL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = D
	ai = Fn3804(m, b+208, b+192)
	a = m.M
	if ai != 0 {
		goto a
	}
	F = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = F
	G = 4701758010974797824
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = G
	aN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = F
	aj = Fn3804(m, b+176, b+160)
	a = m.M
	if aj != 0 {
		goto a
	}
	H = 1
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = H
	I = 4706261610602168320
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = I
	aP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = H
	ak = Fn3804(m, b+144, b+128)
	a = m.M
	if ak != 0 {
		goto a
	}
	J = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = J
	K = 4710765210229538816
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = K
	aR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = J
	al = Fn3804(m, b+112, b+96)
	a = m.M
	if al != 0 {
		goto a
	}
	L = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = L
	N = 4715268809856909312
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = N
	aT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = L
	am = Fn3804(m, b+80, b+64)
	a = m.M
	if am != 0 {
		goto a
	}
	O = 1
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = O
	P = 4719772409484279808
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = P
	aV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = O
	an = Fn3804(m, b+48, b+32)
	a = m.M
	if an != 0 {
		goto a
	}
	Q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = Q
	R = 4733283208366391296
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = R
	aX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aY
	*(*int64)(unsafe.Add(a, uint32(b))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Q
	ao = Fn3804(m, b+16, b)
	a = m.M
	if ao == 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l1))) = 4728779608739020800
	goto b
i:
	e = base.I32_trunc_sat_f64_u(d)
	c = base.I32_wrap_i64(f)
	V = base.B2i32(c != 1)
	if c != 1 {
		goto k
	}
	if e == 2 {
		goto e
	}
k:
	if c != 1 {
		goto l
	}
	if e == 8 {
		goto f
	}
l:
	W = base.B2i32(c != 1)
	if c != 1 {
		goto m
	}
	if e == 32 {
		goto g
	}
m:
	if c != 1 {
		goto c
	}
	if e == 256 {
		goto a
	}
	goto c
	goto c
}
func Fn299(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var am, b, an, ao, ap, c, A, aq, B, C, ar, D, E, as, o, at int32
	var F, G, au, H, I, av, aw, ax, ay, az, aA, aB, aC, aD, aE, J int32
	var aF, j, K, aG, k, aH, aI, aJ, l, L, aK, p, aL, aM int32
	var g, N, aN, aO, aP, aQ, O, aR, aS, aT, aU, P, aV, aW, aX, q int64
	var aY, aZ, Q, h, R, S, a0, a1, a2, a3, a4, a5, T, U, a6, a7 int64
	var V, a8, a9, ba, bb, W, bc, bd, be, bf, bg, bh int64
	var X, r, Y, bi, d, Z, s, aa, bj, e, ab, t, ac, bk, n, bl float64
	var f, ad, u, ae, af, i, ag, v, ah, bm, bn, w, ai, bo, aj, x float64
	var bp, bq, y, ak, z, al float64
	am = m.G0
	b = am - 2512
	m.G0 = b
	if 33030144 <= uint32(b+432) {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(an-(b+432)) < 131073 {
		goto d
	}
	Fn1427(m, b+432)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
d:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = g
	ap = *(*int32)(unsafe.Add(a, _consts[1]))
	c = ap + l1
	N = int64(*(*uint8)(unsafe.Add(a, uint32(c)+4064)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = N
	X = *(*float64)(unsafe.Add(a, uint32(c)+4056))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 37
	r = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = g
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4080)))
	Y = *(*float64)(unsafe.Add(a, uint32(c)+4072))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = base.I64_extend_i32_u(A) & 255
	if N == 1 {
		d = X
		goto k
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aO
	Fn1523(m, b+2496, b+288)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	bi = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	d = bi
k:
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto l
	}
	C = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
m:
	if A&255 == 1 {
		e = Y
		goto n
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aQ
	Fn1523(m, b+2480, b+272)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	bj = *(*float64)(unsafe.Add(a, uint32(b)+2480))
	e = bj
n:
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto o
	}
	E = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
p:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))))
	if as != 1 {
		goto q
	}
	bk = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[38])))
	if base.F64_eq(bk, base.F64_convert_i32_s(E&C)) != 0 {
		goto e
	}
q:
	n = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[36])))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[37]))))
	if o != 1 {
		goto r
	}
	if base.F64_eq(n, float64(0)) != 0 {
		goto e
	}
r:
	O = base.I64_extend_i32_u(o)
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = O
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = O
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = n
	if o == 1 {
		f = n
		goto s
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aS
	Fn1523(m, b+2496, b+16)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	bl = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	f = bl
s:
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto t
	}
	G = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
u:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aU
	Fn1523(m, b+2480, b)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	af = *(*float64)(unsafe.Add(a, uint32(b)+2480))
	i = base.F64_neg(af)
	if base.F64_lt(base.F64_abs(af), float64(9.223372036854776e+18)) == 0 {
		goto v
	}
	I = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
w:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(I & G)
f:
	m.G0 = b + 2512
	return
a:
	return
l:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		B = 0
		goto x
	}
	Z = float64(4.294967296e+09)
	s = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), Z)), d)
	if base.F64_lt(s, float64(0)) != 0 {
		goto y
	}
	aa = s
z:
	B = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aa))
x:
	C = B
	goto m
y:
	aa = base.F64_add(s, Z)
	goto z
o:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		D = 0
		goto A
	}
	ab = float64(4.294967296e+09)
	t = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), ab)), e)
	if base.F64_lt(t, float64(0)) != 0 {
		goto B
	}
	ac = t
C:
	D = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ac))
A:
	E = D
	goto p
B:
	ac = base.F64_add(t, ab)
	goto C
D:
	Fn3694(m, 42, 85048)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bm = *(*float64)(unsafe.Add(a, uint32(c)+904))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = bm
	P = int64(*(*uint8)(unsafe.Add(a, uint32(c)+912)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = P
	aV = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aV
	Fn3806(m, b+400, b+256, 85752, 1236608)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+408))
	if aw != 7 {
		goto E
	}
	bn = *(*float64)(unsafe.Add(a, uint32(b)+400))
	if base.I32_trunc_sat_f64_u(bn) == 0 {
		goto F
	}
E:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aX
	Fn3806(m, b+2496, b+240, 90120, 1236680)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = q
	w = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = w
	if 1 < uint64(q+-1) {
		goto G
	}
	ai = float64(0)
	if base.F64_gt(w, ai)|base.F64_lt(w, ai) != 1 {
		goto b
	}
g:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a5
	Fn3806(m, b+2496, b+128, 90120, 1236824)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = T
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a7
	Fn2492(m, b+2496, b+112, b+96)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = r
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[39]))))
	if aE != 7 {
		goto h
	}
	bo = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[40])))
	J = base.I32_trunc_sat_f64_u(bo)
	if J != 0 {
		goto h
	}
	if J != 0 {
		goto H
	}
	aj = float64(0)
I:
	y = aj
J:
	ak = float64(0)
	if base.F64_gt(y, ak)|base.F64_lt(y, ak) != 1 {
		goto K
	}
	aH = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[39]))) = uint8(aH)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[40]))) = 0
	Fn3723(m, l1)
	a = m.M
K:
	Fn292(m, l0, l1)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto f
t:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		F = 0
		goto L
	}
	ad = float64(4.294967296e+09)
	u = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), ad)), f)
	if base.F64_lt(u, float64(0)) != 0 {
		goto M
	}
	ae = u
N:
	F = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ae))
L:
	G = F
	goto u
M:
	ae = base.F64_add(u, ad)
	goto N
v:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		H = 0
		goto O
	}
	ag = float64(4.294967296e+09)
	v = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), ag)), i)
	if base.F64_lt(v, float64(0)) != 0 {
		goto P
	}
	ah = v
Q:
	H = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ah))
O:
	I = H
	goto w
P:
	ah = base.F64_add(v, ag)
	goto Q
F:
	Fn289(m, l2, l1)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	z = *(*float64)(unsafe.Add(a, uint32(c)+1128))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1136)))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = base.I64_extend_i32_u(l)
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = z
	al = *(*float64)(unsafe.Add(a, uint32(l2)))
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if W != 1 {
		goto R
	}
	p = base.B2i32(l != 1) | base.F64_ne(al, z)
i:
	if p != 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = r
	aL = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[39]))) = uint8(aL)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[40]))) = 0
	Fn3723(m, l1)
	a = m.M
j:
	bg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bh
	goto f
b:
	Q = 6
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = Q
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = h
	R = 7
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = h
	S = 4679808460349505536
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = h
	Fn2095(m, b+384, b+208, b+192, b+176)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+408))
	if aA == 0 {
		goto D
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a3
	Fn1559(m, b+2496, b+160, 90120, b+144, 1236752, 1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto g
G:
	if q == 0 {
		goto b
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aZ
	ay = Fn3680(m, b+224)
	a = m.M
	if ay != 0 {
		goto g
	}
	goto b
h:
	Fn289(m, b+2480, l1)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	x = *(*float64)(unsafe.Add(a, uint32(c)+1128))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1136)))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = base.I64_extend_i32_u(j)
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = x
	V = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	if V != 1 {
		goto S
	}
	bp = *(*float64)(unsafe.Add(a, uint32(b)+2480))
	k = base.B2i32(j == 1) & base.F64_eq(bp, x)
c:
	y = base.F64_convert_i32_s(k)
	goto J
H:
	aj = float64(1)
	goto I
S:
	K = base.I32_wrap_i64(V)
	if K&-129 != 67 {
		goto T
	}
	if j&127 == 67 {
		a8 = *(*int64)(unsafe.Add(a, uint32(b)+2488))
		*(*int64)(unsafe.Add(a, uint32(b)+88)) = a8
		a9 = *(*int64)(unsafe.Add(a, uint32(b)+2480))
		*(*int64)(unsafe.Add(a, uint32(b)+80)) = a9
		ba = *(*int64)(unsafe.Add(a, uint32(b)+2496))
		*(*int64)(unsafe.Add(a, uint32(b)+64)) = ba
		bb = *(*int64)(unsafe.Add(a, uint32(b)+2504))
		*(*int64)(unsafe.Add(a, uint32(b)+72)) = bb
		aG = Fn3787(m, b+80, b+64)
		a = m.M
		k = aG
		goto c
	}
T:
	if K != j {
		k = 0
		goto c
	}
	bq = *(*float64)(unsafe.Add(a, uint32(b)+2480))
	k = base.B2i32(base.I32_trunc_sat_f64_u(bq) == base.I32_trunc_sat_f64_u(x))
	goto c
R:
	L = base.I32_wrap_i64(W)
	if L&-129 != 67 {
		goto U
	}
	if l&127 == 67 {
		bc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = bc
		bd = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = bd
		be = *(*int64)(unsafe.Add(a, uint32(b)+2496))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = be
		bf = *(*int64)(unsafe.Add(a, uint32(b)+2504))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = bf
		aK = Fn3787(m, b+48, b+32)
		a = m.M
		p = base.B2i32(aK == 0)
		goto i
	}
U:
	if L != l {
		goto j
	}
	p = base.B2i32(base.I32_trunc_sat_f64_u(al) != base.I32_trunc_sat_f64_u(z))
	goto i
}
func Fn303(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var G, b, H, I, g, l, h, J, K, L, n, N, o, O, p, P int32
	var Q, R, S, q, c, T, U, V, r, W, X, Y, Z, aa, ab, ac int32
	var ad, ae, af, ag, ah, ai, aj int32
	var d, ak, al, e, am, i, s, an, ao, j, ap, aq, ar, as, at, au int64
	var av, aw, t, u, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, f, v int64
	var aH, aI, aJ, aK, aL, aM, aN, w, aO, aP, aQ, aR, aS, aT, aU, aV int64
	var aW, aX, aY, aZ, a0, a1, a2, a3, x, y, a4, a5, a6, a7, a8, a9 int64
	var ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, z, bl, bm, A int64
	var bn, bo, B, bp, C, D, k, bq, br, bs, E, F, bt float64
	G = m.G0
	b = G - 4752
	m.G0 = b
	if 33030144 <= uint32(b+640) {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(H-(b+640)) < 131073 {
		goto c
	}
	Fn1427(m, b+640)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d
	ak = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = al
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	bn = *(*float64)(unsafe.Add(a, uint32(b)+624))
	l = base.I32_trunc_sat_f64_u(bn)
	h = g + l
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(J) < 4 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(K) < 4 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e = *(*int64)(unsafe.Add(a, uint32(g+L)+24))
	if e == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(e) {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = e
	p = 1
j:
	if p == 6 {
		goto k
	}
	D = float64(0)
l:
	k = D
m:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = k
	if base.F64_eq(k, float64(0)) != 0 {
		goto n
	}
	at = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = at
	au = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = au
	Fn3806(m, b+576, b+400, 84560, 1396520)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aw
	Fn3806(m, b+560, b+384, 84576, 1396592)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = t
	u = 4685705141209268224
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = t
	ax = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aA
	Fn2464(m, b+2704, b+368, b+352, b+336)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
n:
	aB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aC
	Fn299(m, b+624, l1, b+320)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aE
	bq = *(*float64)(unsafe.Add(a, uint32(l6)))
	aF = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	q = 7
	Fn1511(m, b+592, q)
	a = m.M
	br = *(*float64)(unsafe.Add(a, uint32(b)+592))
	c = g + base.I32_trunc_sat_f64_u(br)
	aG = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(aG)
	T = 1793
	*(*uint16)(unsafe.Add(a, uint32(c)+17)) = uint16(T)
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(aF)
	U = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(U)
	V = 1799
	*(*uint16)(unsafe.Add(a, uint32(c)+21)) = uint16(V)
	bs = *(*float64)(unsafe.Add(a, uint32(b)+608))
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = bs
	f = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = f
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = bq
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = f
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(q)
	r = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[41])))
	if r != 0 {
		goto o
	}
	W = Fn3774(m, 188432)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(W)
	v = 72
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = v
	aH = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aJ
	Fn2020(m, b+2704, b+304, 1072520, b+288)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
p:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aN
	Fn297(m, b+2704, l1, b+272)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	if 1 < uint64(w+-1) {
		goto q
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+2704))
	F = float64(0)
	if base.F64_gt(E, F)|base.F64_lt(E, F) == 1 {
		goto d
	}
e:
	if 33030144 <= uint32(b+2704) {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ab-(b+2704)) < 131073 {
		goto f
	}
	Fn1427(m, b+2704)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
f:
	aU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a1
	Fn1101(m, b+2688, l1, b+208, b+192, b+176, b+160)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a3
	Fn492(m, b+544, l1, b+144)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+552))
	if af != 7 {
		goto g
	}
	bt = *(*float64)(unsafe.Add(a, uint32(b)+544))
	if base.I32_trunc_sat_f64_u(bt) != 0 {
		goto g
	}
	z = 2
r:
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = z
s:
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aj == 0 {
		goto t
	}
	bl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bm
u:
	m.G0 = b + 4752
	return
a:
	return
h:
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = j
	o = base.I32_wrap_i64(j)
	if o != 33 {
		p = o
		goto j
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aq
	Fn1896(m, b+512, b+432)
	a = m.M
	ar = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = as
	O = Fn3786(m, b+416, 26696, 8)
	a = m.M
	k = base.F64_convert_i32_s(O)
	goto m
b:
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(l)
	s = 72
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = s
	an = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = an
	Fn2157(m, b+2704, b+448, 3)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	bp = *(*float64)(unsafe.Add(a, uint32(b)+2704))
	j = ao
	C = bp
	goto h
i:
	if e&4398046511104 == 0 {
		goto v
	}
	n = b + 2704
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(n))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
	am = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	bo = *(*float64)(unsafe.Add(a, uint32(b)+2704))
	i = am
	B = bo
w:
	if base.I32_wrap_i64(i) != 0 {
		j = i
		C = B
		goto h
	}
	goto b
v:
	i = int64(uint64(e)>>43) & 255
	B = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto w
k:
	D = float64(1)
	goto l
o:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(r)
	goto p
d:
	aQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aT
	Fn304(m, b+608, l1, b+240, b+224)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto s
q:
	if w == 0 {
		goto e
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aP
	Z = Fn3680(m, b+256)
	a = m.M
	if Z == 0 {
		goto e
	}
	goto d
g:
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = x
	y = 4685716960959266816
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = y
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = x
	a6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a7
	Fn615(m, b+2704, l1, b+128, b+112, b+96)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	bb = *(*int64)(unsafe.Add(a, uint32(l4)))
	bc = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ba
	Fn300(m, b+2704, l1, b+80, b+64, b+48)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	bh = *(*int64)(unsafe.Add(a, uint32(l5)))
	bi = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b))) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bg
	Fn305(m, b+2704, l1, b+32, b+16, b)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	z = bk
	goto r
t:
	A = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
	goto u
}
func Fn486(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var P, b, Q, R, S, T, c, U, V, W, n, X, Y, Z, aa, ab int32
	var ac, e, ad, ae, r, af, ag, ah, s, ai, t, aj, u, ak, v, al int32
	var w, am, an int32
	var x, ao, ap, B, h, y, aq, ar, as, at, au, av, aw, g, ax, ay int64
	var az, aA, aB, aC, aD, aE, j, aF, aG, aH, aI, aJ, aK, aL, aM, aN int64
	var aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, o int64
	var a3, a4, C int64
	var D, E, F, z, i, f, G, a5, d, A, a6, a7, a8, a9, ba, bb float64
	var H, k, I, J, K, L, N, l, p, q, O float64
	_ = ad
	P = m.G0
	b = P - 2432
	m.G0 = b
	if 33030144 <= uint32(b+352) {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(Q-(b+352)) < 131073 {
		goto h
	}
	Fn1427(m, b+352)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
h:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = x
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ap
	Fn3806(m, b+2416, b+320, 161648, 1541168)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	B = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = B
	*(*float64)(unsafe.Add(a, uint32(l2))) = D
	T = *(*int32)(unsafe.Add(a, _consts[1]))
	c = T + l1
	E = base.F64_convert_i32_u(l1)
	F = float64(0)
	h = x
	z = D
	y = B
	i = F
	f = F
q:
	if 1 < uint64(y+-1) {
		goto r
	}
	G = float64(0)
	if base.F64_gt(z, G)|base.F64_lt(z, G) == 1 {
		goto i
	}
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
s:
	m.G0 = b + 2432
	return
b:
	return
i:
	as = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = at
	Fn3806(m, b+2416, b+288, 96928, 1541240)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	if au != 1 {
		o = h
		p = i
		q = f
		goto e
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	if base.F64_ne(a5, float64(8)) != 0 {
		o = h
		p = i
		q = f
		goto e
	}
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aw
	Fn3806(m, b+2416, b+272, 101320, 1541312)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	d = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	A = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[42])))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[43]))))
	g = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = base.I64_extend_i32_u(n)
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = A
	if g != 1 {
		goto t
	}
	if n != 1 {
		goto u
	}
	if base.F64_eq(d, A) != 0 {
		j = h
		k = i
		goto c
	}
u:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[44]))))
	if X != 1 {
		goto v
	}
	a6 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[45])))
	if base.F64_eq(d, a6) != 0 {
		goto f
	}
v:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[46]))))
	if Y != 1 {
		goto w
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[47])))
	if base.F64_eq(d, a7) != 0 {
		goto a
	}
w:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[48]))))
	if Z != 1 {
		goto x
	}
	a8 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[49])))
	if base.F64_eq(d, a8) != 0 {
		goto a
	}
x:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[50]))))
	if aa != 1 {
		goto y
	}
	a9 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[51])))
	if base.F64_eq(d, a9) != 0 {
		goto a
	}
y:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[52]))))
	if ab != 1 {
		goto z
	}
	ba = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[53])))
	if base.F64_eq(d, ba) != 0 {
		goto a
	}
z:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[54]))))
	bb = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[55])))
	if base.B2i32(ac != 1)|base.F64_ne(d, bb) != 0 {
		l = f
		goto d
	}
a:
	l = base.F64_add(f, float64(1))
d:
	o = 37
	p = E
	q = l
e:
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a4
	Fn3806(m, b+2416, b, 161648, 1541456)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	O = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	C = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = C
	*(*float64)(unsafe.Add(a, uint32(l2))) = O
	h = o
	z = O
	y = C
	i = p
	f = q
	goto q
r:
	if y == 0 {
		goto j
	}
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ar
	U = Fn3680(m, b+304)
	a = m.M
	if U == 0 {
		goto j
	}
	goto i
g:
	I = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[47])))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[46]))))
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = base.I64_extend_i32_u(s)
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = g
	if e&-129 != 67 {
		goto k
	}
	if s&127 != 67 {
		goto k
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aM
	ai = Fn3787(m, b+192, b+176)
	a = m.M
	if ai != 0 {
		goto a
	}
l:
	J = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[49])))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[48]))))
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = base.I64_extend_i32_u(t)
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = g
	if e&-129 != 67 {
		goto A
	}
	if t&127 == 67 {
		goto B
	}
A:
	if e != t {
		goto m
	}
	if base.I32_trunc_sat_f64_u(d) == base.I32_trunc_sat_f64_u(J) {
		goto a
	}
m:
	K = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[51])))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[50]))))
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = base.I64_extend_i32_u(u)
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = g
	if e&-129 != 67 {
		goto C
	}
	if u&127 == 67 {
		goto D
	}
C:
	if e != u {
		goto n
	}
	if base.I32_trunc_sat_f64_u(d) == base.I32_trunc_sat_f64_u(K) {
		goto a
	}
n:
	L = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[53])))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[52]))))
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = base.I64_extend_i32_u(v)
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = g
	if e&-129 != 67 {
		goto E
	}
	if v&127 == 67 {
		goto F
	}
E:
	if e != v {
		goto o
	}
	if base.I32_trunc_sat_f64_u(d) == base.I32_trunc_sat_f64_u(L) {
		goto a
	}
o:
	N = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[55])))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[54]))))
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = base.I64_extend_i32_u(w)
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = g
	if e&-129 != 67 {
		goto G
	}
	if w&127 == 67 {
		goto H
	}
G:
	if e != w {
		l = f
		goto d
	}
	if base.I32_trunc_sat_f64_u(d) == base.I32_trunc_sat_f64_u(N) {
		goto a
	}
	l = f
	goto d
c:
	if base.F64_ne(f, float64(0)) != 0 {
		goto I
	}
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = j
	aF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aG
	Fn3806(m, b+336, b+32, 161648, 1541384)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aI
	Fn483(m, l0, l1, b+16)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	goto s
f:
	j = 37
	k = E
	goto c
t:
	e = base.I32_wrap_i64(g)
	ad = base.B2i32(e&-129 != 67)
	if e&-129 != 67 {
		goto J
	}
	if n&127 == 67 {
		goto K
	}
J:
	if e != n {
		goto p
	}
	if base.I32_trunc_sat_f64_u(d) == base.I32_trunc_sat_f64_u(A) {
		j = h
		k = i
		goto c
	}
p:
	H = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[45])))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[44]))))
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = base.I64_extend_i32_u(r)
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = g
	if e&-129 != 67 {
		goto L
	}
	if r&127 == 67 {
		goto M
	}
L:
	if e != r {
		goto g
	}
	if base.I32_trunc_sat_f64_u(d) == base.I32_trunc_sat_f64_u(H) {
		goto f
	}
	goto g
K:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aA
	ae = Fn3787(m, b+256, b+240)
	a = m.M
	if ae != 0 {
		j = h
		k = i
		goto c
	}
	goto p
M:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aE
	af = Fn3787(m, b+224, b+208)
	a = m.M
	if af == 0 {
		goto g
	}
	goto f
I:
	o = j
	p = k
	q = base.F64_add(f, float64(-1))
	goto e
k:
	if e != s {
		goto l
	}
	if base.I32_trunc_sat_f64_u(d) == base.I32_trunc_sat_f64_u(I) {
		goto a
	}
	goto l
B:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aQ
	aj = Fn3787(m, b+160, b+144)
	a = m.M
	if aj != 0 {
		goto a
	}
	goto m
D:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aU
	ak = Fn3787(m, b+128, b+112)
	a = m.M
	if ak != 0 {
		goto a
	}
	goto n
F:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aY
	al = Fn3787(m, b+96, b+80)
	a = m.M
	if al != 0 {
		goto a
	}
	goto o
H:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a2
	am = Fn3787(m, b+64, b+48)
	a = m.M
	if am == 0 {
		l = f
		goto d
	}
	goto a
	goto a
}
func Fn579(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var L, b, N, O, P, c, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, v, aj, ak, al, am, w, an int32
	var ao, e, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC int32
	var aD, aE, aF, aG, k, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR int32
	var aS, aT, aU, aV, aW, aX, aY, aZ, l, a0, a1, a2, n, o, p, f int32
	var a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi int32
	var bj, q, r, s int32
	var d, bk, bl, h, x, y, bm, bn, bo, bp, i, z, bq, br, bs, bt int64
	var g, bu, bv, bw, bx, t, by, bz, bA, bB, bC, bD, bE, bF, bG, bH int64
	var bI, u, bJ, bK, bL, bM, bN, bO, bP, A, bQ, bR, B, bS, bT, C int64
	var bU, bV, D, bW, bX, bY, bZ, b0, E, b1, b2, F, b3, b4, G, b5 int64
	var b6, H, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck int64
	var cl, cm int64
	var j, I, J, cn, co, cp, cq, cr, cs, ct, K, cu float64
	L = m.G0
	b = L - 2752
	m.G0 = b
	if 33030144 <= uint32(b+704) {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(N-(b+704)) < 131073 {
		goto f
	}
	Fn1427(m, b+704)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = d
	bk = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bl
	Fn569(m, b+688, b+432)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+688))
	c = base.I32_trunc_sat_f64_u(j)
	h = *(*int64)(unsafe.Add(a, uint32(b)+696))
	x = h & -129
	if x != 67 {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, _consts[56]))
	if Q != c {
		goto q
	}
	R = 0
	*(*int32)(unsafe.Add(a, _consts[57])) = R
q:
	S = *(*int32)(unsafe.Add(a, _consts[58]))
	if S != c {
		goto r
	}
	T = 0
	*(*int32)(unsafe.Add(a, _consts[59])) = T
r:
	U = *(*int32)(unsafe.Add(a, _consts[60]))
	if U != c {
		goto s
	}
	V = 0
	*(*int32)(unsafe.Add(a, _consts[61])) = V
s:
	W = *(*int32)(unsafe.Add(a, _consts[62]))
	if W != c {
		goto t
	}
	X = 0
	*(*int32)(unsafe.Add(a, _consts[63])) = X
t:
	Y = *(*int32)(unsafe.Add(a, _consts[64]))
	if Y != c {
		goto u
	}
	Z = 0
	*(*int32)(unsafe.Add(a, _consts[65])) = Z
u:
	aa = *(*int32)(unsafe.Add(a, _consts[66]))
	if aa != c {
		goto v
	}
	ab = 0
	*(*int32)(unsafe.Add(a, _consts[67])) = ab
v:
	ac = *(*int32)(unsafe.Add(a, _consts[68]))
	if ac != c {
		goto w
	}
	ad = 0
	*(*int32)(unsafe.Add(a, _consts[69])) = ad
w:
	ae = *(*int32)(unsafe.Add(a, _consts[70]))
	if ae != c {
		goto g
	}
	af = 0
	*(*int32)(unsafe.Add(a, _consts[71])) = af
g:
	if base.I32_wrap_i64(h) != 7 {
		goto h
	}
	if c != 0 {
		goto h
	}
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = 0
	bm = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bn
	Fn3806(m, b+672, b+208, 146088, 1180160)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(l5))) = bp
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[2]))
	v = ah
	i = y
x:
	z = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(z+-1) {
		goto y
	}
	I = *(*float64)(unsafe.Add(a, uint32(l5)))
	J = float64(0)
	if base.F64_gt(I, J)|base.F64_lt(I, J) == 1 {
		goto i
	}
j:
	K = *(*float64)(unsafe.Add(a, uint32(b)+688))
	if i&-129 != 67 {
		goto k
	}
	f = base.I32_trunc_sat_f64_u(K)
	a3 = *(*int32)(unsafe.Add(a, _consts[56]))
	if a3 != f {
		goto z
	}
	a4 = 0
	*(*int32)(unsafe.Add(a, _consts[57])) = a4
z:
	a5 = *(*int32)(unsafe.Add(a, _consts[58]))
	if a5 != f {
		goto A
	}
	a6 = 0
	*(*int32)(unsafe.Add(a, _consts[59])) = a6
A:
	a7 = *(*int32)(unsafe.Add(a, _consts[60]))
	if a7 != f {
		goto B
	}
	a8 = 0
	*(*int32)(unsafe.Add(a, _consts[61])) = a8
B:
	a9 = *(*int32)(unsafe.Add(a, _consts[62]))
	if a9 != f {
		goto C
	}
	ba = 0
	*(*int32)(unsafe.Add(a, _consts[63])) = ba
C:
	bb = *(*int32)(unsafe.Add(a, _consts[64]))
	if bb != f {
		goto D
	}
	bc = 0
	*(*int32)(unsafe.Add(a, _consts[65])) = bc
D:
	bd = *(*int32)(unsafe.Add(a, _consts[66]))
	if bd != f {
		goto E
	}
	be = 0
	*(*int32)(unsafe.Add(a, _consts[67])) = be
E:
	bf = *(*int32)(unsafe.Add(a, _consts[68]))
	if bf != f {
		goto F
	}
	bg = 0
	*(*int32)(unsafe.Add(a, _consts[69])) = bg
F:
	bh = *(*int32)(unsafe.Add(a, _consts[70]))
	if bh != f {
		goto k
	}
	bi = 0
	*(*int32)(unsafe.Add(a, _consts[71])) = bi
k:
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = K
	bj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bj == 0 {
		goto G
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ci
	q = b + 16
	r = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if r < 6 {
		goto l
	}
	if r&2147483519 == 67 {
		goto l
	}
	cu = *(*float64)(unsafe.Add(a, uint32(q)))
	if base.B2i32(r != 7)|base.B2i32(base.I32_trunc_sat_f64_u(cu) != 0) != 0 {
		s = q
		goto H
	}
l:
	s = b
H:
	cj = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ck
c:
	m.G0 = b + 2752
	return
a:
	return
h:
	bO = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bP
	Fn566(m, b+672, b+416)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+680))
	if k < 6 {
		goto d
	}
	cq = *(*float64)(unsafe.Add(a, uint32(b)+672))
	if base.B2i32(k == 7)&base.B2i32(base.I32_trunc_sat_f64_u(cq) == 0) != 0 {
		goto d
	}
	if k|128 == 195 {
		goto d
	}
	A = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = A
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bR
	B = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = A
	Fn1765(m, b+640, b+400, b+384)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
I:
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = C
	bU = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bV
	D = 4680688619407540224
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = C
	Fn1710(m, b+624, b+368, b+352)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if x != 67 {
		goto J
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[56]))
	if aJ != c {
		goto K
	}
	aK = 0
	*(*int32)(unsafe.Add(a, _consts[57])) = aK
K:
	aL = *(*int32)(unsafe.Add(a, _consts[58]))
	if aL != c {
		goto L
	}
	aM = 0
	*(*int32)(unsafe.Add(a, _consts[59])) = aM
L:
	aN = *(*int32)(unsafe.Add(a, _consts[60]))
	if aN != c {
		goto M
	}
	aO = 0
	*(*int32)(unsafe.Add(a, _consts[61])) = aO
M:
	aP = *(*int32)(unsafe.Add(a, _consts[62]))
	if aP != c {
		goto N
	}
	aQ = 0
	*(*int32)(unsafe.Add(a, _consts[63])) = aQ
N:
	aR = *(*int32)(unsafe.Add(a, _consts[64]))
	if aR != c {
		goto O
	}
	aS = 0
	*(*int32)(unsafe.Add(a, _consts[65])) = aS
O:
	aT = *(*int32)(unsafe.Add(a, _consts[66]))
	if aT != c {
		goto P
	}
	aU = 0
	*(*int32)(unsafe.Add(a, _consts[67])) = aU
P:
	aV = *(*int32)(unsafe.Add(a, _consts[68]))
	if aV != c {
		goto Q
	}
	aW = 0
	*(*int32)(unsafe.Add(a, _consts[69])) = aW
Q:
	aX = *(*int32)(unsafe.Add(a, _consts[70]))
	if aX != c {
		goto R
	}
	aY = 0
	*(*int32)(unsafe.Add(a, _consts[71])) = aY
R:
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = j
m:
	bX = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = b0
	Fn1974(m, b+592, b+336, b+320)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+600))
	if l < 6 {
		goto b
	}
	cs = *(*float64)(unsafe.Add(a, uint32(b)+592))
	if base.B2i32(l == 7)&base.B2i32(base.I32_trunc_sat_f64_u(cs) == 0) != 0 {
		goto b
	}
	if l|128 == 195 {
		goto b
	}
	E = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = E
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = b2
	F = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = E
	Fn1765(m, b+576, b+304, b+288)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
S:
	G = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = G
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = b6
	H = 4684400295785005056
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = G
	Fn1710(m, b+560, b+272, b+256)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a2 == 0 {
		goto T
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ca
	n = b + 240
	o = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if o < 6 {
		goto n
	}
	if o&2147483519 == 67 {
		goto n
	}
	ct = *(*float64)(unsafe.Add(a, uint32(n)))
	if base.B2i32(o != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ct) != 0) != 0 {
		p = n
		goto U
	}
n:
	p = b + 224
U:
	cb = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cc
	goto c
i:
	if v&1 == 0 {
		ak = 0
		al = Fn3674(m, ak, 6)
		a = m.M
		am = *(*int32)(unsafe.Add(a, _consts[1]))
		w = al + am
		*(*int32)(unsafe.Add(a, uint32(w)+4)) = l2
		*(*int32)(unsafe.Add(a, uint32(w))) = ai + 344
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bt
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = g
	bu = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bx
	Fn579(m, b+544, b+176, l2, b+160, b+144, b+128, b+112)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = t
	by = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = by
	if i&4294967167 != 67 {
		goto V
	}
	if t&4294967167 != 67 {
		goto e
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bC
	Fn3780(m, b+640, b+64, b+48)
	a = m.M
o:
	u = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = u
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bJ
	if u&-129 != 67 {
		goto p
	}
	cp = *(*float64)(unsafe.Add(a, uint32(b)+688))
	e = base.I32_trunc_sat_f64_u(cp)
	ap = *(*int32)(unsafe.Add(a, _consts[56]))
	if ap != e {
		goto W
	}
	aq = 0
	*(*int32)(unsafe.Add(a, _consts[57])) = aq
W:
	ar = *(*int32)(unsafe.Add(a, _consts[58]))
	if ar != e {
		goto X
	}
	as = 0
	*(*int32)(unsafe.Add(a, _consts[59])) = as
X:
	at = *(*int32)(unsafe.Add(a, _consts[60]))
	if at != e {
		goto Y
	}
	au = 0
	*(*int32)(unsafe.Add(a, _consts[61])) = au
Y:
	av = *(*int32)(unsafe.Add(a, _consts[62]))
	if av != e {
		goto Z
	}
	aw = 0
	*(*int32)(unsafe.Add(a, _consts[63])) = aw
Z:
	ax = *(*int32)(unsafe.Add(a, _consts[64]))
	if ax != e {
		goto aa
	}
	ay = 0
	*(*int32)(unsafe.Add(a, _consts[65])) = ay
aa:
	az = *(*int32)(unsafe.Add(a, _consts[66]))
	if az != e {
		goto ab
	}
	aA = 0
	*(*int32)(unsafe.Add(a, _consts[67])) = aA
ab:
	aB = *(*int32)(unsafe.Add(a, _consts[68]))
	if aB != e {
		goto ac
	}
	aC = 0
	*(*int32)(unsafe.Add(a, _consts[69])) = aC
ac:
	aD = *(*int32)(unsafe.Add(a, _consts[70]))
	if aD != e {
		goto p
	}
	aE = 0
	*(*int32)(unsafe.Add(a, _consts[71])) = aE
p:
	bK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bL
	Fn3806(m, b+624, b+32, 149136, 1180232)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(l5))) = bN
	v = 1
	i = u
	goto x
y:
	if z == 0 {
		goto j
	}
	bq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = br
	aj = Fn3680(m, b+192)
	a = m.M
	if aj == 0 {
		goto j
	}
	goto i
e:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bG
	Fn1593(m, b+544, b+96, b+80)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bI
	goto o
V:
	if i != 1 {
		goto e
	}
	if t != 1 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 1
	cn = *(*float64)(unsafe.Add(a, uint32(b)+688))
	co = *(*float64)(unsafe.Add(a, uint32(b)+672))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_add(cn, co)
	goto o
d:
	bS = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bT
	goto I
b:
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = b4
	goto S
J:
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = h
	if h != 1 {
		goto m
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+632))
	if bW != 1 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 1
	cr = *(*float64)(unsafe.Add(a, uint32(b)+624))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_add(j, cr)
	goto b
T:
	cd = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ce
	goto c
G:
	cl = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cm
	goto c
}
func Fn595(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var Y, b, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int32
	var an, r, s, t, ao, u, v, w, l, j, ap, aq, ar, as, h, at int32
	var x, k, y, z, au, av, aw, ax, ay, A, B, C, az, aA, aB, D int32
	var aC, aD, aE, aF, aG int32
	var c, aH, aI, E, F, n, e, aJ, aK, aL, aM, aN, aO, aP, aQ, aR int64
	var G, H, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, I, J int64
	var a4, a5, a6, a7, a8, K, a9, ba, bb, bc, bd, be, bf, bg, bh, bi int64
	var bj, bk, bl, L, N, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, O int64
	var bw, bx, by, d, bz, bA, bB, bC, i, bD, bE, P, o, bF, bG, Q int64
	var R, bH, f, S, p, T, U, g, V, q, W, X float64
	_ = ac
	Y = m.G0
	b = Y - 2752
	m.G0 = b
	if 33030144 <= uint32(b+704) {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(Z-(b+704)) < 131073 {
		goto c
	}
	Fn1427(m, b+704)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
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
	aH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aI
	Fn3806(m, b+592, b+464, 146088, 1491632)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+592))
	E = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = E
	*(*float64)(unsafe.Add(a, uint32(l5))) = R
	F = E & 4294967295
	if F != 7 {
		goto f
	}
	if base.I32_trunc_sat_f64_u(R) == 0 {
		goto g
	}
f:
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[2]))
	ae = *(*int32)(unsafe.Add(a, _consts[1]))
	n = F
	e = 0
d:
	aJ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aK
	Fn3806(m, b+576, b+448, 86328, 1491704)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if aL != 1 {
		goto e
	}
	bH = *(*float64)(unsafe.Add(a, uint32(b)+576))
	if base.F64_ne(bH, float64(30)) != 0 {
		goto e
	}
	aM = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aN
	Fn3806(m, b+672, b+432, 159616, 1491776)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aR
	Fn3806(m, b+576, b+416, 147208, 1491848)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = H
	aS = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = G
	Fn582(m, b+656, l2, b+400, b+384)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aV
	Fn3806(m, b+576, b+368, 6328, 1491920)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aZ
	Fn3806(m, b+640, b+352, 172656, 1491992)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a3
	Fn584(m, b+688, l2, b+336, b+320)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if n == 0 {
		goto h
	}
	I = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = I
	J = 4676900252094038016
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = J
	a4 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = I
	Fn1777(m, b+624, b+304, b+288, -1554927784)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	if a6 == 1 {
		r = b + 624
		goto i
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a8
	Fn1523(m, b+528, b+272)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	r = b + 528
i:
	f = *(*float64)(unsafe.Add(a, uint32(r)))
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto j
	}
	t = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
k:
	K = 1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_s(t & -5)
	a9 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = K
	Fn1559(m, b+576, b+256, 48512, b+240, 1492064, 1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bf
	u = Fn3786(m, b+224, 172576, 4)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 2
	if u != 0 {
		goto l
	}
	U = float64(1)
m:
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = U
	if u != 0 {
		i = e
		goto b
	}
	bg = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bh
	v = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(v<<1)+uint32(_consts[31]))))
	l = v * 12
	j = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[32])))
	ap = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[33])))
	if uint32(ap) <= uint32(j) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[32]))) = j + w
	aq = *(*int32)(unsafe.Add(a, _consts[34]))
	ar = 72
	*(*uint8)(unsafe.Add(a, uint32(aq+int32(uint32(j)>>4)))) = uint8(ar)
	h = j
o:
	at = 0
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	k = x + h
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 4
	y = h + 16
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	base.MemoryFill(m, x+y, int32(0), int32(32))
	z = 0
	*(*int32)(unsafe.Add(a, uint32(ae+h))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(h)
	au = *(*int32)(unsafe.Add(a, uint32(b)+648))
	if au == z {
		goto p
	}
	bi = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bl
	Fn1559(m, b+608, b+208, 149152, b+192, 1492136, 1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	L = 2
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = L
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = N
	bm = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = N
	Fn586(m, b+576, l2, b+176, b+160, b+144, b+128, b+112)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	i = e
b:
	bD = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bE
	Fn3806(m, b+576, b, 149136, 1492280)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+576))
	P = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = P
	*(*float64)(unsafe.Add(a, uint32(l5))) = X
	o = P & 4294967295
	if o != 7 {
		n = o
		e = i
		goto d
	}
	if base.I32_trunc_sat_f64_u(X) != 0 {
		n = o
		e = i
		goto d
	}
g:
	aE = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aE == 0 {
		goto q
	}
	bF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bG
r:
	m.G0 = b + 2752
	return
a:
	return
p:
	Fn3694(m, 42, 85048)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn3694(m, 42, 85048)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bu = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bv
	Fn3806(m, b+576, b+96, 148856, 1492208)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = O
	bw = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bw
	if O == 1 {
		A = b + 672
		goto s
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = by
	Fn1523(m, b+576, b+80)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	A = b + 576
s:
	g = *(*float64)(unsafe.Add(a, uint32(A)))
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto t
	}
	C = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
u:
	if C&33554432 == 0 {
		i = e
		goto b
	}
	if e != 6 {
		az = 0
		aA = Fn3674(m, az, 6)
		a = m.M
		aB = *(*int32)(unsafe.Add(a, _consts[1]))
		D = aA + aB
		*(*int32)(unsafe.Add(a, uint32(D)+4)) = l2
		*(*int32)(unsafe.Add(a, uint32(D))) = ad + 789
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	bz = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	bB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bC
	Fn595(m, b+576, b+64, l2, b+48, b+32, b+16)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	i = 6
	goto b
j:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		s = 0
		goto v
	}
	S = float64(4.294967296e+09)
	p = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), S)), f)
	if base.F64_lt(p, float64(0)) != 0 {
		goto w
	}
	T = p
x:
	s = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(T))
v:
	t = s
	goto k
w:
	T = base.F64_add(p, S)
	goto x
l:
	U = float64(0)
	goto m
n:
	as = Fn3696(m, w, 72)
	a = m.M
	h = as
	goto o
t:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		B = 0
		goto y
	}
	V = float64(4.294967296e+09)
	q = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), V)), g)
	if base.F64_lt(q, float64(0)) != 0 {
		goto z
	}
	W = q
A:
	B = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(W))
y:
	C = B
	goto u
z:
	W = base.F64_add(q, V)
	goto A
q:
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(l0))) = Q
	goto r
}
func Fn715(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ag, b, u, v, ah, ai, aj, f, g, w, ak, k, al, am, h, x int32
	var an, ao, y, z, ap, aq, A, l, n, e, B, ar, as, C, at, D int32
	var au, E, F, G, av, aw, ax, ay, H, az, aA, o, aB, aC, p, aD int32
	var aE, aF, I, J, q, K, L, aG, r, aH, aI, aJ, aK, aL int32
	var c, N, aM, aN, aO, aP, O, aQ, aR, aS, aT, aU, aV, P, aW, aX int64
	var aY, aZ, d, a0, a1, a2, a3, Q, R, a4, a5, S, T, a6, a7, a8 int64
	var a9, ba, bb, U, V, bc, bd, W, X, be, bf, bg, bh, Y, Z, bi int64
	var bj, bk, bl, i int64
	var s, aa, ab, bm, t, ac, ad, ae, af, bn, bo, bp, j float64
	_, _, _, _, _ = ao, aq, ar, aI, aK
	ag = m.G0
	b = ag - 2640
	m.G0 = b
	u = -1
	v = 0
o:
	if u == 1 {
		G = v
		goto h
	}
	if 33030144 <= uint32(b+560) {
		goto i
	}
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ah-(b+560)) < 131073 {
		goto i
	}
	Fn1427(m, b+560)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
i:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c
	aj = *(*int32)(unsafe.Add(a, _consts[1]))
	f = aj + l1
	s = *(*float64)(unsafe.Add(a, uint32(f)+24))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = base.I64_extend_i32_u(g)
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = s
	aa = *(*float64)(unsafe.Add(a, uint32(l2)))
	N = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if N != 1 {
		goto p
	}
	if g != 1 {
		goto c
	}
	if base.F64_ne(aa, s) != 0 {
		goto c
	}
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4680657833081962496
e:
	m.G0 = b + 2640
	return
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*float64)(unsafe.Add(a, uint32(l0))) = j
	aK = 0
	aL = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, _consts[15])) = aL + -1
	goto e
q:
	bl = *(*int64)(unsafe.Add(a, uint32(b)+360))
	bp = *(*float64)(unsafe.Add(a, uint32(b)+352))
	j = bp
	i = bl
	goto d
r:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4680659482349404160
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, _consts[15])) = aJ + -1
	goto e
a:
	aF = int32(m.ExcTag)
	bk = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aF == 0 {
		goto s
	}
	m.ExcPending = 1
t:
	return
h:
	if G != 0 {
		goto r
	}
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[2]))
	ax = Fn3674(m, av, 6)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, _consts[1]))
	H = ax + ay
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(H))) = aw + 122
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a3
	Fn716(m, b+512, b+200, l1, b+184, b+168, b+152)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if 1 < uint64(Q+-1) {
		goto u
	}
	ad = *(*float64)(unsafe.Add(a, uint32(b)+512))
	ae = float64(0)
	if base.F64_gt(ad, ae)|base.F64_lt(ad, ae) == 1 {
		goto k
	}
	j = float64(86192)
	i = 195
	goto d
c:
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	k = base.I32_wrap_i64(O)
	if k != 33 {
		goto v
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aR
	Fn1896(m, b+464, b+280)
	a = m.M
	aS = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aT
	al = Fn3786(m, b+264, 26712, 6)
	a = m.M
	ab = base.F64_convert_i32_s(al)
w:
	if base.F64_eq(ab, float64(0)) != 0 {
		goto b
	}
	if O&4294967295 != 7 {
		goto x
	}
	bm = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(bm) == 0 {
		goto b
	}
x:
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aV
	Fn3806(m, b+544, b+248, 86176, 1118024)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 37
	t = *(*float64)(unsafe.Add(a, uint32(f)+232))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(f)+240)))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = base.I64_extend_i32_u(h)
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = t
	ac = *(*float64)(unsafe.Add(a, uint32(b)+544))
	P = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if P != 1 {
		goto y
	}
	if h != 1 {
		goto b
	}
	if base.F64_ne(ac, t) != 0 {
		goto b
	}
l:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4680659482349404160
	goto e
p:
	w = base.I32_wrap_i64(N)
	if w&-129 != 67 {
		goto z
	}
	if g&127 == 67 {
		goto A
	}
z:
	if w != g {
		goto c
	}
	if base.I32_trunc_sat_f64_u(aa) == base.I32_trunc_sat_f64_u(s) {
		goto j
	}
	goto c
A:
	aM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aP
	ak = Fn3787(m, b+312, b+296)
	a = m.M
	if ak == 0 {
		goto c
	}
	goto j
v:
	ab = base.F64_convert_i32_u(base.B2i32(2 < uint32(k&-5)) & base.B2i32(k&-129 != 67))
	goto w
b:
	ao = 0
	y = *(*int32)(unsafe.Add(a, _consts[15]))
	z = y + 1
	*(*int32)(unsafe.Add(a, _consts[15])) = z
	ap = *(*int32)(unsafe.Add(a, _consts[16]))
	if y < ap {
		D = z
		goto m
	}
	aq = 0
	A = *(*int32)(unsafe.Add(a, _consts[15]))
	l = *(*int32)(unsafe.Add(a, _consts[16]))
	if A <= l {
		B = l
		goto B
	}
	n = l
C:
	if n != 0 {
		goto D
	}
	e = 8
E:
	if e < A {
		n = e
		goto C
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = e
	B = e
B:
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[17]))
	C = Fn1423(m, as, B*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[17])) = C
	if C != 0 {
		goto F
	}
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	x = base.I32_wrap_i64(P)
	if x&-129 != 67 {
		goto G
	}
	if h&127 == 67 {
		goto H
	}
G:
	if x != h {
		goto b
	}
	if base.I32_trunc_sat_f64_u(ac) == base.I32_trunc_sat_f64_u(t) {
		goto l
	}
	goto b
H:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aZ
	an = Fn3787(m, b+232, b+216)
	a = m.M
	if an == 0 {
		goto b
	}
	goto l
m:
	au = *(*int32)(unsafe.Add(a, _consts[17]))
	E = au + D*164 + -164
	F = b + 332
	if F == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	G = 0
	goto h
F:
	at = *(*int32)(unsafe.Add(a, _consts[15]))
	D = at
	goto m
D:
	e = n << 1
	goto E
I:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	o = *(*int32)(unsafe.Add(a, uint32(b)+520))
	if o < 6 {
		goto f
	}
	bn = *(*float64)(unsafe.Add(a, uint32(b)+512))
	if base.B2i32(o == 7)&base.B2i32(base.I32_trunc_sat_f64_u(bn) == 0) != 0 {
		goto f
	}
	if o|128 == 195 {
		goto f
	}
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = S
	T = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = T
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = S
	Fn1765(m, b+416, b+120, b+104)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a9
J:
	U = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = U
	V = 4680688619407540224
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = V
	bc = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bd
	Fn1710(m, b+528, b+88, b+72)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+536))
	if p < 6 {
		goto g
	}
	bo = *(*float64)(unsafe.Add(a, uint32(b)+528))
	if base.B2i32(p == 7)&base.B2i32(base.I32_trunc_sat_f64_u(bo) == 0) != 0 {
		goto g
	}
	if p|128 == 195 {
		goto g
	}
	W = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = W
	X = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = X
	be = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = W
	Fn1765(m, b+480, b+56, b+40)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
K:
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = Y
	Z = 4680689169163354112
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = Z
	bi = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y
	Fn1710(m, b+352, b+24, b+8)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto q
u:
	R = 195
	af = float64(86192)
	if Q == 0 {
		j = af
		i = R
		goto d
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a5
	aA = Fn3680(m, b+136)
	a = m.M
	if aA == 0 {
		j = af
		i = R
		goto d
	}
	goto k
f:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bb
	goto J
g:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bh
	goto K
s:
	I = int32(bk)
	m.G0 = b
	J = *(*int32)(unsafe.Add(a, uint32(I+4)))
	q = *(*int32)(unsafe.Add(a, uint32(I)))
	K = b + 332
	L = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if L == 0 {
		goto n
	}
	if K == 0 {
		goto n
	}
	aG = *(*int32)(unsafe.Add(a, uint32(q)))
	if aG == K {
		goto L
	}
	r = 0
M:
	if r != 0 {
		goto N
	}
	Fn21(m, q, J)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	u = r
	v = J
	goto o
n:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	r = L
	goto M
}
func Fn762(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var x, b, y, z, A, B, C, D, E, F, G, H, I, J, K, L int32
	var N, O, P, Q, i, R, S, T, U, V, W, X, Y, j, Z, aa int32
	var e, ab, ac, f, ad, ae, af, k, ag, ah, ai, aj, ak, al, am, an int64
	var ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, l, aA, aB, aC int64
	var aD, aE, aF, aG, aH, h, n, c, aI, aJ, aK, aL, aM, aN, aO, aP int64
	var aQ, aR, aS, aT, o, d, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3 int64
	var a4, a5, p, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi int64
	var bj, q int64
	var g, bk, r, s, t, u, bl, v, w float64
	_ = B
	x = m.G0
	b = x - 2800
	m.G0 = b
	if 33030144 <= uint32(b+752) {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(y-(b+752)) < 131073 {
		goto e
	}
	Fn1427(m, b+752)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
e:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = e
	ab = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ac
	Fn3806(m, b+704, b+576, 86328, 1249928)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	g = *(*float64)(unsafe.Add(a, uint32(b)+704))
	f = *(*int64)(unsafe.Add(a, uint32(b)+712))
	B = base.B2i32(f != 1)
	if f != 1 {
		goto f
	}
	if base.F64_ne(g, float64(5))&base.F64_ne(g, float64(6)) != 0 {
		goto f
	}
	ad = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ae
	Fn3806(m, b+704, b+560, 147208, 1250000)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = af
	bk = *(*float64)(unsafe.Add(a, uint32(b)+704))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = bk
	k = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if 1 < uint64(k+-1) {
		goto j
	}
	r = *(*float64)(unsafe.Add(a, uint32(l6)))
	s = float64(0)
	if base.F64_gt(r, s)|base.F64_lt(r, s) == 1 {
		goto g
	}
h:
	a6 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a7
	Fn3806(m, b+688, b+448, 162680, 1250144)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	bb = *(*int64)(unsafe.Add(a, uint32(l7)))
	bc = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ba
	Fn2464(m, b+720, b+432, b+416, b+400)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
k:
	be = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bh
	Fn540(m, b+704, l2, b+384, b+368)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, _consts[1]))
	j = Y + l2
	Z = 2
	*(*uint8)(unsafe.Add(a, uint32(j)+1472)) = uint8(Z)
	*(*int64)(unsafe.Add(a, uint32(j)+1464)) = 4607182418800017408
c:
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa == 0 {
		goto l
	}
	bi = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bj
m:
	m.G0 = b + 2800
	return
a:
	return
f:
	if f != 1 {
		goto n
	}
	if base.F64_eq(g, float64(4)) != 0 {
		goto c
	}
n:
	if f != 1 {
		goto b
	}
	if base.F64_ne(g, float64(27)) != 0 {
		goto b
	}
	as = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = av
	Fn540(m, b+704, l2, b+352, b+336)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l8)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l8))) = 0
	aw = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ax
	Fn3806(m, b+720, b+320, 86568, 1251656)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = az
	Fn756(m, b+704, b+304)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+712))
	if 1 < uint64(l+-1) {
		goto o
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+704))
	u = float64(0)
	if base.F64_gt(t, u)|base.F64_lt(t, u) == 1 {
		goto i
	}
b:
	aG = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aH
	Fn3806(m, b+672, b+256, 146088, 1251800)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = h
	n = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = n
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l5))) = n
	if base.I32_wrap_i64(h) != 7 {
		goto p
	}
	bl = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(bl) == 0 {
		goto c
	}
p:
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[2]))
	P = Fn3674(m, N, 6)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	i = P + Q
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(i))) = O + 777
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	aI = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aR
	Fn762(m, b+624, b+240, l2, b+224, b+208, b+192, b+176, b+160, b+144)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aT
	Fn3806(m, b+624, b+128, 149136, 1251872)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	v = *(*float64)(unsafe.Add(a, uint32(b)+624))
	o = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = o
	*(*float64)(unsafe.Add(a, uint32(l5))) = v
	if base.I32_wrap_i64(o) != 7 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(v) == 0 {
		goto c
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d
	aU = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	aW = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a3
	Fn762(m, b+624, b+112, l2, b+96, b+80, b+64, b+48, b+32, b+16)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a5
	Fn3806(m, b+624, b, 149136, 1251944)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	w = *(*float64)(unsafe.Add(a, uint32(b)+624))
	p = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = p
	*(*float64)(unsafe.Add(a, uint32(l5))) = w
	if base.I32_wrap_i64(p) != 7 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(w) != 0 {
		goto d
	}
	goto c
g:
	ai = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aj
	Fn3806(m, b+688, b+528, 162664, 1250072)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	an = *(*int64)(unsafe.Add(a, uint32(l7)))
	ao = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = am
	aq = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ar
	Fn2469(m, b+720, b+512, b+496, b+480, b+464)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto k
j:
	if k == 0 {
		goto h
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ah
	D = Fn3680(m, b+544)
	a = m.M
	if D == 0 {
		goto h
	}
	goto g
i:
	aC = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aD
	Fn3806(m, b+688, b+272, 147208, 1251728)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(l7)+8)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(l7))) = aF
	goto b
o:
	if l == 0 {
		goto b
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aB
	J = Fn3680(m, b+288)
	a = m.M
	if J == 0 {
		goto b
	}
	goto i
l:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	goto m
}
func Fn887(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var L, b, N, O, P, c, h, Q, R, S, T, U, V, W, n, X int32
	var Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, i, aj, ak, al, am int32
	var an, ao int32
	var f, o, ap, aq, p, q, r, ar, as, at, au, j, av, aw, s, ax int64
	var ay, t, az, u, v, aA, aB, aC, aD, w, x, aE, aF, aG, aH, y int64
	var z, aI, aJ, aK, aL, aM, aN, k, aO, aP, aQ, A, B, aR, aS, C int64
	var aT, aU, aV, aW, aX, D, g, aY, aZ, a0, a1, a2, a3, a4, a5, a6 int64
	var d, E, F, a7, a8 int64
	var a9, e, ba, G, H, I, bb, bc, bd, be, J, bf, l, K float64
	L = m.G0
	b = L - 2720
	m.G0 = b
	if 33030144 <= uint32(b+640) {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(N-(b+640)) < 131073 {
		goto e
	}
	Fn1427(m, b+640)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
e:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = f
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	c = P + l1
	a9 = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[73]))) = a9
	o = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[74]))) = uint8(o)
	if uint32(base.I32_wrap_i64(o)) < 3 {
		goto i
	}
	Fn3723(m, l1)
	a = m.M
i:
	e = float64(0)
f:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[75]))))
	ba = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[76])))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = base.I64_extend_i32_u(h) & 255
	if 1 < uint32((h+-1)&255) {
		goto j
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+624))
	H = float64(0)
	if base.F64_gt(G, H)|base.F64_lt(G, H) == 1 {
		goto g
	}
c:
	S = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[77]))) = uint8(S)
	p = 0
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[78]))) = p
	T = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[75]))) = uint8(T)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[76]))) = p
	I = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[79])))
	q = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[80]))))
	*(*float64)(unsafe.Add(a, uint32(b)+2688)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = I
	r = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = r
	if q != r {
		goto k
	}
	if base.F64_ge(e, I) == 0 {
		goto h
	}
l:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = d
	E = 4686674360709152768
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = E
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	Fn1509(m, b+592, b+384, b+368, b+352, b+336)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a8
	Fn3692(m, b+320)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
m:
	Fn3694(m, 42, 85048)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn3694(m, 42, 85048)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn3694(m, 42, 85048)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.G0 = b + 2720
	return
g:
	R = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[81]))) = uint8(R)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[82]))) = 0
	Fn3723(m, l1)
	a = m.M
	goto c
j:
	if h&255 == 0 {
		goto c
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aq
	Q = Fn3680(m, b+432)
	a = m.M
	if Q == 0 {
		goto c
	}
	goto g
h:
	W = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[83]))) = uint8(W)
	j = 0
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[84]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(l1)
	n = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[85]))) = uint8(n)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[86]))) = j
	Fn3723(m, l1)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[87]))) = uint8(n)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[88]))) = j
	Fn3723(m, l1)
	a = m.M
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aw
	Fn3806(m, b+2704, b+304, 147224, 1572776)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	if s == 0 {
		goto b
	}
	if s != 7 {
		goto q
	}
	bb = *(*float64)(unsafe.Add(a, uint32(b)+2704))
	if base.I32_trunc_sat_f64_u(bb) == 0 {
		goto b
	}
q:
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ay
	Fn3806(m, b+624, b+288, 147224, 1572848)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
	az = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(l0))) = az
	if base.I32_wrap_i64(t) == 0 {
		goto o
	}
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = u
	v = 7
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = v
	aA = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = v
	Fn1559(m, b+2704, b+272, 162136, b+256, 1572920, 1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aD
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = w
	x = 7
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = x
	aE = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = x
	Fn1559(m, b+2704, b+240, 148872, b+224, 1572992, 1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aH
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = y
	z = 7
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = z
	aI = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = z
	Fn1559(m, b+2704, b+208, 187728, b+192, 1573064, 1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aN
	Fn3806(m, b+2704, b+176, 187744, 1573136)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = k
	aO = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aO
	if k == 0 {
		goto b
	}
	if k != 7 {
		goto r
	}
	bc = *(*float64)(unsafe.Add(a, uint32(b)+624))
	if base.I32_trunc_sat_f64_u(bc) == 0 {
		goto b
	}
r:
	aP = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aQ
	Fn3806(m, b+608, b+160, 187744, 1573208)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+616))
	if ae == 0 {
		goto n
	}
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = A
	B = 1
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = B
	aR = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = B
	Fn1559(m, b+2704, b+144, 46744, b+128, 1573280, 1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
b:
	ag = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[89]))) = uint8(ag)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[90]))) = -4616189618054758400
	C = int64(*(*uint8)(unsafe.Add(a, uint32(c)+912)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = C
	bd = *(*float64)(unsafe.Add(a, uint32(c)+904))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = bd
	aT = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[91]))))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aT
	be = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[92])))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = be
	if C == 0 {
		goto m
	}
	J = base.F64_add(e, float64(1))
	aU = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aX
	Fn1559(m, b+2704, b+112, 85736, b+96, 1573352, 1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	D = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[93]))))
	bf = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[94])))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = bf
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g
	aY = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a4
	Fn3633(m, l0, b+80, b+64, b+48, b+32, b+16)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[75]))))
	l = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[76])))
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = base.I64_extend_i32_u(i) & 255
	if 1 < uint32((i+-1)&255) {
		goto s
	}
	K = float64(0)
	if base.F64_gt(l, K)|base.F64_lt(l, K) == 1 {
		e = J
		goto f
	}
d:
	goto p
k:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = au
	U = Fn3800(m, b+416, b+400)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if uint32(U) <= 1 {
		goto l
	}
	goto h
s:
	if i&255 == 0 {
		goto d
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b))) = a6
	aj = Fn3680(m, b)
	a = m.M
	if aj != 0 {
		e = J
		goto f
	}
	goto d
	goto d
}
func Fn1078(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var V, b, W, X, Y, Z, aa, ab, n, ac, o, p, ad, q, g, ae int32
	var af, ag, ah, r, d, ai, aj, ak, s, al, am, an, ao, t, u, ap int32
	var aq, v, w, ar, as, at, x, y, au int32
	var f, z, av, aw, ax, ay, az, aA, aB, aC, aD, A, B, aE, aF, aG int64
	var aH, aI, aJ, aK, aL, aM, aN, e, aO, i, C, aP, aQ, j, aR, aS int64
	var aT, aU, aV, aW, aX, aY, aZ, a0, D, E, F, G, a1, a2, a3, a4 int64
	var a5, a6, k, a7, H, a8, a9, ba, bb, bc, bd, I, J, K, L, be int64
	var bf, bg, bh int64
	var bi, bj, N, c, O, bk, bl, P, bm, l, Q, R, S, T, U, bn float64
	var bo, h float64
	V = m.G0
	b = V - 2496
	m.G0 = b
	if 33030144 <= uint32(b+416) {
		goto i
	}
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(W-(b+416)) < 131073 {
		goto i
	}
	Fn1427(m, b+416)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
i:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = f
	z = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if z != 72 {
		goto m
	}
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	bi = *(*float64)(unsafe.Add(a, uint32(l2)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+base.I32_trunc_sat_f64_u(bi))))
	n = Y
	N = base.F64_convert_i32_u(aa)
n:
	if n != 0 {
		goto o
	}
	if base.F64_eq(N, float64(0)) != 0 {
		goto c
	}
o:
	ay = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = az
	Fn1077(m, b+2480, b+320)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(l5))) = aB
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	p = base.I32_wrap_i64(z)
	c = float64(0)
p:
	if p == 72 {
		goto q
	}
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aD
	Fn2465(m, b+2480, b+304)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	O = *(*float64)(unsafe.Add(a, uint32(b)+2480))
	A = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = O
	B = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = B
	if A != B {
		goto r
	}
	if base.F64_lt(c, O) == 0 {
		goto c
	}
s:
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = c
	if p&-129 != 67 {
		goto t
	}
	aI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aL
	Fn1679(m, b+2480, b+224, b+208)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aN
f:
	D = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = D
	Fn3806(m, b+384, b+144, 86568, 1428704)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	F = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	Q = *(*float64)(unsafe.Add(a, uint32(l3)))
	R = *(*float64)(unsafe.Add(a, uint32(b)+384))
	G = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if G != 1 {
		goto u
	}
	if F != 1 {
		goto a
	}
	if base.F64_eq(R, Q) != 0 {
		goto g
	}
a:
	c = base.F64_add(c, float64(1))
	goto p
b:
	return
m:
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aw
	Fn2465(m, b+2480, b+336)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	bj = *(*float64)(unsafe.Add(a, uint32(b)+2480))
	n = base.B2i32(ax != 1)
	N = bj
	goto n
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = h
	m.G0 = b + 2496
	return
c:
	h = float64(-1)
	goto d
t:
	aV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aY
	Fn2471(m, b+2480, b+256, b+240)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a0
	goto f
v:
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = c
	if base.F64_gt(c, float64(-1)) == 0 {
		goto j
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto j
	}
	d = base.I32_trunc_sat_f64_u(c)
w:
	if 2147483646 < uint32(d) {
		goto k
	}
	if base.F64_ne(c, base.F64_convert_i32_u(d)) != 0 {
		goto k
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(ai) <= uint32(d) {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(aj) <= uint32(d) {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = *(*int64)(unsafe.Add(a, uint32(o+ak+d<<3)))
	if e == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(e) {
		goto x
	}
	j = 1
	l = base.F64_reinterpret_i64(e)
l:
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = l
	goto f
r:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aH
	af = Fn3800(m, b+288, b+272)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	if af != -1 {
		goto c
	}
	goto s
q:
	bk = *(*float64)(unsafe.Add(a, uint32(l2)))
	q = base.I32_trunc_sat_f64_u(bk)
	g = o + q
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if base.F64_lt(c, base.F64_convert_i32_u(ae)) != 0 {
		goto v
	}
	goto c
j:
	if base.F64_gt(c, float64(0)) != 0 {
		goto y
	}
	r = 0
z:
	d = r
	goto w
y:
	r = -1
	goto z
k:
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aU
	Fn2471(m, b+368, b+192, b+176)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	goto f
e:
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(q)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = C
	aP = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aP
	Fn2157(m, b+2480, b+160, d)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	bm = *(*float64)(unsafe.Add(a, uint32(b)+2480))
	j = aQ
	l = bm
	goto l
x:
	if e&4398046511104 == 0 {
		goto A
	}
	s = b + 2480
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(s))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
	aO = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	bl = *(*float64)(unsafe.Add(a, uint32(b)+2480))
	i = aO
	P = bl
B:
	if base.I32_wrap_i64(i) != 0 {
		j = i
		l = P
		goto l
	}
	goto e
A:
	i = int64(uint64(e)>>43) & 255
	P = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto B
g:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a6
	Fn3806(m, b+2480, b+96, 156648, 1428776)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = k
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a7
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	S = *(*float64)(unsafe.Add(a, uint32(l4)))
	T = *(*float64)(unsafe.Add(a, uint32(b)+368))
	if k != 1 {
		goto C
	}
	if H != 1 {
		goto a
	}
	if base.F64_eq(T, S) != 0 {
		goto h
	}
	goto a
u:
	t = base.I32_wrap_i64(F)
	u = base.I32_wrap_i64(G)
	if u&-129 != 67 {
		goto D
	}
	if t&-129 == 67 {
		goto E
	}
D:
	if u != t {
		goto a
	}
	if base.I32_trunc_sat_f64_u(R) == base.I32_trunc_sat_f64_u(Q) {
		goto g
	}
	goto a
E:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a4
	ap = Fn3787(m, b+128, b+112)
	a = m.M
	if ap == 0 {
		goto a
	}
	goto g
h:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bd
	Fn3806(m, b+2480, b+48, 149312, 1428848)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
	Fn1077(m, b+2480, b+32)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	K = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	U = *(*float64)(unsafe.Add(a, uint32(l5)))
	L = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	if L != 1 {
		goto F
	}
	if K != 1 {
		goto a
	}
	bn = *(*float64)(unsafe.Add(a, uint32(b)+2480))
	if base.F64_eq(bn, U) != 0 {
		h = c
		goto d
	}
	goto a
C:
	v = base.I32_wrap_i64(H)
	w = base.I32_wrap_i64(k)
	if w&-129 != 67 {
		goto G
	}
	if v&-129 == 67 {
		goto H
	}
G:
	if w != v {
		goto a
	}
	if base.I32_trunc_sat_f64_u(T) == base.I32_trunc_sat_f64_u(S) {
		goto h
	}
	goto a
H:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bb
	ar = Fn3787(m, b+80, b+64)
	a = m.M
	if ar == 0 {
		goto a
	}
	goto h
F:
	x = base.I32_wrap_i64(K)
	y = base.I32_wrap_i64(L)
	if y&-129 != 67 {
		goto I
	}
	if x&-129 == 67 {
		goto J
	}
I:
	if y != x {
		goto a
	}
	bo = *(*float64)(unsafe.Add(a, uint32(b)+2480))
	if base.I32_trunc_sat_f64_u(bo) == base.I32_trunc_sat_f64_u(U) {
		h = c
		goto d
	}
	goto a
J:
	be = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bh
	au = Fn3787(m, b+16, b)
	a = m.M
	if au != 0 {
		h = c
		goto d
	}
	goto a
	goto a
}
func Fn1217(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ab, b, ac, ad, ae, c, p, af, ag, ah, g, ai, aj, ak, al, z int32
	var am, an, ao, A, B, ap, h, f, aq, C, i, j, D, ar, as, at int32
	var au, av int32
	var d, q, aw, ax, E, k, F, ay, r, G, s, az, aA, l, aB, aC int64
	var aD, aE, H, I, J, aF, aG, K, aH, aI, aJ, aK, aL, aM, aN, aO int64
	var aP, L, t, N, aQ, aR, aS, aT, O, aU, aV, aW, aX, P, Q, aY int64
	var aZ, R int64
	var S, a0, T, u, U, V, a1, W, v, X, Y, a2, e, Z, w, aa float64
	var a3, x, n, a4, o, y, a5 float64
	ab = m.G0
	b = ab - 2512
	m.G0 = b
	if 33030144 <= uint32(b+432) {
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ac-(b+432)) < 131073 {
		goto g
	}
	Fn1427(m, b+432)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
g:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d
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
	ae = *(*int32)(unsafe.Add(a, _consts[1]))
	c = ae + l1
	p = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[95]))) = uint8(p)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[96]))) = d
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[97]))) = uint8(p)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[98]))) = d
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[99]))) = uint8(p)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[100]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[101]))))
	if af != 1 {
		goto m
	}
	S = float64(0)
	a0 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[102])))
	if base.F64_eq(a0, S) != 0 {
		u = S
		goto n
	}
m:
	Fn1218(m, b+416, l1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+416))
	q = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = T
	if 2 <= uint64(q+-1) {
		goto o
	}
	u = T
n:
	U = float64(0)
	if base.F64_gt(u, U)|base.F64_lt(u, U) == 1 {
		goto h
	}
	g = 0
f:
	a1 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[103])))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a1
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = k
	F = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[104]))))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = k
	ay = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ay
	Fn2475(m, b+384, b+240, b+224)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = 0
	r = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[105]))))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = r
	W = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[106])))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = W
	G = 7
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = G
	if r != G {
		goto p
	}
	if base.I32_trunc_sat_f64_u(W) == 0 {
		goto q
	}
p:
	s = r
i:
	az = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aA
	Fn3806(m, b+2496, b+208, 5336, 1168496)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = l
	v = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = v
	aB = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aE
	Fn228(m, b+320, l1, b+192, b+176)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+320))
	H = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if H != 1 {
		goto j
	}
	if base.F64_ne(X, float64(0)) != 0 {
		goto j
	}
	if s == 0 {
		goto r
	}
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = I
	J = 7
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = J
	aF = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = J
	Fn1559(m, b+2496, b+160, 5336, b+144, 1355408, 1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Y = *(*float64)(unsafe.Add(a, uint32(b)+368))
	K = *(*int64)(unsafe.Add(a, uint32(b)+376))
	z = base.I32_wrap_i64(K)
	switch z {
	case 0:
		goto s
	default:
	case 7:
		goto t
	}
u:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aK
	Fn1559(m, b+2496, b+128, 5336, b+112, 1355480, 1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
k:
	if base.I32_wrap_i64(l) != 7 {
		goto c
	}
	if base.I32_trunc_sat_f64_u(v) != 0 {
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[107]))) = uint8(K)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[108]))) = Y
	if uint32(z) < 3 {
		goto c
	}
	Fn3723(m, l1)
	a = m.M
c:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aP
	L = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = L
	t = L & 4294967295
	if t != 7 {
		s = t
		goto i
	}
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+352))
	if base.I32_trunc_sat_f64_u(a3) != 0 {
		s = t
		goto i
	}
q:
	x = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[109])))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[110]))))
	n = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[111])))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[112]))))
	N = base.I64_extend_i32_u(f)
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = N
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = base.I64_extend_i32_u(h) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = x
	if f != 1 {
		goto v
	}
	if h&255 != 1 {
		goto e
	}
	if base.F64_ne(n, x) != 0 {
		goto e
	}
b:
	P = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = P
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = Q
	aY = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = P
	Fn227(m, b+2496, l1, b+16, b)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
d:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[101]))))
	if at != 1 {
		goto w
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[102])))
	if base.F64_eq(a5, float64(0)) != 0 {
		goto x
	}
w:
	au = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[101]))) = uint8(au)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[102]))) = 0
x:
	R = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
	m.G0 = b + 2512
	return
a:
	return
h:
	E = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[101]))))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = E
	V = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[102])))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = V
	g = base.B2i32(E != 1) | base.F64_ne(V, float64(0))
	goto f
o:
	if q == 0 {
		g = 0
		goto f
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ax
	ah = Fn3680(m, b+256)
	a = m.M
	if ah != 0 {
		goto h
	}
	g = 0
	goto f
r:
	Fn3694(m, 42, 85048)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aM
	if g != 0 {
		goto y
	}
	if H == 1 {
		e = X
		goto z
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aO
	Fn1523(m, b+2496, b+96)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	e = a2
z:
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto A
	}
	B = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
B:
	if B&3 == 0 {
		goto c
	}
y:
	ap = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[99]))) = uint8(ap)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[100]))) = 4607182418800017408
	goto c
s:
	Fn3694(m, 42, 85048)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	if base.I32_trunc_sat_f64_u(Y) != 0 {
		goto u
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[105]))) = uint8(l)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[106]))) = v
	if uint32(base.I32_wrap_i64(l)) < 3 {
		goto k
	}
	Fn3723(m, l1)
	a = m.M
	goto k
A:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		A = 0
		goto C
	}
	Z = float64(4.294967296e+09)
	w = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), Z)), e)
	if base.F64_lt(w, float64(0)) != 0 {
		goto D
	}
	aa = w
E:
	A = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aa))
C:
	B = A
	goto B
D:
	aa = base.F64_add(w, Z)
	goto E
l:
	y = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[113])))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = O
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = base.I64_extend_i32_u(j) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = y
	if i&255 != 1 {
		goto F
	}
	if j&255 != 1 {
		goto d
	}
	if base.F64_eq(o, y) != 0 {
		goto b
	}
	goto d
e:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[112]))))
	a4 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[111])))
	o = a4
	O = base.I64_extend_i32_u(C) & 255
	i = C
	goto l
v:
	if f&127 != 67 {
		goto G
	}
	if h&127 == 67 {
		goto H
	}
G:
	if f != h&255 {
		o = n
		O = N
		i = f
		goto l
	}
	if base.I32_trunc_sat_f64_u(n) != base.I32_trunc_sat_f64_u(x) {
		goto e
	}
	goto b
H:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aT
	aq = Fn3787(m, b+80, b+64)
	a = m.M
	if aq != 0 {
		goto b
	}
	goto e
F:
	if i&127 != 67 {
		goto I
	}
	if j&127 == 67 {
		goto J
	}
I:
	D = 255
	if i&D != j&D {
		goto d
	}
	if base.I32_trunc_sat_f64_u(o) == base.I32_trunc_sat_f64_u(y) {
		goto b
	}
	goto d
J:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aX
	ar = Fn3787(m, b+48, b+32)
	a = m.M
	if ar == 0 {
		goto d
	}
	goto b
	goto b
}
func Fn1306(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var S, b, T, U, V, W, X, Y, Z, aa, r, ab, s, ac, ad, t int32
	var ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq int32
	var c, ar, k, as, at, au, av, aw, h, ax, ay, az, aA, aB, aC, aD int64
	var e, aE, aF, aG, aH, aI, aJ, aK, u, v, aL, aM, aN, aO, aP, aQ int64
	var aR, aS, l, aT, aU, aV, aW, aX, aY, aZ, n, a0, a1, a2, a3, a4 int64
	var a5, a6, a7, w, d, a8, a9, ba, bb, bc, bd, x, y, be, bf, z int64
	var A, o int64
	var B, C, D, bg, f, E, bh, i, F, G, p, H, I, J, K, L float64
	var bi, N, g, O, P, Q, j, R, q float64
	S = m.G0
	b = S - 2544
	m.G0 = b
	if 33030144 <= uint32(b+480) {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(T-(b+480)) < 131073 {
		goto f
	}
	Fn1427(m, b+480)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
f:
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
	ar = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ar
	k = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	if 1 < uint64(k+-1) {
		goto r
	}
	B = *(*float64)(unsafe.Add(a, uint32(l1)))
	C = float64(0)
	if base.F64_gt(B, C)|base.F64_lt(B, C) == 1 {
		goto g
	}
h:
	bg = *(*float64)(unsafe.Add(a, uint32(l0)))
	f = bg
s:
	h = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = f
	if 1 < uint64(h+-1) {
		goto t
	}
	E = float64(0)
	if base.F64_gt(f, E)|base.F64_lt(f, E) == 1 {
		goto i
	}
	e = h
	i = f
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = i
	aE = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = e
	if 1 < uint64(e+-1) {
		goto u
	}
	F = *(*float64)(unsafe.Add(a, uint32(b)+464))
	G = float64(0)
	if base.F64_gt(F, G)|base.F64_lt(F, G) == 1 {
		goto j
	}
c:
	m.G0 = b + 2544
	return
a:
	return
g:
	au = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = av
	Fn3806(m, b+2528, b+352, 156192, 1205144)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aw
	*(*float64)(unsafe.Add(a, uint32(l0))) = D
	f = D
	goto s
r:
	if k == 0 {
		goto h
	}
	as = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = at
	V = Fn3680(m, b+368)
	a = m.M
	if V == 0 {
		goto h
	}
	goto g
i:
	az = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aA
	Fn3806(m, b+448, b+320, 156192, 1205216)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aC
	Fn2480(m, b+2528, b+304)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	bh = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	e = aD
	i = bh
	goto b
t:
	if h == 0 {
		e = 0
		i = f
		goto b
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ay
	X = Fn3680(m, b+336)
	a = m.M
	if X == 0 {
		e = h
		i = f
		goto b
	}
	goto i
j:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aI
	r = Fn3786(m, b+272, 46760, 5)
	a = m.M
	if r != 0 {
		goto v
	}
	d = 2
	g = base.F64_convert_i32_u(r)
k:
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	if 1 < uint64(d+-1) {
		goto w
	}
	O = *(*float64)(unsafe.Add(a, uint32(b)+448))
	P = float64(0)
	if base.F64_gt(O, P)|base.F64_lt(O, P) == 1 {
		goto d
	}
l:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bd
	x = 2
	ao = Fn3786(m, b+32, 150792, 8)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = x
	Q = base.F64_convert_i32_s(ao)
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = Q
	y = x
	j = Q
x:
	R = float64(0)
	if base.F64_gt(j, R)|base.F64_lt(j, R) == 1 {
		o = y
		q = j
		goto m
	}
n:
	be = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bf
	Fn3806(m, b+2528, b+16, 120576, 1205648)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = A
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	aq = Fn3786(m, b, 560, 4)
	a = m.M
	o = 2
	q = base.F64_convert_i32_s(aq)
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*float64)(unsafe.Add(a, uint32(l0))) = q
	goto c
u:
	if e == 0 {
		goto c
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aG
	aa = Fn3680(m, b+288)
	a = m.M
	if aa == 0 {
		goto c
	}
	goto j
v:
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aK
	Fn3806(m, b+2528, b+256, 86568, 1205288)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = u
	s = Fn3786(m, b+240, 139104, 4)
	a = m.M
	if s != 0 {
		t = s
		goto y
	}
	aL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aM
	Fn3806(m, b+432, b+224, 86568, 1205360)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aO
	ad = Fn3786(m, b+208, 139080, 6)
	a = m.M
	t = ad
y:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 2
	p = base.F64_convert_i32_s(t)
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = p
	H = float64(0)
	if base.F64_gt(p, H)|base.F64_lt(p, H) != 0 {
		goto z
	}
	aP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aQ
	Fn3806(m, b+416, b+192, 86568, 1205432)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aS
	af = Fn3786(m, b+176, 139096, 3)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_s(af)
z:
	l = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = l
	aT = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aT
	if 1 < uint64(l+-1) {
		goto A
	}
	I = *(*float64)(unsafe.Add(a, uint32(b)+432))
	J = float64(0)
	if base.F64_gt(I, J)|base.F64_lt(I, J) != 1 {
		goto e
	}
o:
	n = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = n
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a0
	if 1 < uint64(n+-1) {
		goto B
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+416))
	L = float64(0)
	if base.F64_gt(K, L)|base.F64_lt(K, L) == 1 {
		goto p
	}
q:
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a5
	Fn3806(m, b+384, b+96, 86568, 1205576)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a7
	w = 2
	al = Fn3786(m, b+80, 139048, 8)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = w
	N = base.F64_convert_i32_s(al)
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = N
	d = w
	g = N
	goto k
e:
	aW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aX
	Fn3806(m, b+400, b+144, 86568, 1205504)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aZ
	ai = Fn3786(m, b+128, 139120, 3)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_s(ai)
	goto o
A:
	if l == 0 {
		goto e
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aV
	ag = Fn3680(m, b+160)
	a = m.M
	if ag != 0 {
		goto o
	}
	goto e
p:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	bi = *(*float64)(unsafe.Add(a, uint32(b)+400))
	d = a3
	g = bi
	goto k
B:
	if n == 0 {
		goto q
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a2
	aj = Fn3680(m, b+112)
	a = m.M
	if aj == 0 {
		goto q
	}
	goto p
d:
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = d
	if uint64(d+-1) < 2 {
		y = d
		j = g
		goto x
	}
	if d == 0 {
		goto n
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bb
	an = Fn3680(m, b+48)
	a = m.M
	if an != 0 {
		o = d
		q = g
		goto m
	}
	goto n
w:
	if d == 0 {
		goto l
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a9
	am = Fn3680(m, b+64)
	a = m.M
	if am == 0 {
		goto l
	}
	goto d
	goto d
}
func Fn1339(m *base.Module, l0 int32, l1 int32, l2 float64, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var S, b, T, U, V, W, X, Y, Z, d, aa, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, n, o, p, q, r, al, am, s, t, an, u int32
	var v, w, ao, ap, aq, ar, as int32
	var c, at, au, av, aw, ax, ay, az, aA, aB, aC, h, aD, aE, aF, aG int64
	var aH, aI, aJ, aK, aL, x, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV int64
	var aW, aX, aY, aZ, y, z, a0, a1, A, a2, a3, a4, B, a5, a6, a7 int64
	var a8, a9, ba, bb, C, bc, bd, be, bf, bg, D, bh, bi, bj, bk, bl int64
	var bm, bn, bo, bp, bq, br, E int64
	var bs, F, bt, bu, bv, G, H, bw, f, I, i, J, K, j, L, N float64
	var bx, e, O, k, P, g, Q, l, R float64
	S = m.G0
	b = S - 2736
	m.G0 = b
	if 33030144 <= uint32(b+688) {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(T-(b+688)) < 131073 {
		goto c
	}
	Fn1427(m, b+688)
	a = m.M
	U = m.ExcPending
	if U != 0 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	Fn914(m, b+672, l1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if W != 0 {
		goto d
	}
	bs = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(bs) != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = 0
f:
	av = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(l5))) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ay
	Fn3806(m, b+656, b+400, 149152, 1411928)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aA
	Fn3806(m, b+624, b+384, 162152, 1412000)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 37
	F = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = F
	aB = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aC
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	d = Z + l1
	h = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[85]))))
	if h != 7 {
		goto g
	}
	bt = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[86])))
	if base.I32_trunc_sat_f64_u(bt) == 0 {
		goto b
	}
g:
	aa = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if aa != 7 {
		goto h
	}
	bu = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(bu) == 0 {
		goto b
	}
h:
	aD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aE
	bv = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[86])))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = h
	aF = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aF
	Fn3806(m, b+592, b+368, 149152, 1412072)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aH
	Fn3806(m, b+576, b+352, 187664, 1412144)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aL
	Fn1291(m, b+480, l1, b+336, b+320)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if 1 < uint64(x+-1) {
		goto i
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+480))
	H = float64(0)
	if base.F64_gt(G, H)|base.F64_lt(G, H) == 1 {
		goto e
	}
b:
	y = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[74]))))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = y
	bw = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[73])))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = bw
	if y == 0 {
		goto j
	}
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = z
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a1
	A = 4676900252094038016
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = z
	Fn1777(m, b+560, b+192, b+176, -1554927784)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	if a2 == 1 {
		n = b + 560
		goto k
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a4
	Fn1523(m, b+416, b+160)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	n = b + 416
k:
	f = *(*float64)(unsafe.Add(a, uint32(n)))
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto l
	}
	p = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
m:
	if base.F64_lt(base.F64_abs(l2), float64(9.223372036854776e+18)) == 0 {
		goto n
	}
	r = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l2))
o:
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_s(r | p)
	B = 1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = B
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = B
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a7
	Fn1559(m, b+464, b+144, 48512, b+128, 1412288, 1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = F
	ba = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bb
	C = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[115]))))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = C
	N = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[116])))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = N
	if C == 1 {
		e = N
		goto p
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bd
	Fn1523(m, b+464, b+112)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	bx = *(*float64)(unsafe.Add(a, uint32(b)+464))
	e = bx
p:
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto q
	}
	t = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
r:
	be = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if be == 1 {
		u = l3
		goto s
	}
	bf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bg
	Fn1523(m, b+416, b+96)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	u = b + 416
s:
	g = *(*float64)(unsafe.Add(a, uint32(u)))
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto t
	}
	w = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
u:
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_s(w | t)
	D = 1
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = D
	bh = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bn
	Fn1340(m, b+512, l1, b+80, b+64, b+48, b+32)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+584))
	if ap == 0 {
		goto v
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b))) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = br
	Fn1559(m, b+496, b+16, 149152, b, 1412360, 1)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
w:
	E = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
	m.G0 = b + 2736
	return
a:
	return
d:
	at = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = au
	goto f
v:
	Fn3694(m, 42, 85048)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn3694(m, 42, 85048)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aV
	af = *(*int32)(unsafe.Add(a, uint32(b)+680))
	Fn1340(m, b+608, l1, b+288, b+272, b+256, b+240)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 0 {
		goto x
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aZ
	Fn1559(m, b+464, b+224, 149152, b+208, 1412216, 1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto w
i:
	if x == 0 {
		goto b
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aN
	ae = Fn3680(m, b+304)
	a = m.M
	if ae == 0 {
		goto b
	}
	goto e
x:
	Fn3694(m, 42, 85048)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		o = 0
		goto y
	}
	I = float64(4.294967296e+09)
	i = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), I)), f)
	if base.F64_lt(i, float64(0)) != 0 {
		goto z
	}
	J = i
A:
	o = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(J))
y:
	p = o
	goto m
z:
	J = base.F64_add(i, I)
	goto A
n:
	if 9218868437227405311 < base.I64_reinterpret_f64(l2)&9223372036854775807 {
		q = 0
		goto B
	}
	K = float64(4.294967296e+09)
	j = base.F64_copysign(base.F64_sub(l2, base.F64_mul(base.F64_trunc(base.F64_mul(l2, float64(2.3283064365386963e-10))), K)), l2)
	if base.F64_lt(j, float64(0)) != 0 {
		goto C
	}
	L = j
D:
	q = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(L))
B:
	r = q
	goto o
C:
	L = base.F64_add(j, K)
	goto D
q:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		s = 0
		goto E
	}
	O = float64(4.294967296e+09)
	k = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), O)), e)
	if base.F64_lt(k, float64(0)) != 0 {
		goto F
	}
	P = k
G:
	s = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(P))
E:
	t = s
	goto r
F:
	P = base.F64_add(k, O)
	goto G
t:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		v = 0
		goto H
	}
	Q = float64(4.294967296e+09)
	l = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), Q)), g)
	if base.F64_lt(l, float64(0)) != 0 {
		goto I
	}
	R = l
J:
	v = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(R))
H:
	w = v
	goto u
I:
	R = base.F64_add(l, Q)
	goto J
}
func Fn1343(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var W, b, X, Y, Z, aa, ab, ac, ad, q, j, d, ae, r, af, ag int32
	var ah, e, ai, aj, ak, al, am, an, ao, s, t, u, o, k, ap, aq int32
	var ar, f, g, v, w, as, at, au, x, y, p, l, av, aw, ax, ay int32
	var h, z, az, n int32
	var c, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, i, A, aK, aL, aM int64
	var B, C, aN, aO, D, aP, aQ, E, aR, aS, aT, aU, F, G, H, I int64
	var J, aV, aW, aX, aY, aZ, a0, a1, a2, a3, K, L, N, O, P, Q int64
	var a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, R, S, T int64
	var bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt int64
	var bu, bv, U, V, bw, bx, by, bz float64
	W = m.G0
	b = W - 2864
	m.G0 = b
	if 33030144 <= uint32(b+816) {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(X-(b+816)) < 131073 {
		goto b
	}
	Fn1427(m, b+816)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c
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
	Fn1334(m, b+800, l1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aB
	aa = *(*int32)(unsafe.Add(a, uint32(b)+808))
	if aa == 0 {
		goto e
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aF
	Fn1559(m, b+768, b+512, 158224, b+496, 1407104, 1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+792))
	if ac == 0 {
		goto f
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aJ
	Fn1559(m, b+752, b+480, 149152, b+464, 1407176, 1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	q = 5
	Fn1511(m, b+784, q)
	a = m.M
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	bu = *(*float64)(unsafe.Add(a, uint32(b)+784))
	d = j + base.I32_trunc_sat_f64_u(bu)
	ae = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(d)+17)) = 117901057
	i = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = i
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(q)
	r = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[117])))
	if r != 0 {
		goto g
	}
	af = Fn3774(m, 190888)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(af)
	A = 72
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = A
	aK = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aM
	Fn2020(m, b+640, b+448, 1074392, b+432)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
h:
	B = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = C
	aN = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = B
	Fn1559(m, b+640, b+416, 158256, b+400, 1407248, 1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(l1)
	e = j + l1
	D = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[118]))))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = D
	bv = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[119])))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = bv
	if D != 6 {
		goto i
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aQ
	Fn1927(m, b+624, b+272)
	a = m.M
	E = *(*int64)(unsafe.Add(a, uint32(b)+632))
	if 1 < uint64(E+-1) {
		goto j
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+624))
	V = float64(0)
	if base.F64_gt(U, V)|base.F64_lt(U, V) == 1 {
		goto c
	}
d:
	bc = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[74]))))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bc
	bz = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[73])))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = bz
	s = int32(*(*uint8)(unsafe.Add(a, _consts[120])))
	t = 72
	u = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[31]))))
	o = s * 12
	k = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[32])))
	ap = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[33])))
	if uint32(ap) <= uint32(k) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[32]))) = k + u
	aq = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*uint8)(unsafe.Add(a, uint32(aq+int32(uint32(k)>>4)))) = uint8(t)
	f = k
l:
	g = j + f
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = f + 16
	v = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = v
	bd = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = be
	Fn3768(m, f, v, b+128)
	a = m.M
	w = 2
	*(*int32)(unsafe.Add(a, uint32(g))) = w
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = -2234207627640831
	bf = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bg
	Fn3768(m, f, w, b+112)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g))) = 3
	R = 0
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = R
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(f)
	S = 7
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = S
	T = 72
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = T
	bh = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = R
	bj = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bj
	Fn1776(m, b+720, b+96, b+80, b+64)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
m:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bl
n:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bp
	Fn1559(m, b+640, b+48, 158104, b+32, 1074464, 1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = 2
	x = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(x<<1)+uint32(_consts[31]))))
	p = x * 12
	l = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[32])))
	av = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[33])))
	if uint32(av) <= uint32(l) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[32]))) = l + y
	aw = *(*int32)(unsafe.Add(a, _consts[34]))
	ax = 72
	*(*uint8)(unsafe.Add(a, uint32(aw+int32(uint32(l)>>4)))) = uint8(ax)
	h = l
p:
	z = 0
	az = *(*int32)(unsafe.Add(a, _consts[1]))
	n = az + h
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = h + 16
	*(*int32)(unsafe.Add(a, uint32(n))) = z
	bq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = br
	Fn3768(m, h, 0, b+16)
	a = m.M
	bs = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b))) = bt
	Fn3768(m, h, 1, b)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(h)
	m.G0 = b + 2864
	return
a:
	return
f:
	Fn3694(m, 42, 85048)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn3694(m, 42, 85048)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(r)
	goto h
i:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a3
	Fn3806(m, b+640, b+384, 86128, 1690352)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	bx = *(*float64)(unsafe.Add(a, uint32(b)+640))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = bx
	K = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = K
	L = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[74]))))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = L
	by = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[73])))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = by
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = N
	O = 7
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = O
	P = 2
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = P
	Q = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = Q
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = O
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = L
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = Q
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a9
	Fn2507(m, b+640, b+368, b+352, b+336, b+320, b+304, b+288)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bb
	goto n
c:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aU
	Fn3806(m, b+704, b+240, 86128, 1407320)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	F = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[74]))))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = F
	bw = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[73])))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = bw
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = G
	H = 7
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = H
	I = 2
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = I
	J = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = J
	aV = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = F
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = J
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a1
	Fn2507(m, b+720, b+224, b+208, b+192, b+176, b+160, b+144)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto m
j:
	if E == 0 {
		goto d
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aS
	ai = Fn3680(m, b+256)
	a = m.M
	if ai == 0 {
		goto d
	}
	goto c
k:
	ar = Fn3696(m, u, t)
	a = m.M
	f = ar
	goto l
o:
	ay = Fn3696(m, y, 72)
	a = m.M
	h = ay
	goto p
}
func Fn1625(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, g, j, Q, R, S, T, U, V, W, X, Y, k, Z, aa, l int64
	var ab, ac, ad, ae, af, ag, ah, ai, n, o, aj, ak, p, q, r, s int64
	var t, u, al, am, an, ao, ap, aq, ar, as, v, w, at, au, x, y int64
	var av, aw, ax, z, A, ay, az, aA, aB, B, aC, aD, C int64
	var aE, b, h, aF, D, aG, aH, aI, aJ, E, aK, f, aL, aM, aN, aO int32
	var aP, F, G, H, aQ, aR, aS, I, aT, aU, aV, aW, aX, aY, J, aZ int32
	var a0, a1, a2, a3, K, a4, a5, a6, a7, a8, a9, i, ba, L, N, bb int32
	var bc, bd, be int32
	var O, bf, bg, bh, e, P, bi, bj, bk, bl, bm, bn, c, bo float64
	d = 0
	aE = m.G0
	b = aE - 576
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	g = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	h = base.I32_wrap_i64(g)
	if h&-129 == 67 {
		goto d
	}
	if h < 6 {
		goto d
	}
	j = g & 4294967295
	O = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(j == 7)&base.B2i32(base.I32_trunc_sat_f64_u(O) == 0) != 0 {
		goto d
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if Q&4294967167 != 67 {
		goto n
	}
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = S
o:
	V = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = W
	if h != 9 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = O
	if j != 9 {
		goto c
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = Y
	Fn1927(m, b+560, b+384)
	a = m.M
	bf = *(*float64)(unsafe.Add(a, uint32(b)+560))
	D = base.I32_trunc_sat_f64_u(bf)
	if D == 0 {
		goto p
	}
	aG = *(*int32)(unsafe.Add(a, _consts[1]))
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(aG+D))))
	if aH != 0 {
		goto c
	}
p:
	k = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = k
	Z = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aa
	l = 4676641866861510656
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = k
	Fn1802(m, b+544, b+368, b+352)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+552))
	if aJ != 6 {
		goto c
	}
	bg = *(*float64)(unsafe.Add(a, uint32(b)+544))
	if base.I32_trunc_sat_f64_u(bg) != 79640 {
		goto c
	}
	E = 0
	aK = *(*int32)(unsafe.Add(a, _consts[1]))
	bh = *(*float64)(unsafe.Add(a, uint32(l1)))
	f = aK + base.I32_trunc_sat_f64_u(bh)
	aL = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = E
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(f)+20)))
	if aM == E {
		goto q
	}
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ae
	Fn1737(m, b+560, b+48, b+32, 2, aN)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
r:
	e = *(*float64)(unsafe.Add(a, uint32(b)+560))
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto g
	}
	H = base.I32_trunc_sat_f64_s(e)
s:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aL
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	aQ = *(*int32)(unsafe.Add(a, _consts[122]))
	if H == -1 {
		goto t
	}
	P = base.F64_convert_i32_s(aQ)
u:
	*(*float64)(unsafe.Add(a, uint32(l0))) = P
e:
	m.G0 = b + 576
	return
d:
	Fn3694(m, 42, 50944)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = U
	Fn1506(m, b+560, b+400)
	a = m.M
	aF = m.ExcPending
	if aF == 0 {
		goto o
	}
a:
	return
c:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aR != 9 {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, _consts[1]))
	bi = *(*float64)(unsafe.Add(a, uint32(l1)))
	I = aS + base.I32_trunc_sat_f64_u(bi)
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(I)+20)))
	if aT != 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = 1
	aU = *(*int32)(unsafe.Add(a, uint32(I)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_s(aU)
v:
	p = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = q
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = r
	s = 1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = s
	Fn1675(m, b+560, b+304, b+288)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	bj = *(*float64)(unsafe.Add(a, uint32(b)+560))
	if base.F64_ne(bj, float64(0)) != 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = 0
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aX != 9 {
		goto j
	}
	aY = *(*int32)(unsafe.Add(a, _consts[1]))
	bk = *(*float64)(unsafe.Add(a, uint32(l1)))
	J = aY + base.I32_trunc_sat_f64_u(bk)
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(J)+20)))
	if aZ != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = 0
i:
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = as
	Fn1566(m, b+464, b+224, b+208)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if a2 != 9 {
		goto k
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[1]))
	bl = *(*float64)(unsafe.Add(a, uint32(l1)))
	K = a3 + base.I32_trunc_sat_f64_u(bl)
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(K)+20)))
	if a4 != 0 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = 1
	a5 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_s(a5)
w:
	x = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = y
	av = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aw
	Fn1675(m, b+560, b+160, b+144)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	bm = *(*float64)(unsafe.Add(a, uint32(b)+560))
	if base.F64_ne(bm, float64(0)) != 0 {
		goto f
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if a8 != 9 {
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[1]))
	bn = *(*float64)(unsafe.Add(a, uint32(l1)))
	i = a9 + base.I32_trunc_sat_f64_u(bn)
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(i)+20)))
	if ba != 0 {
		goto b
	}
	ax = int64(*(*uint32)(unsafe.Add(a, uint32(b)+488)))
	if ax != 1 {
		goto b
	}
	c = *(*float64)(unsafe.Add(a, uint32(b)+480))
	if base.F64_ne(c, base.F64_trunc(c)) != 0 {
		goto b
	}
	if base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto b
	}
	if base.F64_lt(c, float64(-2.147483648e+09)) != 0 {
		goto b
	}
	if base.F64_ne(c, float64(0)) != 0 {
		goto x
	}
	if base.F64_lt(base.F64_div(float64(1), c), float64(0)) != 0 {
		goto b
	}
x:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto l
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = base.I32_trunc_sat_f64_s(c)
f:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+472))
	if bc != 7 {
		goto m
	}
	bo = *(*float64)(unsafe.Add(a, uint32(b)+464))
	if base.I32_trunc_sat_f64_u(bo) != 0 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4616189618054758400
	goto e
q:
	af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b))) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ai
	Fn1603(m, b+560, b+16, b, 2, 0)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto r
g:
	if base.F64_lt(e, float64(0)) != 0 {
		goto y
	}
	F = 2147483647
z:
	if base.F64_ne(e, e) != 0 {
		goto A
	}
	G = F
B:
	H = G
	goto s
y:
	F = -2147483648
	goto z
A:
	G = 0
	goto B
t:
	P = float64(-1)
	goto u
h:
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = n
	o = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = o
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = n
	Fn1759(m, b+544, b+336, b+320)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto v
j:
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = t
	u = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = u
	al = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = t
	an = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ao
	Fn1764(m, b+544, b+272, b+256, b+240)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto i
k:
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = v
	w = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = w
	at = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = v
	Fn1759(m, b+544, b+192, b+176)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto w
b:
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = z
	A = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = A
	ay = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = z
	aA = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aB
	Fn1764(m, b+544, b+128, b+112, b+96)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto f
l:
	if base.F64_lt(c, float64(0)) != 0 {
		goto C
	}
	L = 2147483647
D:
	if base.F64_ne(c, c) != 0 {
		goto E
	}
	N = L
F:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = N
	goto f
C:
	L = -2147483648
	goto D
E:
	N = 0
	goto F
m:
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = B
	aC = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aD
	C = 4676657260024299520
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B
	Fn1759(m, l0, b+80, b+64)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn1862(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var s, aC, b, N, p, j, q, O, aD, aE, aF, aG, P, Q, R, C int32
	var t, aH, aI, aJ, k, D, u, l, S, T, aK, c, aL, v, w, E int32
	var U, F, V, aM, aN, aO, W, X, Y, aP, aQ, Z, G, H, r, aa int32
	var aR, aS, ab, aT, ac, aU, ad, ae, d, e, f, af, n, x, aV, aW int32
	var ag, aX, aY, aZ, I, a0, a1, a2, ah, a3, y, a4, a5, ai, a6, a7 int32
	var a8, a9, ba, J, aj, bb, bc, ak, al, K, am, an, bd, L, be, bf int32
	var bg, bh int32
	var o, ao, ap, aq, bi, ar, z, bj, bk, bl, bm, g, bn, bo, h, as int64
	var bp, bq, A, br, bs, bt, bu, at, bv, bw, i, au, av, aw, B, bx int64
	var by, bz, bA, ax, bB, bC, ay, az, bD, bE, bF, bG, bH, bI, bJ int64
	var bK, bL, aA, aB, bM, bN float64
	_, _, _, _, _ = aO, aQ, aR, aY, a7
	s = 0
	aC = m.G0
	b = aC - 480
	m.G0 = b
	N = -1
	p = s
	j = s
	q = s
	O = s
m:
	if N == 1 {
		d = p
		e = j
		f = q
		af = O
		goto i
	}
	o = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = o
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aD != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = q
	Fn3694(m, 42, 46976)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
o:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.G0 = b + 480
	return
a:
	goto p
b:
	bc = int32(m.ExcTag)
	bJ = int64(m.ExcVals[0])
	m.ExcPending = 0
	if bc == 0 {
		goto q
	}
	m.ExcPending = 1
r:
	return
i:
	if af != 0 {
		goto s
	}
	bl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bm
	n = d + e
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	if x == 0 {
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if aV == 0 {
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(n)+4))
	g = *(*int64)(unsafe.Add(a, uint32(d+aW)))
	if g == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(g) {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = g
	y = x
d:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bw
	if uint32(y) < 2 {
		goto e
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(a4) <= 1 {
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	i = *(*int64)(unsafe.Add(a, uint32(d+a5)+8))
	if i == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(i) {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = i
f:
	av = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aw
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = f
	bx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = B
	bz = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = av
	Fn2469(m, b+272, b+136, b+120, b+104, b+88)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	a7 = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, _consts[15])) = a8 + -1
v:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 32
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(f)
	ax = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(ax+-1) {
		goto w
	}
	aA = *(*float64)(unsafe.Add(a, uint32(l1)))
	aB = float64(0)
	if base.F64_gt(aA, aB)|base.F64_lt(aA, aB) == 1 {
		goto j
	}
	goto a
n:
	aF = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aF == 6 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = q
	Fn3694(m, 42, 47016)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	goto o
x:
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = q
	P = int32(*(*uint8)(unsafe.Add(a, _consts[120])))
	Q = 32
	R = int32(*(*uint16)(unsafe.Add(a, uint32(P<<1)+uint32(_consts[31]))))
	C = P * 12
	t = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[32])))
	aH = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[33])))
	if uint32(aH) <= uint32(t) {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[32]))) = t + R
	aI = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*uint8)(unsafe.Add(a, uint32(aI+int32(uint32(t)>>4)))) = uint8(Q)
	k = t
z:
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = k
	D = 0
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	l = u + k
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = ao
	ap = -2251799813685248
	*(*int64)(unsafe.Add(a, uint32(l))) = ap
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = ao
	*(*uint8)(unsafe.Add(a, uint32(l)+34)) = uint8(D)
	*(*uint8)(unsafe.Add(a, uint32(l)+32)) = uint8(D)
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = ap
	aq = 32
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aq
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(k)
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aq
	bi = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bi
	S = b + 336
	T = b + 200
	aK = m.G0
	c = aK - 48
	m.G0 = c
	aL = *(*int32)(unsafe.Add(a, _consts[1]))
	v = Fn3773(m, D, 2)
	a = m.M
	w = aL + v
	bK = *(*float64)(unsafe.Add(a, uint32(T)))
	*(*float64)(unsafe.Add(a, uint32(w)+24)) = bK
	ar = *(*int64)(unsafe.Add(a, uint32(T)+8))
	*(*uint8)(unsafe.Add(a, uint32(w)+32)) = uint8(ar)
	if uint32(base.I32_wrap_i64(ar)) < 3 {
		goto A
	}
	Fn3723(m, v)
	a = m.M
A:
	E = 2
	*(*uint8)(unsafe.Add(a, uint32(w)+16)) = uint8(E)
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 0
	U = 0
	F = Fn3765(m, U, E)
	a = m.M
	V = *(*int32)(unsafe.Add(a, _consts[123]))
	aM = Fn3772(m, V+E, v)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(aM)
	z = 6
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = z
	bj = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bj
	Fn3771(m, F, U, c+16)
	a = m.M
	aN = Fn3772(m, V+3, v)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(aN)
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = z
	bk = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = bk
	Fn3771(m, F, 1, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(S))) = base.F64_convert_i32_u(F)
	m.G0 = c + 48
	aO = 0
	W = *(*int32)(unsafe.Add(a, _consts[15]))
	X = W + 1
	*(*int32)(unsafe.Add(a, _consts[15])) = X
	bL = *(*float64)(unsafe.Add(a, uint32(b)+336))
	Y = base.I32_trunc_sat_f64_u(bL)
	aP = *(*int32)(unsafe.Add(a, _consts[16]))
	if W < aP {
		ac = X
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = k
	aQ = 0
	Z = *(*int32)(unsafe.Add(a, _consts[15]))
	G = *(*int32)(unsafe.Add(a, _consts[16]))
	if Z <= G {
		aa = G
		goto B
	}
	H = G
C:
	if H != 0 {
		goto D
	}
	r = 8
E:
	if r < Z {
		H = r
		goto C
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = r
	aa = r
B:
	aR = 0
	aS = *(*int32)(unsafe.Add(a, _consts[17]))
	ab = Fn1423(m, aS, aa*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[17])) = ab
	if ab != 0 {
		goto F
	}
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	aJ = Fn3696(m, R, Q)
	a = m.M
	k = aJ
	goto z
k:
	aU = *(*int32)(unsafe.Add(a, _consts[17]))
	ad = aU + ac*164 + -164
	ae = b + 220
	if ae == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ae
	d = u
	e = Y
	f = k
	af = 0
	goto i
F:
	aT = *(*int32)(unsafe.Add(a, _consts[15]))
	ac = aT
	goto k
D:
	r = H << 1
	goto E
G:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	at = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = at
	y = x
	goto d
s:
	aY = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, _consts[15])) = aZ + -1
	bn = *(*int64)(unsafe.Add(a, _consts[18]))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bn
	bo = *(*int64)(unsafe.Add(a, _consts[19]))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bo
	I = d + e
	a0 = *(*int32)(unsafe.Add(a, uint32(I)))
	if uint32(a0) < 2 {
		goto g
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if uint32(a1) <= 1 {
		goto g
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	h = *(*int64)(unsafe.Add(a, uint32(d+a2)+8))
	if h == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(h) {
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = h
h:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bq
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = f
	br = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = A
	bt = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bu
	Fn2464(m, b+224, b+184, b+168, b+152)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	goto v
t:
	if g&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+472)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+468)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+476)) = f
		ag = b + 320
		*(*int64)(unsafe.Add(a, uint32(ag)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ag))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		aX = *(*int32)(unsafe.Add(a, uint32(n)))
		y = aX
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	y = x
	goto d
g:
	as = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = as
	goto h
H:
	if h&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+472)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+468)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+476)) = f
		ah = b + 256
		*(*int64)(unsafe.Add(a, uint32(ah)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ah))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto h
e:
	au = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = au
	goto f
u:
	if i&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+472)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+468)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+476)) = f
		ai = b + 304
		*(*int64)(unsafe.Add(a, uint32(ai)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ai))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto f
j:
	bM = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(bM) == 73768 {
		goto a
	}
	ay = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ay
	az = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = f
	bD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ay
	Fn1777(m, b+448, b+56, b+40, 132808088)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+456))
	if J&-129 == 67 {
		goto a
	}
	if J < 6 {
		goto a
	}
	bN = *(*float64)(unsafe.Add(a, uint32(b)+448))
	aj = 0
	if base.B2i32(J != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bN) != aj) == aj {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = f
	bF = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bI
	Fn1786(m, b+416, b+24, b+8)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
	goto a
w:
	if ax == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = f
	bB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bC
	a9 = Fn3680(m, b+72)
	a = m.M
	if a9 == 0 {
		goto a
	}
	goto j
q:
	ak = int32(bJ)
	m.G0 = b
	al = *(*int32)(unsafe.Add(a, uint32(ak+4)))
	K = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = b + 220
	an = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if an == 0 {
		goto l
	}
	if am == 0 {
		goto l
	}
	bd = *(*int32)(unsafe.Add(a, uint32(K)))
	if bd == am {
		goto I
	}
	L = 0
J:
	if L != 0 {
		be = *(*int32)(unsafe.Add(a, uint32(b)+476))
		bf = *(*int32)(unsafe.Add(a, uint32(b)+472))
		bg = *(*int32)(unsafe.Add(a, uint32(b)+468))
		N = L
		p = bf
		j = bg
		q = be
		O = al
		goto m
	}
	Fn21(m, K, al)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	L = an
	goto J
}
func Fn1878(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, v, o, w, x, Z, aa, ab, d, ac, ad, ae, af, y, z, ag int64
	var ah, p, A, B, ai, aj, ak, e, al, am, an, ao, C, ap, D, aq int64
	var ar, E, as, at, au, av, aw, ax, ay, az, aA, F, aB, aC, h, G int64
	var aD, aE, aF, aG, aH, aI, aJ, q, c, aK, r, H, I, aL, aM, aN int64
	var f, aO, aP, aQ, aR, J, K, aS, aT, aU, aV, aW, aX, L, aY, aZ int64
	var a0, b, N, a1, O, a2, a3, a4, P, a5, a6, a7, a8, a9, ba, Q int32
	var bb, bc, bd, R, be, bf, bg, S, bh, bi, T, bj, bk int32
	var s, bl, i, t, bm, j, U, V, bn, k, bo, bp, W, u, bq, l float64
	var n, X, Y float64
	g = 0
	a0 = m.G0
	b = a0 - 496
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = g
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	N = base.I32_wrap_i64(v)
	if N != 33 {
		goto q
	}
	s = *(*float64)(unsafe.Add(a, uint32(l2)))
	o = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(o) != 7 {
		d = o
		i = s
		goto e
	}
	if base.I32_trunc_sat_f64_u(s) == 0 {
		d = o
		i = s
		goto e
	}
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = w
	x = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = x
	Z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	Fn1765(m, b+464, b+64, b+48)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	bl = *(*float64)(unsafe.Add(a, uint32(b)+464))
	ab = *(*int64)(unsafe.Add(a, uint32(b)+472))
	d = ab
	i = bl
e:
	O = base.I32_wrap_i64(d)
	if O != 5 {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = i
f:
	y = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = z
	ag = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ah
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	Fn1879(m, l0, b+16, b)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
b:
	m.G0 = b + 496
	return
q:
	if 11 < uint32(N+-80) {
		goto g
	}
	t = *(*float64)(unsafe.Add(a, uint32(l2)))
	p = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(p) != 7 {
		j = t
		e = p
		goto h
	}
	if base.I32_trunc_sat_f64_u(t) == 0 {
		j = t
		e = p
		goto h
	}
	A = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = A
	B = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = B
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = A
	Fn1765(m, b+464, b+368, b+352)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	bm = *(*float64)(unsafe.Add(a, uint32(b)+464))
	ak = *(*int64)(unsafe.Add(a, uint32(b)+472))
	j = bm
	e = ak
h:
	P = base.I32_wrap_i64(e)
	if P != 5 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = j
i:
	C = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = C
	ap = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ap
	if C&4294967167 == 67 {
		goto t
	}
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = D
u:
	E = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = E
	as = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = as
	if base.I32_wrap_i64(E) != 1 {
		goto g
	}
	at = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aw
	Fn1692(m, l0, b+96, b+80)
	a = m.M
	a7 = m.ExcPending
	if a7 == 0 {
		goto b
	}
a:
	return
r:
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = i
	if O&-129 == 67 {
		ac = *(*int64)(unsafe.Add(a, uint32(b)+488))
		*(*int64)(unsafe.Add(a, uint32(b)+472)) = ac
		ad = *(*int64)(unsafe.Add(a, uint32(b)+480))
		*(*int64)(unsafe.Add(a, uint32(b)+464)) = ad
		goto f
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = af
	Fn1506(m, b+464, b+32)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto f
g:
	ax = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aA
	Fn1791(m, b+400, b+304, b+288)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if 1 < uint64(F+-1) {
		goto v
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+400))
	V = float64(0)
	if base.F64_gt(U, V)|base.F64_lt(U, V) == 1 {
		goto j
	}
k:
	bn = *(*float64)(unsafe.Add(a, uint32(l1)))
	ba = *(*int32)(unsafe.Add(a, _consts[1]))
	h = v
	k = bn
c:
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = G
	aD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aD
	Q = base.I32_wrap_i64(G)
	if Q == 7 {
		goto l
	}
	if Q != 33 {
		goto w
	}
	aE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aF
	Fn1769(m, b+464, b+256)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+472))
	bo = *(*float64)(unsafe.Add(a, uint32(b)+464))
	q = aG
	W = bo
x:
	if base.I32_wrap_i64(q) == 0 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = W
y:
	c = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = c
	aK = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l1))) = aK
	if base.I32_wrap_i64(c) != 33 {
		goto z
	}
	u = *(*float64)(unsafe.Add(a, uint32(l2)))
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(r) != 7 {
		f = r
		l = u
		goto n
	}
	if base.I32_trunc_sat_f64_u(u) == 0 {
		f = r
		l = u
		goto n
	}
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = H
	I = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = I
	aL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = H
	Fn1765(m, b+464, b+176, b+160)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bq = *(*float64)(unsafe.Add(a, uint32(b)+464))
	aN = *(*int64)(unsafe.Add(a, uint32(b)+472))
	f = aN
	l = bq
n:
	S = base.I32_wrap_i64(f)
	if S != 5 {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = l
o:
	J = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = K
	aS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = J
	Fn1879(m, l0, b+128, b+112)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto b
s:
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = j
	if P&-129 == 67 {
		al = *(*int64)(unsafe.Add(a, uint32(b)+488))
		*(*int64)(unsafe.Add(a, uint32(b)+472)) = al
		am = *(*int64)(unsafe.Add(a, uint32(b)+480))
		*(*int64)(unsafe.Add(a, uint32(b)+464)) = am
		goto i
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ao
	Fn1506(m, b+464, b+336)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto i
t:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ar
	Fn1992(m, b+480, b+320)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto u
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
v:
	if F == 0 {
		goto k
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aC
	a9 = Fn3680(m, b+272)
	a = m.M
	if a9 == 0 {
		goto k
	}
	goto j
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
B:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
m:
	Fn1880(m, b+480, base.I32_wrap_i64(h))
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto y
l:
	bp = *(*float64)(unsafe.Add(a, uint32(b)+480))
	R = ba + base.I32_trunc_sat_f64_u(bp)
	aJ = int64(*(*uint8)(unsafe.Add(a, uint32(R)+5)))
	be = *(*int32)(unsafe.Add(a, uint32(R)+8))
	q = aJ
	W = base.F64_convert_i32_s(be)
	goto x
w:
	aH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aI
	Fn1767(m, b+480, b+240)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if bd != 7 {
		goto m
	}
	goto l
z:
	if c == 0 {
		goto d
	}
	n = *(*float64)(unsafe.Add(a, uint32(l1)))
	T = base.I32_trunc_sat_f64_u(n)
	if T == base.I32_trunc_sat_f64_u(k) {
		goto d
	}
	if base.B2i32(c == 7)&base.B2i32(T == 0) != 0 {
		goto d
	}
	aU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aX
	Fn1791(m, b+384, b+224, b+208)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if 1 < uint64(L+-1) {
		goto C
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+384))
	Y = float64(0)
	if base.F64_gt(X, Y)|base.F64_lt(X, Y) != 1 {
		h = c
		k = n
		goto c
	}
p:
	goto B
A:
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = l
	if S&-129 == 67 {
		aO = *(*int64)(unsafe.Add(a, uint32(b)+488))
		*(*int64)(unsafe.Add(a, uint32(b)+472)) = aO
		aP = *(*int64)(unsafe.Add(a, uint32(b)+480))
		*(*int64)(unsafe.Add(a, uint32(b)+464)) = aP
		goto o
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aR
	Fn1506(m, b+464, b+144)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto o
C:
	if L == 0 {
		h = c
		k = n
		goto c
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aZ
	bk = Fn3680(m, b+192)
	a = m.M
	if bk == 0 {
		h = c
		k = n
		goto c
	}
	goto p
	goto p
}
func Fn1929(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, aj, ak, al, am, an, A, f, B, ao, ap, aq, ar, as, at, r int64
	var l, au, av, aw, ax, ay, az, C, D, E, F, aA, aB, G, H, aC int64
	var aD, I, J, aE, aF, aG, aH, aI, K, aJ, aK, aL, aM, aN, aO, aP int64
	var aQ, aR, aS, aT, aU, aV, L, aW, aX, aY, N, aZ, a0, a1, a2, a3 int64
	var a4, b, a5, n, d, e, j, a6, a7, O, P, Q, a8, g, a9, ba int32
	var R, S, s, o, bb, bc, bd, T, U, h, V, W, X, Y, be, Z int32
	var aa, bf, ab, ac, bg, bh, bi, ad, bj, bk, t, bl, bm, bn, u, bo int32
	var bp, ae, bq, br, bs, p, v, w, x, af, ag, bt, bu, y, z, bv int32
	var bw, bx, by, bz, bA, bB, bC, bD, bE, bF int32
	var bG, bH, i, bI, q, k, bJ, ah, ai float64
	c = 0
	a4 = m.G0
	b = a4 - 560
	m.G0 = b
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
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if a5 != 72 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	bG = *(*float64)(unsafe.Add(a, uint32(l1)))
	d = base.I32_trunc_sat_f64_u(bG)
	e = n + d
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	if j < 1 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(d)
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if a6 < j {
		goto c
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ak
	Fn1772(m, b+544, b+352)
	a = m.M
	bH = *(*float64)(unsafe.Add(a, uint32(b)+544))
	if base.F64_ne(bH, float64(0)) != 0 {
		goto m
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = am
	Fn1793(m, b+544, b+336)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	i = *(*float64)(unsafe.Add(a, uint32(b)+544))
	if base.F64_gt(i, float64(-2.147483649e+09)) == 0 {
		goto f
	}
	if base.F64_lt(i, float64(2.147483648e+09)) == 0 {
		goto f
	}
	Q = base.I32_trunc_sat_f64_s(i)
n:
	a8 = *(*int32)(unsafe.Add(a, uint32(e)))
	g = 0
o:
	if uint32(g) < uint32(a8) {
		goto p
	}
	o = 0
e:
	if o&Q == 0 {
		goto c
	}
m:
	bb = *(*int32)(unsafe.Add(a, uint32(e)))
	if bb == 0 {
		goto q
	}
	bc = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bc != 0 {
		goto r
	}
q:
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = A
d:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ap
	U = Fn3770(m, d, j)
	a = m.M
	h = j + -1
	V = h << 3
	if V == 0 {
		goto s
	}
	W = 2147483647
	if uint32(U) < uint32(W) {
		goto t
	}
	X = W
u:
	Y = n + X
	base.MemoryCopy(m, Y, Y+8, V)
s:
	if d == 0 {
		goto b
	}
	be = 0
	Z = *(*int32)(unsafe.Add(a, _consts[124]))
	if Z == be {
		goto b
	}
	aa = int32(uint32(d) >> 4)
	if uint32(d) < uint32(Z) {
		goto v
	}
	bf = *(*int32)(unsafe.Add(a, _consts[125]))
	ab = int32(uint32(d) >> 5)
	ac = bf + ab&134217472 + ab&224
	aq = *(*int64)(unsafe.Add(a, uint32(ac)))
	ar = *(*int64)(unsafe.Add(a, uint32(ac)+16))
	if aq&(int64(1)<<(uint(base.I64_extend_i32_u(aa))%64))&(ar^-1) == 0 {
		goto w
	}
v:
	bg = *(*int32)(unsafe.Add(a, _consts[126]))
	bh = 1
	*(*uint8)(unsafe.Add(a, uint32(bg+int32(uint32(d)>>9)))) = uint8(bh)
w:
	bi = *(*int32)(unsafe.Add(a, _consts[34]))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(bi+aa))))
	if ad == 72 {
		goto b
	}
	if ad == 246 {
		goto b
	}
	bj = 72
	bk = *(*int32)(unsafe.Add(a, _consts[127]))
	t = int32(uint32(d) >> 13)
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(bk+t))))
	switch bl + -1 {
	case 0:
		goto x
	case 1:
		goto y
	default:
	}
b:
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	v = p + d
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(w) <= uint32(h) {
		y = p
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if uint32(x) <= uint32(h) {
		y = p
		goto g
	}
	if uint32(w) < uint32(x) {
		goto z
	}
	af = x
A:
	ag = (af - h) << 3
	if ag == 0 {
		goto B
	}
	bt = *(*int32)(unsafe.Add(a, uint32(v)+4))
	base.MemoryFill(m, p+bt+h<<3, int32(0), ag)
B:
	bu = *(*int32)(unsafe.Add(a, _consts[1]))
	y = bu
g:
	*(*int32)(unsafe.Add(a, uint32(y+d))) = h
	as = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(l0))) = at
h:
	m.G0 = b + 560
	return
i:
	Fn3694(m, 42, 4816)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	r = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if r == 0 {
		goto i
	}
	if r != 7 {
		goto C
	}
	bI = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(bI) == 0 {
		goto i
	}
C:
	z = base.I32_wrap_i64(r)
	if uint32(z+-1) < 2 {
		goto j
	}
	if z == 195 {
		goto j
	}
	if z != 67 {
		goto D
	}
j:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = l
	au = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ax
	Fn1909(m, b+400, b+320, b+304, b+288)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
E:
	C = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = D
	Fn1760(m, b+544, b+272)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	q = *(*float64)(unsafe.Add(a, uint32(b)+544))
	if base.F64_ne(q, float64(0)) != 0 {
		goto F
	}
	E = 1
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = E
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = F
	aA = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aB
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	Fn1926(m, b+544, b+16, b)
	a = m.M
	bx = m.ExcPending
	if bx == 0 {
		G = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
		*(*int64)(unsafe.Add(a, uint32(l0))) = G
		goto h
	}
a:
	return
f:
	if base.F64_lt(i, float64(0)) != 0 {
		goto G
	}
	O = 2147483647
H:
	if base.F64_ne(i, i) != 0 {
		goto I
	}
	P = O
J:
	Q = P
	goto n
G:
	O = -2147483648
	goto H
I:
	P = 0
	goto J
K:
	o = R
	goto e
p:
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if !(uint32(g) < uint32(a9)) {
		o = 0
		goto e
	}
	ba = *(*int32)(unsafe.Add(a, uint32(e)+4))
	an = *(*int64)(unsafe.Add(a, uint32(n+ba+g<<3)))
	if base.B2i32(an == 0) != 0 {
		o = 0
		goto e
	}
	R = 1
	S = g + R
	if S < g {
		goto L
	}
	s = S
M:
	if s < j {
		g = s
		goto o
	}
	goto K
L:
	s = 2147483647
	goto M
r:
	bd = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = *(*int64)(unsafe.Add(a, uint32(n+bd)))
	if f == 0 {
		B = 0
		*(*int64)(unsafe.Add(a, uint32(b)+552)) = B
		*(*int64)(unsafe.Add(a, uint32(b)+544)) = B
		goto d
	}
	if !(18444492273895866367 < uint64(f)) {
		*(*int64)(unsafe.Add(a, uint32(b)+552)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+544)) = f
		goto d
	}
	if f&4398046511104 != 0 {
		T = b + 544
		*(*int64)(unsafe.Add(a, uint32(T)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(T))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto d
t:
	X = U
	goto u
k:
	bs = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*uint8)(unsafe.Add(a, uint32(bs+int32(uint32(d)>>4)))) = uint8(bj)
	goto b
y:
	if d&8191 != 0 {
		goto b
	}
	goto k
x:
	bm = 0
	bn = *(*int32)(unsafe.Add(a, _consts[128]))
	u = bn + t*12
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(u)+2)))
	if bo&8 == bm {
		ae = t
		goto N
	}
	bp = *(*int32)(unsafe.Add(a, uint32(u)+8))
	ae = bp
N:
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	br = base.I32_rem_u_s(d-ae<<13, bq)
	if br == 0 {
		goto k
	}
	goto b
z:
	af = w
	goto A
D:
	ay = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = az
	goto E
F:
	H = 1
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = H
	aC = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aD
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = H
	Fn1762(m, b+480, b+256, b+240)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if base.F64_gt(q, float64(1)) == 0 {
		goto O
	}
	k = float64(1)
P:
	J = 1
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = J
	aE = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = J
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = k
	aG = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aG
	Fn1761(m, b+544, b+224, b+208)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_add(k, float64(-1))
	aH = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aI
	bJ = *(*float64)(unsafe.Add(a, uint32(b)+544))
	if base.F64_eq(bJ, float64(0)) != 0 {
		goto Q
	}
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = k
	K = 1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = K
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = K
	aL = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aL
	Fn1762(m, b+416, b+160, b+144)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aR
	Fn1775(m, b+544, b+128, b+112, b+96)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
l:
	ah = base.F64_add(k, float64(1))
	if base.F64_lt(ah, q) != 0 {
		k = ah
		goto P
	}
O:
	ai = base.F64_add(q, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = ai
	L = 1
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = L
	aW = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = L
	aY = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aY
	Fn1537(m, b+544, b+80, b+64)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = ai
	N = 1
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a1
	Fn1926(m, b+544, b+48, b+32)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a3
	goto h
Q:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aV
	Fn1537(m, b+544, b+192, b+176)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto l
	goto l
}
func Fn1932(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, o, l, U, V, W, X, Y, Z, aa, y, ab, z, A, B, ac int64
	var ad, ae, af, ag, C, ah, D, f, ai, aj, ak, al, E, am, an, ao int64
	var ap, aq, ar, as, at, au, av, F, aw, ax, g, ay, az, aA, aB, G int64
	var aC, aD, aE, aF, aG, aH, aI, aJ, H, aK, aL, aM int64
	var aN, b, aO, p, aP, aQ, aR, I, q, h, r, aS, J, aT, K, L int32
	var i, aU, aV, aW, N, aX, O, n, aY, P, j, aZ, a0, a1, Q, a2 int32
	var a3, a4, a5, a6 int32
	var a7, a8, s, a9, ba, R, t, bb, d, u, k, S, e, v, w, x float64
	var T float64
	c = 0
	aN = m.G0
	b = aN - 512
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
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
	aO = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	switch aO {
	case 0:
		goto o
	default:
	case 6:
		goto g
	}
p:
	Fn3694(m, 42, 50776)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if base.F64_lt(w, s) == 0 {
		goto q
	}
	x = w
r:
	H = 1
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = H
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = x
	aK = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b))) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	Fn1537(m, b+496, b+16, b)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	T = base.F64_add(x, float64(1))
	if base.F64_lt(T, s) != 0 {
		x = T
		goto r
	}
q:
	m.G0 = b + 512
	return
g:
	o = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if o == 0 {
		goto i
	}
	if o != 7 {
		goto s
	}
	a8 = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(a8) == 0 {
		goto i
	}
s:
	p = base.I32_wrap_i64(o)
	if uint32(p+-1) < 2 {
		goto j
	}
	if p == 195 {
		goto j
	}
	if p != 67 {
		goto t
	}
j:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = l
	U = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = X
	Fn1909(m, b+368, b+336, b+320, b+304)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
u:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
	y = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = y
	ab = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ab
	Fn1760(m, b+496, b+288)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = z
	s = *(*float64)(unsafe.Add(a, uint32(b)+496))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = s
	A = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = A
	B = 2
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = B
	ac = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = z
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = af
	Fn1933(m, b+496, b+272, b+256, b+240, b+224)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 72
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+496))
	I = base.I32_trunc_sat_f64_u(a9)
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(I)
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	h = q + I
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aS != 72 {
		k = float64(0)
		goto b
	}
	ba = *(*float64)(unsafe.Add(a, uint32(l0)))
	J = base.I32_trunc_sat_f64_u(ba)
	R = base.F64_convert_i32_u(J)
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = R
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = C
	ah = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ah
	Fn1793(m, b+496, b+208)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	t = float64(0)
	bb = *(*float64)(unsafe.Add(a, uint32(b)+496))
	if base.F64_eq(bb, t) != 0 {
		k = t
		goto b
	}
	if r < 1 {
		k = t
		goto b
	}
	d = float64(0)
v:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = R
	D = 1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = d
	K = base.F64_gt(d, float64(-1)) & base.F64_lt(d, float64(4.294967296e+09))
	if K != 1 {
		goto w
	}
	i = base.I32_trunc_sat_f64_u(d)
x:
	if 2147483646 < uint32(i) {
		goto k
	}
	if base.F64_ne(d, base.F64_convert_i32_u(i)) != 0 {
		goto k
	}
	aU = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(aU) <= uint32(i) {
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(aV) <= uint32(i) {
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(h)+4))
	f = *(*int64)(unsafe.Add(a, uint32(q+aW+i<<3)))
	if f == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(f) {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = f
d:
	am = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = an
z:
	if K == 0 {
		goto A
	}
	n = base.I32_trunc_sat_f64_u(d)
B:
	if 2147483646 < uint32(n) {
		goto l
	}
	if base.F64_ne(d, base.F64_convert_i32_u(n)) != 0 {
		goto l
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ap
	Fn3771(m, J, n, b+112)
	a = m.M
C:
	u = base.F64_add(d, float64(1))
	if base.F64_lt(u, base.F64_convert_i32_s(r)) != 0 {
		d = u
		goto v
	}
	k = u
b:
	S = base.F64_convert_i32_s(r)
	if base.F64_lt(k, S) == 0 {
		w = k
		goto h
	}
	e = k
D:
	F = 1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = e
	aw = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ax
	if base.F64_gt(e, float64(-1)) == 0 {
		goto m
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto m
	}
	j = base.I32_trunc_sat_f64_u(e)
E:
	if 2147483646 < uint32(j) {
		goto n
	}
	if base.F64_ne(e, base.F64_convert_i32_u(j)) != 0 {
		goto n
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(aZ) <= uint32(j) {
		goto e
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(a0) <= uint32(j) {
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	g = *(*int64)(unsafe.Add(a, uint32(q+a1+j<<3)))
	if g == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(g) {
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = g
f:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aD
G:
	aE = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aJ
	Fn1775(m, b+496, b+64, b+48, b+32)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	v = base.F64_add(e, float64(1))
	if base.F64_lt(v, S) != 0 {
		e = v
		goto D
	}
	w = v
	goto h
o:
	a7 = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(a7) != 0 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = 6
	*(*int64)(unsafe.Add(a, uint32(l2))) = 4679919511023910912
	goto g
i:
	Fn3694(m, 42, 4816)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = Z
	goto u
a:
	return
w:
	if base.F64_gt(d, float64(0)) != 0 {
		goto H
	}
	L = 0
I:
	i = L
	goto x
H:
	L = -1
	goto I
c:
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = E
	goto d
k:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = al
	Fn1759(m, b+384, b+192, b+176)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto z
y:
	if f&4398046511104 != 0 {
		N = b + 496
		*(*int64)(unsafe.Add(a, uint32(N)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(N))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto d
A:
	if base.F64_gt(d, float64(0)) != 0 {
		goto J
	}
	O = 0
K:
	n = O
	goto B
J:
	O = -1
	goto K
l:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = av
	Fn1764(m, b+496, b+160, b+144, b+128)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto C
m:
	if base.F64_gt(e, float64(0)) != 0 {
		goto L
	}
	P = 0
M:
	j = P
	goto E
L:
	P = -1
	goto M
e:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = G
	goto f
n:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aB
	Fn1759(m, b+400, b+96, b+80)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto G
F:
	if g&4398046511104 != 0 {
		Q = b + 496
		*(*int64)(unsafe.Add(a, uint32(Q)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(Q))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto f
}
func Fn1937(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, av, aw, ax, ay, az, aA, aB, u, o, aC, aD, aE, aF, aG, aH int64
	var I, J, aI, K, aJ, aK, aL, L, aM, aN, aO, aP, aQ, aR, aS, aT int64
	var aU, aV, aW, aX, aY, f, N, O, P, Q, aZ, a0, a1, R, a2, a3 int64
	var a4 int64
	var a5, b, h, S, p, e, a6, c, l, i, a7, a8, T, U, V, a9 int32
	var j, ba, bb, W, X, v, n, g, Y, Z, aa, w, ab, x, ac, ad int32
	var bc, bd, ae, af, be, ag, ah, bf, bg, bh, ai, bi, bj, y, bk, bl int32
	var bm, z, bn, bo, aj, bp, bq, br, q, A, B, C, ak, al, bs, bt int32
	var D, E, bu, bv, bw, bx, by, bz, am, an, r, F, bA, bB, bC, ao int32
	var bD, ap, bE, bF, bG, bH int32
	var bI, bJ, bK, k, bL, s, aq, ar, as, G, t, bM, H, at, au float64
	d = 0
	a5 = m.G0
	b = a5 - 464
	m.G0 = b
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
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	bI = *(*float64)(unsafe.Add(a, uint32(l2)))
	S = base.I32_trunc_sat_f64_u(bI)
	p = h + S
	e = *(*int32)(unsafe.Add(a, uint32(p)))
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if a6 != 72 {
		goto c
	}
	bJ = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = base.I32_trunc_sat_f64_u(bJ)
	l = h + c
	i = *(*int32)(unsafe.Add(a, uint32(l)))
	if i < 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(c)
	a7 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if a7 < i {
		goto c
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aw
	Fn1772(m, b+448, b+304)
	a = m.M
	bK = *(*float64)(unsafe.Add(a, uint32(b)+448))
	if base.F64_ne(bK, float64(0)) != 0 {
		goto l
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ay
	Fn1793(m, b+448, b+288)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	k = *(*float64)(unsafe.Add(a, uint32(b)+448))
	if base.F64_gt(k, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto g
	}
	V = base.I32_trunc_sat_f64_s(k)
m:
	if i != 0 {
		goto n
	}
	n = 1
d:
	if n&V == 0 {
		goto c
	}
l:
	g = i + e
	if e < 1 {
		goto b
	}
	Y = Fn3770(m, c, g)
	a = m.M
	Z = 2147483647
	if uint32(Y) < uint32(Z) {
		goto o
	}
	aa = Z
p:
	w = h + aa
	ab = 3
	x = e << (uint(ab) % 32)
	ac = i << (uint(ab) % 32)
	if ac == 0 {
		goto q
	}
	base.MemoryCopy(m, w+x, w, ac)
q:
	ad = 0
	bc = Fn3770(m, S, ad)
	a = m.M
	if x == ad {
		goto r
	}
	base.MemoryCopy(m, w, h+bc, x)
r:
	if c == 0 {
		goto b
	}
	bd = 0
	ae = *(*int32)(unsafe.Add(a, _consts[124]))
	if ae == bd {
		goto b
	}
	af = int32(uint32(c) >> 4)
	if uint32(c) < uint32(ae) {
		goto s
	}
	be = *(*int32)(unsafe.Add(a, _consts[125]))
	ag = int32(uint32(c) >> 5)
	ah = be + ag&134217472 + ag&224
	aA = *(*int64)(unsafe.Add(a, uint32(ah)))
	aB = *(*int64)(unsafe.Add(a, uint32(ah)+16))
	if aA&(int64(1)<<(uint(base.I64_extend_i32_u(af))%64))&(aB^-1) == 0 {
		goto t
	}
s:
	bf = *(*int32)(unsafe.Add(a, _consts[126]))
	bg = 1
	*(*uint8)(unsafe.Add(a, uint32(bf+int32(uint32(c)>>9)))) = uint8(bg)
t:
	bh = *(*int32)(unsafe.Add(a, _consts[34]))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(bh+af))))
	if ai == 72 {
		goto b
	}
	if ai == 246 {
		goto b
	}
	bi = 72
	bj = *(*int32)(unsafe.Add(a, _consts[127]))
	y = int32(uint32(c) >> 13)
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(bj+y))))
	switch bk + -1 {
	case 0:
		goto u
	case 1:
		goto v
	default:
	}
b:
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	A = q + c
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if uint32(B) <= uint32(g) {
		D = q
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if uint32(C) <= uint32(g) {
		D = q
		goto h
	}
	if uint32(B) < uint32(C) {
		goto w
	}
	ak = C
x:
	al = (ak - g) << 3
	if al == 0 {
		goto y
	}
	bs = *(*int32)(unsafe.Add(a, uint32(A)+4))
	base.MemoryFill(m, q+bs+g<<3, int32(0), al)
y:
	bt = *(*int32)(unsafe.Add(a, _consts[1]))
	D = bt
h:
	*(*int32)(unsafe.Add(a, uint32(D+c))) = g
	au = base.F64_convert_i32_s(g)
z:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = au
	m.G0 = b + 464
	return
i:
	Fn3694(m, 42, 4816)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn3694(m, 42, 52632)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn3694(m, 45, 52680)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	u = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if u == 0 {
		goto i
	}
	if u != 7 {
		goto C
	}
	bL = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(bL) == 0 {
		goto i
	}
C:
	E = base.I32_wrap_i64(u)
	if uint32(E+-1) < 2 {
		goto j
	}
	if E == 195 {
		goto j
	}
	if E != 67 {
		goto D
	}
j:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = o
	aC = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aF
	Fn1909(m, b+336, b+272, b+256, b+240)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
E:
	I = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = J
	Fn1760(m, b+448, b+224)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	s = *(*float64)(unsafe.Add(a, uint32(b)+448))
	if e < 1 {
		goto F
	}
	aq = base.F64_convert_i32_u(e)
	ar = base.F64_add(s, aq)
	if base.F64_gt(ar, float64(9.007199254740991e+15)) != 0 {
		goto A
	}
	if base.F64_gt(ar, float64(4.294967295e+09)) == 0 {
		goto G
	}
	aI = int64(*(*uint32)(unsafe.Add(a, uint32(b)+424)))
	if aI == 72 {
		goto B
	}
G:
	as = float64(0)
	if base.F64_gt(s, as) == 0 {
		goto H
	}
	G = s
I:
	t = base.F64_add(G, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = t
	K = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = K
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = K
	aL = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aL
	Fn1761(m, b+448, b+208, b+192)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_add(base.F64_add(G, aq), float64(-1))
	bM = *(*float64)(unsafe.Add(a, uint32(b)+448))
	if base.F64_eq(bM, float64(0)) != 0 {
		goto J
	}
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = t
	L = 1
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = L
	aM = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = L
	aO = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aO
	Fn1762(m, b+352, b+144, b+128)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aU
	Fn1775(m, b+448, b+112, b+96, b+80)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
K:
	if base.F64_gt(t, float64(0)) != 0 {
		G = t
		goto I
	}
H:
	am = 1
	if am < e {
		goto L
	}
	an = am
M:
	r = 0
	F = h
	H = as
N:
	bA = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(bA) <= uint32(r) {
		goto e
	}
	bB = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(bB) <= uint32(r) {
		goto e
	}
	bC = *(*int32)(unsafe.Add(a, uint32(p)+4))
	f = *(*int64)(unsafe.Add(a, uint32(F+bC)))
	if f == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(f) {
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = f
f:
	O = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = P
	Q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = Q
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = O
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = H
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a1
	Fn1775(m, b+448, b+64, b+48, b+32)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	ap = r + 1
	if an != ap {
		r = ap
		F = F + 8
		H = base.F64_add(H, float64(1))
		goto N
	}
F:
	at = base.F64_add(s, base.F64_convert_i32_s(e))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = at
	R = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = R
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = R
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b))) = a4
	Fn1926(m, b+448, b+16, b)
	a = m.M
	bE = m.ExcPending
	if bE == 0 {
		au = at
		goto z
	}
a:
	return
g:
	if base.F64_lt(k, float64(0)) != 0 {
		goto P
	}
	T = 2147483647
Q:
	if base.F64_ne(k, k) != 0 {
		goto R
	}
	U = T
S:
	V = U
	goto m
P:
	T = -2147483648
	goto Q
R:
	U = 0
	goto S
n:
	a9 = *(*int32)(unsafe.Add(a, uint32(l)))
	j = 0
T:
	if uint32(j) < uint32(a9) {
		goto U
	}
	n = 0
	goto d
V:
	n = W
	goto d
U:
	ba = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if !(uint32(j) < uint32(ba)) {
		n = 0
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l)+4))
	az = *(*int64)(unsafe.Add(a, uint32(h+bb+j<<3)))
	if base.B2i32(az == 0) != 0 {
		n = 0
		goto d
	}
	W = 1
	X = j + W
	if X < j {
		goto W
	}
	v = X
X:
	if v < i {
		j = v
		goto T
	}
	goto V
W:
	v = 2147483647
	goto X
o:
	aa = Y
	goto p
k:
	br = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*uint8)(unsafe.Add(a, uint32(br+int32(uint32(c)>>4)))) = uint8(bi)
	goto b
v:
	if c&8191 != 0 {
		goto b
	}
	goto k
u:
	bl = 0
	bm = *(*int32)(unsafe.Add(a, _consts[128]))
	z = bm + y*12
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(z)+2)))
	if bn&8 == bl {
		aj = y
		goto Y
	}
	bo = *(*int32)(unsafe.Add(a, uint32(z)+8))
	aj = bo
Y:
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	bq = base.I32_rem_u_s(c-aj<<13, bp)
	if bq == 0 {
		goto k
	}
	goto b
w:
	ak = B
	goto x
D:
	aG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aH
	goto E
J:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aY
	Fn1537(m, b+448, b+176, b+160)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto K
L:
	an = e
	goto M
e:
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = N
	goto f
O:
	if f&4398046511104 != 0 {
		ao = b + 448
		*(*int64)(unsafe.Add(a, uint32(ao)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ao))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto f
}
func Fn1983(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var a3, b, e, c, f, s, a4, B, k, T, U, V, W, t, X, a5 int32
	var a6, Y, Z, l, C, a7, aa, a8, ab, ac, a9, ad, u, ba, D, E int32
	var v, ae, af, bb, w, F, x, bc, ag, n, ah, ai, bd, aj, ak, be int32
	var al, G, bf, bg, am, H, an, ao, o, ap, bh, bi, I, J, K, bj int32
	var aq, bk, i, bl, ar, as, at, bm, bn, bo, y, L, bp, bq, au, av int32
	var aw, ax, ay, az, z, br, N, O, bs, aA, aB, bt, A, aC, bu, aD int32
	var aE, bv, aF, d, bw, P, aG, bx, p, aH, by, aI, bz, aJ, aK, aL int32
	var bA, aM, aN, bB, aO, aP, bC, bD, bE, aQ, bF, bG, Q, bH, bI, bJ int32
	var R, bK, bL, aR, bM, bN, bO, bP, bQ int32
	var aS, g, aT, bR, bS, bT, bU, aU, aV, bV, bW, aW, bX, bY, bZ, b0 int64
	var S, b1, b2, b3, b4, q, aX, b5, aY, b6, b7, b8, b9, ca, cb, cc int64
	var cd, ce, cf, cg, ch int64
	var aZ, h, ci, r, j, a0, a1, cj, a2 float64
	a3 = m.G0
	b = a3 - 288
	m.G0 = b
	aS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if base.I32_wrap_i64(aS) != 7 {
		goto d
	}
	aZ = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = base.I32_trunc_sat_f64_u(aZ)
	if e == 0 {
		goto d
	}
	g = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	h = *(*float64)(unsafe.Add(a, uint32(l2)))
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	f = c + e
	s = int32(*(*uint16)(unsafe.Add(a, uint32(f)+6)))
	if s != 0 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aS
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = aZ
	a4 = *(*int32)(unsafe.Add(a, uint32(f)))
	B = a4 * 20
	k = *(*int32)(unsafe.Add(a, uint32(f)+12))
	T = B + k
	if base.I32_wrap_i64(g) != 5 {
		goto m
	}
	if B < 1 {
		goto e
	}
	U = base.I32_trunc_sat_f64_u(h)
	V = 2147483647
	if uint32(U) < uint32(V) {
		goto n
	}
	W = V
o:
	t = k
p:
	X = c + t
	a5 = *(*int32)(unsafe.Add(a, uint32(X+4)))
	if a5 != W {
		goto q
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(X+18))))
	if a6&255 == 5 {
		i = t
		goto c
	}
q:
	Y = t + 20
	if Y < T {
		t = Y
		goto p
	}
e:
	d = 0
a:
	if d == 0 {
		goto d
	}
	bw = *(*int32)(unsafe.Add(a, _consts[129]))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(f)+6)))
	if P != 0 {
		goto r
	}
	aG = f + 12
s:
	bx = *(*int32)(unsafe.Add(a, uint32(aG)))
	p = d + -1
	if P != 0 {
		goto t
	}
	aH = 20
u:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(c+bx+p*aH+16))))
	if by&9 != 8 {
		goto d
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b0
	Fn1533(m, b+272, b)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(f)+12))
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	a0 = *(*float64)(unsafe.Add(a, uint32(l4)))
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(f)+6)))
	if bz != 0 {
		goto v
	}
	aJ = c + aI + p*20
	*(*uint8)(unsafe.Add(a, uint32(aJ)+17)) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(aJ)+8)) = a0
w:
	if uint32(base.I32_wrap_i64(S)) < 3 {
		goto b
	}
	bA = 0
	aM = *(*int32)(unsafe.Add(a, _consts[124]))
	if aM == bA {
		goto b
	}
	aN = int32(uint32(e) >> 4)
	if uint32(e) < uint32(aM) {
		goto x
	}
	bB = *(*int32)(unsafe.Add(a, _consts[125]))
	aO = int32(uint32(e) >> 5)
	aP = bB + aO&134217472 + aO&224
	b1 = *(*int64)(unsafe.Add(a, uint32(aP)))
	b2 = *(*int64)(unsafe.Add(a, uint32(aP)+16))
	if b1&(int64(1)<<(uint(base.I64_extend_i32_u(aN))%64))&(b2^-1) == 0 {
		goto y
	}
x:
	bC = *(*int32)(unsafe.Add(a, _consts[126]))
	bD = 1
	*(*uint8)(unsafe.Add(a, uint32(bC+int32(uint32(e)>>9)))) = uint8(bD)
y:
	bE = *(*int32)(unsafe.Add(a, _consts[34]))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(bE+aN))))
	if aQ == 7 {
		goto b
	}
	if aQ == 246 {
		goto b
	}
	bF = 7
	bG = *(*int32)(unsafe.Add(a, _consts[127]))
	Q = int32(uint32(e) >> 13)
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(bG+Q))))
	switch bH + -1 {
	case 0:
		goto z
	case 1:
		goto A
	default:
	}
b:
	b3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b4
f:
	m.G0 = b + 288
	return
d:
	a1 = *(*float64)(unsafe.Add(a, uint32(l4)))
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if base.I32_wrap_i64(q) != 58 {
		aY = q
		a2 = a1
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = q
	aX = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aX
	Fn3784(m, b+272, b+112)
	a = m.M
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+280))
	cj = *(*float64)(unsafe.Add(a, uint32(b)+272))
	aY = b5
	a2 = cj
B:
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = aY
	*(*float64)(unsafe.Add(a, uint32(l4))) = a2
	if l5 == 0 {
		goto C
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cb
	Fn1780(m, l0, b+96, b+80, b+64, l3)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto D
	}
	goto f
l:
	if base.I32_wrap_i64(g) != 5 {
		goto E
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if at != 0 {
		goto F
	}
	d = 0
	goto a
c:
	if i != 0 {
		goto G
	}
	d = 0
	goto a
m:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if Z&8 != 0 {
		goto H
	}
	if B < 1 {
		goto e
	}
	l = k
I:
	C = c + l
	a7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if a7 != l3 {
		goto J
	}
	aa = *(*int32)(unsafe.Add(a, uint32(C+4)))
	if aa == base.I32_trunc_sat_f64_u(h) {
		i = l
		goto c
	}
	aT = int64(*(*uint8)(unsafe.Add(a, uint32(C+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_s(aa)
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aT
	bR = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bS
	a8 = Fn3787(m, b+144, b+128)
	a = m.M
	if a8 != 0 {
		i = l
		goto c
	}
J:
	ab = l + 20
	if ab < T {
		l = ab
		goto I
	}
	goto e
n:
	W = U
	goto o
H:
	if Z&32 == 0 {
		goto K
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bU
	ac = b + 272
	a9 = 0
	ad = *(*int32)(unsafe.Add(a, _consts[1]))
	ci = *(*float64)(unsafe.Add(a, uint32(b+192)))
	u = ad + base.I32_trunc_sat_f64_u(ci)
	ba = *(*int32)(unsafe.Add(a, uint32(u)+12))
	D = ad + ba
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D)+19)))
	v = E & 31
	ae = *(*int32)(unsafe.Add(a, uint32(u)))
	af = int32(1) << (uint(E) % 32)
	if af < 16 {
		w = a9
		goto g
	}
	if 15 < uint32(v) {
		goto L
	}
	r = base.F64_convert_i32_u(int32(5) << (uint(v) % 32))
M:
	if base.F64_gt(r, float64(-2.147483649e+09)) == 0 {
		goto h
	}
	if base.F64_lt(r, float64(2.147483648e+09)) == 0 {
		goto h
	}
	w = base.I32_trunc_sat_f64_s(r)
g:
	F = int32(int64(D) + int64(int32(20)<<(uint(E)%32)))
	if w == 0 {
		goto N
	}
	base.MemoryFill(m, F, int32(0), w)
N:
	if ae < 1 {
		goto O
	}
	x = 0
P:
	bc = *(*int32)(unsafe.Add(a, uint32(D+x*20)))
	ag = bc
Q:
	n = ag & int32(int64(int32(2)<<(uint(v)%32))+int64(int32(-1)))
	if af < 32769 {
		goto R
	}
	ah = 2
	ai = F + int32(uint32(n)>>(uint(ah)%32))*20 + n<<(uint(ah)%32)&12
	bd = *(*int32)(unsafe.Add(a, uint32(ai)))
	if bd != 0 {
		goto i
	}
	aj = x + 1
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj
	G = aj
S:
	if G != ae {
		x = G
		goto P
	}
O:
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(ac))) = aU
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = aU
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	bg = bf & 223
	*(*uint8)(unsafe.Add(a, uint32(u)+4)) = uint8(bg)
K:
	am = c + k
	H = int32(*(*uint8)(unsafe.Add(a, uint32(am)+19)))
	an = int32(int64(am) + int64(int32(20)<<(uint(H)%32)))
	ao = l3
T:
	o = ao & int32(int64(int32(2)<<(uint(H)%32))+int64(int32(-1)))
	if int32(1)<<(uint(H)%32) < 32769 {
		goto U
	}
	ap = 2
	bh = *(*int32)(unsafe.Add(a, uint32(an+int32(uint32(o)>>(uint(ap)%32))*20+o<<(uint(ap)%32)&12)))
	I = bh
V:
	if I == 0 {
		goto e
	}
	J = k + -20 + I*20
	K = c + J
	bj = *(*int32)(unsafe.Add(a, uint32(K)))
	if bj != l3 {
		goto W
	}
	aq = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if aq == base.I32_trunc_sat_f64_u(h) {
		i = J
		goto c
	}
	aV = int64(*(*uint8)(unsafe.Add(a, uint32(K)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_s(aq)
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aV
	bV = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bW
	bk = Fn3787(m, b+176, b+160)
	a = m.M
	if bk != 0 {
		i = J
		goto c
	}
W:
	ao = o + 1
	goto T
h:
	bb = Fn3683(m, r)
	a = m.M
	w = bb
	goto g
L:
	r = base.F64_convert_i32_s(int32(10) << (uint(v) % 32))
	goto M
X:
	al = x + 1
	*(*uint16)(unsafe.Add(a, uint32(ak))) = uint16(al)
	G = al
	goto S
i:
	ag = n + 1
	goto Q
R:
	ak = F + n>>3*20 + n<<1&14
	be = int32(*(*uint16)(unsafe.Add(a, uint32(ak))))
	if be == 0 {
		goto X
	}
	goto i
U:
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(an+o>>3*20+o<<1&14))))
	I = bi
	goto V
G:
	bl = *(*int32)(unsafe.Add(a, uint32(f)+12))
	j = base.F64_add(base.F64_div(base.F64_convert_i32_s(i-bl), float64(20)), float64(1))
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto Y
	}
	if base.F64_lt(j, float64(2.147483648e+09)) != 0 {
		d = base.I32_trunc_sat_f64_s(j)
		goto a
	}
Y:
	if base.F64_lt(j, float64(0)) != 0 {
		goto Z
	}
	ar = 2147483647
aa:
	if base.F64_ne(j, j) != 0 {
		goto ab
	}
	as = ar
ac:
	d = as
	goto a
Z:
	ar = -2147483648
	goto aa
ab:
	as = 0
	goto ac
ad:
	d = L + 1
	goto a
E:
	if s != 1 {
		goto ae
	}
	d = 0
	goto a
F:
	bm = 0
	bn = *(*int32)(unsafe.Add(a, _consts[129]))
	bo = *(*int32)(unsafe.Add(a, uint32(c+bn+s*24)+8))
	y = bo + c + 17
	L = bm
af:
	bp = *(*int32)(unsafe.Add(a, uint32(y+-5)))
	if bp != base.I32_trunc_sat_f64_u(h) {
		goto ag
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if bq&255 == 5 {
		goto ad
	}
ag:
	au = L + 1
	if at != au {
		y = y + 12
		L = au
		goto af
	}
	d = 0
	goto a
ae:
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[129]))
	ax = s * 24
	ay = aw + ax
	az = c + ay
	z = int32(*(*uint16)(unsafe.Add(a, uint32(az)+6)))
	if 11 < uint32(z) {
		goto ah
	}
	if z == 0 {
		d = av
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(az)+8))
	N = 0
	O = c + br + 8
ai:
	bs = *(*int32)(unsafe.Add(a, uint32(O)))
	if bs == l3 {
		goto aj
	}
	aA = N + 1
	if z != aA {
		N = aA
		O = O + 12
		goto ai
	}
	d = 0
	goto a
j:
	bu = *(*int32)(unsafe.Add(a, uint32(c+aC+ax)+8))
	aD = c + bu + A*12
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if aE != base.I32_trunc_sat_f64_u(h) {
		goto ak
	}
	d = A
	goto a
aj:
	A = N + 1
	aC = aw
	goto j
ah:
	aB = Fn2050(m, ay, z, l3)
	a = m.M
	if aB == 0 {
		d = av
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, _consts[129]))
	A = aB
	aC = bt
	goto j
ak:
	aW = int64(*(*uint8)(unsafe.Add(a, uint32(aD+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_s(aE)
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bY
	bv = Fn3787(m, b+224, b+208)
	a = m.M
	if bv != 0 {
		goto al
	}
	aF = 0
am:
	d = aF
	goto a
al:
	aF = A
	goto am
r:
	aG = c + bw + P*24 + 8
	goto s
t:
	aH = 12
	goto u
v:
	aK = c + aI
	aL = p << 3
	*(*float64)(unsafe.Add(a, uint32(aK+aL+p&-8+8))) = a0
	*(*uint8)(unsafe.Add(a, uint32(aK+p+aL&-64))) = uint8(S)
	goto w
k:
	bO = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*uint8)(unsafe.Add(a, uint32(bO+int32(uint32(e)>>4)))) = uint8(bF)
	goto b
A:
	if e&8191 != 0 {
		goto b
	}
	goto k
z:
	bI = 0
	bJ = *(*int32)(unsafe.Add(a, _consts[128]))
	R = bJ + Q*12
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(R)+2)))
	if bK&8 == bI {
		aR = Q
		goto an
	}
	bL = *(*int32)(unsafe.Add(a, uint32(R)+8))
	aR = bL
an:
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(R))))
	bN = base.I32_rem_u_s(e-aR<<13, bM)
	if bN == 0 {
		goto k
	}
	goto b
C:
	cc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ch
	Fn1890(m, l0, b+48, b+32, b+16, l3)
	a = m.M
	bQ = m.ExcPending
	if bQ == 0 {
		goto f
	}
D:
	return
}
func Fn2007(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var cr, b, aQ, cs, ct, cu, cv, h, X, i, aR, aS, aT, cw, j, u int32
	var cx, cy, cz, Y, cA, aU, Z, A, cB, cC, aV, cD, cE, cF, cG, aW int32
	var aX, aa, B, cH, cI, cJ, aY, cK, k, v, cL, cM, cN, ab, cO, aZ int32
	var ac, C, cP, cQ, a0, cR, cS, cT, cU, l, a1, a2, ad, ae, D, E int32
	var F, cV, a3, cW, a4, cX, cY, af, ag, a5, ah, ai, a6, cZ, a7, c0 int32
	var c1, c2, c3, c, aj, n, a8, a9, ba, c4, o, w, c5, c6, c7, ak int32
	var c8, bb, al, G, c9, da, bc, db, dc, dd, de, bd, be, am, H, df int32
	var dg, dh, bf, di, p, x, dj, dk, dl, an, dm, bg, ao, I, dn, do int32
	var bh, dp, dq, dr, ds, q, bi, ap, bj, aq, J, K, L, dt, bk, du int32
	var bl, dv, dw, ar, as, bm, at, au, bn, dx, bo, av, bp, aw, N, bq int32
	var dy, O, P, y, br, bs, z, ax, bt, bu, ay, bv, bw, bx, r, by int32
	var bz, bA, s, bB, bC, bD, bE, az, Q, aA, aB, bF, dz, dA, bG, bH int32
	var bI int32
	var dB, dC, e, aC, bJ, bK, f, bL, bM, dD, R, t, d, aD, bN, g float64
	var S float64
	var dE, dF, dG, dH, dI, dJ, dK, dL, dM, bO, aE, dN, dO, bP, bQ, aF int64
	var bR, aG, bS, bT, T, bU, bV, bW, dP, dQ, dR, bX, aH, dS, dT, bY int64
	var bZ, aI, b0, aJ, b1, b2, U, b3, b4, b5, dU, b6, dV, dW, dX, dY int64
	var dZ, d0, d1, d2, d3, d4, d5, b7, d6, d7, b8, aK, d8, d9, b9, ca int64
	var aL, cb, aM, cc, cd, V, ce, cf, cg, ea, eb, ec, ch, aN, ed, ee int64
	var ci, cj, aO, ck, aP, cl, cm, W, cn, co, cp, ef, cq int64
	_, _, _, _, _, _, _, _, _, _, _, _ = cy, cD, cG, cM, cR, cU, c6, db, de, dk, dp, ds
	cr = m.G0
	b = cr - 64
	m.G0 = b
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch aQ {
	case 0:
		goto A
	case 1, 2, 3, 4, 5, 6:
		goto i
	case 7:
		goto B
	default:
	}
	if aQ == 67 {
		goto d
	}
i:
	dE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if dE&4294967167 != 67 {
		goto C
	}
	dF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dG
D:
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l1))) = dK
	cv = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cv != 195 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	dC = *(*float64)(unsafe.Add(a, uint32(l1)))
	X = base.I32_trunc_sat_f64_u(dC)
	i = *(*int32)(unsafe.Add(a, uint32(h+X)))
	aR = i << 1
	aS = aR + 6
	if uint32(aS) < 8193 {
		goto E
	}
	aT = 67
	cw = m.G0
	j = cw - 32
	m.G0 = j
	u = aS
j:
	cx = *(*int32)(unsafe.Add(a, _consts[124]))
	if cx != 0 {
		goto F
	}
	Fn3698(m)
	a = m.M
	goto j
d:
	c0 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if c0 != 0 {
		goto G
	}
	b6 = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = b6
	*(*int64)(unsafe.Add(a, uint32(l3))) = b6
G:
	dV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dV&4294967167 != 67 {
		goto H
	}
	dW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dX
I:
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l2))) = d1
	c2 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if c2 != 1 {
		goto J
	}
	d2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d3
K:
	e = *(*float64)(unsafe.Add(a, uint32(b)+48))
	if base.F64_eq(e, e) != 0 {
		goto L
	}
	f = math.Float64frombits(uint64(0x7ff0000000000000))
b:
	bL = *(*float64)(unsafe.Add(a, uint32(l2)))
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	b7 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if b7 != 195 {
		bM = bL
		cq = b7
		goto k
	}
	aj = base.I32_trunc_sat_f64_u(bL)
	n = *(*int32)(unsafe.Add(a, uint32(c+aj)))
	a8 = n << 1
	a9 = a8 + 6
	if uint32(a9) < 8193 {
		goto M
	}
	ba = 67
	c4 = m.G0
	o = c4 - 32
	m.G0 = o
	w = a9
l:
	c5 = *(*int32)(unsafe.Add(a, _consts[124]))
	if c5 != 0 {
		goto N
	}
	Fn3698(m)
	a = m.M
	goto l
B:
	dB = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(dB) != 0 {
		goto i
	}
	Fn3694(m, 42, 6712)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn3694(m, 42, 6712)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
C:
	dH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dI
	Fn1506(m, b+48, b+32)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto D
e:
	*(*int32)(unsafe.Add(a, uint32(h+l))) = i
	if i == 0 {
		goto m
	}
	a1 = i & 3
	if uint32(i) < 4 {
		ag = 0
		goto O
	}
	a2 = 0
	ad = l
	ae = X
P:
	D = h + ad
	E = 4
	F = h + ae
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(F+E))))
	*(*uint16)(unsafe.Add(a, uint32(D+E))) = uint16(cV)
	a3 = 6
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(F+5))))
	*(*uint16)(unsafe.Add(a, uint32(D+a3))) = uint16(cW)
	a4 = 8
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(F+a3))))
	*(*uint16)(unsafe.Add(a, uint32(D+a4))) = uint16(cX)
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(F+7))))
	*(*uint16)(unsafe.Add(a, uint32(D+10))) = uint16(cY)
	af = a2 + E
	if i&-4 != af {
		a2 = af
		ad = ad + a4
		ae = ae + E
		goto P
	}
	if a1 == 0 {
		goto m
	}
	ag = af
O:
	a5 = 4
	ah = ag + X + h + a5
	ai = l + ag<<1 + h + a5
	a6 = a1
Q:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	*(*uint16)(unsafe.Add(a, uint32(ai))) = uint16(cZ)
	a7 = a6 + -1
	if a7 != 0 {
		ah = ah + 1
		ai = ai + 2
		a6 = a7
		goto Q
	}
m:
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_convert_i32_u(l)
	goto d
E:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aR+13)>>3))+uint32(_consts[130]))))
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(aW<<1)+uint32(_consts[31]))))
	aa = aW * 12
	B = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[32])))
	cH = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[33])))
	if uint32(cH) <= uint32(B) {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[32]))) = B + aX
	cI = *(*int32)(unsafe.Add(a, _consts[34]))
	cJ = 67
	*(*uint8)(unsafe.Add(a, uint32(cI+int32(uint32(B)>>4)))) = uint8(cJ)
	l = B
	goto e
S:
	l = aV
	goto e
T:
	cD = 0
	cE = *(*int32)(unsafe.Add(a, _consts[131]))
	*(*int32)(unsafe.Add(a, uint32(j+16))) = cE
	*(*int32)(unsafe.Add(a, uint32(j))) = u
	dP = *(*int64)(unsafe.Add(a, _consts[132]))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = int64(uint64(dP) >> 20)
	cF = *(*int32)(unsafe.Add(a, _consts[133]))
	cG = Fn3668(m, cF, 33562026, j)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.G0 = j + 32
	goto S
U:
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[32]))) = A + aU
	cC = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*uint8)(unsafe.Add(a, uint32(cC+int32(uint32(A)>>4)))) = uint8(aT)
	aV = A
	goto n
F:
	cy = 0
	dL = *(*int64)(unsafe.Add(a, _consts[134]))
	dM = *(*int64)(unsafe.Add(a, _consts[135]))
	bO = dL + dM
	aE = int64(*(*uint32)(unsafe.Add(a, _consts[136])))
	dN = *(*int64)(unsafe.Add(a, _consts[137]))
	if dN < 51 {
		aG = aE
		goto V
	}
	dO = *(*int64)(unsafe.Add(a, _consts[138]))
	bP = dO << 1
	bQ = 134217728
	if bP < bQ {
		goto W
	}
	aF = bQ
X:
	if aE < aF {
		goto Y
	}
	bR = aE
Z:
	aG = bR
V:
	bS = 134217728
	bT = int64(*(*uint32)(unsafe.Add(a, _consts[131])))
	if uint64(bT) < uint64(bS) {
		goto aa
	}
	T = 0
ab:
	bU = 1048576
	if uint64(bU) < uint64(T) {
		goto ac
	}
	bV = bU
ad:
	if uint64(T) < uint64(aG) {
		goto ae
	}
	bW = aG
af:
	if bO < bW {
		goto ag
	}
	*(*int64)(unsafe.Add(a, _consts[134])) = 0
	Fn3717(m, bO)
	a = m.M
ag:
	if uint32(u) < 8193 {
		goto ah
	}
	cz = Fn3718(m, u, aT)
	a = m.M
	aV = cz
	goto n
W:
	aF = bP
	goto X
Y:
	bR = aF
	goto Z
aa:
	T = int64(uint64(bS-bT) >> 2)
	goto ab
ac:
	bV = T
	goto ad
ae:
	bW = bV
	goto af
ah:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(u+7)>>3))+uint32(_consts[130]))))
	cA = Fn3716(m, Y)
	a = m.M
	if cA == 0 {
		goto T
	}
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(Y<<1)+uint32(_consts[31]))))
	Z = Y * 12
	A = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[32])))
	cB = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[33])))
	if uint32(cB) <= uint32(A) {
		u = aU
		goto j
	}
	goto U
R:
	aY = 67
	cK = m.G0
	k = cK - 32
	m.G0 = k
	v = aX
o:
	cL = *(*int32)(unsafe.Add(a, _consts[124]))
	if cL != 0 {
		goto ai
	}
	Fn3698(m)
	a = m.M
	goto o
aj:
	l = a0
	goto e
ak:
	cR = 0
	cS = *(*int32)(unsafe.Add(a, _consts[131]))
	*(*int32)(unsafe.Add(a, uint32(k+16))) = cS
	*(*int32)(unsafe.Add(a, uint32(k))) = v
	dU = *(*int64)(unsafe.Add(a, _consts[132]))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = int64(uint64(dU) >> 20)
	cT = *(*int32)(unsafe.Add(a, _consts[133]))
	cU = Fn3668(m, cT, 33562026, k)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.G0 = k + 32
	goto aj
al:
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[32]))) = C + aZ
	cQ = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*uint8)(unsafe.Add(a, uint32(cQ+int32(uint32(C)>>4)))) = uint8(aY)
	a0 = C
	goto p
ai:
	cM = 0
	dQ = *(*int64)(unsafe.Add(a, _consts[134]))
	dR = *(*int64)(unsafe.Add(a, _consts[135]))
	bX = dQ + dR
	aH = int64(*(*uint32)(unsafe.Add(a, _consts[136])))
	dS = *(*int64)(unsafe.Add(a, _consts[137]))
	if dS < 51 {
		aJ = aH
		goto am
	}
	dT = *(*int64)(unsafe.Add(a, _consts[138]))
	bY = dT << 1
	bZ = 134217728
	if bY < bZ {
		goto an
	}
	aI = bZ
ao:
	if aH < aI {
		goto ap
	}
	b0 = aH
aq:
	aJ = b0
am:
	b1 = 134217728
	b2 = int64(*(*uint32)(unsafe.Add(a, _consts[131])))
	if uint64(b2) < uint64(b1) {
		goto ar
	}
	U = 0
as:
	b3 = 1048576
	if uint64(b3) < uint64(U) {
		goto at
	}
	b4 = b3
au:
	if uint64(U) < uint64(aJ) {
		goto av
	}
	b5 = aJ
aw:
	if bX < b5 {
		goto ax
	}
	*(*int64)(unsafe.Add(a, _consts[134])) = 0
	Fn3717(m, bX)
	a = m.M
ax:
	if uint32(v) < 8193 {
		goto ay
	}
	cN = Fn3718(m, v, aY)
	a = m.M
	a0 = cN
	goto p
an:
	aI = bY
	goto ao
ap:
	b0 = aI
	goto aq
ar:
	U = int64(uint64(b1-b2) >> 2)
	goto as
at:
	b4 = U
	goto au
av:
	b5 = b4
	goto aw
ay:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(v+7)>>3))+uint32(_consts[130]))))
	cO = Fn3716(m, ab)
	a = m.M
	if cO == 0 {
		goto ak
	}
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(ab<<1)+uint32(_consts[31]))))
	ac = ab * 12
	C = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[32])))
	cP = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[33])))
	if uint32(cP) <= uint32(C) {
		v = aZ
		goto o
	}
	goto al
H:
	dY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dZ
	Fn1506(m, b+48, b+16)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	goto I
J:
	d4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = d5
	Fn1514(m, b+48, b)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	goto K
L:
	aC = float64(0)
	if base.F64_gt(e, aC)|base.F64_lt(e, aC) != 1 {
		f = aC
		goto b
	}
	if base.F64_ne(base.F64_abs(e), math.Float64frombits(uint64(0x7ff0000000000000))) == 0 {
		f = e
		goto b
	}
	bJ = float64(0)
	bK = base.F64_trunc(e)
	if base.F64_eq(bK, bJ) != 0 {
		f = bJ
		goto b
	}
	f = bK
	goto b
k:
	dD = *(*float64)(unsafe.Add(a, uint32(l1)))
	av = base.I32_trunc_sat_f64_u(dD)
	bp = *(*int32)(unsafe.Add(a, uint32(c+av)))
	aw = base.I32_trunc_sat_f64_u(bM)
	N = c + aw
	bq = *(*int32)(unsafe.Add(a, uint32(N)))
	if bq != -1 {
		r = bq
		goto q
	}
	R = float64(0)
	dy = *(*int32)(unsafe.Add(a, uint32(N)+4))
	O = *(*int32)(unsafe.Add(a, uint32(N)+8))
	P = *(*int32)(unsafe.Add(a, uint32(c+(dy-O)+-4)))
	if P < 0 {
		d = R
		goto c
	}
	y = base.I32_wrap_i64(cq)
	if 83 <= y {
		goto az
	}
	z = 1
f:
	ax = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if -1 < ax {
		goto aA
	}
	if P < O {
		d = R
		goto c
	}
	t = base.F64_floor(base.F64_div(base.F64_convert_i32_s(P-O), base.F64_convert_i32_u(z)))
	if base.F64_gt(t, float64(-2.147483649e+09)) == 0 {
		goto r
	}
	if base.F64_lt(t, float64(2.147483648e+09)) == 0 {
		goto r
	}
	ay = base.I32_trunc_sat_f64_s(t)
aB:
	if ay < 0 {
		d = R
		goto c
	}
	bv = ay
aC:
	d = base.F64_convert_i32_u(bv)
c:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto s
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto s
	}
	r = base.I32_trunc_sat_f64_s(d)
q:
	aD = float64(-1)
	if bp < r {
		S = aD
		goto g
	}
	by = bp - r
	if base.F64_lt(f, base.F64_convert_i32_s(by)) == 0 {
		s = by
		goto t
	}
	bN = float64(0)
	if base.F64_lt(f, bN) != 0 {
		goto aD
	}
	g = f
aE:
	if base.F64_gt(g, float64(-2.147483649e+09)) == 0 {
		goto u
	}
	if base.F64_lt(g, float64(2.147483648e+09)) == 0 {
		goto u
	}
	s = base.I32_trunc_sat_f64_s(g)
t:
	if s < 0 {
		S = aD
		goto g
	}
	bB = 2147483647
	if uint32(av) < uint32(bB) {
		goto aF
	}
	bC = bB
aG:
	bD = 2147483647
	if uint32(aw) < uint32(bD) {
		goto aH
	}
	bE = bD
aI:
	az = bC + s<<1 + c + 4
	Q = s
aJ:
	if r < 1 {
		bI = s
		goto aK
	}
	aA = bE + c + 4
	aB = az
	bF = r
aL:
	dz = int32(*(*uint16)(unsafe.Add(a, uint32(aB))))
	dA = int32(*(*uint16)(unsafe.Add(a, uint32(aA))))
	if dz != dA {
		goto aM
	}
	bG = 2
	bH = bF + -1
	if bH != 0 {
		aA = aA + bG
		aB = aB + bG
		bF = bH
		goto aL
	}
	bI = Q
aK:
	S = base.F64_convert_i32_u(bI)
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = S
	m.G0 = b + 64
	return
h:
	*(*int32)(unsafe.Add(a, uint32(c+q))) = n
	if n == 0 {
		goto v
	}
	bi = n & 3
	if uint32(n) < 4 {
		as = 0
		goto aN
	}
	ap = aj
	bj = 0
	aq = q
aO:
	J = c + aq
	K = 4
	L = c + ap
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(L+K))))
	*(*uint16)(unsafe.Add(a, uint32(J+K))) = uint16(dt)
	bk = 6
	du = int32(*(*uint8)(unsafe.Add(a, uint32(L+5))))
	*(*uint16)(unsafe.Add(a, uint32(J+bk))) = uint16(du)
	bl = 8
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(L+bk))))
	*(*uint16)(unsafe.Add(a, uint32(J+bl))) = uint16(dv)
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(L+7))))
	*(*uint16)(unsafe.Add(a, uint32(J+10))) = uint16(dw)
	ar = bj + K
	if n&-4 != ar {
		ap = ap + K
		bj = ar
		aq = aq + bl
		goto aO
	}
	if bi == 0 {
		goto v
	}
	as = ar
aN:
	bm = 4
	at = as + aj + c + bm
	au = q + as<<1 + c + bm
	bn = bi
aP:
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	*(*uint16)(unsafe.Add(a, uint32(au))) = uint16(dx)
	bo = bn + -1
	if bo != 0 {
		at = at + 1
		au = au + 2
		bn = bo
		goto aP
	}
v:
	bM = base.F64_convert_i32_u(q)
	cq = 67
	goto k
M:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(a8+13)>>3))+uint32(_consts[130]))))
	be = int32(*(*uint16)(unsafe.Add(a, uint32(bd<<1)+uint32(_consts[31]))))
	am = bd * 12
	H = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[32])))
	df = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[33])))
	if uint32(df) <= uint32(H) {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[32]))) = H + be
	dg = *(*int32)(unsafe.Add(a, _consts[34]))
	dh = 67
	*(*uint8)(unsafe.Add(a, uint32(dg+int32(uint32(H)>>4)))) = uint8(dh)
	q = H
	goto h
aR:
	q = bc
	goto h
aS:
	db = 0
	dc = *(*int32)(unsafe.Add(a, _consts[131]))
	*(*int32)(unsafe.Add(a, uint32(o+16))) = dc
	*(*int32)(unsafe.Add(a, uint32(o))) = w
	ea = *(*int64)(unsafe.Add(a, _consts[132]))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = int64(uint64(ea) >> 20)
	dd = *(*int32)(unsafe.Add(a, _consts[133]))
	de = Fn3668(m, dd, 33562026, o)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	m.G0 = o + 32
	goto aR
aT:
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[32]))) = G + bb
	da = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*uint8)(unsafe.Add(a, uint32(da+int32(uint32(G)>>4)))) = uint8(ba)
	bc = G
	goto w
N:
	c6 = 0
	d6 = *(*int64)(unsafe.Add(a, _consts[134]))
	d7 = *(*int64)(unsafe.Add(a, _consts[135]))
	b8 = d6 + d7
	aK = int64(*(*uint32)(unsafe.Add(a, _consts[136])))
	d8 = *(*int64)(unsafe.Add(a, _consts[137]))
	if d8 < 51 {
		aM = aK
		goto aU
	}
	d9 = *(*int64)(unsafe.Add(a, _consts[138]))
	b9 = d9 << 1
	ca = 134217728
	if b9 < ca {
		goto aV
	}
	aL = ca
aW:
	if aK < aL {
		goto aX
	}
	cb = aK
aY:
	aM = cb
aU:
	cc = 134217728
	cd = int64(*(*uint32)(unsafe.Add(a, _consts[131])))
	if uint64(cd) < uint64(cc) {
		goto aZ
	}
	V = 0
a0:
	ce = 1048576
	if uint64(ce) < uint64(V) {
		goto a1
	}
	cf = ce
a2:
	if uint64(V) < uint64(aM) {
		goto a3
	}
	cg = aM
a4:
	if b8 < cg {
		goto a5
	}
	*(*int64)(unsafe.Add(a, _consts[134])) = 0
	Fn3717(m, b8)
	a = m.M
a5:
	if uint32(w) < 8193 {
		goto a6
	}
	c7 = Fn3718(m, w, ba)
	a = m.M
	bc = c7
	goto w
aV:
	aL = b9
	goto aW
aX:
	cb = aL
	goto aY
aZ:
	V = int64(uint64(cc-cd) >> 2)
	goto a0
a1:
	cf = V
	goto a2
a3:
	cg = cf
	goto a4
a6:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(w+7)>>3))+uint32(_consts[130]))))
	c8 = Fn3716(m, ak)
	a = m.M
	if c8 == 0 {
		goto aS
	}
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(ak<<1)+uint32(_consts[31]))))
	al = ak * 12
	G = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[32])))
	c9 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[33])))
	if uint32(c9) <= uint32(G) {
		w = bb
		goto l
	}
	goto aT
aQ:
	bf = 67
	di = m.G0
	p = di - 32
	m.G0 = p
	x = be
x:
	dj = *(*int32)(unsafe.Add(a, _consts[124]))
	if dj != 0 {
		goto a7
	}
	Fn3698(m)
	a = m.M
	goto x
a8:
	q = bh
	goto h
a9:
	dp = 0
	dq = *(*int32)(unsafe.Add(a, _consts[131]))
	*(*int32)(unsafe.Add(a, uint32(p+16))) = dq
	*(*int32)(unsafe.Add(a, uint32(p))) = x
	ef = *(*int64)(unsafe.Add(a, _consts[132]))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = int64(uint64(ef) >> 20)
	dr = *(*int32)(unsafe.Add(a, _consts[133]))
	ds = Fn3668(m, dr, 33562026, p)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	m.G0 = p + 32
	goto a8
ba:
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[32]))) = I + bg
	do = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*uint8)(unsafe.Add(a, uint32(do+int32(uint32(I)>>4)))) = uint8(bf)
	bh = I
	goto y
a7:
	dk = 0
	eb = *(*int64)(unsafe.Add(a, _consts[134]))
	ec = *(*int64)(unsafe.Add(a, _consts[135]))
	ch = eb + ec
	aN = int64(*(*uint32)(unsafe.Add(a, _consts[136])))
	ed = *(*int64)(unsafe.Add(a, _consts[137]))
	if ed < 51 {
		aP = aN
		goto bb
	}
	ee = *(*int64)(unsafe.Add(a, _consts[138]))
	ci = ee << 1
	cj = 134217728
	if ci < cj {
		goto bc
	}
	aO = cj
bd:
	if aN < aO {
		goto be
	}
	ck = aN
bf:
	aP = ck
bb:
	cl = 134217728
	cm = int64(*(*uint32)(unsafe.Add(a, _consts[131])))
	if uint64(cm) < uint64(cl) {
		goto bg
	}
	W = 0
bh:
	cn = 1048576
	if uint64(cn) < uint64(W) {
		goto bi
	}
	co = cn
bj:
	if uint64(W) < uint64(aP) {
		goto bk
	}
	cp = aP
bl:
	if ch < cp {
		goto bm
	}
	*(*int64)(unsafe.Add(a, _consts[134])) = 0
	Fn3717(m, ch)
	a = m.M
bm:
	if uint32(x) < 8193 {
		goto bn
	}
	dl = Fn3718(m, x, bf)
	a = m.M
	bh = dl
	goto y
bc:
	aO = ci
	goto bd
be:
	ck = aO
	goto bf
bg:
	W = int64(uint64(cl-cm) >> 2)
	goto bh
bi:
	co = W
	goto bj
bk:
	cp = co
	goto bl
bn:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(x+7)>>3))+uint32(_consts[130]))))
	dm = Fn3716(m, an)
	a = m.M
	if dm == 0 {
		goto a9
	}
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(an<<1)+uint32(_consts[31]))))
	ao = an * 12
	I = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[32])))
	dn = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[33])))
	if uint32(dn) <= uint32(I) {
		x = bg
		goto x
	}
	goto ba
az:
	if !(85 <= uint32(y)) {
		z = 2
		goto f
	}
	if !(87 <= uint32(y)) {
		z = 4
		goto f
	}
	if y == 90 {
		goto bo
	}
	br = 8
bp:
	if y == 89 {
		goto bq
	}
	bs = br
br:
	z = bs
	goto f
bo:
	br = 4
	goto bp
bq:
	bs = 2
	goto br
r:
	if base.F64_lt(t, float64(0)) != 0 {
		goto bs
	}
	bt = 2147483647
bt:
	if base.F64_ne(t, t) != 0 {
		goto bu
	}
	bu = bt
bv:
	ay = bu
	goto aB
aA:
	if ax*z+O <= P {
		bv = ax
		goto aC
	}
	d = R
	goto c
bs:
	bt = -2147483648
	goto bt
bu:
	bu = 0
	goto bv
s:
	if base.F64_lt(d, float64(0)) != 0 {
		goto bw
	}
	bw = 2147483647
bx:
	if base.F64_ne(d, d) != 0 {
		goto by
	}
	bx = bw
bz:
	r = bx
	goto q
bw:
	bw = -2147483648
	goto bx
by:
	bx = 0
	goto bz
u:
	if base.F64_lt(g, float64(0)) != 0 {
		goto bA
	}
	bz = 2147483647
bB:
	if base.F64_ne(g, g) != 0 {
		goto bC
	}
	bA = bz
bD:
	s = bA
	goto t
aD:
	g = bN
	goto aE
bA:
	bz = -2147483648
	goto bB
bC:
	bA = 0
	goto bD
aF:
	bC = av
	goto aG
aH:
	bE = aw
	goto aI
z:
	S = aD
	goto g
aM:
	if 0 < Q {
		az = az + -2
		Q = Q + -1
		goto aJ
	}
	goto z
	goto z
}
func Fn2059(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, Z, aG, aH, aI, aJ, aK, aL, t, aa, E, ab, w, F, aM, aN int32
	var aO, aP, aQ, aR, u, ac, G, ad, x, ae, aS, f, aT, af, aU, aV int32
	var aW, aX, aY, aZ, ag, ah, ai, aj, y, H, I, J, a0, a1, i, ak int32
	var K, al, am, an, a2, g, a3, ao, d, a4, a5, j, ap, L, aq, N int32
	var ar, a6, a7, k, as, O, at, a8, a9, l, au, P, av, ba, bb, n int32
	var aw, Q, bc, R, z, e, bd, be, ax, A, bf, bg, bh, bi, bj, bk int32
	var bl, ay, az, bm, o, B, C, bn, h, bo, bp, p, aA, S, T, bq int32
	var br, q, aB, U, V, bs, bt, r, aC, W, X, bu, bv, s, aD, Y int32
	var aE, aF, c int32
	var bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, v, bI, bJ, bK float64
	var bL, D float64
	_, _, _, _, _, _, _, _, _, _, _ = aG, aJ, aM, aP, aU, aX, a3, bg, bj, bm, bn
	b = *(*int32)(unsafe.Add(a, _consts[139]))
	if l0 != 120 {
		goto r
	}
	Z = *(*int32)(unsafe.Add(a, _consts[140]))
	if Z <= b {
		E = -1
		goto d
	}
	bw = *(*float64)(unsafe.Add(a, _consts[141]))
	if base.F64_eq(bw, float64(0)) != 0 {
		goto s
	}
	aG = 0
	aH = *(*int32)(unsafe.Add(a, _consts[1]))
	bx = *(*float64)(unsafe.Add(a, _consts[142]))
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(aH+base.I32_trunc_sat_f64_u(bx)+b<<1)+4)))
	t = aI
t:
	aa = t + -48
	if uint32(aa) < 10 {
		w = aa
		goto e
	}
	if 5 < uint32(t+-97) {
		E = t
		goto d
	}
	w = t + -87
e:
	F = b + 1
	if Z <= F {
		G = -1
		goto f
	}
	bz = *(*float64)(unsafe.Add(a, _consts[141]))
	if base.F64_eq(bz, float64(0)) != 0 {
		goto u
	}
	aM = 0
	aN = *(*int32)(unsafe.Add(a, _consts[1]))
	bA = *(*float64)(unsafe.Add(a, _consts[142]))
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(aN+base.I32_trunc_sat_f64_u(bA)+F<<1)+4)))
	u = aO
v:
	ac = u + -48
	if uint32(ac) < 10 {
		x = ac
		goto g
	}
	if 5 < uint32(u+-97) {
		G = u
		goto f
	}
	x = u + -87
g:
	ae = -1
	if w < 0 {
		c = ae
		goto a
	}
	if x < 0 {
		c = ae
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[139])) = b + 2
	return x + w<<4
a:
	return c
r:
	aS = 0
	f = *(*int32)(unsafe.Add(a, _consts[140]))
	aT = *(*int32)(unsafe.Add(a, _consts[143]))
	af = aT & 144
	if af == aS {
		goto c
	}
	if f <= b {
		goto c
	}
	bC = *(*float64)(unsafe.Add(a, _consts[141]))
	if base.F64_eq(bC, float64(0)) != 0 {
		goto w
	}
	aU = 0
	aV = *(*int32)(unsafe.Add(a, _consts[1]))
	bD = *(*float64)(unsafe.Add(a, _consts[142]))
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(aV+base.I32_trunc_sat_f64_u(bD)+b<<1)+4)))
	ag = aW
x:
	if ag != 123 {
		goto c
	}
	if b+1 < f {
		goto y
	}
	return -1
d:
	if uint32(E+-65) < 6 {
		goto z
	}
	ab = -1
A:
	w = ab
	goto e
s:
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, _consts[1]))
	by = *(*float64)(unsafe.Add(a, _consts[142]))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(aK+base.I32_trunc_sat_f64_u(by)+b)+4)))
	t = aL
	goto t
z:
	ab = E + -55
	goto A
f:
	if uint32(G+-65) < 6 {
		goto B
	}
	ad = -1
C:
	x = ad
	goto g
u:
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[1]))
	bB = *(*float64)(unsafe.Add(a, _consts[142]))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+base.I32_trunc_sat_f64_u(bB)+F)+4)))
	u = aR
	goto v
B:
	ad = G + -55
	goto C
c:
	g = -1
	if f <= b {
		c = g
		goto a
	}
	a3 = 0
	ao = *(*int32)(unsafe.Add(a, _consts[1]))
	bH = *(*float64)(unsafe.Add(a, _consts[142]))
	d = ao + base.I32_trunc_sat_f64_u(bH)
	v = *(*float64)(unsafe.Add(a, _consts[141]))
	if base.F64_eq(v, float64(0)) != 0 {
		goto D
	}
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(d+b<<1)+4)))
	j = a4
E:
	ap = j + -48
	if uint32(ap) < 10 {
		L = ap
		goto h
	}
	if 5 < uint32(j+-97) {
		goto F
	}
	L = j + -87
h:
	if f < b {
		goto G
	}
	aq = f
H:
	N = aq - b
	if N == 1 {
		c = g
		goto a
	}
	ar = b + 1
	if base.F64_ne(v, float64(0)) != 0 {
		goto I
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(d+ar)+4)))
	k = a6
J:
	as = k + -48
	if uint32(as) < 10 {
		O = as
		goto i
	}
	if uint32(k+-97) < 6 {
		goto K
	}
	if uint32(k+-71) < 4294967290 {
		c = g
		goto a
	}
	O = k + -55
i:
	if N == 2 {
		c = g
		goto a
	}
	at = b + 2
	if base.F64_ne(v, float64(0)) != 0 {
		goto L
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(d+at)+4)))
	l = a8
M:
	au = l + -48
	if uint32(au) < 10 {
		P = au
		goto j
	}
	if uint32(l+-97) < 6 {
		goto N
	}
	if uint32(l+-71) < 4294967290 {
		c = g
		goto a
	}
	P = l + -55
j:
	if N == 3 {
		c = g
		goto a
	}
	av = b + 3
	if base.F64_ne(v, float64(0)) != 0 {
		goto O
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(d+av)+4)))
	n = ba
P:
	aw = n + -48
	if uint32(aw) < 10 {
		Q = aw
		goto k
	}
	if uint32(n+-97) < 6 {
		goto Q
	}
	if uint32(n+-71) < 4294967290 {
		c = g
		goto a
	}
	Q = n + -55
k:
	bc = 0
	R = 4
	z = b + R
	*(*int32)(unsafe.Add(a, _consts[139])) = z
	e = Q + (P+(L<<8+O<<(uint(R)%32)))<<(uint(R)%32)
	if af == bc {
		c = e
		goto a
	}
	if e&-1024 != 55296 {
		c = e
		goto a
	}
	if f <= z {
		c = e
		goto a
	}
	if base.F64_eq(v, float64(0)) != 0 {
		goto R
	}
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(d+z<<1)+4)))
	ax = bd
S:
	if ax != 92 {
		c = e
		goto a
	}
	A = b + 5
	if f <= A {
		c = e
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, _consts[140]))
	if bf <= A {
		ay = -1
		goto l
	}
	bI = *(*float64)(unsafe.Add(a, _consts[141]))
	if base.F64_eq(bI, float64(0)) != 0 {
		goto T
	}
	bg = 0
	bh = *(*int32)(unsafe.Add(a, _consts[1]))
	bJ = *(*float64)(unsafe.Add(a, _consts[142]))
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(bh+base.I32_trunc_sat_f64_u(bJ)+A<<1)+4)))
	az = bi
U:
	if az != 117 {
		c = e
		goto a
	}
	bm = 0
	o = *(*int32)(unsafe.Add(a, _consts[139]))
	B = o + 2
	*(*int32)(unsafe.Add(a, _consts[139])) = B
	C = *(*int32)(unsafe.Add(a, _consts[140]))
	if C <= B {
		goto b
	}
	bn = 0
	bL = *(*float64)(unsafe.Add(a, _consts[142]))
	h = ao + base.I32_trunc_sat_f64_u(bL)
	D = *(*float64)(unsafe.Add(a, _consts[141]))
	if base.F64_eq(D, float64(0)) != 0 {
		goto V
	}
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(h+B<<1)+4)))
	p = bo
W:
	aA = p + -48
	if uint32(aA) < 10 {
		S = aA
		goto m
	}
	if 5 < uint32(p+-97) {
		goto X
	}
	S = p + -87
m:
	T = o + 3
	if C <= T {
		goto b
	}
	if base.F64_ne(D, float64(0)) != 0 {
		goto Y
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(h+T)+4)))
	q = bq
Z:
	aB = q + -48
	if uint32(aB) < 10 {
		U = aB
		goto n
	}
	if uint32(q+-97) < 6 {
		goto aa
	}
	if uint32(q+-71) < 4294967290 {
		goto b
	}
	U = q + -55
n:
	V = o + 4
	if C <= V {
		goto b
	}
	if base.F64_ne(D, float64(0)) != 0 {
		goto ab
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(h+V)+4)))
	r = bs
ac:
	aC = r + -48
	if uint32(aC) < 10 {
		W = aC
		goto o
	}
	if uint32(r+-97) < 6 {
		goto ad
	}
	if uint32(r+-71) < 4294967290 {
		goto b
	}
	W = r + -55
o:
	X = o + 5
	if C <= X {
		goto b
	}
	if base.F64_ne(D, float64(0)) != 0 {
		goto ae
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(h+X)+4)))
	s = bu
af:
	aD = s + -48
	if uint32(aD) < 10 {
		Y = aD
		goto p
	}
	if uint32(s+-97) < 6 {
		goto ag
	}
	if uint32(s+-71) < 4294967290 {
		goto b
	}
	Y = s + -55
p:
	aE = 4
	aF = Y + (W+(S<<8+U<<(uint(aE)%32)))<<(uint(aE)%32)
	if uint32(aF+-57344) < 4294966272 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[139])) = o + 6
	return e<<10 + aF + -56613888
w:
	aX = 0
	aY = *(*int32)(unsafe.Add(a, _consts[1]))
	bE = *(*float64)(unsafe.Add(a, _consts[142]))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(aY+base.I32_trunc_sat_f64_u(bE)+b)+4)))
	ag = aZ
	goto x
y:
	ah = 0
	bF = *(*float64)(unsafe.Add(a, _consts[142]))
	ai = base.I32_trunc_sat_f64_u(bF)
	aj = *(*int32)(unsafe.Add(a, _consts[1]))
	bG = *(*float64)(unsafe.Add(a, _consts[141]))
	y = ah
	H = ai + b<<1 + aj + 6
	I = ah
	J = -2 - b
ah:
	if base.F64_eq(bG, float64(0)) != 0 {
		goto ai
	}
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	i = a0
aj:
	if i == 125 {
		goto ak
	}
	ak = i + -48
	if uint32(ak) < 10 {
		K = ak
		goto q
	}
	if 5 < uint32(i+-97) {
		goto al
	}
	K = i + -87
q:
	al = K + I<<4
	if al <= 1114111 {
		goto am
	}
	return -1
an:
	return -1
ak:
	if y != 0 {
		goto ao
	}
	return -1
ai:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(ai+b+aj+5+y))))
	i = a1
	goto aj
al:
	if uint32(i+-71) < 4294967290 {
		goto an
	}
	K = i + -55
	goto q
am:
	am = -1
	an = y + 1
	if f+(b^-1) != an {
		y = an
		H = H + 2
		I = al
		J = J + am
		goto ah
	}
	c = am
	goto a
ao:
	a2 = 0
	*(*int32)(unsafe.Add(a, _consts[139])) = a2 - J
	return I
D:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(d+b)+4)))
	j = a5
	goto E
F:
	if uint32(j+-71) < 4294967290 {
		c = g
		goto a
	}
	L = j + -55
	goto h
G:
	aq = b
	goto H
I:
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(d+ar<<1)+4)))
	k = a7
	goto J
K:
	O = k + -87
	goto i
L:
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(d+at<<1)+4)))
	l = a9
	goto M
N:
	P = l + -87
	goto j
O:
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(d+av<<1)+4)))
	n = bb
	goto P
Q:
	Q = n + -87
	goto k
R:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(d+z)+4)))
	ax = be
	goto S
l:
	az = ay
	goto U
T:
	bj = 0
	bk = *(*int32)(unsafe.Add(a, _consts[1]))
	bK = *(*float64)(unsafe.Add(a, _consts[142]))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(bk+base.I32_trunc_sat_f64_u(bK)+A)+4)))
	ay = bl
	goto l
b:
	*(*int32)(unsafe.Add(a, _consts[139])) = o
	c = e
	goto a
V:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(h+B)+4)))
	p = bp
	goto W
X:
	if uint32(p+-71) < 4294967290 {
		goto b
	}
	S = p + -55
	goto m
Y:
	br = int32(*(*uint16)(unsafe.Add(a, uint32(h+T<<1)+4)))
	q = br
	goto Z
aa:
	U = q + -87
	goto n
ab:
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(h+V<<1)+4)))
	r = bt
	goto ac
ad:
	W = r + -87
	goto o
ae:
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(h+X<<1)+4)))
	s = bv
	goto af
ag:
	Y = s + -87
	goto p
}
func Fn2160(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var am, b, F, c, d, an, ao, t, g, G, H, I, J, o, K, ap int32
	var aq, L, N, h, u, ar, O, as, P, Q, at, R, p, au, v, w int32
	var q, S, T, av, r, x, s, aw, U, i, V, W, ax, X, Y, ay int32
	var Z, y, az, aA, aa, z, ab, ac, j, ad, aB, aC, A, B, C, aD int32
	var ae, aE, e, aF, af, ag, D, aG, E, aH, aI, aJ int32
	var ah, k, ai, aK, aL, aM, aN, aj, ak, aO, aP, aQ, aR, aS, aT, aU int64
	var aV, aW int64
	var al, l, aX, n, f, aY, aZ float64
	am = m.G0
	b = am - 176
	m.G0 = b
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if base.I32_wrap_i64(ah) != 7 {
		goto a
	}
	al = *(*float64)(unsafe.Add(a, uint32(l1)))
	F = base.I32_trunc_sat_f64_u(al)
	if F == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	d = c + F
	an = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	if an != 0 {
		goto a
	}
	l = *(*float64)(unsafe.Add(a, uint32(l2)))
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ah
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = al
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	t = ao * 20
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	G = t + g
	if base.I32_wrap_i64(k) != 5 {
		goto h
	}
	if t < 1 {
		goto a
	}
	H = base.I32_trunc_sat_f64_u(l)
	I = 2147483647
	if uint32(H) < uint32(I) {
		goto i
	}
	J = I
j:
	o = g
k:
	K = c + o
	ap = *(*int32)(unsafe.Add(a, uint32(K+4)))
	if ap != J {
		goto l
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(K+18))))
	if aq&255 == 5 {
		e = o
		goto b
	}
l:
	L = o + 20
	if L < G {
		o = L
		goto k
	}
a:
	if l4 == 0 {
		goto m
	}
	aZ = *(*float64)(unsafe.Add(a, uint32(l2)))
	aR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aS
	Fn3806(m, l0, b+32, base.I32_trunc_sat_f64_u(aZ), l4)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto n
	}
c:
	m.G0 = b + 176
	return
b:
	if e == 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	f = base.F64_add(base.F64_div(base.F64_convert_i32_s(e-aF), float64(20)), float64(1))
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto d
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto d
	}
	D = base.I32_trunc_sat_f64_s(f)
o:
	if D == 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	E = c + aG + D*20
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(E+-4))))
	if aH&1 != 0 {
		goto a
	}
	aY = *(*float64)(unsafe.Add(a, uint32(E+-12)))
	aQ = int64(*(*uint8)(unsafe.Add(a, uint32(E+-3))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aQ
	*(*float64)(unsafe.Add(a, uint32(l0))) = aY
	goto c
h:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if N&8 != 0 {
		goto p
	}
	if t < 1 {
		goto a
	}
	h = g
q:
	u = c + h
	ar = *(*int32)(unsafe.Add(a, uint32(u)))
	if ar != l3 {
		goto r
	}
	O = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if O == base.I32_trunc_sat_f64_u(l) {
		e = h
		goto b
	}
	ai = int64(*(*uint8)(unsafe.Add(a, uint32(u+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_s(O)
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ai
	aK = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aL
	as = Fn3787(m, b+64, b+48)
	a = m.M
	if as != 0 {
		e = h
		goto b
	}
r:
	P = h + 20
	if P < G {
		h = P
		goto q
	}
	goto a
i:
	J = H
	goto j
p:
	if N&32 == 0 {
		goto s
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aN
	Q = b + 160
	at = 0
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	aX = *(*float64)(unsafe.Add(a, uint32(b+112)))
	p = R + base.I32_trunc_sat_f64_u(aX)
	au = *(*int32)(unsafe.Add(a, uint32(p)+12))
	v = R + au
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v)+19)))
	q = w & 31
	S = *(*int32)(unsafe.Add(a, uint32(p)))
	T = int32(1) << (uint(w) % 32)
	if T < 16 {
		r = at
		goto e
	}
	if 15 < uint32(q) {
		goto t
	}
	n = base.F64_convert_i32_u(int32(5) << (uint(q) % 32))
u:
	if base.F64_gt(n, float64(-2.147483649e+09)) == 0 {
		goto f
	}
	if base.F64_lt(n, float64(2.147483648e+09)) == 0 {
		goto f
	}
	r = base.I32_trunc_sat_f64_s(n)
e:
	x = int32(int64(v) + int64(int32(20)<<(uint(w)%32)))
	if r == 0 {
		goto v
	}
	base.MemoryFill(m, x, int32(0), r)
v:
	if S < 1 {
		goto w
	}
	s = 0
x:
	aw = *(*int32)(unsafe.Add(a, uint32(v+s*20)))
	U = aw
y:
	i = U & int32(int64(int32(2)<<(uint(q)%32))+int64(int32(-1)))
	if T < 32769 {
		goto z
	}
	V = 2
	W = x + int32(uint32(i)>>(uint(V)%32))*20 + i<<(uint(V)%32)&12
	ax = *(*int32)(unsafe.Add(a, uint32(W)))
	if ax != 0 {
		goto g
	}
	X = s + 1
	*(*int32)(unsafe.Add(a, uint32(W))) = X
	y = X
A:
	if y != S {
		s = y
		goto x
	}
w:
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(Q))) = aj
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = aj
	az = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	aA = az & 223
	*(*uint8)(unsafe.Add(a, uint32(p)+4)) = uint8(aA)
s:
	aa = c + g
	z = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+19)))
	ab = int32(int64(aa) + int64(int32(20)<<(uint(z)%32)))
	ac = l3
B:
	j = ac & int32(int64(int32(2)<<(uint(z)%32))+int64(int32(-1)))
	if int32(1)<<(uint(z)%32) < 32769 {
		goto C
	}
	ad = 2
	aB = *(*int32)(unsafe.Add(a, uint32(ab+int32(uint32(j)>>(uint(ad)%32))*20+j<<(uint(ad)%32)&12)))
	A = aB
D:
	if A == 0 {
		goto a
	}
	B = g + -20 + A*20
	C = c + B
	aD = *(*int32)(unsafe.Add(a, uint32(C)))
	if aD != l3 {
		goto E
	}
	ae = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if ae == base.I32_trunc_sat_f64_u(l) {
		e = B
		goto b
	}
	ak = int64(*(*uint8)(unsafe.Add(a, uint32(C)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_s(ae)
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ak
	aO = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aP
	aE = Fn3787(m, b+96, b+80)
	a = m.M
	if aE != 0 {
		e = B
		goto b
	}
E:
	ac = j + 1
	goto B
f:
	av = Fn3683(m, n)
	a = m.M
	r = av
	goto e
t:
	n = base.F64_convert_i32_s(int32(10) << (uint(q) % 32))
	goto u
F:
	Z = s + 1
	*(*uint16)(unsafe.Add(a, uint32(Y))) = uint16(Z)
	y = Z
	goto A
g:
	U = i + 1
	goto y
z:
	Y = x + i>>3*20 + i<<1&14
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if ay == 0 {
		goto F
	}
	goto g
C:
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(ab+j>>3*20+j<<1&14))))
	A = aC
	goto D
d:
	if base.F64_lt(f, float64(0)) != 0 {
		goto G
	}
	af = 2147483647
H:
	if base.F64_ne(f, f) != 0 {
		goto I
	}
	ag = af
J:
	D = ag
	goto o
G:
	af = -2147483648
	goto H
I:
	ag = 0
	goto J
m:
	aT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aW
	Fn1777(m, l0, b+16, b, l3)
	a = m.M
	aJ = m.ExcPending
	if aJ == 0 {
		goto c
	}
n:
	return
}
func Fn2371(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Q, b, R, S, t, g, h, T, U, V, W, X, u, Y, Z, aa int32
	var ab, ac, ad, ae, af, v, w, o, k, ag, ah, ai, i, l, x, aj int32
	var y, e, z, p, ak, al, am, A, an, ao, ap, aq, ar, d, as, at int32
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH int32
	var j, aI, aJ, B, C, aK, aL, aM, aN, aO, aP, aQ, aR, D, E, aS int64
	var aT, aU, aV, F, aW, aX, aY, aZ, a0, a1, a2, a3, a4, G, a5, a6 int64
	var f, a7, q, H, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj int64
	var bk, bl, n, r, I, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw int64
	var bx, by, bz, J int64
	var c, bA, K, L, bB, bC, bD, bE, bF, N, bG, bH, O, bI, s, bJ float64
	var bK, P float64
	_ = T
	Q = m.G0
	b = Q - 2528
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(R-(b+448)) < 131073 {
		goto g
	}
	Fn1427(m, b+448)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
g:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = j
	t = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = base.B2i32(h != 72)
	c = float64(0)
o:
	if h != 72 {
		goto p
	}
	bA = *(*float64)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(bA))))
	L = base.F64_convert_i32_u(U)
q:
	if base.F64_lt(c, L) != 0 {
		goto h
	}
r:
	P = *(*float64)(unsafe.Add(a, uint32(b)+432))
	J = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if J&-129 != 67 {
		goto i
	}
	d = base.I32_trunc_sat_f64_u(P)
	as = *(*int32)(unsafe.Add(a, _consts[56]))
	if as != d {
		goto s
	}
	at = 0
	*(*int32)(unsafe.Add(a, _consts[57])) = at
s:
	au = *(*int32)(unsafe.Add(a, _consts[58]))
	if au != d {
		goto t
	}
	av = 0
	*(*int32)(unsafe.Add(a, _consts[59])) = av
t:
	aw = *(*int32)(unsafe.Add(a, _consts[60]))
	if aw != d {
		goto u
	}
	ax = 0
	*(*int32)(unsafe.Add(a, _consts[61])) = ax
u:
	ay = *(*int32)(unsafe.Add(a, _consts[62]))
	if ay != d {
		goto v
	}
	az = 0
	*(*int32)(unsafe.Add(a, _consts[63])) = az
v:
	aA = *(*int32)(unsafe.Add(a, _consts[64]))
	if aA != d {
		goto w
	}
	aB = 0
	*(*int32)(unsafe.Add(a, _consts[65])) = aB
w:
	aC = *(*int32)(unsafe.Add(a, _consts[66]))
	if aC != d {
		goto x
	}
	aD = 0
	*(*int32)(unsafe.Add(a, _consts[67])) = aD
x:
	aE = *(*int32)(unsafe.Add(a, _consts[68]))
	if aE != d {
		goto y
	}
	aF = 0
	*(*int32)(unsafe.Add(a, _consts[69])) = aF
y:
	aG = *(*int32)(unsafe.Add(a, _consts[70]))
	if aG != d {
		goto i
	}
	aH = 0
	*(*int32)(unsafe.Add(a, _consts[71])) = aH
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	*(*float64)(unsafe.Add(a, uint32(l0))) = P
	m.G0 = b + 2528
	return
a:
	return
h:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = c
	if h != 195 {
		goto d
	}
	if base.F64_ge(c, float64(0)) == 0 {
		goto d
	}
	bB = *(*float64)(unsafe.Add(a, uint32(l1)))
	u = g + base.I32_trunc_sat_f64_u(bB)
	Y = *(*int32)(unsafe.Add(a, uint32(u)))
	if base.F64_lt(c, base.F64_convert_i32_s(Y)) == 0 {
		goto d
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(u+base.I32_trunc_sat_f64_u(c))+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(Z)
z:
	bC = *(*float64)(unsafe.Add(a, uint32(b)+400))
	D = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = 4636526185122103296
	E = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = E
	if D != E {
		goto A
	}
	bD = *(*float64)(unsafe.Add(a, uint32(b)+400))
	if base.F64_ge(bD, float64(97)) != 0 {
		goto j
	}
e:
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = c
	if h != 72 {
		goto B
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto k
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto k
	}
	e = base.I32_trunc_sat_f64_u(c)
C:
	if 2147483646 < uint32(e) {
		goto l
	}
	if base.F64_ne(c, base.F64_convert_i32_u(e)) != 0 {
		goto l
	}
	bG = *(*float64)(unsafe.Add(a, uint32(l1)))
	z = base.I32_trunc_sat_f64_u(bG)
	p = g + z
	ak = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(ak) <= uint32(e) {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(al) <= uint32(e) {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(p)+4))
	f = *(*int64)(unsafe.Add(a, uint32(g+am+e<<3)))
	if f == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(f) {
		goto D
	}
	s = base.F64_reinterpret_i64(f)
	n = 1
m:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = s
	r = n
E:
	I = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if I&4294967167 != 67 {
		goto F
	}
	if r&4294967167 != 67 {
		goto f
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b))) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bp
	Fn3780(m, b+2512, b+16, b)
	a = m.M
	bq = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = br
n:
	by = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bz
	c = base.F64_add(c, float64(1))
	goto o
G:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aN
	W = Fn3800(m, b+336, b+320)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != -1 {
		goto r
	}
	goto h
p:
	aI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aJ
	Fn2465(m, b+2512, b+352)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+2512))
	B = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = K
	C = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = C
	if B != C {
		goto G
	}
	L = K
	goto q
d:
	aO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aR
	Fn2462(m, b+400, b+304, b+288)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto z
j:
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = 4638285403726544896
	F = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = F
	aW = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if aW != F {
		goto H
	}
	bE = *(*float64)(unsafe.Add(a, uint32(b)+400))
	if base.F64_le(bE, float64(122)) == 0 {
		goto e
	}
I:
	if D == 1 {
		N = bC
		goto J
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a2
	Fn1523(m, b+2512, b+208)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	bF = *(*float64)(unsafe.Add(a, uint32(b)+2512))
	N = bF
J:
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_add(N, float64(-32))
	v = 72
	w = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[31]))))
	o = t * 12
	k = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[32])))
	ag = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[33])))
	if uint32(ag) <= uint32(k) {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[32]))) = k + w
	ah = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*uint8)(unsafe.Add(a, uint32(ah+int32(uint32(k)>>4)))) = uint8(v)
	i = k
L:
	l = g + i
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = i + 16
	x = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = x
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a4
	Fn3768(m, i, x, b+192)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(i)
	G = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = G
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a5
	Fn2214(m, b+416, b+176)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	r = a6
	goto E
A:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aV
	ab = Fn3800(m, b+272, b+256)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if 1 < uint32(ab) {
		goto e
	}
	goto j
H:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a0
	ad = Fn3800(m, b+240, b+224)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if 0 < ad {
		goto e
	}
	goto I
K:
	ai = Fn3696(m, w, v)
	a = m.M
	i = ai
	goto L
c:
	bl = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	bI = *(*float64)(unsafe.Add(a, uint32(b)+2512))
	s = bI
	n = bl
	goto m
B:
	if h&-129 != 67 {
		goto M
	}
	bd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bg
	Fn1679(m, b+2512, b+128, b+112)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto c
k:
	if base.F64_gt(c, float64(0)) != 0 {
		goto N
	}
	y = 0
O:
	e = y
	goto C
N:
	y = -1
	goto O
l:
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bc
	Fn2471(m, b+2512, b+96, b+80)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto c
b:
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(z)
	H = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = H
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a8
	Fn2157(m, b+2512, b+64, e)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto c
D:
	if f&4398046511104 == 0 {
		goto P
	}
	A = b + 2512
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(A))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	bH = *(*float64)(unsafe.Add(a, uint32(b)+2512))
	O = bH
	q = a7
Q:
	if base.I32_wrap_i64(q) != 0 {
		s = O
		n = q
		goto m
	}
	goto b
P:
	O = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	q = int64(uint64(f)>>43) & 255
	goto Q
M:
	bh = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bk
	Fn2471(m, b+2512, b+160, b+144)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto c
f:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bv
	Fn1593(m, b+2512, b+48, b+32)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bx
	goto n
F:
	if I != 1 {
		goto f
	}
	if r != 1 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 1
	bJ = *(*float64)(unsafe.Add(a, uint32(b)+432))
	bK = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_add(bJ, bK)
	goto n
}
func Fn2515(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var y, bQ, b, ad, g, aB, aC, i, B, h, aD, r, l, o, j, k int32
	var ae, aE, aF, bR, aG, P, af, u, bS, bT, bU, aH, aI, aJ, bV, bW int32
	var bX, n, bY, bZ, b0, ag, b1, b2, b3, ah, b4, b5, aK, b6, b7, b8 int32
	var b9, c, Q, ca, v, aL, aM, aN, aO, aP, R, aQ, S, T, ai, aR int32
	var aS, aj, aT, ak, aU, aV, cb, C, cc, cd, aW, al, am, D, aX, ce int32
	var cf, aY, cg, aZ, a0, f, z, E, F, a1, a2, ch, G, ci, a3, cj int32
	var a4, a5, ck, cl, cm, a6, a7, cn, co, cp, cq, H, cr, a8, cs, a9 int32
	var ba, ct, cu, cv, an, ao, bb, bc, cw, bd, be, ap, U, cx, cy, cz int32
	var cA, s, cB, cC, cD, aq, cE, cF, cG, ar, cH, cI, bf, cJ, cK, cL int32
	var cM, V, cN, bg, d, I, bh, w, bi, bj, bk, bl, bm, W, bn, X int32
	var Y, as, bo, bp, at, bq, au, br, bs, av, Z, cO, J, cP, cQ, cR int32
	var K, cS, cT, bt, aw, ax, L, bu, cU, cV, bv, cW, bw, bx, by, e int32
	var t, x, bz, bA, cX, N, cY, bB, cZ, bC, bD, c0, c1, c2, c3, c4 int32
	var c5, c6, bE, A, c7, c8, bF, bG, aa, c9, da, db, O, dc, bH, dd int32
	var bI, bJ, de, df, ay, dg, bK, bL, az, bM, bN, dh, aA, di, dj, dk int32
	var dl, dm, dn, do, dp int32
	var dq, dr, ds, dt, du, dv, p, dw, dx, dy, dz, dA, dB, dC, dD, dE int64
	var dF, dG, ab, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT int64
	var dU, dV, dW, dX, dY, q, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8 int64
	var d9, bO, bP, ac, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el int64
	var em, en, eo, ep, eq, er, es, et, eu, ev, ew int64
	_, _, _, _, _, _, _ = cb, cd, ce, cm, cR, cT, cU
	y = 0
	bQ = m.G0
	b = bQ - 352
	m.G0 = b
	ad = l1 & 7
	if ad == 2 {
		goto u
	}
	g = 39
v:
	aB = l7 << 3
	aC = aB + 168
	i = aC
	B = b
	h = ad
	aD = -1
	r = y
	l = y
	o = y
	j = y
	k = y
	ae = y
w:
	switch aD + -1 {
	case 0:
		f = i
		z = h
		E = j
		F = k
		a1 = ae
		goto i
	case 1:
		by = B
		e = r
		t = l
		x = o
		bz = ae
		goto j
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[144])) = 9
	switch ad + -2 {
	case 0, 2:
		goto x
	default:
	}
	if 1024 < uint32(aC) {
		goto y
	}
	an = B - (aB+183)&-16
	m.G0 = an
	bg = an
	d = an
	I = o
	bh = 0
z:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = k
	dT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dY
	w = 0
	bi = b + 152
	bj = b + 136
	bk = b + 120
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = w
	q = 0
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = q
	dZ = *(*int64)(unsafe.Add(a, uint32(bi)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(bi)))
	*(*int64)(unsafe.Add(a, uint32(d))) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(bj)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(bj)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(bk)))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(bk)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = d4
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+132)) = l7
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = l4
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = bh
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+96)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+104)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+136)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+144)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+152)) = w
	if l7 < 1 {
		goto k
	}
	bl = l7 & 3
	if uint32(l7) < 4 {
		bo = w
		goto A
	}
	bm = 0
	W = bm
	bn = bm
B:
	X = d + w + W
	Y = l8 + W
	d5 = *(*int64)(unsafe.Add(a, uint32(Y)))
	*(*int64)(unsafe.Add(a, uint32(X+168))) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(Y+8)))
	*(*int64)(unsafe.Add(a, uint32(X+176))) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(Y+16)))
	*(*int64)(unsafe.Add(a, uint32(X+184))) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(Y+24)))
	*(*int64)(unsafe.Add(a, uint32(X+192))) = d8
	as = bn + 4
	if l7&2147483644 != as {
		W = W + 32
		bn = as
		goto B
	}
	if bl == 0 {
		goto k
	}
	bo = as
A:
	bp = bo << 3
	at = w + bp + d + 168
	bq = bl
	au = l8 + bp
C:
	d9 = *(*int64)(unsafe.Add(a, uint32(au)))
	*(*int64)(unsafe.Add(a, uint32(at))) = d9
	br = 8
	bs = bq + -1
	if bs != 0 {
		at = at + br
		bq = bs
		au = au + br
		goto C
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = k
	av = 0
	Z = Fn3674(m, 2, 32)
	a = m.M
	cO = *(*int32)(unsafe.Add(a, _consts[1]))
	J = Z + cO
	*(*uint8)(unsafe.Add(a, uint32(J)+32)) = uint8(av)
	bO = 0
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = bO
	bP = -2251799813685248
	*(*int64)(unsafe.Add(a, uint32(J))) = bP
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = bO
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = bP
	cP = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*uint8)(unsafe.Add(a, uint32(Z+cP)+33)) = uint8(av)
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 32
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(Z)
	cQ = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*uint8)(unsafe.Add(a, uint32(Z+cQ)+34)) = uint8(av)
	cR = 0
	K = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, _consts[15])) = K + 1
	cS = *(*int32)(unsafe.Add(a, _consts[16]))
	if K < cS {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = k
	cT = 0
	bt = *(*int32)(unsafe.Add(a, _consts[15]))
	aw = *(*int32)(unsafe.Add(a, _consts[16]))
	if bt <= aw {
		bu = aw
		goto D
	}
	ax = aw
E:
	if ax != 0 {
		goto F
	}
	L = 8
G:
	if L < bt {
		ax = L
		goto E
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = L
	bu = L
D:
	cU = 0
	cV = *(*int32)(unsafe.Add(a, _consts[17]))
	bv = Fn1423(m, cV, bu*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[17])) = bv
	if bv != 0 {
		goto l
	}
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	g = 38
	goto v
H:
	m.G0 = b + 352
	return
e:
	goto H
m:
	dg = int32(m.ExcTag)
	ew = int64(m.ExcVals[0])
	m.ExcPending = 0
	if dg == 0 {
		goto I
	}
	m.ExcPending = 1
J:
	return
j:
	if bz != 0 {
		goto K
	}
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ac
	bA = b + 72
	cX = *(*int32)(unsafe.Add(a, uint32(e)+136))
	switch cX {
	case 0:
		goto a
	default:
	case 2:
		goto L
	}
	Fn3697(m, 33561723)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	co = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = z
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = F
	cp = *(*int32)(unsafe.Add(a, uint32(f)+112))
	*(*int32)(unsafe.Add(a, _consts[145])) = cp
	dL = *(*int64)(unsafe.Add(a, _consts[146]))
	dM = *(*int64)(unsafe.Add(a, uint32(f)+96))
	*(*int64)(unsafe.Add(a, _consts[146])) = dM
	*(*int64)(unsafe.Add(a, uint32(f)+80)) = dL
	dN = *(*int64)(unsafe.Add(a, _consts[147]))
	dO = *(*int64)(unsafe.Add(a, uint32(f)+104))
	*(*int64)(unsafe.Add(a, _consts[147])) = dO
	*(*int64)(unsafe.Add(a, uint32(f)+88)) = dN
	cq = *(*int32)(unsafe.Add(a, uint32(f)+156))
	*(*int32)(unsafe.Add(a, _consts[148])) = cq
	H = *(*int32)(unsafe.Add(a, uint32(f)+116))
	if H == co {
		goto g
	}
	cr = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[124]))
	if a8 == cr {
		goto g
	}
	if uint32(H) < uint32(a8) {
		goto N
	}
	cs = *(*int32)(unsafe.Add(a, _consts[125]))
	a9 = int32(uint32(H) >> 5)
	ba = cs + a9&134217472 + a9&224
	dP = *(*int64)(unsafe.Add(a, uint32(ba)))
	dQ = *(*int64)(unsafe.Add(a, uint32(ba)+16))
	if dP&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(H)>>4)))%64))&(dQ^-1) == 0 {
		goto g
	}
N:
	ct = *(*int32)(unsafe.Add(a, _consts[126]))
	cu = 1
	*(*uint8)(unsafe.Add(a, uint32(ct+int32(uint32(H)>>9)))) = uint8(cu)
g:
	*(*int64)(unsafe.Add(a, uint32(f)+136)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = F
	dR = *(*int64)(unsafe.Add(a, _consts[19]))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dR
	dS = *(*int64)(unsafe.Add(a, _consts[18]))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dS
	Fn3692(m, b+184)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		ay = B
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = base.I64_extend_i32_u(a7)
	cn = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(cn)
	goto e
i:
	if a1 != 0 {
		goto M
	}
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ab
	a2 = b + 168
	ch = *(*int32)(unsafe.Add(a, uint32(f)+136))
	switch ch {
	case 0:
		goto b
	default:
	case 2:
		goto O
	}
	Fn3697(m, 33561723)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = g
	aE = l7 << 3
	aF = aE + 168
	if uint32(aF) < 8193 {
		goto P
	}
	bR = Fn3696(m, aF, g)
	a = m.M
	n = bR
f:
	if n < 1 {
		goto c
	}
	bY = 0
	bZ = *(*int32)(unsafe.Add(a, _consts[124]))
	if bZ == bY {
		goto c
	}
	b0 = *(*int32)(unsafe.Add(a, _consts[127]))
	ag = int32(uint32(n) >> 13)
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(b0+ag))))
	switch b1 + -1 {
	case 0:
		goto Q
	case 1:
		goto R
	default:
	}
c:
	b9 = *(*int32)(unsafe.Add(a, _consts[1]))
	c = b9 + n
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = g
	Q = c + 116
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = Q
	ca = *(*int32)(unsafe.Add(a, uint32(c)+116))
	dq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dv
	v = 0
	aL = b + 232
	aM = b + 216
	aN = b + 200
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = v
	p = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = p
	dw = *(*int64)(unsafe.Add(a, uint32(aL)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(aL)))
	*(*int64)(unsafe.Add(a, uint32(c))) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(aM)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(aM)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(aN)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(aN)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = dB
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = l7
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = ca
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = v
	if l7 < 1 {
		goto o
	}
	aO = l7 & 3
	if uint32(l7) < 4 {
		aR = v
		goto S
	}
	aP = 0
	R = aP
	aQ = aP
T:
	S = c + v + R
	T = l8 + R
	dC = *(*int64)(unsafe.Add(a, uint32(T)))
	*(*int64)(unsafe.Add(a, uint32(S+168))) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(T+8)))
	*(*int64)(unsafe.Add(a, uint32(S+176))) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(T+16)))
	*(*int64)(unsafe.Add(a, uint32(S+184))) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(T+24)))
	*(*int64)(unsafe.Add(a, uint32(S+192))) = dF
	ai = aQ + 4
	if l7&2147483644 != ai {
		R = R + 32
		aQ = ai
		goto T
	}
	if aO == 0 {
		goto o
	}
	aR = ai
S:
	aS = aR << 3
	aj = v + aS + c + 168
	aT = aO
	ak = l8 + aS
U:
	dG = *(*int64)(unsafe.Add(a, uint32(ak)))
	*(*int64)(unsafe.Add(a, uint32(aj))) = dG
	aU = 8
	aV = aT + -1
	if aV != 0 {
		aj = aj + aU
		aT = aV
		ak = ak + aU
		goto U
	}
o:
	if l1&32 != 0 {
		goto V
	}
	a6 = Q
	a7 = g
	goto n
P:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aE+175)>>3))+uint32(_consts[130]))))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(aG<<1)+uint32(_consts[31]))))
	af = aG * 12
	u = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[32])))
	bS = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[33])))
	if uint32(bS) <= uint32(u) {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[32]))) = u + P
	bT = 0
	bU = *(*int32)(unsafe.Add(a, _consts[34]))
	if g == 250 {
		goto X
	}
	aH = bT
Y:
	if uint32(g) < 196 {
		goto Z
	}
	aI = aH
aa:
	if g != 0 {
		goto ab
	}
	aJ = -2
ac:
	*(*uint8)(unsafe.Add(a, uint32(bU+int32(uint32(u)>>4)))) = uint8(aJ)
	if g != 0 {
		n = u
		goto f
	}
	if P == 0 {
		n = u
		goto f
	}
	bV = 0
	bW = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, bW+u, bV, P)
	n = u
	goto f
W:
	bX = Fn3696(m, P, g)
	a = m.M
	n = bX
	goto f
X:
	aH = g
	goto Y
Z:
	aI = g
	goto aa
ab:
	aJ = aI
	goto ac
p:
	b8 = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*uint8)(unsafe.Add(a, uint32(b8+int32(uint32(n)>>4)))) = uint8(g)
	goto c
R:
	if n&8191 != 0 {
		goto c
	}
	goto p
Q:
	b2 = 0
	b3 = *(*int32)(unsafe.Add(a, _consts[128]))
	ah = b3 + ag*12
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+2)))
	if b4&8 == b2 {
		aK = ag
		goto ad
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	aK = b5
ad:
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(ah))))
	b7 = base.I32_rem_u_s(n-aK<<13, b6)
	if b7 == 0 {
		goto p
	}
	goto c
V:
	cb = 0
	C = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, _consts[15])) = C + 1
	cc = *(*int32)(unsafe.Add(a, _consts[16]))
	if C < cc {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = g
	cd = 0
	aW = *(*int32)(unsafe.Add(a, _consts[15]))
	al = *(*int32)(unsafe.Add(a, _consts[16]))
	if aW <= al {
		aX = al
		goto ae
	}
	am = al
af:
	if am != 0 {
		goto ag
	}
	D = 8
ah:
	if D < aW {
		am = D
		goto af
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = D
	aX = D
ae:
	ce = 0
	cf = *(*int32)(unsafe.Add(a, _consts[17]))
	aY = Fn1423(m, cf, aX*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[17])) = aY
	if aY != 0 {
		goto q
	}
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	cg = *(*int32)(unsafe.Add(a, _consts[17]))
	aZ = cg + C*164
	a0 = b + 252
	if a0 == 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a0
	f = c
	z = C
	E = Q
	F = g
	a1 = 0
	goto i
ag:
	D = am << 1
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	*(*int32)(unsafe.Add(a, _consts[15])) = z
	a6 = E
	a7 = F
	goto n
b:
	cm = Fn3816(m, f)
	a = m.M
	goto aj
O:
	*(*int64)(unsafe.Add(a, uint32(f)+148)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+144)) = 0
	dH = *(*int64)(unsafe.Add(a, uint32(a2)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+72)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(a2)))
	*(*int64)(unsafe.Add(a, uint32(f)+64)) = dI
	G = *(*int32)(unsafe.Add(a, uint32(f)+116))
	if G == 0 {
		goto b
	}
	ci = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[124]))
	if a3 == ci {
		goto b
	}
	if uint32(G) < uint32(a3) {
		goto ak
	}
	cj = *(*int32)(unsafe.Add(a, _consts[125]))
	a4 = int32(uint32(G) >> 5)
	a5 = cj + a4&134217472 + a4&224
	dJ = *(*int64)(unsafe.Add(a, uint32(a5)))
	dK = *(*int64)(unsafe.Add(a, uint32(a5)+16))
	if dJ&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(G)>>4)))%64))&(dK^-1) == 0 {
		goto b
	}
ak:
	ck = *(*int32)(unsafe.Add(a, _consts[126]))
	cl = 1
	*(*uint8)(unsafe.Add(a, uint32(ck+int32(uint32(G)>>9)))) = uint8(cl)
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = k
	ao = 247
	bb = l7 << 3
	bc = bb + 168
	if uint32(bc) < 8193 {
		goto al
	}
	cw = Fn3696(m, bc, ao)
	a = m.M
	s = cw
r:
	if s < 1 {
		goto d
	}
	cB = 0
	cC = *(*int32)(unsafe.Add(a, _consts[124]))
	if cC == cB {
		goto d
	}
	cD = *(*int32)(unsafe.Add(a, _consts[127]))
	aq = int32(uint32(s) >> 13)
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(cD+aq))))
	switch cE + -1 {
	case 0:
		goto am
	case 1:
		goto an
	default:
	}
d:
	cM = *(*int32)(unsafe.Add(a, _consts[1]))
	V = cM + s
	*(*int32)(unsafe.Add(a, uint32(V)+116)) = s
	cN = *(*int32)(unsafe.Add(a, uint32(V)+116))
	bg = B
	d = V
	I = V
	bh = cN
	goto z
al:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bb+175)>>3))+uint32(_consts[130]))))
	be = int32(*(*uint16)(unsafe.Add(a, uint32(bd<<1)+uint32(_consts[31]))))
	ap = bd * 12
	U = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[32])))
	cx = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[33])))
	if !(uint32(cx) <= uint32(U)) {
		*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[32]))) = U + be
		cy = 0
		cz = *(*int32)(unsafe.Add(a, _consts[34]))
		*(*uint8)(unsafe.Add(a, uint32(cz+int32(uint32(U)>>4)))) = uint8(cy)
		s = U
		goto r
	}
	cA = Fn3696(m, be, ao)
	a = m.M
	s = cA
	goto r
s:
	cL = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*uint8)(unsafe.Add(a, uint32(cL+int32(uint32(s)>>4)))) = uint8(ao)
	goto d
an:
	if s&8191 != 0 {
		goto d
	}
	goto s
am:
	cF = 0
	cG = *(*int32)(unsafe.Add(a, _consts[128]))
	ar = cG + aq*12
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+2)))
	if cH&8 == cF {
		bf = aq
		goto ao
	}
	cI = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	bf = cI
ao:
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(ar))))
	cK = base.I32_rem_u_s(s-bf<<13, cJ)
	if cK == 0 {
		goto s
	}
	goto d
l:
	cW = *(*int32)(unsafe.Add(a, _consts[17]))
	bw = cW + K*164
	bx = b + 252
	if bx == 0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(bw))) = bx
	by = bg
	e = d
	t = K
	x = I
	bz = 0
	goto j
F:
	L = ax << 1
	goto G
ap:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	c9 = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = t
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = k
	da = *(*int32)(unsafe.Add(a, uint32(e)+112))
	*(*int32)(unsafe.Add(a, _consts[145])) = da
	em = *(*int64)(unsafe.Add(a, _consts[146]))
	en = *(*int64)(unsafe.Add(a, uint32(e)+96))
	*(*int64)(unsafe.Add(a, _consts[146])) = en
	*(*int64)(unsafe.Add(a, uint32(e)+80)) = em
	eo = *(*int64)(unsafe.Add(a, _consts[147]))
	ep = *(*int64)(unsafe.Add(a, uint32(e)+104))
	*(*int64)(unsafe.Add(a, _consts[147])) = ep
	*(*int64)(unsafe.Add(a, uint32(e)+88)) = eo
	db = *(*int32)(unsafe.Add(a, uint32(e)+156))
	*(*int32)(unsafe.Add(a, _consts[148])) = db
	O = *(*int32)(unsafe.Add(a, uint32(e)+116))
	if O == c9 {
		goto h
	}
	dc = 0
	bH = *(*int32)(unsafe.Add(a, _consts[124]))
	if bH == dc {
		goto h
	}
	if uint32(O) < uint32(bH) {
		goto aq
	}
	dd = *(*int32)(unsafe.Add(a, _consts[125]))
	bI = int32(uint32(O) >> 5)
	bJ = dd + bI&134217472 + bI&224
	eq = *(*int64)(unsafe.Add(a, uint32(bJ)))
	er = *(*int64)(unsafe.Add(a, uint32(bJ)+16))
	if eq&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(O)>>4)))%64))&(er^-1) == 0 {
		goto h
	}
aq:
	de = *(*int32)(unsafe.Add(a, _consts[126]))
	df = 1
	*(*uint8)(unsafe.Add(a, uint32(de+int32(uint32(O)>>9)))) = uint8(df)
h:
	*(*int64)(unsafe.Add(a, uint32(e)+136)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = k
	es = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = es
	et = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = et
	eu = *(*int64)(unsafe.Add(a, _consts[18]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eu
	ev = *(*int64)(unsafe.Add(a, _consts[19]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ev
	Fn1630(m, b+256, b+104, b+88)
	a = m.M
	goto e
ar:
	c3 = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = t
	if c2 == c3 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = e
	ee = *(*int64)(unsafe.Add(a, uint32(e)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(e)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eh
	Fn1561(m, b+272, b+56, b+40)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		ay = by
		goto m
	}
	goto e
a:
	c2 = Fn3816(m, e)
	a = m.M
	goto ar
L:
	*(*int64)(unsafe.Add(a, uint32(e)+148)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+144)) = 0
	ea = *(*int64)(unsafe.Add(a, uint32(bA)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+72)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(bA)))
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = eb
	N = *(*int32)(unsafe.Add(a, uint32(e)+116))
	if N == 0 {
		goto a
	}
	cY = 0
	bB = *(*int32)(unsafe.Add(a, _consts[124]))
	if bB == cY {
		goto a
	}
	if uint32(N) < uint32(bB) {
		goto at
	}
	cZ = *(*int32)(unsafe.Add(a, _consts[125]))
	bC = int32(uint32(N) >> 5)
	bD = cZ + bC&134217472 + bC&224
	ec = *(*int64)(unsafe.Add(a, uint32(bD)))
	ed = *(*int64)(unsafe.Add(a, uint32(bD)+16))
	if ec&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(N)>>4)))%64))&(ed^-1) == 0 {
		goto a
	}
at:
	c0 = *(*int32)(unsafe.Add(a, _consts[126]))
	c1 = 1
	*(*uint8)(unsafe.Add(a, uint32(c0+int32(uint32(N)>>9)))) = uint8(c1)
	goto a
as:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = k
	c5 = *(*int32)(unsafe.Add(a, uint32(e)+116))
	if c5 == 0 {
		goto au
	}
	aa = e
av:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = k
	ei = *(*int64)(unsafe.Add(a, uint32(aa)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(aa)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = el
	Fn3811(m, b+24, aa, b+8)
	a = m.M
	goto e
au:
	c6 = *(*int32)(unsafe.Add(a, uint32(e)+128))
	bE = 0
	A = Fn3813(m, 247, c6, bE)
	a = m.M
	c7 = *(*int32)(unsafe.Add(a, uint32(A)+116))
	c8 = *(*int32)(unsafe.Add(a, uint32(e)+128))
	bF = c8 + 168
	if bF == bE {
		goto aw
	}
	base.MemoryCopy(m, A, e, bF)
aw:
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(A)+132)) = bG
	*(*int32)(unsafe.Add(a, uint32(A)+116)) = c7
	*(*int32)(unsafe.Add(a, uint32(A)+112)) = bG
	aa = A
	goto av
I:
	bK = int32(ew)
	m.G0 = ay
	bL = *(*int32)(unsafe.Add(a, uint32(bK+4)))
	az = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = b + 252
	bN = *(*int32)(unsafe.Add(a, uint32(az)+4))
	if bN == 0 {
		goto t
	}
	if bM == 0 {
		goto t
	}
	dh = *(*int32)(unsafe.Add(a, uint32(az)))
	if dh == bM {
		goto ax
	}
	aA = 0
ay:
	if aA != 0 {
		di = *(*int32)(unsafe.Add(a, uint32(b)+348))
		dj = *(*int32)(unsafe.Add(a, uint32(b)+344))
		dk = *(*int32)(unsafe.Add(a, uint32(b)+340))
		dl = *(*int32)(unsafe.Add(a, uint32(b)+336))
		dm = *(*int32)(unsafe.Add(a, uint32(b)+332))
		dn = *(*int32)(unsafe.Add(a, uint32(b)+328))
		do = *(*int32)(unsafe.Add(a, uint32(b)+324))
		i = dj
		B = ay
		h = dl
		aD = aA
		r = dn
		l = do
		o = dm
		j = dk
		k = di
		ae = bL
		goto w
	}
	Fn21(m, az, bL)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	aA = bN
	goto ay
}
