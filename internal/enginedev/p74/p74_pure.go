package p74

import (
	base "github.com/rin2yh/goreact/internal/enginedev/base"
	_ "github.com/rin2yh/goreact/internal/enginedev/p73"
	"unsafe"
)

func Fn80(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var H, a, I, J, K, d, L, N, O, P, Q, R, S, j, T, U int32
	var f, V, W, X, Y, Z, aa int32
	var c, k, ab, ac, ad, g, ae, af, ag, ah, l, n, o, p, ai, aj int64
	var ak, al, am, an, q, ao, ap, aq, r, s, e, t, ar, as, at, au int64
	var av, aw, ax, ay, az, u, v, aA, aB, aC, aD, w, aE, aF, x, aG int64
	var aH, aI, aJ, h, aK, aL, aM, y, z, A, B, aN, aO, aP, aQ, aR int64
	var aS, aT, aU, C int64
	var aV, i, D, aW, aX, E, aY, aZ, F, G float64
	H = m.G0
	a = H - 2784
	m.G0 = a
	if 33030144 <= uint32(a+720) {
		goto e
	}
	I = *(*int32)(unsafe.Add(b, _consts[5]))
	if uint32(I-(a+720)) < 131073 {
		goto e
	}
	Fn1428(m, a+720)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = c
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
	K = *(*int32)(unsafe.Add(b, _consts[0]))
	d = K + l1
	k = int64(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[1]))))
	aV = *(*float64)(unsafe.Add(b, uint32(d)+uint32(_consts[2])))
	*(*float64)(unsafe.Add(b, uint32(a)+688)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = k
	ab = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = ad
	Fn2484(m, a+2768, a+464, a+448)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	i = *(*float64)(unsafe.Add(b, uint32(a)+2768))
	g = *(*int64)(unsafe.Add(b, uint32(a)+2776))
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = g
	*(*float64)(unsafe.Add(b, uint32(a)+2768)) = i
	if 1 < uint64(g+-1) {
		goto i
	}
	D = float64(0)
	if base.F64_gt(i, D)|base.F64_lt(i, D) != 1 {
		goto c
	}
f:
	aW = *(*float64)(unsafe.Add(b, uint32(d)+uint32(_consts[6])))
	*(*float64)(unsafe.Add(b, uint32(a)+688)) = aW
	q = int64(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[7]))))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = q
	ao = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	ap = *(*int64)(unsafe.Add(b, uint32(l3)))
	aq = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = ao
	Fn2472(m, a+624, a+320, a+304)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(b, uint32(a)+632))
	if S == 0 {
		goto j
	}
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = 2
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = 0
g:
	f = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if f < 6 {
		goto d
	}
	aZ = *(*float64)(unsafe.Add(b, uint32(l2)))
	if base.B2i32(f == 7)&base.B2i32(base.I32_trunc_sat_f64_u(aZ) == 0) != 0 {
		goto d
	}
	if f|128 == 195 {
		goto d
	}
	u = 195
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = u
	v = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = v
	aA = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = u
	Fn1766(m, a+704, a+192, a+176)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
k:
	w = 195
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = w
	aE = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = aF
	x = 4684511346459410432
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = w
	Fn1711(m, a+608, a+160, a+144)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = aJ
	Fn2484(m, a+2768, a+128, a+112)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(b, uint32(a)+2776))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = h
	aK = *(*int64)(unsafe.Add(b, uint32(a)+2768))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = aK
	if 1 < uint64(h+-1) {
		goto l
	}
	F = *(*float64)(unsafe.Add(b, uint32(a)+704))
	G = float64(0)
	if base.F64_gt(F, G)|base.F64_lt(F, G) != 1 {
		goto b
	}
h:
	C = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = C
	*(*int64)(unsafe.Add(b, uint32(l0))) = C
	m.G0 = a + 2784
	return
a:
	return
c:
	ag = *(*int64)(unsafe.Add(b, _consts[3]))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = ag
	ah = *(*int64)(unsafe.Add(b, _consts[4]))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = ah
	Fn3808(m, a+672, a+416, 84800, 1182176)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = l
	n = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = l
	Fn3808(m, a+640, a+400, 84816, 1182248)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	o = 195
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = o
	p = 4684507498168713216
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = o
	ai = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = aj
	ak = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = al
	am = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = am
	an = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = an
	Fn2470(m, a+2768, a+384, a+368, a+352, a+336)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto f
i:
	if g == 0 {
		goto c
	}
	ae = *(*int64)(unsafe.Add(b, uint32(a)+2776))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+2768))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = af
	N = Fn3682(m, a+432)
	b = m.M
	if N != 0 {
		goto f
	}
	goto c
j:
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = 2
	aX = *(*float64)(unsafe.Add(b, uint32(a)+624))
	j = base.I32_trunc_sat_f64_u(aX)
	if j != 0 {
		goto m
	}
	E = float64(1)
n:
	*(*float64)(unsafe.Add(b, uint32(a)+704)) = E
	if j != 0 {
		goto g
	}
	r = 4679808460349505536
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = r
	s = 6
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = s
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = e
	t = 7
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = e
	ar = int64(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[7]))))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = ar
	aY = *(*float64)(unsafe.Add(b, uint32(d)+uint32(_consts[6])))
	*(*float64)(unsafe.Add(b, uint32(a)+672)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = e
	Fn2096(m, a+656, a+288, a+272, a+256)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = as
	at = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = at
	au = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = ax
	Fn2467(m, a+2768, a+240, a+224, a+208)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(b, uint32(a)+2776))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+2768))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = az
	goto g
m:
	E = float64(0)
	goto n
d:
	aC = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = aD
	goto k
b:
	y = 1
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = y
	z = 4611686018427387904
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = z
	A = 0
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = A
	B = 2
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = B
	aN = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = B
	Fn81(m, a+2768, l1, a+80, a+64, a+48, a+32)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a))) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aU
	Fn2493(m, a+2768, a+16, a)
	b = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto h
l:
	if h == 0 {
		goto b
	}
	aL = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = aM
	Y = Fn3682(m, a+96)
	b = m.M
	if Y != 0 {
		goto h
	}
	goto b
	goto b
}
func Fn144(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var h, Y, b, y, z, i, j, k, q, A, Z, aa, ab, ac, c, ad int32
	var ae, l, n, o, af, ag, ah, ai, B, C, aj, ak, D, r, s, p int32
	var E, al, am, F, an, G, ao, H, I, e, f, g, d, J, ap, aq int32
	var ar, as, at, au, av, aw, ax, ay, az, aA, aB, t, u, v, aC, K int32
	var L, w, N, O, aD, x, aE, aF, aG, aH, aI int32
	var P, Q, aJ, aK, R, aL, aM, aN, aO, aP, S, aQ, aR, aS, aT, aU int64
	var aV, aW, T, U, V, aX, aY, aZ, a0, a1, a2, W, a3, a4, a5, a6 int64
	var a7, a8, a9, ba, bb, X, bc, bd int64
	var be, bf, bg, bh, bi, bj, bk float64
	_, _, _, _ = ak, al, at, av
	h = 0
	Y = m.G0
	b = Y - 4496
	m.G0 = b
	y = 33030144
	z = -1
	i = h
	j = h
	k = h
	q = h
	A = h
j:
	if z == 1 {
		e = i
		f = j
		g = k
		d = q
		J = A
		goto c
	}
	if uint32(y) <= uint32(b+352) {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(Z-(b+352)) < 131073 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = q
	Fn1428(m, b+352)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
d:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = ab
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = P
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	c = ac + l1
	ad = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[12]))) = uint8(ad)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[13]))) = 4681264213744680960
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = c
	Fn3725(m, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = c
	Fn908(m, b+264, l1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = c
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(c)+912)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = Q
	be = *(*float64)(unsafe.Add(a, uint32(c)+904))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = be
	l = b + 328
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = l
	n = c + 912
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	o = c + 904
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Q
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aJ
	Fn3808(m, b+248, b+160, 86896, 1407392)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	bf = *(*float64)(unsafe.Add(a, uint32(b)+248))
	aK = *(*int64)(unsafe.Add(a, uint32(b)+256))
	R = int64(*(*uint8)(unsafe.Add(a, uint32(c)+912)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = R
	bg = *(*float64)(unsafe.Add(a, uint32(c)+904))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aK
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = bf
	aL = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[14]))))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aL
	bh = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[15])))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = bh
	if R != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = c
	Fn3696(m, 42, 84208)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
e:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 4496
	return
l:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bd
	goto b
m:
	if W == 0 {
		goto n
	}
	ba = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bb
	goto b
a:
	aC = int32(m.ExcTag)
	a9 = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aC == 0 {
		goto o
	}
	m.ExcPending = 1
p:
	return
c:
	if J != 0 {
		goto q
	}
	if uint32(y) <= uint32(b+2432) {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(ap-(b+2432)) < 131073 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	Fn1428(m, b+2432)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	Fn909(m, b+2416, l1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	S = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[16]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = S
	bi = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[17])))
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = bi
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = S
	aT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aU
	Fn1260(m, b+216, l1, b+112, b+96, b+80)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = au + -1
	aV = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 2
r:
	V = int64(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*int64)(unsafe.Add(a, uint32(f))) = V
	bj = *(*float64)(unsafe.Add(a, uint32(g)))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = bj
	if V != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	Fn3696(m, 42, 84208)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto e
k:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = c
	aM = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aP
	Fn1560(m, b+232, b+144, 86896, b+128, 1407464, 1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = 0
	B = *(*int32)(unsafe.Add(a, _consts[18]))
	C = B + 1
	*(*int32)(unsafe.Add(a, _consts[18])) = C
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = ai
	aj = *(*int32)(unsafe.Add(a, _consts[19]))
	if B < aj {
		G = C
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = c
	ak = 0
	D = *(*int32)(unsafe.Add(a, _consts[18]))
	r = *(*int32)(unsafe.Add(a, _consts[19]))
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
	*(*int32)(unsafe.Add(a, _consts[19])) = p
	E = p
t:
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[20]))
	F = Fn1424(m, am, E*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[20])) = F
	if F != 0 {
		goto x
	}
	Fn2090(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ao = *(*int32)(unsafe.Add(a, _consts[20]))
	H = ao + G*164 + -164
	I = b + 180
	if I == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	e = n
	f = l
	g = o
	d = c
	J = 0
	goto c
x:
	an = *(*int32)(unsafe.Add(a, _consts[18]))
	G = an
	goto g
v:
	p = s << 1
	goto w
y:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = aw + -1
	T = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = T
	U = *(*int64)(unsafe.Add(a, _consts[22]))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 1
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	aX = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a0
	Fn1560(m, b+184, b+64, 86896, b+48, 1411136, 1)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if az != 1 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b))) = a2
	Fn3694(m, b)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto e
z:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+300))
	W = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if aB != 2 {
		goto m
	}
	if W == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a6
	t = b + 32
	u = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if u < 6 {
		goto h
	}
	if u&2147483519 == 67 {
		goto h
	}
	bk = *(*float64)(unsafe.Add(a, uint32(t)))
	if base.B2i32(u != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bk) != 0) != 0 {
		v = t
		goto A
	}
h:
	v = b + 16
A:
	a7 = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a8
	goto b
o:
	K = int32(a9)
	m.G0 = b
	L = *(*int32)(unsafe.Add(a, uint32(K+4)))
	w = *(*int32)(unsafe.Add(a, uint32(K)))
	N = b + 180
	O = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if O == 0 {
		goto i
	}
	if N == 0 {
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, uint32(w)))
	if aD == N {
		goto B
	}
	x = 0
C:
	if x != 0 {
		aE = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
		aF = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
		aG = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
		aH = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
		z = x
		i = aG
		j = aH
		k = aF
		q = aE
		A = L
		goto j
	}
	Fn21(m, w, L)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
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
	x = O
	goto C
n:
	X = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(l0))) = X
	goto b
}
func Fn145(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, Y, b, y, z, i, j, k, q, A, Z, aa, ab, ac, c, ad int32
	var ae, l, n, o, af, ag, ah, ai, B, C, aj, ak, D, r, s, p int32
	var E, al, am, F, an, G, ao, H, I, f, e, g, d, J, ap, aq int32
	var ar, as, at, au, av, aw, ax, ay, az, aA, aB, t, u, v, aC, K int32
	var L, w, N, O, aD, x, aE, aF, aG, aH, aI int32
	var P, Q, aJ, aK, R, aL, aM, aN, aO, aP, aQ, S, aR, aS, aT, aU int64
	var aV, aW, aX, T, U, V, aY, aZ, a0, a1, a2, a3, W, a4, a5, a6 int64
	var a7, a8, a9, ba, bb, bc, X, bd, be int64
	var bf, bg, bh, bi, bj, bk, bl, bm float64
	_, _, _, _ = ak, al, at, av
	h = 0
	Y = m.G0
	b = Y - 4496
	m.G0 = b
	y = 33030144
	z = -1
	i = h
	j = h
	k = h
	q = h
	A = h
j:
	if z == 1 {
		f = i
		e = j
		g = k
		d = q
		J = A
		goto c
	}
	if uint32(y) <= uint32(b+352) {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(Z-(b+352)) < 131073 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = q
	Fn1428(m, b+352)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
d:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = ab
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = P
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	c = ac + l1
	ad = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[12]))) = uint8(ad)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[13]))) = 4681266412767936512
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = c
	Fn3725(m, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = c
	Fn908(m, b+264, l1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = c
	bf = *(*float64)(unsafe.Add(a, uint32(c)+904))
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(c)+912)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = Q
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = bf
	l = b + 328
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = l
	n = c + 912
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	o = c + 904
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Q
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aJ
	Fn3808(m, b+248, b+160, 86896, 1411280)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	bg = *(*float64)(unsafe.Add(a, uint32(b)+248))
	aK = *(*int64)(unsafe.Add(a, uint32(b)+256))
	R = int64(*(*uint8)(unsafe.Add(a, uint32(c)+912)))
	bh = *(*float64)(unsafe.Add(a, uint32(c)+904))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aK
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = bg
	aL = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[14]))))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aL
	bi = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[15])))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = bi
	if R != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = c
	Fn3696(m, 42, 84208)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
e:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 4496
	return
l:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0))) = be
	goto b
m:
	if W == 0 {
		goto n
	}
	bb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bc
	goto b
a:
	aC = int32(m.ExcTag)
	ba = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aC == 0 {
		goto o
	}
	m.ExcPending = 1
p:
	return
c:
	if J != 0 {
		goto q
	}
	bj = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[23])))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = bj
	aQ = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[24]))))
	*(*int64)(unsafe.Add(a, uint32(e))) = aQ
	if uint32(y) <= uint32(b+2432) {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(ap-(b+2432)) < 131073 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	Fn1428(m, b+2432)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	Fn909(m, b+2416, l1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	S = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[16]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = S
	bk = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[17])))
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = bk
	aR = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = S
	aU = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aV
	Fn1260(m, b+216, l1, b+112, b+96, b+80)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = au + -1
	aW = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 2
r:
	V = int64(*(*uint8)(unsafe.Add(a, uint32(f))))
	bl = *(*float64)(unsafe.Add(a, uint32(g)))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = bl
	*(*int64)(unsafe.Add(a, uint32(e))) = V
	if V != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	Fn3696(m, 42, 84208)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto e
k:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = c
	aM = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aP
	Fn1560(m, b+232, b+144, 86896, b+128, 1411352, 1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = 0
	B = *(*int32)(unsafe.Add(a, _consts[18]))
	C = B + 1
	*(*int32)(unsafe.Add(a, _consts[18])) = C
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = ai
	aj = *(*int32)(unsafe.Add(a, _consts[19]))
	if B < aj {
		G = C
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = c
	ak = 0
	D = *(*int32)(unsafe.Add(a, _consts[18]))
	r = *(*int32)(unsafe.Add(a, _consts[19]))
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
	*(*int32)(unsafe.Add(a, _consts[19])) = p
	E = p
t:
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[20]))
	F = Fn1424(m, am, E*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[20])) = F
	if F != 0 {
		goto x
	}
	Fn2090(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ao = *(*int32)(unsafe.Add(a, _consts[20]))
	H = ao + G*164 + -164
	I = b + 180
	if I == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	f = n
	e = l
	g = o
	d = c
	J = 0
	goto c
x:
	an = *(*int32)(unsafe.Add(a, _consts[18]))
	G = an
	goto g
v:
	p = s << 1
	goto w
y:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = aw + -1
	T = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = T
	U = *(*int64)(unsafe.Add(a, _consts[22]))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 1
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	aY = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a1
	Fn1560(m, b+184, b+64, 86896, b+48, 1411424, 1)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if az != 1 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b))) = a3
	Fn3694(m, b)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto e
z:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+300))
	W = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if aB != 2 {
		goto m
	}
	if W == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a7
	t = b + 32
	u = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if u < 6 {
		goto h
	}
	if u&2147483519 == 67 {
		goto h
	}
	bm = *(*float64)(unsafe.Add(a, uint32(t)))
	if base.B2i32(u != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bm) != 0) != 0 {
		v = t
		goto A
	}
h:
	v = b + 16
A:
	a8 = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a9
	goto b
o:
	K = int32(ba)
	m.G0 = b
	L = *(*int32)(unsafe.Add(a, uint32(K+4)))
	w = *(*int32)(unsafe.Add(a, uint32(K)))
	N = b + 180
	O = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if O == 0 {
		goto i
	}
	if N == 0 {
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, uint32(w)))
	if aD == N {
		goto B
	}
	x = 0
C:
	if x != 0 {
		aE = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
		aF = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
		aG = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
		aH = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
		z = x
		i = aG
		j = aH
		k = aF
		q = aE
		A = L
		goto j
	}
	Fn21(m, w, L)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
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
	x = O
	goto C
n:
	X = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(l0))) = X
	goto b
}
func Fn167(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var o, Y, b, w, x, d, e, f, y, Z, aa, ab, ac, c, ad, ae int32
	var af, ag, ah, ai, aj, j, k, l, ak, al, am, an, z, A, ao, ap int32
	var B, p, q, n, C, aq, ar, D, as, E, at, F, G, g, h, i int32
	var H, au, av, aw, ax, I, ay, az, aA, aB, aC, r, s, t, aD, J int32
	var K, u, L, N, aE, v, aF, aG, aH, aI int32
	var O, aJ, aK, aL, aM, P, Q, aN, aO, aP, aQ, R, aR, aS, S, aT int64
	var aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, T, U, V, a4, a5, a6 int64
	var a7, a8, a9, W, ba, bb, bc, bd, be, bf, bg, bh, bi, X, bj, bk int64
	var bl, bm, bn, bo, bp, bq float64
	_, _, _ = ap, aq, aw
	o = 0
	Y = m.G0
	b = Y - 4592
	m.G0 = b
	w = 33030144
	x = -1
	d = o
	e = o
	f = o
	y = o
j:
	if x == 1 {
		g = d
		h = e
		i = f
		H = y
		goto c
	}
	if uint32(w) <= uint32(b+416) {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(Z-(b+416)) < 131073 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = f
	Fn1428(m, b+416)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
d:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = ab
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = O
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	c = ac + l1
	ad = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[12]))) = uint8(ad)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[13]))) = 4681261464965611520
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = f
	Fn3725(m, l1)
	a = m.M
	if uint32(w) <= uint32(b+2528) {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(ae-(b+2528)) < 131073 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = f
	Fn1428(m, b+2528)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = f
	aJ = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aJ
	aK = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aK
	Fn3808(m, b+2512, b+224, 84800, 1416752)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = f
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aM
	Fn3808(m, b+2496, b+208, 84816, 1416824)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	P = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = P
	Q = 4685860722104598528
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = f
	aN = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = P
	Fn2465(m, b+2464, b+192, b+176, b+160)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = f
	Fn93(m, b+328, l1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	R = int64(*(*uint8)(unsafe.Add(a, uint32(c)+912)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = R
	bl = *(*float64)(unsafe.Add(a, uint32(c)+904))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = bl
	j = b + 392
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = j
	k = c + 912
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	l = c + 904
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = R
	aR = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aR
	Fn3808(m, b+312, b+144, 86896, 1416896)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	bm = *(*float64)(unsafe.Add(a, uint32(b)+312))
	aS = *(*int64)(unsafe.Add(a, uint32(b)+320))
	S = int64(*(*uint8)(unsafe.Add(a, uint32(c)+912)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = S
	bn = *(*float64)(unsafe.Add(a, uint32(c)+904))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aS
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = bm
	aT = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[28]))))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aT
	bo = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[29])))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = bo
	if S != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = l
	Fn3696(m, 42, 84208)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
f:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 4592
	return
l:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bk
	goto b
m:
	if W == 0 {
		goto n
	}
	bh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bi
	goto b
a:
	aD = int32(m.ExcTag)
	bg = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aD == 0 {
		goto o
	}
	m.ExcPending = 1
p:
	return
c:
	if H != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = i
	aY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a1
	Fn108(m, b+280, l1, b+96, b+80)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = 2
	av = *(*int32)(unsafe.Add(a, _consts[18]))
	I = av
r:
	*(*int32)(unsafe.Add(a, _consts[18])) = I + -1
	V = int64(*(*uint8)(unsafe.Add(a, uint32(g))))
	*(*int64)(unsafe.Add(a, uint32(h))) = V
	bp = *(*float64)(unsafe.Add(a, uint32(i)))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = bp
	if V != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = i
	Fn3696(m, 42, 84208)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto f
k:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = l
	aU = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aX
	Fn1560(m, b+296, b+128, 86896, b+112, 1416968, 1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = 0
	z = *(*int32)(unsafe.Add(a, _consts[18]))
	A = z + 1
	*(*int32)(unsafe.Add(a, _consts[18])) = A
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = an
	ao = *(*int32)(unsafe.Add(a, _consts[19]))
	if z < ao {
		E = A
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = l
	ap = 0
	B = *(*int32)(unsafe.Add(a, _consts[18]))
	p = *(*int32)(unsafe.Add(a, _consts[19]))
	if B <= p {
		C = p
		goto t
	}
	q = p
u:
	if q != 0 {
		goto v
	}
	n = 8
w:
	if n < B {
		q = n
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = n
	C = n
t:
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[20]))
	D = Fn1424(m, ar, C*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[20])) = D
	if D != 0 {
		goto x
	}
	Fn2090(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	at = *(*int32)(unsafe.Add(a, _consts[20]))
	F = at + E*164 + -164
	G = b + 244
	if G == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	g = k
	h = j
	i = l
	H = 0
	goto c
x:
	as = *(*int32)(unsafe.Add(a, _consts[18]))
	E = as
	goto g
v:
	n = q << 1
	goto w
y:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[18]))
	T = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = T
	U = *(*int64)(unsafe.Add(a, _consts[22]))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = 1
	I = ax
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = i
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a7
	Fn1560(m, b+248, b+64, 86896, b+48, 1417040, 1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if aA != 1 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = i
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b))) = a9
	Fn3694(m, b)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto f
z:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+364))
	W = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if aC != 2 {
		goto m
	}
	if W == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = i
	ba = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bd
	r = b + 32
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if s < 6 {
		goto h
	}
	if s&2147483519 == 67 {
		goto h
	}
	bq = *(*float64)(unsafe.Add(a, uint32(r)))
	if base.B2i32(s != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bq) != 0) != 0 {
		t = r
		goto A
	}
h:
	t = b + 16
A:
	be = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bf
	goto b
o:
	J = int32(bg)
	m.G0 = b
	K = *(*int32)(unsafe.Add(a, uint32(J+4)))
	u = *(*int32)(unsafe.Add(a, uint32(J)))
	L = b + 244
	N = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if N == 0 {
		goto i
	}
	if L == 0 {
		goto i
	}
	aE = *(*int32)(unsafe.Add(a, uint32(u)))
	if aE == L {
		goto B
	}
	v = 0
C:
	if v != 0 {
		aF = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
		aG = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
		aH = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
		x = v
		d = aG
		e = aH
		f = aF
		y = K
		goto j
	}
	Fn21(m, u, K)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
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
	v = N
	goto C
n:
	X = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(l0))) = X
	goto b
}
func Fn170(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var o, Y, b, w, x, d, e, f, y, Z, aa, ab, ac, c, ad, ae int32
	var af, ag, ah, ai, aj, j, k, l, ak, al, am, an, z, A, ao, ap int32
	var B, p, q, n, C, aq, ar, D, as, E, at, F, G, g, h, i int32
	var H, au, av, aw, ax, I, ay, az, aA, aB, aC, r, s, t, aD, J int32
	var K, u, L, N, aE, v, aF, aG, aH, aI int32
	var O, aJ, aK, aL, aM, P, Q, aN, aO, aP, aQ, R, aR, aS, S, aT int64
	var aU, aV, aW, aX, aY, aZ, a0, a1, T, U, V, a2, a3, a4, a5, a6 int64
	var a7, W, a8, a9, ba, bb, bc, bd, be, bf, bg, X, bh, bi int64
	var bj, bk, bl, bm, bn, bo float64
	_, _, _ = ap, aq, aw
	o = 0
	Y = m.G0
	b = Y - 4576
	m.G0 = b
	w = 33030144
	x = -1
	d = o
	e = o
	f = o
	y = o
j:
	if x == 1 {
		g = d
		h = e
		i = f
		H = y
		goto c
	}
	if uint32(w) <= uint32(b+400) {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(Z-(b+400)) < 131073 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = f
	Fn1428(m, b+400)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
d:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = ab
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = O
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	c = ac + l1
	ad = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[12]))) = uint8(ad)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[13]))) = 4681266412767936512
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = f
	Fn3725(m, l1)
	a = m.M
	if uint32(w) <= uint32(b+2512) {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(ae-(b+2512)) < 131073 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = f
	Fn1428(m, b+2512)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = f
	aJ = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aJ
	aK = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aK
	Fn3808(m, b+2496, b+208, 84800, 1416752)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = f
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aM
	Fn3808(m, b+2480, b+192, 84816, 1416824)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	P = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = P
	Q = 4685860722104598528
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = f
	aN = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Fn2465(m, b+2448, b+176, b+160, b+144)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = f
	Fn93(m, b+312, l1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	R = int64(*(*uint8)(unsafe.Add(a, uint32(c)+912)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = R
	bj = *(*float64)(unsafe.Add(a, uint32(c)+904))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = bj
	j = b + 376
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = j
	k = c + 912
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = k
	l = c + 904
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = R
	aR = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aR
	Fn3808(m, b+296, b+128, 86896, 1417328)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	bk = *(*float64)(unsafe.Add(a, uint32(b)+296))
	aS = *(*int64)(unsafe.Add(a, uint32(b)+304))
	S = int64(*(*uint8)(unsafe.Add(a, uint32(c)+912)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = S
	bl = *(*float64)(unsafe.Add(a, uint32(c)+904))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aS
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = bk
	aT = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[28]))))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aT
	bm = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[29])))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = bm
	if S != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = l
	Fn3696(m, 42, 84208)
	a = m.M
	al = m.ExcPending
	if al != 0 {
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
	bh = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bi
	goto b
m:
	if W == 0 {
		goto n
	}
	bf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bg
	goto b
a:
	aD = int32(m.ExcTag)
	be = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aD == 0 {
		goto o
	}
	m.ExcPending = 1
p:
	return
c:
	if H != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = i
	aY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aZ
	Fn911(m, b+264, l1, b+80)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = 2
	av = *(*int32)(unsafe.Add(a, _consts[18]))
	I = av
r:
	*(*int32)(unsafe.Add(a, _consts[18])) = I + -1
	V = int64(*(*uint8)(unsafe.Add(a, uint32(g))))
	*(*int64)(unsafe.Add(a, uint32(h))) = V
	bn = *(*float64)(unsafe.Add(a, uint32(i)))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = bn
	if V != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = i
	Fn3696(m, 42, 84208)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto f
k:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = l
	aU = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aX
	Fn1560(m, b+280, b+112, 86896, b+96, 1417400, 1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = 0
	z = *(*int32)(unsafe.Add(a, _consts[18]))
	A = z + 1
	*(*int32)(unsafe.Add(a, _consts[18])) = A
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = an
	ao = *(*int32)(unsafe.Add(a, _consts[19]))
	if z < ao {
		E = A
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = l
	ap = 0
	B = *(*int32)(unsafe.Add(a, _consts[18]))
	p = *(*int32)(unsafe.Add(a, _consts[19]))
	if B <= p {
		C = p
		goto t
	}
	q = p
u:
	if q != 0 {
		goto v
	}
	n = 8
w:
	if n < B {
		q = n
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = n
	C = n
t:
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[20]))
	D = Fn1424(m, ar, C*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[20])) = D
	if D != 0 {
		goto x
	}
	Fn2090(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	at = *(*int32)(unsafe.Add(a, _consts[20]))
	F = at + E*164 + -164
	G = b + 228
	if G == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	g = k
	h = j
	i = l
	H = 0
	goto c
x:
	as = *(*int32)(unsafe.Add(a, _consts[18]))
	E = as
	goto g
v:
	n = q << 1
	goto w
y:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[18]))
	T = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = T
	U = *(*int64)(unsafe.Add(a, _consts[22]))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = 1
	I = ax
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = i
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a5
	Fn1560(m, b+232, b+64, 86896, b+48, 1417472, 1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if aA != 1 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = i
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b))) = a7
	Fn3694(m, b)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto f
z:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+348))
	W = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if aC != 2 {
		goto m
	}
	if W == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = i
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bb
	r = b + 32
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if s < 6 {
		goto h
	}
	if s&2147483519 == 67 {
		goto h
	}
	bo = *(*float64)(unsafe.Add(a, uint32(r)))
	if base.B2i32(s != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bo) != 0) != 0 {
		t = r
		goto A
	}
h:
	t = b + 16
A:
	bc = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bd
	goto b
o:
	J = int32(be)
	m.G0 = b
	K = *(*int32)(unsafe.Add(a, uint32(J+4)))
	u = *(*int32)(unsafe.Add(a, uint32(J)))
	L = b + 228
	N = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if N == 0 {
		goto i
	}
	if L == 0 {
		goto i
	}
	aE = *(*int32)(unsafe.Add(a, uint32(u)))
	if aE == L {
		goto B
	}
	v = 0
C:
	if v != 0 {
		aF = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
		aG = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
		aH = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
		x = v
		d = aG
		e = aH
		f = aF
		y = K
		goto j
	}
	Fn21(m, u, K)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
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
	v = N
	goto C
n:
	X = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(l0))) = X
	goto b
}
func Fn189(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var o, Y, b, w, x, d, e, f, y, Z, aa, ab, ac, c, ad, ae int32
	var af, ag, ah, ai, aj, j, k, l, ak, al, am, an, z, A, ao, ap int32
	var B, p, q, n, C, aq, ar, D, as, E, at, F, G, g, h, i int32
	var H, au, av, aw, ax, I, ay, az, aA, aB, aC, r, s, t, aD, J int32
	var K, u, L, N, aE, v, aF, aG, aH, aI int32
	var O, aJ, aK, aL, aM, P, Q, aN, aO, aP, aQ, R, aR, aS, S, aT int64
	var aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, T, U, V, a4, a5, a6 int64
	var a7, a8, a9, W, ba, bb, bc, bd, be, bf, bg, bh, bi, X, bj, bk int64
	var bl, bm, bn, bo, bp, bq float64
	_, _, _ = ap, aq, aw
	o = 0
	Y = m.G0
	b = Y - 4592
	m.G0 = b
	w = 33030144
	x = -1
	d = o
	e = o
	f = o
	y = o
j:
	if x == 1 {
		g = d
		h = e
		i = f
		H = y
		goto c
	}
	if uint32(w) <= uint32(b+416) {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(Z-(b+416)) < 131073 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = f
	Fn1428(m, b+416)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
d:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = ab
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = O
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	c = ac + l1
	ad = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[12]))) = uint8(ad)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[13]))) = 4681261464965611520
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = f
	Fn3725(m, l1)
	a = m.M
	if uint32(w) <= uint32(b+2528) {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(ae-(b+2528)) < 131073 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = f
	Fn1428(m, b+2528)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = f
	aJ = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aJ
	aK = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aK
	Fn3808(m, b+2512, b+224, 84800, 1416752)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = f
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aM
	Fn3808(m, b+2496, b+208, 84816, 1416824)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	P = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = P
	Q = 4685860722104598528
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = f
	aN = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = P
	Fn2465(m, b+2464, b+192, b+176, b+160)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = f
	Fn908(m, b+328, l1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	R = int64(*(*uint8)(unsafe.Add(a, uint32(c)+912)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = R
	bl = *(*float64)(unsafe.Add(a, uint32(c)+904))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = bl
	j = b + 392
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = j
	k = c + 912
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	l = c + 904
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = R
	aR = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aR
	Fn3808(m, b+312, b+144, 86896, 1417544)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	bm = *(*float64)(unsafe.Add(a, uint32(b)+312))
	aS = *(*int64)(unsafe.Add(a, uint32(b)+320))
	S = int64(*(*uint8)(unsafe.Add(a, uint32(c)+912)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = S
	bn = *(*float64)(unsafe.Add(a, uint32(c)+904))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aS
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = bm
	aT = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[14]))))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aT
	bo = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[15])))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = bo
	if S != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = l
	Fn3696(m, 42, 84208)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
f:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 4592
	return
l:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bk
	goto b
m:
	if W == 0 {
		goto n
	}
	bh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bi
	goto b
a:
	aD = int32(m.ExcTag)
	bg = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aD == 0 {
		goto o
	}
	m.ExcPending = 1
p:
	return
c:
	if H != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = i
	aY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a1
	Fn109(m, b+280, l1, b+96, b+80)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = 2
	av = *(*int32)(unsafe.Add(a, _consts[18]))
	I = av
r:
	*(*int32)(unsafe.Add(a, _consts[18])) = I + -1
	V = int64(*(*uint8)(unsafe.Add(a, uint32(g))))
	*(*int64)(unsafe.Add(a, uint32(h))) = V
	bp = *(*float64)(unsafe.Add(a, uint32(i)))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = bp
	if V != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = i
	Fn3696(m, 42, 84208)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto f
k:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = l
	aU = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aX
	Fn1560(m, b+296, b+128, 86896, b+112, 1417616, 1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = 0
	z = *(*int32)(unsafe.Add(a, _consts[18]))
	A = z + 1
	*(*int32)(unsafe.Add(a, _consts[18])) = A
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = an
	ao = *(*int32)(unsafe.Add(a, _consts[19]))
	if z < ao {
		E = A
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = l
	ap = 0
	B = *(*int32)(unsafe.Add(a, _consts[18]))
	p = *(*int32)(unsafe.Add(a, _consts[19]))
	if B <= p {
		C = p
		goto t
	}
	q = p
u:
	if q != 0 {
		goto v
	}
	n = 8
w:
	if n < B {
		q = n
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = n
	C = n
t:
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[20]))
	D = Fn1424(m, ar, C*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[20])) = D
	if D != 0 {
		goto x
	}
	Fn2090(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	at = *(*int32)(unsafe.Add(a, _consts[20]))
	F = at + E*164 + -164
	G = b + 244
	if G == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	g = k
	h = j
	i = l
	H = 0
	goto c
x:
	as = *(*int32)(unsafe.Add(a, _consts[18]))
	E = as
	goto g
v:
	n = q << 1
	goto w
y:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[18]))
	T = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = T
	U = *(*int64)(unsafe.Add(a, _consts[22]))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = 1
	I = ax
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = i
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a7
	Fn1560(m, b+248, b+64, 86896, b+48, 1417688, 1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if aA != 1 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = i
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b))) = a9
	Fn3694(m, b)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto f
z:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+364))
	W = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if aC != 2 {
		goto m
	}
	if W == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = i
	ba = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bd
	r = b + 32
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if s < 6 {
		goto h
	}
	if s&2147483519 == 67 {
		goto h
	}
	bq = *(*float64)(unsafe.Add(a, uint32(r)))
	if base.B2i32(s != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bq) != 0) != 0 {
		t = r
		goto A
	}
h:
	t = b + 16
A:
	be = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bf
	goto b
o:
	J = int32(bg)
	m.G0 = b
	K = *(*int32)(unsafe.Add(a, uint32(J+4)))
	u = *(*int32)(unsafe.Add(a, uint32(J)))
	L = b + 244
	N = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if N == 0 {
		goto i
	}
	if L == 0 {
		goto i
	}
	aE = *(*int32)(unsafe.Add(a, uint32(u)))
	if aE == L {
		goto B
	}
	v = 0
C:
	if v != 0 {
		aF = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
		aG = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
		aH = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
		x = v
		d = aG
		e = aH
		f = aF
		y = K
		goto j
	}
	Fn21(m, u, K)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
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
	v = N
	goto C
n:
	X = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(l0))) = X
	goto b
}
func Fn210(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var o, Y, b, w, x, d, e, f, y, Z, aa, ab, ac, c, ad, ae int32
	var af, ag, ah, ai, aj, j, k, l, ak, al, am, an, z, A, ao, ap int32
	var B, p, q, n, C, aq, ar, D, as, E, at, F, G, g, h, i int32
	var H, au, av, aw, ax, I, ay, az, aA, aB, aC, r, s, t, aD, J int32
	var K, u, L, N, aE, v, aF, aG, aH, aI int32
	var O, aJ, aK, aL, aM, P, Q, aN, aO, aP, aQ, R, aR, aS, S, aT int64
	var aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, T, U, V, a4, a5, a6 int64
	var a7, a8, a9, W, ba, bb, bc, bd, be, bf, bg, bh, bi, X, bj, bk int64
	var bl, bm, bn, bo, bp, bq float64
	_, _, _ = ap, aq, aw
	o = 0
	Y = m.G0
	b = Y - 4592
	m.G0 = b
	w = 33030144
	x = -1
	d = o
	e = o
	f = o
	y = o
j:
	if x == 1 {
		g = d
		h = e
		i = f
		H = y
		goto c
	}
	if uint32(w) <= uint32(b+416) {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(Z-(b+416)) < 131073 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = f
	Fn1428(m, b+416)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
d:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = ab
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = O
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	c = ac + l1
	ad = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[12]))) = uint8(ad)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[13]))) = 4681261464965611520
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = f
	Fn3725(m, l1)
	a = m.M
	if uint32(w) <= uint32(b+2528) {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(ae-(b+2528)) < 131073 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = f
	Fn1428(m, b+2528)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = f
	aJ = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aJ
	aK = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aK
	Fn3808(m, b+2512, b+224, 84800, 1416752)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = f
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aM
	Fn3808(m, b+2496, b+208, 84816, 1416824)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	P = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = P
	Q = 4685860722104598528
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = f
	aN = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = P
	Fn2465(m, b+2464, b+192, b+176, b+160)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = f
	Fn908(m, b+328, l1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	R = int64(*(*uint8)(unsafe.Add(a, uint32(c)+912)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = R
	bl = *(*float64)(unsafe.Add(a, uint32(c)+904))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = bl
	j = b + 392
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = j
	k = c + 912
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	l = c + 904
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = R
	aR = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aR
	Fn3808(m, b+312, b+144, 86896, 1418408)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	bm = *(*float64)(unsafe.Add(a, uint32(b)+312))
	aS = *(*int64)(unsafe.Add(a, uint32(b)+320))
	S = int64(*(*uint8)(unsafe.Add(a, uint32(c)+912)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = S
	bn = *(*float64)(unsafe.Add(a, uint32(c)+904))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aS
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = bm
	aT = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[14]))))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aT
	bo = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[15])))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = bo
	if S != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = l
	Fn3696(m, 42, 84208)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
f:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 4592
	return
l:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bk
	goto b
m:
	if W == 0 {
		goto n
	}
	bh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bi
	goto b
a:
	aD = int32(m.ExcTag)
	bg = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aD == 0 {
		goto o
	}
	m.ExcPending = 1
p:
	return
c:
	if H != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = i
	aY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a1
	Fn109(m, b+280, l1, b+96, b+80)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = 2
	av = *(*int32)(unsafe.Add(a, _consts[18]))
	I = av
r:
	*(*int32)(unsafe.Add(a, _consts[18])) = I + -1
	V = int64(*(*uint8)(unsafe.Add(a, uint32(g))))
	*(*int64)(unsafe.Add(a, uint32(h))) = V
	bp = *(*float64)(unsafe.Add(a, uint32(i)))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = bp
	if V != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = i
	Fn3696(m, 42, 84208)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto f
k:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = l
	aU = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aX
	Fn1560(m, b+296, b+128, 86896, b+112, 1418480, 1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = 0
	z = *(*int32)(unsafe.Add(a, _consts[18]))
	A = z + 1
	*(*int32)(unsafe.Add(a, _consts[18])) = A
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = an
	ao = *(*int32)(unsafe.Add(a, _consts[19]))
	if z < ao {
		E = A
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = l
	ap = 0
	B = *(*int32)(unsafe.Add(a, _consts[18]))
	p = *(*int32)(unsafe.Add(a, _consts[19]))
	if B <= p {
		C = p
		goto t
	}
	q = p
u:
	if q != 0 {
		goto v
	}
	n = 8
w:
	if n < B {
		q = n
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = n
	C = n
t:
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[20]))
	D = Fn1424(m, ar, C*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[20])) = D
	if D != 0 {
		goto x
	}
	Fn2090(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	at = *(*int32)(unsafe.Add(a, _consts[20]))
	F = at + E*164 + -164
	G = b + 244
	if G == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	g = k
	h = j
	i = l
	H = 0
	goto c
x:
	as = *(*int32)(unsafe.Add(a, _consts[18]))
	E = as
	goto g
v:
	n = q << 1
	goto w
y:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[18]))
	T = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = T
	U = *(*int64)(unsafe.Add(a, _consts[22]))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = 1
	I = ax
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = i
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a7
	Fn1560(m, b+248, b+64, 86896, b+48, 1418552, 1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if aA != 1 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = i
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b))) = a9
	Fn3694(m, b)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto f
z:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+364))
	W = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if aC != 2 {
		goto m
	}
	if W == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = i
	ba = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bd
	r = b + 32
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if s < 6 {
		goto h
	}
	if s&2147483519 == 67 {
		goto h
	}
	bq = *(*float64)(unsafe.Add(a, uint32(r)))
	if base.B2i32(s != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bq) != 0) != 0 {
		t = r
		goto A
	}
h:
	t = b + 16
A:
	be = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bf
	goto b
o:
	J = int32(bg)
	m.G0 = b
	K = *(*int32)(unsafe.Add(a, uint32(J+4)))
	u = *(*int32)(unsafe.Add(a, uint32(J)))
	L = b + 244
	N = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if N == 0 {
		goto i
	}
	if L == 0 {
		goto i
	}
	aE = *(*int32)(unsafe.Add(a, uint32(u)))
	if aE == L {
		goto B
	}
	v = 0
C:
	if v != 0 {
		aF = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
		aG = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
		aH = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
		x = v
		d = aG
		e = aH
		f = aF
		y = K
		goto j
	}
	Fn21(m, u, K)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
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
	v = N
	goto C
n:
	X = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(l0))) = X
	goto b
}
func Fn211(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var o, Y, b, w, x, d, e, f, y, Z, aa, ab, ac, c, ad, ae int32
	var af, ag, ah, ai, aj, j, k, l, ak, al, am, an, z, A, ao, ap int32
	var B, p, q, n, C, aq, ar, D, as, E, at, F, G, g, h, i int32
	var H, au, av, aw, ax, I, ay, az, aA, aB, aC, r, s, t, aD, J int32
	var K, u, L, N, aE, v, aF, aG, aH, aI int32
	var O, aJ, aK, aL, aM, P, Q, aN, aO, aP, aQ, R, aR, aS, S, aT int64
	var aU, aV, aW, aX, aY, aZ, a0, a1, T, U, V, a2, a3, a4, a5, a6 int64
	var a7, W, a8, a9, ba, bb, bc, bd, be, bf, bg, X, bh, bi int64
	var bj, bk, bl, bm, bn, bo float64
	_, _, _ = ap, aq, aw
	o = 0
	Y = m.G0
	b = Y - 4576
	m.G0 = b
	w = 33030144
	x = -1
	d = o
	e = o
	f = o
	y = o
j:
	if x == 1 {
		g = d
		h = e
		i = f
		H = y
		goto c
	}
	if uint32(w) <= uint32(b+400) {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(Z-(b+400)) < 131073 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = f
	Fn1428(m, b+400)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
d:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = ab
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = O
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	c = ac + l1
	ad = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[12]))) = uint8(ad)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[13]))) = 4681264213744680960
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = f
	Fn3725(m, l1)
	a = m.M
	if uint32(w) <= uint32(b+2512) {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(ae-(b+2512)) < 131073 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = f
	Fn1428(m, b+2512)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = f
	aJ = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aJ
	aK = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aK
	Fn3808(m, b+2496, b+208, 84800, 1416752)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = f
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aM
	Fn3808(m, b+2480, b+192, 84816, 1416824)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	P = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = P
	Q = 4685860722104598528
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = f
	aN = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Fn2465(m, b+2448, b+176, b+160, b+144)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = f
	Fn908(m, b+312, l1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	R = int64(*(*uint8)(unsafe.Add(a, uint32(c)+912)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = R
	bj = *(*float64)(unsafe.Add(a, uint32(c)+904))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = bj
	j = b + 376
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = j
	k = c + 912
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = k
	l = c + 904
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = R
	aR = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aR
	Fn3808(m, b+296, b+128, 86896, 1418624)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	bk = *(*float64)(unsafe.Add(a, uint32(b)+296))
	aS = *(*int64)(unsafe.Add(a, uint32(b)+304))
	S = int64(*(*uint8)(unsafe.Add(a, uint32(c)+912)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = S
	bl = *(*float64)(unsafe.Add(a, uint32(c)+904))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aS
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = bk
	aT = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[14]))))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aT
	bm = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[15])))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = bm
	if S != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = l
	Fn3696(m, 42, 84208)
	a = m.M
	al = m.ExcPending
	if al != 0 {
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
	bh = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bi
	goto b
m:
	if W == 0 {
		goto n
	}
	bf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bg
	goto b
a:
	aD = int32(m.ExcTag)
	be = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aD == 0 {
		goto o
	}
	m.ExcPending = 1
p:
	return
c:
	if H != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = i
	aY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aZ
	Fn910(m, b+264, l1, b+80)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = 2
	av = *(*int32)(unsafe.Add(a, _consts[18]))
	I = av
r:
	*(*int32)(unsafe.Add(a, _consts[18])) = I + -1
	V = int64(*(*uint8)(unsafe.Add(a, uint32(g))))
	*(*int64)(unsafe.Add(a, uint32(h))) = V
	bn = *(*float64)(unsafe.Add(a, uint32(i)))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = bn
	if V != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = i
	Fn3696(m, 42, 84208)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto f
k:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = l
	aU = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aX
	Fn1560(m, b+280, b+112, 86896, b+96, 1418696, 1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = 0
	z = *(*int32)(unsafe.Add(a, _consts[18]))
	A = z + 1
	*(*int32)(unsafe.Add(a, _consts[18])) = A
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = an
	ao = *(*int32)(unsafe.Add(a, _consts[19]))
	if z < ao {
		E = A
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = l
	ap = 0
	B = *(*int32)(unsafe.Add(a, _consts[18]))
	p = *(*int32)(unsafe.Add(a, _consts[19]))
	if B <= p {
		C = p
		goto t
	}
	q = p
u:
	if q != 0 {
		goto v
	}
	n = 8
w:
	if n < B {
		q = n
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = n
	C = n
t:
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[20]))
	D = Fn1424(m, ar, C*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[20])) = D
	if D != 0 {
		goto x
	}
	Fn2090(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	at = *(*int32)(unsafe.Add(a, _consts[20]))
	F = at + E*164 + -164
	G = b + 228
	if G == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	g = k
	h = j
	i = l
	H = 0
	goto c
x:
	as = *(*int32)(unsafe.Add(a, _consts[18]))
	E = as
	goto g
v:
	n = q << 1
	goto w
y:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[18]))
	T = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = T
	U = *(*int64)(unsafe.Add(a, _consts[22]))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = 1
	I = ax
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = i
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a5
	Fn1560(m, b+232, b+64, 86896, b+48, 1418768, 1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if aA != 1 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = i
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b))) = a7
	Fn3694(m, b)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto f
z:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+348))
	W = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if aC != 2 {
		goto m
	}
	if W == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = i
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bb
	r = b + 32
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if s < 6 {
		goto h
	}
	if s&2147483519 == 67 {
		goto h
	}
	bo = *(*float64)(unsafe.Add(a, uint32(r)))
	if base.B2i32(s != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bo) != 0) != 0 {
		t = r
		goto A
	}
h:
	t = b + 16
A:
	bc = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bd
	goto b
o:
	J = int32(be)
	m.G0 = b
	K = *(*int32)(unsafe.Add(a, uint32(J+4)))
	u = *(*int32)(unsafe.Add(a, uint32(J)))
	L = b + 228
	N = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if N == 0 {
		goto i
	}
	if L == 0 {
		goto i
	}
	aE = *(*int32)(unsafe.Add(a, uint32(u)))
	if aE == L {
		goto B
	}
	v = 0
C:
	if v != 0 {
		aF = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
		aG = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
		aH = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
		x = v
		d = aG
		e = aH
		f = aF
		y = K
		goto j
	}
	Fn21(m, u, K)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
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
	v = N
	goto C
n:
	X = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(l0))) = X
	goto b
}
func Fn412(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ae, b, af, ag, ah, ai, aj, ak, al, j, r, am, s, t, u, an int32
	var v, w, ao, ap, aq, ar, x, y, z, as, at, au, A, B, C, av int32
	var aw, ax, ay, az, D, E, F, aA, G, H, aB, aC, aD, aE int32
	var d, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, I, aR, aS int64
	var aT, aU, aV, J, aW, aX, aY, aZ, a0, K, a1, a2, a3, a4, a5, a6 int64
	var a7, L, a8, a9, ba, bb, bc, bd, be, bf, N, O, bg, bh, bi, bj int64
	var bk, bl, bm, P, bn, bo, bp, Q int64
	var R, e, S, k, T, bq, c, U, l, V, br, f, W, n, X, g float64
	var Y, o, Z, h, aa, p, ab, i, ac, q, ad float64
	ae = m.G0
	b = ae - 2528
	m.G0 = b
	if 33030144 <= uint32(b+480) {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(af-(b+480)) < 131073 {
		goto b
	}
	Fn1428(m, b+480)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	aF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aI
	Fn3808(m, b+448, b+304, 146216, 1576304)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+472))
	if ai == 0 {
		goto c
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aM
	Fn1560(m, b+432, b+288, 146216, b+272, 1576376, 1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aQ
	Fn3808(m, b+432, b+256, 122232, 1576448)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = I
	aR = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aR
	al = *(*int32)(unsafe.Add(a, _consts[0]))
	j = al + l1
	R = *(*float64)(unsafe.Add(a, uint32(j)+3352))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = R
	r = int32(*(*uint8)(unsafe.Add(a, uint32(j)+3360)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = base.I64_extend_i32_u(r) & 255
	if I == 1 {
		s = b + 448
		goto d
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aT
	Fn1524(m, b+368, b+240)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	s = b + 368
d:
	e = *(*float64)(unsafe.Add(a, uint32(s)))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto e
	}
	u = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
f:
	if r&255 == 1 {
		c = R
		goto g
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aV
	Fn1524(m, b+352, b+224)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	bq = *(*float64)(unsafe.Add(a, uint32(b)+352))
	c = bq
g:
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto h
	}
	w = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
i:
	J = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(j)+3424)))
	if ao != 1 {
		goto j
	}
	br = *(*float64)(unsafe.Add(a, uint32(j)+3416))
	if base.F64_eq(br, base.F64_convert_i32_s(w&u)) != 0 {
		goto k
	}
j:
	if J != 9 {
		goto l
	}
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aX
	Fn1997(m, b+400, b+144)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
m:
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a0
	K = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = K
	if K == 1 {
		x = b + 384
		goto n
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a2
	Fn1524(m, b+368, b+128)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	x = b + 368
n:
	f = *(*float64)(unsafe.Add(a, uint32(x)))
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto o
	}
	z = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
p:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_s(z & -805308421)
q:
	av = *(*int32)(unsafe.Add(a, uint32(b)+472))
	if av == 0 {
		goto r
	}
	ba = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bd
	Fn1560(m, b+368, b+112, 48576, b+96, 1576664, 1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bf
	ax = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ax == 0 {
		goto s
	}
	N = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = N
	O = 4684298041203621888
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = O
	bg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = N
	Fn1778(m, b+384, b+80, b+64, -1595575382)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if bi == 1 {
		D = b + 384
		goto t
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bk
	Fn1524(m, b+368, b+48)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	D = b + 368
t:
	h = *(*float64)(unsafe.Add(a, uint32(D)))
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto u
	}
	F = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
v:
	bl = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bm
	Fn1524(m, b+352, b+32)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	i = *(*float64)(unsafe.Add(a, uint32(b)+352))
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto w
	}
	H = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
x:
	P = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = P
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_s(F & (H ^ -1))
	bn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b))) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = P
	Fn1560(m, b+464, b+16, 147208, b, 1576736, 1)
	a = m.M
	aB = m.ExcPending
	if aB == 0 {
		Q = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
		*(*int64)(unsafe.Add(a, uint32(l0))) = Q
		m.G0 = b + 2528
		return
	}
a:
	return
s:
	Fn3696(m, 42, 84208)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn3696(m, 42, 84208)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn3696(m, 42, 84208)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		t = 0
		goto y
	}
	S = float64(4.294967296e+09)
	k = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), S)), e)
	if base.F64_lt(k, float64(0)) != 0 {
		goto z
	}
	T = k
A:
	t = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(T))
y:
	u = t
	goto f
z:
	T = base.F64_add(k, S)
	goto A
h:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		v = 0
		goto B
	}
	U = float64(4.294967296e+09)
	l = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), U)), c)
	if base.F64_lt(l, float64(0)) != 0 {
		goto C
	}
	V = l
D:
	v = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(V))
B:
	w = v
	goto i
C:
	V = base.F64_add(l, U)
	goto D
k:
	if J != 9 {
		goto E
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a4
	Fn1997(m, b+400, b+192)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
F:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a7
	L = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = L
	if L == 1 {
		A = b + 384
		goto G
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a9
	Fn1524(m, b+368, b+176)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	A = b + 368
G:
	g = *(*float64)(unsafe.Add(a, uint32(A)))
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto H
	}
	C = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
I:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_s(C & -2053)
	goto q
l:
	aY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aZ
	Fn3808(m, b+400, b+160, 48576, 1576520)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto m
o:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		y = 0
		goto J
	}
	W = float64(4.294967296e+09)
	n = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), W)), f)
	if base.F64_lt(n, float64(0)) != 0 {
		goto K
	}
	X = n
L:
	y = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(X))
J:
	z = y
	goto p
K:
	X = base.F64_add(n, W)
	goto L
E:
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a6
	Fn3808(m, b+400, b+208, 48576, 1576592)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto F
H:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		B = 0
		goto M
	}
	Y = float64(4.294967296e+09)
	o = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), Y)), g)
	if base.F64_lt(o, float64(0)) != 0 {
		goto N
	}
	Z = o
O:
	B = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(Z))
M:
	C = B
	goto I
N:
	Z = base.F64_add(o, Y)
	goto O
u:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		E = 0
		goto P
	}
	aa = float64(4.294967296e+09)
	p = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), aa)), h)
	if base.F64_lt(p, float64(0)) != 0 {
		goto Q
	}
	ab = p
R:
	E = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ab))
P:
	F = E
	goto v
Q:
	ab = base.F64_add(p, aa)
	goto R
w:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		G = 0
		goto S
	}
	ac = float64(4.294967296e+09)
	q = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), ac)), i)
	if base.F64_lt(q, float64(0)) != 0 {
		goto T
	}
	ad = q
U:
	G = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ad))
S:
	H = G
	goto x
T:
	ad = base.F64_add(q, ac)
	goto U
}
func Fn446(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var I, b, J, K, L, f, N, O, P, h, i, Q, R, S, T, j int32
	var k, l, U, n, V, W, X, g, Y, Z, aa, ab, ac, ad, ae int32
	var c, o, af, ag, p, ah, ai, q, aj, ak, r, s, al, am, an, ao int64
	var ap, aq, t, u, ar, as, at, au, av, aw, ax, ay, v, az, aA, w int64
	var x, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, y, aL, aM, z, A int64
	var aN, aO, aP, aQ, aR, aS, B, C, aT, aU, aV, aW, aX, aY, aZ, a0 int64
	var D int64
	var a1, a2, E, F, a3, d, e, G, H, a4, a5 float64
	_ = U
	I = m.G0
	b = I - 2544
	m.G0 = b
	if 33030144 <= uint32(b+496) {
		goto i
	}
	J = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(J-(b+496)) < 131073 {
		goto i
	}
	Fn1428(m, b+496)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
i:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	o = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if o == c {
		goto c
	}
	if o != 7 {
		goto k
	}
	a1 = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(a1) == 0 {
		goto c
	}
k:
	af = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ag
	Fn436(m, b+480, b, b+336)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if f < 6 {
		goto f
	}
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+480))
	if base.B2i32(f == 7)&base.B2i32(base.I32_trunc_sat_f64_u(a2) == 0) != 0 {
		goto f
	}
	if f|128 == 195 {
		goto f
	}
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = p
	ah = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ai
	q = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = p
	Fn1766(m, b+464, b+320, b+304)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
l:
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = r
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = r
	al = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = am
	Fn1711(m, l3, b+288, b+272)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aq
	Fn3808(m, b+432, b+256, 3152, 1193696)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	E = *(*float64)(unsafe.Add(a, uint32(l3)))
	t = *(*int64)(unsafe.Add(a, uint32(b)+440))
	F = *(*float64)(unsafe.Add(a, uint32(b)+432))
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if u != 1 {
		goto m
	}
	if t != 1 {
		goto b
	}
	if base.F64_ne(E, F) != 0 {
		goto b
	}
g:
	v = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if v == 0 {
		goto n
	}
	if v != 7 {
		goto c
	}
	a3 = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(a3) != 0 {
		goto c
	}
n:
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aA
	Fn3808(m, b+480, b+176, 101232, 1193840)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	d = *(*float64)(unsafe.Add(a, uint32(l3)))
	e = *(*float64)(unsafe.Add(a, uint32(b)+480))
	x = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if x != 1 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 2
	j = base.B2i32(w != 1) | base.F64_ne(e, d)
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(j)
	if j != 0 {
		goto d
	}
e:
	D = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
	m.G0 = b + 2544
	return
a:
	return
p:
	Fn3696(m, 42, 84208)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn3696(m, 42, 84208)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn3696(m, 42, 84208)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aK
	y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if y == 0 {
		goto j
	}
	if y != 7 {
		goto s
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(a4) == 0 {
		goto j
	}
s:
	aL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aM
	Fn436(m, b+448, b, b+96)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+456))
	if g < 6 {
		goto h
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+448))
	if base.B2i32(g == 7)&base.B2i32(base.I32_trunc_sat_f64_u(a5) == 0) != 0 {
		goto h
	}
	if g|128 == 195 {
		goto h
	}
	z = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = z
	A = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = A
	aN = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = A
	Fn1766(m, b+384, b+80, b+64)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aQ
t:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = B
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = C
	aT = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aU
	Fn1711(m, b+384, b+48, b+32)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aW
u:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if aa == 0 {
		goto p
	}
	aX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b))) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a0
	Fn1560(m, b+448, b+16, 101232, b, 1193984, 1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto e
f:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ak
	goto l
b:
	R = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if R == 0 {
		goto r
	}
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ay
	Fn1560(m, b+384, b+208, 3152, b+192, 1193768, 1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto g
m:
	h = base.I32_wrap_i64(t)
	i = base.I32_wrap_i64(u)
	if i&-129 != 67 {
		goto v
	}
	if h&-129 == 67 {
		goto w
	}
v:
	if i != h {
		goto b
	}
	if base.I32_trunc_sat_f64_u(E) != base.I32_trunc_sat_f64_u(F) {
		goto b
	}
	goto g
w:
	ar = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = au
	Q = Fn3789(m, b+240, b+224)
	a = m.M
	if Q != 0 {
		goto g
	}
	goto b
d:
	V = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if V == 0 {
		goto q
	}
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aI
	Fn1560(m, b+448, b+128, 101232, b+112, 1193912, 1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto e
o:
	k = base.I32_wrap_i64(w)
	l = base.I32_wrap_i64(x)
	if l&-129 != 67 {
		goto x
	}
	if k&-129 == 67 {
		goto y
	}
x:
	if l == k {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = 4607182418800017408
	goto d
y:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aE
	n = Fn3789(m, b+160, b+144)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 2
	if n != 0 {
		goto A
	}
	H = float64(1)
B:
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = H
	if n != 0 {
		goto e
	}
	goto d
z:
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 2
	U = base.B2i32(base.I32_trunc_sat_f64_u(e) != base.I32_trunc_sat_f64_u(d))
	if base.I32_trunc_sat_f64_u(e) != base.I32_trunc_sat_f64_u(d) {
		goto C
	}
	G = float64(0)
D:
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = G
	if base.I32_trunc_sat_f64_u(e) != base.I32_trunc_sat_f64_u(d) {
		goto d
	}
	goto e
C:
	G = float64(1)
	goto D
A:
	H = float64(0)
	goto B
j:
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = 0
	goto u
h:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aS
	goto t
}
func Fn514(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var E, b, F, G, H, I, c, J, K, L, i, N, O, P, Q, R int32
	var S, e, T, U, j, V, k, W, l, X, n, Y, o, Z, p, aa int32
	var ab int32
	var ac, ad, t, q, ae, af, ag, ah, ai, aj, ak, g, al, am, an, ao int64
	var ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE int64
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, u int64
	var v, r, f, w, aR, d, s, aS, aT, aU, aV, aW, aX, x, y, z float64
	var A, B, C, h, D float64
	_ = T
	E = m.G0
	b = E - 2384
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto j
	}
	F = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(F-(b+304)) < 131073 {
		goto j
	}
	Fn1428(m, b+304)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto d
	}
j:
	ac = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ad
	Fn3808(m, b+2368, b+288, 154464, 1183328)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto d
	}
	v = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	t = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = t
	*(*float64)(unsafe.Add(a, uint32(l2))) = v
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	c = I + l1
	r = v
	q = t
	f = float64(0)
o:
	if 1 < uint64(q+-1) {
		goto p
	}
	w = float64(0)
	if base.F64_gt(r, w)|base.F64_lt(r, w) == 1 {
		goto k
	}
l:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
q:
	m.G0 = b + 2384
	return
d:
	return
k:
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ah
	Fn3808(m, b+2368, b+256, 95904, 1183400)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto d
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	if ai != 1 {
		h = f
		goto b
	}
	aR = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	if base.F64_ne(aR, float64(8)) != 0 {
		h = f
		goto b
	}
	aj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ak
	Fn3808(m, b+2368, b+240, 100296, 1183472)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto d
	}
	d = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	s = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[33])))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))))
	g = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = base.I64_extend_i32_u(i)
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = s
	if g != 1 {
		goto r
	}
	if i != 1 {
		goto s
	}
	if base.F64_eq(d, s) != 0 {
		goto a
	}
s:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))))
	if N != 1 {
		goto t
	}
	aS = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[36])))
	if base.F64_eq(d, aS) != 0 {
		goto a
	}
t:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[37]))))
	if O != 1 {
		goto u
	}
	aT = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[38])))
	if base.F64_eq(d, aT) != 0 {
		goto a
	}
u:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[39]))))
	if P != 1 {
		goto v
	}
	aU = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[40])))
	if base.F64_eq(d, aU) != 0 {
		goto a
	}
v:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[41]))))
	if Q != 1 {
		goto w
	}
	aV = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[42])))
	if base.F64_eq(d, aV) != 0 {
		goto a
	}
w:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[43]))))
	if R != 1 {
		goto x
	}
	aW = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[44])))
	if base.F64_eq(d, aW) != 0 {
		goto c
	}
x:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[45]))))
	aX = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[46])))
	if base.B2i32(S != 1)|base.F64_ne(d, aX) == 0 {
		goto c
	}
	h = f
b:
	aP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aQ
	Fn3808(m, b+2368, b, 154464, 1183544)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto d
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	u = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = u
	*(*float64)(unsafe.Add(a, uint32(l2))) = D
	r = D
	q = u
	f = h
	goto o
p:
	if q == 0 {
		goto l
	}
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = af
	J = Fn3682(m, b+272)
	a = m.M
	if J == 0 {
		goto l
	}
	goto k
c:
	h = base.F64_add(f, float64(1))
	goto b
e:
	B = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[44])))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[43]))))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = base.I64_extend_i32_u(o)
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = g
	if e&-129 != 67 {
		goto m
	}
	if o&127 != 67 {
		goto m
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aK
	Z = Fn3789(m, b+64, b+48)
	a = m.M
	if Z == 0 {
		goto f
	}
	goto c
a:
	if base.F64_ne(f, float64(0)) != 0 {
		goto y
	}
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aG
	goto q
r:
	e = base.I32_wrap_i64(g)
	T = base.B2i32(e&-129 != 67)
	if e&-129 != 67 {
		goto z
	}
	if i&127 == 67 {
		goto A
	}
z:
	if e != i {
		goto n
	}
	if base.I32_trunc_sat_f64_u(d) == base.I32_trunc_sat_f64_u(s) {
		goto a
	}
n:
	x = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[36])))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = base.I64_extend_i32_u(j)
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = g
	if e&-129 != 67 {
		goto B
	}
	if j&127 == 67 {
		goto C
	}
B:
	if e != j {
		goto g
	}
	if base.I32_trunc_sat_f64_u(d) != base.I32_trunc_sat_f64_u(x) {
		goto g
	}
	goto a
A:
	al = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ao
	U = Fn3789(m, b+224, b+208)
	a = m.M
	if U != 0 {
		goto a
	}
	goto n
g:
	y = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[38])))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[37]))))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = base.I64_extend_i32_u(k)
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = g
	if e&-129 != 67 {
		goto D
	}
	if k&127 == 67 {
		goto E
	}
D:
	if e != k {
		goto h
	}
	if base.I32_trunc_sat_f64_u(d) != base.I32_trunc_sat_f64_u(y) {
		goto h
	}
	goto a
C:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = as
	V = Fn3789(m, b+192, b+176)
	a = m.M
	if V != 0 {
		goto a
	}
	goto g
h:
	z = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[40])))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[39]))))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = base.I64_extend_i32_u(l)
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = g
	if e&-129 != 67 {
		goto F
	}
	if l&127 == 67 {
		goto G
	}
F:
	if e != l {
		goto i
	}
	if base.I32_trunc_sat_f64_u(d) != base.I32_trunc_sat_f64_u(z) {
		goto i
	}
	goto a
E:
	at = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aw
	W = Fn3789(m, b+160, b+144)
	a = m.M
	if W != 0 {
		goto a
	}
	goto h
i:
	A = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[42])))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[41]))))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = base.I64_extend_i32_u(n)
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = g
	if e&-129 != 67 {
		goto H
	}
	if n&127 == 67 {
		goto I
	}
H:
	if e != n {
		goto e
	}
	if base.I32_trunc_sat_f64_u(d) == base.I32_trunc_sat_f64_u(A) {
		goto a
	}
	goto e
G:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aA
	X = Fn3789(m, b+128, b+112)
	a = m.M
	if X != 0 {
		goto a
	}
	goto i
I:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aE
	Y = Fn3789(m, b+96, b+80)
	a = m.M
	if Y == 0 {
		goto e
	}
	goto a
y:
	h = base.F64_add(f, float64(-1))
	goto b
f:
	C = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[46])))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[45]))))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = base.I64_extend_i32_u(p)
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = g
	if e&-129 != 67 {
		goto J
	}
	if p&127 == 67 {
		goto K
	}
J:
	if e != p {
		h = f
		goto b
	}
	if base.I32_trunc_sat_f64_u(d) == base.I32_trunc_sat_f64_u(C) {
		goto c
	}
	h = f
	goto b
m:
	if e != o {
		goto f
	}
	if base.I32_trunc_sat_f64_u(d) == base.I32_trunc_sat_f64_u(B) {
		goto c
	}
	goto f
K:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aO
	aa = Fn3789(m, b+32, b+16)
	a = m.M
	if aa == 0 {
		h = f
		goto b
	}
	goto c
	goto c
}
func Fn575(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var S, b, T, U, V, W, t, u, v, X, w, Y, Z, aa, ab, ac int32
	var ad, ae, x, y, z, af, ag, ah, ai, aj, ak, al, am, A, an, ao int32
	var ap, aq, B, ar, as, at, au int32
	var f, av, aw, ax, ay, az, aA, aB, C, D, E, n, d, i, aC, aD int64
	var aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT int64
	var aU, o, p, F, aV, G, H, aW, aX, aY, aZ, c, I, a0, a1, a2 int64
	var a3, j, e, a4, a5, a6, a7, k, l, a8, a9, J, q, ba, bb, K int64
	var g, L, r, N, O, bc, bd, be, h, P, s, Q, bf, R float64
	S = m.G0
	b = S - 2640
	m.G0 = b
	if 33030144 <= uint32(b+592) {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(T-(b+592)) < 131073 {
		goto c
	}
	Fn1428(m, b+592)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
c:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = f
	av = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aw
	Fn3808(m, b+576, b+368, 147848, 1337048)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if ax == 1 {
		t = b + 576
		goto h
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = az
	Fn1524(m, b+512, b+352)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	t = b + 512
h:
	g = *(*float64)(unsafe.Add(a, uint32(t)))
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto i
	}
	v = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
j:
	if v&18874368 == 0 {
		goto d
	}
	aA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aB
	Fn3808(m, b+512, b+336, 145080, 1337120)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	O = *(*float64)(unsafe.Add(a, uint32(b)+512))
	C = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = C
	*(*float64)(unsafe.Add(a, uint32(l5))) = O
	D = C & 4294967295
	if D != 7 {
		goto k
	}
	if base.I32_trunc_sat_f64_u(O) == 0 {
		goto d
	}
k:
	w = *(*int32)(unsafe.Add(a, _consts[47]))
	E = 0
	n = D
	d = E
	i = E
e:
	aC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aD
	Fn3808(m, b+480, b+320, 87488, 1337192)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if aE != 1 {
		goto f
	}
	bc = *(*float64)(unsafe.Add(a, uint32(b)+480))
	if base.F64_ne(bc, float64(22)) != 0 {
		goto f
	}
	aF = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aG
	Fn3808(m, b+480, b+304, 148144, 1337264)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if aa != 7 {
		k = d
		l = i
		goto g
	}
	bd = *(*float64)(unsafe.Add(a, uint32(b)+480))
	if base.I32_trunc_sat_f64_u(bd) != 0 {
		k = d
		l = i
		goto g
	}
f:
	aH = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aI
	Fn3808(m, b+480, b+288, 87488, 1337336)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if aJ != 1 {
		j = d
		goto b
	}
	be = *(*float64)(unsafe.Add(a, uint32(b)+480))
	if base.F64_ne(be, float64(30)) != 0 {
		j = d
		goto b
	}
	if n != 9 {
		goto l
	}
	aK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aL
	Fn1997(m, b+560, b+256)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
m:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+568))
	if aQ == 1 {
		x = b + 560
		goto n
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aS
	Fn1524(m, b+480, b+240)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	x = b + 480
n:
	h = *(*float64)(unsafe.Add(a, uint32(x)))
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto o
	}
	z = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
p:
	if z&18874368 == 0 {
		j = d
		goto b
	}
	aT = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aU
	Fn3808(m, b+480, b+224, 146200, 1337480)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = o
	Fn3808(m, b+480, b+208, 176320, 1337552)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = F
	aV = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aV
	if base.I32_wrap_i64(F) != 7 {
		goto q
	}
	bf = *(*float64)(unsafe.Add(a, uint32(b)+560))
	if base.I32_trunc_sat_f64_u(bf) == 0 {
		j = d
		goto b
	}
q:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+552))
	if ah == 0 {
		goto r
	}
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = G
	H = 7
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = H
	aW = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = H
	Fn1560(m, b+480, b+192, 176320, b+176, 1337624, 1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aZ
	Fn3808(m, b+528, b+160, 145080, 1337696)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if d != 6 {
		ak = 0
		al = Fn3676(m, ak, 6)
		a = m.M
		am = *(*int32)(unsafe.Add(a, _consts[0]))
		A = al + am
		*(*int32)(unsafe.Add(a, uint32(A)+4)) = l2
		*(*int32)(unsafe.Add(a, uint32(A))) = w + 762
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	I = 2
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = I
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	Fn566(m, b+480, b+144, l2, b+128, b+112, b+96, b+80)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	j = 6
b:
	if i != 6 {
		ao = 0
		ap = Fn3676(m, ao, 6)
		a = m.M
		aq = *(*int32)(unsafe.Add(a, _consts[0]))
		B = ap + aq
		*(*int32)(unsafe.Add(a, uint32(B)+4)) = l2
		*(*int32)(unsafe.Add(a, uint32(B))) = w + 768
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = e
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	a6 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a7
	Fn575(m, b+480, b+64, l2, b+48, b+32, b+16)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	k = j
	l = 6
g:
	a8 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a9
	Fn3808(m, b+480, b, 148128, 1337768)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+480))
	J = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = J
	*(*float64)(unsafe.Add(a, uint32(l5))) = R
	q = J & 4294967295
	if q != 7 {
		n = q
		d = k
		i = l
		goto e
	}
	if base.I32_trunc_sat_f64_u(R) != 0 {
		n = q
		d = k
		i = l
		goto e
	}
d:
	at = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if at == 0 {
		goto s
	}
	ba = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bb
t:
	m.G0 = b + 2640
	return
a:
	return
i:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		u = 0
		goto u
	}
	L = float64(4.294967296e+09)
	r = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), L)), g)
	if base.F64_lt(r, float64(0)) != 0 {
		goto v
	}
	N = r
w:
	u = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(N))
u:
	v = u
	goto j
v:
	N = base.F64_add(r, L)
	goto w
r:
	Fn3696(m, 42, 84208)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aM = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aN
	Fn3808(m, b+480, b+272, 48576, 1337408)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aP
	goto m
o:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		y = 0
		goto x
	}
	P = float64(4.294967296e+09)
	s = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), P)), h)
	if base.F64_lt(s, float64(0)) != 0 {
		goto y
	}
	Q = s
z:
	y = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(Q))
x:
	z = y
	goto p
y:
	Q = base.F64_add(s, P)
	goto z
s:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
	goto t
}
func Fn576(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var E, b, F, G, H, I, J, K, L, N, k, O, P, l, Q, R int32
	var S, T, n, U, V, W, o, p, q, X, Y, Z, aa, ab, r, ac int32
	var ad, ae, af, ag, ah, ai, aj, ak, s, al, am, an int32
	var h, ao, ap, aq, ar, as, t, at, au, u, av, aw, c, v, ax, ay int64
	var az, aA, d, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, w, aM int64
	var e, aN, aO, aP, aQ, aR, aS, x, y, f, aT, aU, aV, aW, aX, aY int64
	var z, A, g, aZ, a0, a1, a2, a3, a4, B int64
	var a5, i, C, j, D, a6, a7 float64
	E = m.G0
	b = E - 2800
	m.G0 = b
	if 33030144 <= uint32(b+752) {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(F-(b+752)) < 131073 {
		goto c
	}
	Fn1428(m, b+752)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = h
	ao = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ap
	Fn3808(m, b+688, b+480, 87488, 1334744)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if aq != 1 {
		goto d
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+688))
	if base.F64_ne(a5, float64(30)) != 0 {
		goto d
	}
	ar = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = as
	Fn3808(m, b+736, b+464, 146200, 1334816)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+744))
	if J == 0 {
		goto e
	}
	t = 7
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = t
	at = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = au
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = t
	Fn1560(m, b+720, b+448, 176320, b+432, 1334888, 1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aw
	Fn3808(m, b+704, b+416, 145080, 1336976)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = 0
	k = *(*int32)(unsafe.Add(a, _consts[47]))
	O = Fn3676(m, N, 6)
	a = m.M
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	l = O + P
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(l))) = k + 762
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c
	v = 2
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	ax = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	Fn566(m, b+672, b+400, l2, b+384, b+368, b+352, b+336)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = 0
	S = Fn3676(m, R, 6)
	a = m.M
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	n = S + T
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(n))) = k + 768
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	aB = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aE
	Fn575(m, b+560, b+320, l2, b+304, b+288, b+272)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
b:
	am = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if am == 0 {
		goto f
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a4
g:
	m.G0 = b + 2800
	return
a:
	return
e:
	Fn3696(m, 42, 84208)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aG
	Fn3808(m, b+736, b+256, 147848, 1337840)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+744))
	if aH == 1 {
		o = b + 736
		goto h
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aJ
	Fn1524(m, b+688, b+240)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	o = b + 688
h:
	i = *(*float64)(unsafe.Add(a, uint32(o)))
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto i
	}
	q = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
j:
	if q&33554432 == 0 {
		goto k
	}
	aK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aL
	Fn3808(m, b+720, b+224, 145080, 1337912)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = w
	aM = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(l5))) = aM
	if base.I32_wrap_i64(w) != 7 {
		goto l
	}
	a6 = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(a6) == 0 {
		goto b
	}
l:
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[47]))
	aa = Fn3676(m, Y, 6)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	r = aa + ab
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(r))) = Z + 769
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	aN = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aQ
	Fn576(m, b+672, b+208, l2, b+192, b+176, b+160)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aS
	Fn3808(m, b+672, b+144, 148128, 1337984)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = y
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(l5))) = y
m:
	ae = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if ae != 7 {
		goto n
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(a7) == 0 {
		goto b
	}
n:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = f
	aT = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f
	aV = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aW
	Fn576(m, b+672, b+128, l2, b+112, b+96, b+80)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aY
	Fn3808(m, b+672, b+64, 148128, 1337984)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = A
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(l5))) = A
	goto m
i:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		p = 0
		goto o
	}
	C = float64(4.294967296e+09)
	j = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), C)), i)
	if base.F64_lt(j, float64(0)) != 0 {
		goto p
	}
	D = j
q:
	p = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(D))
o:
	q = p
	goto j
p:
	D = base.F64_add(j, C)
	goto q
k:
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[47]))
	aj = Fn3676(m, ah, 6)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, _consts[0]))
	s = aj + ak
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(s))) = ai + 768
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = a2
	Fn575(m, b+688, b+48, l2, b+32, b+16, b)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
f:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	goto g
}
func Fn602(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var S, b, T, U, V, g, h, j, W, r, e, X, Y, s, Z, aa int32
	var t, c, u, v, ab, ac, ad, w, f, ae, af, x, y, ag, ah, z int32
	var d, A, B, ai, aj, ak, al, am, an, C, ao, ap, aq int32
	var i, ar, as, D, at, E, k, F, au, av, aw, ax, G, H, ay, az int64
	var aA, aB, aC, l, aD, aE, aF, n, I, aG, aH, aI, aJ, aK, aL, J int64
	var K, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int64
	var o, L, N, a1, a2, a3, a4 int64
	var a5, O, p, a6, P, a7, q, a8, Q, a9, ba, R float64
	S = m.G0
	b = S - 2448
	m.G0 = b
	if 33030144 <= uint32(b+400) {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(T-(b+400)) < 131073 {
		goto c
	}
	Fn1428(m, b+400)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
c:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = i
	ar = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = as
	Fn3808(m, b+384, b+240, 148144, 1204712)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
	at = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0))) = at
	if base.I32_wrap_i64(D) != 7 {
		goto b
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.I32_trunc_sat_f64_u(a5) != 0 {
		goto b
	}
	E = 37
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = E
	O = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = O
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = g + l1
	j = int32(*(*uint8)(unsafe.Add(a, uint32(h)+688)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[24]))))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = E
	p = *(*float64)(unsafe.Add(a, uint32(h)+680))
	a6 = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[23])))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = O
	r = 5
	Fn1512(m, b+352, r)
	a = m.M
	P = *(*float64)(unsafe.Add(a, uint32(b)+352))
	e = g + base.I32_trunc_sat_f64_u(P)
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(W)
	X = 7
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(X)
	Y = 1793
	*(*uint16)(unsafe.Add(a, uint32(e)+17)) = uint16(Y)
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(j)
	k = 0
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = k
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = a6
	*(*float64)(unsafe.Add(a, uint32(e)+56)) = p
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(r)
	s = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[48])))
	if s != 0 {
		goto e
	}
	Z = Fn3776(m, 157168)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(Z)
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = F
	au = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aw
	Fn2021(m, b+304, b+224, 1065392, b+208)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
f:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+360))
	t = 5
	Fn1512(m, b+336, t)
	a = m.M
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+336))
	c = g + base.I32_trunc_sat_f64_u(a7)
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(ax)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(j)
	u = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(u)
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(u)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = p
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = p
	G = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = G
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = P
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = G
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(t)
	v = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[49])))
	if v != 0 {
		goto g
	}
	ab = Fn3776(m, 157272)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(ab)
	H = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = H
	ay = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aA
	Fn2021(m, b+304, b+192, 1065464, b+176)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
h:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aC
	Fn1512(m, b+304, 2)
	a = m.M
	l = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = l
	aD = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aE
	q = *(*float64)(unsafe.Add(a, uint32(b)+384))
	aF = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aF
	a8 = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[23])))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[24]))))
	w = 5
	Fn1512(m, b+368, w)
	a = m.M
	Q = *(*float64)(unsafe.Add(a, uint32(b)+368))
	f = g + base.I32_trunc_sat_f64_u(Q)
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(ad)
	ae = 7
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(ae)
	af = 1793
	*(*uint16)(unsafe.Add(a, uint32(f)+17)) = uint16(af)
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(l)
	n = 0
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = n
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = a8
	*(*float64)(unsafe.Add(a, uint32(f)+56)) = q
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(w)
	x = base.I32_wrap_i64(l)
	y = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[50])))
	if y != 0 {
		goto i
	}
	ag = Fn3776(m, 157328)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(ag)
	I = 72
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = I
	aG = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aI
	Fn2021(m, b+304, b+160, 1065536, b+144)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
j:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+376))
	z = 5
	Fn1512(m, b+304, z)
	a = m.M
	aK = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aL
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+352))
	d = g + base.I32_trunc_sat_f64_u(a9)
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(aJ)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(x)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(x)
	A = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(A)
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(A)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = q
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = q
	J = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = J
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = Q
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = J
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(z)
	B = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[51])))
	if B != 0 {
		goto k
	}
	ai = Fn3776(m, 157384)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(ai)
	K = 72
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = K
	aM = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aO
	Fn2021(m, b+304, b+128, 1065608, b+112)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
l:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aS
	Fn1560(m, b+304, b+96, 5336, b+80, 1065680, 1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if al == 0 {
		goto m
	}
	aT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aW
	Fn1560(m, b+304, b+64, 148144, b+48, 1204784, 1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a0
	Fn3808(m, b+304, b+32, 146928, 1204856)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = o
	L = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = L
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l2))) = L
	N = o & 4294967295
	if N != 7 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 2
	ba = *(*float64)(unsafe.Add(a, uint32(l2)))
	C = base.I32_trunc_sat_f64_u(ba)
	if C != 0 {
		goto o
	}
	R = float64(0)
p:
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = R
	if C != 0 {
		goto d
	}
b:
	m.G0 = b + 2448
	return
a:
	return
q:
	Fn3696(m, 42, 84208)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn3696(m, 42, 84208)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(s)
	goto f
g:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(v)
	goto h
i:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(y)
	goto j
k:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(B)
	goto l
d:
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a4
	Fn1560(m, b+304, b+16, 148144, b, 1204928, 1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
n:
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = 4607182418800017408
	if N == 0 {
		goto q
	}
	goto d
o:
	R = float64(1)
	goto p
}
func Fn612(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var E, b, F, G, H, I, J, h, K, L, N, O, P, Q, R, S int32
	var T, i, U, j, V, k, W, X, l, Y, Z, n, aa, o, ab, p int32
	var ac, ad, ae int32
	var e, af, ag, q, ah, ai, r, aj, ak, al, f, am, an, ao, ap, aq int64
	var ar, as, at, au, s, t, av, aw, u, c, ax, ay, az, aA, aB, v int64
	var w, x, aC, aD, y, d, aE, aF, aG, z int64
	var A, B, aH, g, C, D, aI, aJ float64
	E = m.G0
	b = E - 2784
	m.G0 = b
	if 33030144 <= uint32(b+720) {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(F-(b+720)) < 131073 {
		goto e
	}
	Fn1428(m, b+720)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
e:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = e
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ag
	Fn3808(m, b+704, b+416, 161712, 1246904)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+712))
	if 1 < uint64(q+-1) {
		goto f
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+704))
	B = float64(0)
	if base.F64_gt(A, B)|base.F64_lt(A, B) != 1 {
		goto c
	}
b:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	m.G0 = b + 2784
	return
a:
	return
g:
	Fn3696(m, 42, 84208)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn3696(m, 42, 84208)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	h = J + l1
	r = int64(*(*uint8)(unsafe.Add(a, uint32(h)+1232)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = r
	aH = *(*float64)(unsafe.Add(a, uint32(h)+1224))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = aH
	aj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = r
	Fn2472(m, b+2768, b+384, b+368)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	g = *(*float64)(unsafe.Add(a, uint32(b)+2768))
	f = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = g
	if 1 < uint64(f+-1) {
		goto i
	}
	C = float64(0)
	if base.F64_gt(g, C)|base.F64_lt(g, C) != 1 {
		goto d
	}
j:
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = f
	if base.I32_wrap_i64(f) != 7 {
		goto k
	}
	D = g
l:
	if base.I32_trunc_sat_f64_u(D) == 0 {
		goto b
	}
k:
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ap
	Fn593(m, b+656, l1, b+336)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+664))
	if O != 7 {
		goto m
	}
	aI = *(*float64)(unsafe.Add(a, uint32(b)+656))
	if base.I32_trunc_sat_f64_u(aI) == 0 {
		goto b
	}
m:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ar
	Fn3808(m, b+672, b+320, 91744, 1246976)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if as&4294967167 == 67 {
		goto n
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = au
	Fn3808(m, b+2768, b+304, 91744, 1247048)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+2776))
	if R != 1 {
		goto o
	}
n:
	S = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if S == 0 {
		goto h
	}
	s = 2
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = s
	t = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = t
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = av
	Fn1560(m, b+2768, b+128, 161712, b+112, 1247120, 1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	i = 0
	U = *(*int32)(unsafe.Add(a, _consts[47]))
	j = Fn3676(m, i, 6)
	a = m.M
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	k = j + V
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(k))) = U + 953
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(j)
	u = 6
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = u
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = u
	ax = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	Fn467(m, b+2768, l1, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
f:
	if q == 0 {
		goto c
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ai
	I = Fn3682(m, b+400)
	a = m.M
	if I != 0 {
		goto b
	}
	goto c
d:
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = 0
	D = float64(0)
	goto l
i:
	if f == 0 {
		goto d
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = an
	L = Fn3682(m, b+352)
	a = m.M
	if L != 0 {
		goto j
	}
	goto d
o:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aB
	Fn3808(m, b+2768, b+288, 119664, 1247336)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	if v == 0 {
		goto b
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 2
	l = base.B2i32(v != 7) | base.B2i32(base.I32_trunc_sat_f64_u(aJ) != 0)
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(l)
	if l != 1 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Y == 0 {
		goto g
	}
	w = 2
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = w
	x = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = x
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aC
	Fn1560(m, b+2768, b+272, 161712, b+256, 1247408, 1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	n = 0
	aa = *(*int32)(unsafe.Add(a, _consts[47]))
	o = Fn3676(m, n, 6)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	p = o + ab
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(p))) = aa + 954
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(o)
	y = 6
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = y
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = y
	aE = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
	Fn467(m, b+640, l1, b+240, b+224, b+208, b+192, b+176, b+160, b+144)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn665(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var V, b, W, X, t, e, h, Y, u, Z, aa, j, v, ab, w, f int32
	var x, ac, ad, ae, y, c, af, z, ag, ah, ai, A, B, p, k, aj int32
	var ak, al, am, i, an, C, l, D, n, ao, E, ap, aq, F, ar, as int32
	var q, r, s int32
	var g, at, au, av, G, aw, ax, ay, H, I, J, az, K, aA, aB, aC int64
	var aD, aE, d, L, N, O, o, P, aF, aG, Q, aH, aI, aJ, aK, aL int64
	var aM, aN, aO, aP, aQ, aR, aS, R, aT, aU, aV, aW, aX, S, aY, aZ int64
	var a0, a1, a2, a3, a4, a5, a6, a7, a8 int64
	var a9, ba, T, U, bb, bc, bd, be, bf, bg, bh, bi, bj float64
	V = m.G0
	b = V - 2592
	m.G0 = b
	if 33030144 <= uint32(b+544) {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(W-(b+544)) < 131073 {
		goto b
	}
	Fn1428(m, b+544)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
b:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = g
	at = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = au
	t = 2
	Fn1512(m, b+512, t)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+512))
	h = e + base.I32_trunc_sat_f64_u(a9)
	Y = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(Y)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = -4616189618054758400
	ba = *(*float64)(unsafe.Add(a, uint32(b)+528))
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = ba
	av = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(av)
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(t)
	u = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[52])))
	if u != 0 {
		goto d
	}
	Z = Fn3776(m, 93288)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(Z)
	G = 72
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = G
	aw = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ay
	Fn2021(m, b+416, b+288, 1056320, b+272)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
e:
	H = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(l4))) = I
	J = 37
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = J
	T = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = T
	j = e + l1
	v = int32(*(*uint8)(unsafe.Add(a, uint32(j)+320)))
	U = *(*float64)(unsafe.Add(a, uint32(j)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = U
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = base.I64_extend_i32_u(v) & 255
	bb = *(*float64)(unsafe.Add(a, uint32(j)+808))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(j)+816)))
	w = 3
	Fn1512(m, b+448, w)
	a = m.M
	bc = *(*float64)(unsafe.Add(a, uint32(b)+448))
	f = e + base.I32_trunc_sat_f64_u(bc)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(v)
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = U
	bd = *(*float64)(unsafe.Add(a, uint32(b)+480))
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = bd
	az = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(az)
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(ab)
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = bb
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(w)
	x = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[53])))
	if x != 0 {
		goto f
	}
	ac = Fn3776(m, 93752)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(ac)
	K = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = K
	aA = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aC
	Fn2021(m, b+416, b+256, 1056392, b+240)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
g:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aE
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	L = 4680735348651720704
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = L
	N = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	Fn1510(m, b+528, b+224, b+208, b+192, b+176)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	O = 7
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = O
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = O
	y = 7
	Fn1512(m, b+464, y)
	a = m.M
	be = *(*float64)(unsafe.Add(a, uint32(b)+464))
	c = e + base.I32_trunc_sat_f64_u(be)
	P = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = P
	af = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(af)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681144366977253376
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = P
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+17)) = 117899521
	bf = *(*float64)(unsafe.Add(a, uint32(b)+528))
	*(*float64)(unsafe.Add(a, uint32(c)+64)) = bf
	aF = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*uint8)(unsafe.Add(a, uint32(c)+21)) = uint8(aF)
	bg = *(*float64)(unsafe.Add(a, uint32(b)+480))
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = bg
	aG = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*uint8)(unsafe.Add(a, uint32(c)+22)) = uint8(aG)
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(y)
	z = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[54])))
	if z != 0 {
		goto h
	}
	ag = Fn3776(m, 93856)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(ag)
	Q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Q
	aH = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aJ
	Fn2021(m, b+416, b+160, 1056464, b+144)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
i:
	aK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aN
	Fn1560(m, b+416, b+128, 93320, b+112, 1056536, 1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aP
	A = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	B = int32(*(*uint16)(unsafe.Add(a, uint32(A<<1)+uint32(_consts[56]))))
	p = A * 12
	k = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[57])))
	aj = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[58])))
	if uint32(aj) <= uint32(k) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[57]))) = k + B
	ak = *(*int32)(unsafe.Add(a, _consts[59]))
	al = 72
	*(*uint8)(unsafe.Add(a, uint32(ak+int32(uint32(k)>>4)))) = uint8(al)
	i = k
k:
	an = 0
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	l = C + i
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 4
	D = i + 16
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	base.MemoryFill(m, C+D, int32(0), int32(32))
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aR
	Fn1512(m, b+480, 2)
	a = m.M
	bh = *(*float64)(unsafe.Add(a, uint32(b)+480))
	n = e + base.I32_trunc_sat_f64_u(bh)
	bi = *(*float64)(unsafe.Add(a, uint32(b)+512))
	*(*float64)(unsafe.Add(a, uint32(n)+24)) = bi
	aS = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(aS)
	ao = 1
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(ao)
	E = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[60])))
	if E != 0 {
		goto l
	}
	ap = Fn3776(m, 93944)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(ap)
	R = 72
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = R
	aT = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aV
	Fn2021(m, b+416, b+96, 1056608, b+80)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
m:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aX
	Fn3773(m, i, 0, b+64)
	a = m.M
	F = 1
	*(*int32)(unsafe.Add(a, uint32(e+i))) = F
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(i)
	S = 72
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = S
	aY = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a0
	Fn1560(m, b+416, b+48, 89392, b+32, 1056680, F)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if as == 0 {
		goto n
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a4
	q = b + 16
	r = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if r < 6 {
		goto c
	}
	if r&2147483519 == 67 {
		goto c
	}
	bj = *(*float64)(unsafe.Add(a, uint32(q)))
	if base.B2i32(r != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bj) != 0) != 0 {
		s = q
		goto o
	}
c:
	s = b
o:
	a5 = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a6
p:
	m.G0 = b + 2592
	return
a:
	return
d:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(u)
	goto e
f:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(x)
	goto g
h:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(z)
	goto i
j:
	am = Fn3698(m, B, 72)
	a = m.M
	i = am
	goto k
l:
	*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(E)
	goto m
n:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a8
	goto p
}
func Fn708(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var C, b, D, E, h, F, G, H, I, J, K, L, N, O, P, Q int32
	var R, S, i, f, T, j, U, V, W, X, k, g, Y, l, Z, aa int32
	var ab int32
	var c, n, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int64
	var aq, ar, as, at, au, av, aw, ax, o, p, ay, az, q, r, aA, aB int64
	var aC, s, aD, aE, aF, d, t, u, aG, aH, v, aI, aJ, aK, aL, aM int64
	var aN, aO, w, aP, aQ, aR, e, x, y, aS, aT, aU, aV int64
	var z, aW, aX, aY, A, B, aZ, a0 float64
	C = m.G0
	b = C - 2704
	m.G0 = b
	if 33030144 <= uint32(b+656) {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(D-(b+656)) < 131073 {
		goto f
	}
	Fn1428(m, b+656)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
f:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c
	n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	h = base.I32_wrap_i64(n)
	if h != 33 {
		goto i
	}
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ad
	Fn1897(m, b+576, b+416)
	a = m.M
	ae = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = af
	F = Fn3788(m, b+400, 26712, 6)
	a = m.M
	z = base.F64_convert_i32_s(F)
j:
	if base.F64_eq(z, float64(0)) != 0 {
		goto b
	}
	if n&4294967295 != 7 {
		goto k
	}
	aW = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(aW) == 0 {
		goto b
	}
k:
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ah
	Fn3808(m, b+640, b+384, 368, 1497032)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aj
	H = Fn3788(m, b+368, 208120, 12)
	a = m.M
	if H != 0 {
		goto l
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = al
	I = Fn3788(m, b+256, 208136, 10)
	a = m.M
	if I != 0 {
		goto m
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = an
	J = Fn3788(m, b+128, 208152, 17)
	a = m.M
	if J == 0 {
		goto b
	}
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ap
	Fn3808(m, b+624, b+112, 392, 1497104)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ar
	L = Fn3788(m, b+96, 208680, 72)
	a = m.M
	if L != 0 {
		goto c
	}
	as = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = at
	Fn3808(m, b+608, b+80, 392, 1497176)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = av
	O = Fn3788(m, b+64, 208760, 77)
	a = m.M
	if O != 0 {
		goto c
	}
	aw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ax
	Fn3808(m, b+544, b+48, 392, 1497248)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	Q = Fn3788(m, b+32, 208848, 55)
	a = m.M
	if Q != 0 {
		goto c
	}
	ay = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = az
	Fn3808(m, b+544, b+16, 392, 1497320)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = r
	*(*int64)(unsafe.Add(a, uint32(b))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	S = Fn3788(m, b, 208912, 47)
	a = m.M
	if S == 0 {
		goto b
	}
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
d:
	m.G0 = b + 2704
	return
a:
	return
i:
	z = base.F64_convert_i32_u(base.B2i32(2 < uint32(h&-5)) & base.B2i32(h&-129 != 67))
	goto j
g:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aV
	goto d
e:
	aM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aN
	Fn1512(m, b+592, 2)
	a = m.M
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+592))
	g = k + base.I32_trunc_sat_f64_u(aZ)
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+608))
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = a0
	aO = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(aO)
	Y = 1
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(Y)
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[62])))
	if l != 0 {
		goto n
	}
	Z = Fn3776(m, 208656)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(Z)
	w = 72
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = w
	aP = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aR
	Fn2021(m, b+544, b+224, 1081088, b+208)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
o:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = e
	x = 4686401681825464320
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = x
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = y
	aS = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aT
	Fn1510(m, b+624, b+192, b+176, b+160, b+144)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto g
b:
	aK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aL
	goto d
m:
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(v+-1) {
		goto p
	}
	A = *(*float64)(unsafe.Add(a, uint32(l2)))
	B = float64(0)
	if base.F64_gt(A, B)|base.F64_lt(A, B) == 1 {
		goto h
	}
	goto e
l:
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aB
	Fn1512(m, b+608, 2)
	a = m.M
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	aX = *(*float64)(unsafe.Add(a, uint32(b)+608))
	f = i + base.I32_trunc_sat_f64_u(aX)
	aY = *(*float64)(unsafe.Add(a, uint32(b)+624))
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = aY
	aC = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(aC)
	T = 1
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(T)
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[61])))
	if j != 0 {
		goto q
	}
	U = Fn3776(m, 208408)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(U)
	s = 72
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = s
	aD = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aF
	Fn2021(m, b+544, b+352, 1081016, b+336)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
r:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d
	t = 4686392885732442112
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = t
	u = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = u
	aG = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aH
	Fn1510(m, l0, b+320, b+304, b+288, b+272)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto d
q:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(j)
	goto r
h:
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = 0
	goto g
p:
	if v == 0 {
		goto e
	}
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aJ
	X = Fn3682(m, b+240)
	a = m.M
	if X == 0 {
		goto e
	}
	goto h
n:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(l)
	goto o
}
func Fn732(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var N, b, O, P, Q, R, S, T, U, V, q, r, W, X, Y, s int32
	var t, Z, aa, ab int32
	var ac, ad, u, ae, af, f, ag, ah, ai, aj, ak, al, am, an, v, ao int64
	var ap, g, aq, ar, as, at, au, av, h, aw, ax, ay, az, aA, aB, i int64
	var aC, aD, aE, aF, aG, aH, w, x, aI, aJ, aK, aL, aM, aN, l, y int64
	var aO, aP, aQ, aR, aS, aT, j, aU, aV, aW, aX, aY, aZ, k, a0, a1 int64
	var a2, a3, a4, a5 int64
	var e, z, A, c, B, C, D, n, d, E, F, G, H, I, J, a6 float64
	var o, K, p, L float64
	N = m.G0
	b = N - 2592
	m.G0 = b
	if 33030144 <= uint32(b+528) {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(O-(b+528)) < 131073 {
		goto e
	}
	Fn1428(m, b+528)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
e:
	ac = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ad
	e = float64(0)
k:
	u = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if 1 < uint64(u+-1) {
		goto l
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+512))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) == 1 {
		goto f
	}
g:
	am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = an
	c = float64(0)
m:
	v = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if 1 < uint64(v+-1) {
		goto n
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+496))
	C = float64(0)
	if base.F64_gt(B, C)|base.F64_lt(B, C) == 1 {
		goto h
	}
i:
	if base.F64_gt(e, c) == 0 {
		d = e
		goto o
	}
	D = e
p:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = h
	aw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = h
	ay = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = az
	Fn2465(m, b+2576, b+256, b+240, b+224)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(l1))) = aB
	n = base.F64_add(D, float64(-1))
	if base.F64_gt(n, c) != 0 {
		D = n
		goto p
	}
	d = n
o:
	if base.F64_gt(c, d) == 0 {
		goto q
	}
	E = c
r:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = i
	aC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aF
	Fn2465(m, b+2576, b+208, b+192, b+176)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(l2))) = aH
	F = base.F64_add(E, float64(-1))
	if base.F64_gt(F, d) != 0 {
		E = F
		goto r
	}
q:
	G = float64(0)
	if base.F64_gt(d, G)|base.F64_lt(d, G) != 1 {
		goto j
	}
	H = d
s:
	I = *(*float64)(unsafe.Add(a, uint32(l1)))
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	J = *(*float64)(unsafe.Add(a, uint32(l2)))
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if x != 1 {
		goto t
	}
	if w != 1 {
		goto d
	}
	if base.F64_ne(I, J) != 0 {
		goto d
	}
b:
	aS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aT
u:
	m.G0 = b + 2592
	return
a:
	return
f:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = f
	ag = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f
	ai = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aj
	Fn2465(m, b+2576, b+368, b+352, b+336)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = al
	e = base.F64_add(e, float64(1))
	goto k
l:
	if u == 0 {
		goto g
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = af
	Q = Fn3682(m, b+384)
	a = m.M
	if Q == 0 {
		goto g
	}
	goto f
h:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = g
	aq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = g
	as = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = at
	Fn2465(m, b+2576, b+304, b+288, b+272)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = av
	c = base.F64_add(c, float64(1))
	goto m
n:
	if v == 0 {
		goto i
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ap
	S = Fn3682(m, b+320)
	a = m.M
	if S == 0 {
		goto i
	}
	goto h
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto u
c:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = j
	aU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
	aW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aX
	Fn2465(m, b+2576, b+80, b+64, b+48)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(l1))) = aZ
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = k
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a3
	Fn2465(m, b+2576, b+32, b+16, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(l2))) = a5
	p = base.F64_add(H, float64(-1))
	L = float64(0)
	if base.F64_gt(p, L)|base.F64_lt(p, L) != 0 {
		H = p
		goto s
	}
	goto j
d:
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if X != 7 {
		goto v
	}
	a6 = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(a6) == 0 {
		goto c
	}
v:
	aM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aN
	Fn3808(m, b+2576, b+128, 146928, 1196864)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	o = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	l = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = o
	K = *(*float64)(unsafe.Add(a, uint32(l1)))
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if y != 1 {
		goto w
	}
	if l != 1 {
		goto c
	}
	if base.F64_ne(K, o) != 0 {
		goto c
	}
	goto b
t:
	q = base.I32_wrap_i64(w)
	r = base.I32_wrap_i64(x)
	if r&-129 != 67 {
		goto x
	}
	if q&-129 == 67 {
		goto y
	}
x:
	if r != q {
		goto d
	}
	if base.I32_trunc_sat_f64_u(I) != base.I32_trunc_sat_f64_u(J) {
		goto d
	}
	goto b
y:
	aI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aL
	W = Fn3789(m, b+160, b+144)
	a = m.M
	if W != 0 {
		goto b
	}
	goto d
w:
	s = base.I32_wrap_i64(l)
	t = base.I32_wrap_i64(y)
	if t&-129 != 67 {
		goto z
	}
	if s&-129 == 67 {
		goto A
	}
z:
	if t != s {
		goto c
	}
	if base.I32_trunc_sat_f64_u(K) == base.I32_trunc_sat_f64_u(o) {
		goto b
	}
	goto c
A:
	aO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aR
	Z = Fn3789(m, b+112, b+96)
	a = m.M
	if Z == 0 {
		goto c
	}
	goto b
	goto b
}
func Fn827(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var L, b, N, O, P, Q, R, i, j, k, S, c, f, r, T, s int32
	var t, l, U, V, W, X, Y, Z, aa, u, ab, ac, ad, ae, af, v int32
	var ag, ah, ai, n, o, p int32
	var d, w, x, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, y int64
	var z, av, aw, ax, ay, A, az, aA, aB, aC, aD, aE, aF, aG, B, C int64
	var aH, aI, aJ, aK, aL, aM, aN, aO, D, aP, aQ, aR, aS, aT, aU, aV int64
	var E, aW, aX, aY, aZ, a0, a1, a2, a3, a4 int64
	var a5, a6, e, g, F, G, a7, h, H, I, a8, a9, J, ba, bb, bc float64
	var bd, K, be, q, bf, bg, bh float64
	_ = T
	L = m.G0
	b = L - 2560
	m.G0 = b
	if 33030144 <= uint32(b+496) {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(N-(b+496)) < 131073 {
		goto f
	}
	Fn1428(m, b+496)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
f:
	d = 0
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
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = w
	x = 4683876378494369792
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = x
	aj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = x
	Fn1879(m, b+2544, b+304, b+288)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	if base.F64_eq(a5, float64(0)) != 0 {
		goto k
	}
	al = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = am
	Fn3808(m, b+480, b+32, 134936, 1138616)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if R == 0 {
		goto l
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aq
	i = b + 16
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if j < 6 {
		goto g
	}
	if j&2147483519 == 67 {
		goto g
	}
	a6 = *(*float64)(unsafe.Add(a, uint32(i)))
	if base.B2i32(j != 7)|base.B2i32(base.I32_trunc_sat_f64_u(a6) != 0) != 0 {
		k = i
		goto m
	}
g:
	k = b
m:
	ar = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = as
d:
	m.G0 = b + 2560
	return
a:
	return
k:
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	c = S + l1
	e = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[63])))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[64]))))
	y = base.I64_extend_i32_u(f)
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = e
	g = *(*float64)(unsafe.Add(a, uint32(l4)))
	z = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if z != 1 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 2
	if f != 1 {
		goto b
	}
	if base.F64_ne(g, e) != 0 {
		goto b
	}
c:
	aW = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[65]))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aW
	bg = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[66])))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = bg
	ai = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ai == 0 {
		goto o
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a0
	n = b + 64
	o = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if o < 6 {
		goto h
	}
	if o&2147483519 == 67 {
		goto h
	}
	bh = *(*float64)(unsafe.Add(a, uint32(n)))
	if base.B2i32(o != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bh) != 0) != 0 {
		p = n
		goto p
	}
h:
	p = b + 48
p:
	a1 = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a2
	goto d
l:
	at = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l0))) = au
	goto d
i:
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = h
	if 1 < uint32((l+-1)&255) {
		goto q
	}
	H = float64(0)
	if base.F64_gt(h, H)|base.F64_lt(h, H) == 1 {
		goto j
	}
e:
	ag = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[65]))) = uint8(ag)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[66]))) = 0
	q = float64(0)
r:
	ah = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[67]))) = uint8(ah)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[68]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = q
	bf = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[63]))) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 1
	E = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[64]))) = uint8(E)
	if uint32(base.I32_wrap_i64(E)) < 3 {
		goto c
	}
	Fn3725(m, l1)
	a = m.M
	goto c
b:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[64]))))
	a7 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[63])))
	h = a7
	l = t
	A = base.I64_extend_i32_u(t) & 255
	goto i
n:
	r = base.I32_wrap_i64(z)
	if r&-129 != 67 {
		goto s
	}
	if f&127 == 67 {
		goto t
	}
s:
	if r == f {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = 4607182418800017408
	h = e
	l = f
	A = y
	goto i
t:
	av = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ay
	s = Fn3789(m, b+272, b+256)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 2
	if s != 0 {
		goto v
	}
	G = float64(1)
w:
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = G
	if s != 0 {
		goto c
	}
	goto b
u:
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 2
	T = base.B2i32(base.I32_trunc_sat_f64_u(g) != base.I32_trunc_sat_f64_u(e))
	if base.I32_trunc_sat_f64_u(g) != base.I32_trunc_sat_f64_u(e) {
		goto x
	}
	F = float64(0)
y:
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = F
	if base.I32_trunc_sat_f64_u(g) != base.I32_trunc_sat_f64_u(e) {
		goto b
	}
	goto c
x:
	F = float64(1)
	goto y
v:
	G = float64(0)
	goto w
j:
	aB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aC
	Fn3808(m, b+448, b+224, 87728, 1138688)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aE
	W = Fn3788(m, b+208, 134952, 9)
	a = m.M
	if W == 0 {
		goto e
	}
	aF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aG
	Fn3808(m, b+2544, b+192, 134968, 1138760)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	I = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	B = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	a8 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[63])))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = I
	C = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[64]))))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = C
	aH = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aH
	Fn3808(m, b+400, b+176, 134968, 1138832)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if B == 1 {
		J = I
		goto z
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aJ
	Fn1524(m, b+2544, b+160)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	J = a9
z:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if aK == 1 {
		u = b + 400
		goto A
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aM
	Fn1524(m, b+320, b+144)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	u = b + 320
A:
	ba = *(*float64)(unsafe.Add(a, uint32(u)))
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[65]))) = uint8(ab)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[66]))) = base.F64_sub(J, ba)
	aN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aO
	Fn3808(m, b+384, b+128, 134984, 1138904)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	bb = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[63])))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = bb
	D = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[64]))))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = D
	aP = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aP
	bc = *(*float64)(unsafe.Add(a, uint32(b)+384))
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+392))
	Fn3808(m, b+352, b+112, 134984, 1138976)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if aQ == 1 {
		K = bc
		goto B
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aS
	Fn1524(m, b+2544, b+96)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	bd = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	K = bd
B:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+360))
	if aT == 1 {
		v = b + 352
		goto C
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aV
	Fn1524(m, b+320, b+80)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	v = b + 320
C:
	be = *(*float64)(unsafe.Add(a, uint32(v)))
	q = base.F64_sub(K, be)
	goto r
q:
	if l&255 == 0 {
		goto e
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aA
	U = Fn3682(m, b+240)
	a = m.M
	if U == 0 {
		goto e
	}
	goto j
o:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a4
	goto d
}
func Fn889(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var z, b, h, i, A, B, C, j, k, D, E, l, d, e, c, n int32
	var F, G, o, H, p, I, q, r, s, J, K, L, N, O, P, Q int32
	var R, t, u, f, v, w, S, g, T, U int32
	var x, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj int64
	var y int64
	_, _, _, _, _ = C, E, F, L, O
	z = m.G0
	b = z - 2208
	m.G0 = b
	h = -1
	i = 0
g:
	if h == 1 {
		s = i
		goto b
	}
	if 33030144 <= uint32(b+160) {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(A-(b+160)) < 131073 {
		goto c
	}
	Fn1428(m, b+160)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
c:
	C = 0
	j = *(*int32)(unsafe.Add(a, _consts[18]))
	k = j + 1
	*(*int32)(unsafe.Add(a, _consts[18])) = k
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = x
	D = *(*int32)(unsafe.Add(a, _consts[19]))
	if j < D {
		p = k
		goto d
	}
	E = 0
	l = *(*int32)(unsafe.Add(a, _consts[18]))
	d = *(*int32)(unsafe.Add(a, _consts[19]))
	if l <= d {
		n = d
		goto h
	}
	e = d
i:
	if e != 0 {
		goto j
	}
	c = 8
k:
	if c < l {
		e = c
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = c
	n = c
h:
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[20]))
	o = Fn1424(m, G, n*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[20])) = o
	if o != 0 {
		goto l
	}
	Fn2090(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	U = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if U == 0 {
		goto n
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aj
o:
	m.G0 = b + 2208
	return
e:
	goto m
a:
	R = int32(m.ExcTag)
	ah = int64(m.ExcVals[0])
	m.ExcPending = 0
	if R == 0 {
		goto p
	}
	m.ExcPending = 1
q:
	return
b:
	if s != 0 {
		goto r
	}
	V = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = W
	Fn3808(m, b+144, b+40, 161176, 1352960)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aa
	Fn2476(m, b+128, b+24, b+8)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = N + -1
	goto e
d:
	I = *(*int32)(unsafe.Add(a, _consts[20]))
	q = I + p*164 + -164
	r = b + 108
	if r == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	s = 0
	goto b
l:
	H = *(*int32)(unsafe.Add(a, _consts[18]))
	p = H
	goto d
j:
	c = e << 1
	goto k
s:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = P + -1
	ab = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	ae = *(*int64)(unsafe.Add(a, uint32(l5)))
	af = *(*int64)(unsafe.Add(a, _consts[22]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ad
	ag = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ag
	Fn1394(m, b+112, l1, b+88, b+72, b+56)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto e
p:
	t = int32(ah)
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(t+4)))
	f = *(*int32)(unsafe.Add(a, uint32(t)))
	v = b + 108
	w = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if w == 0 {
		goto f
	}
	if v == 0 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if S == v {
		goto t
	}
	g = 0
u:
	if g != 0 {
		goto v
	}
	Fn21(m, f, u)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	h = g
	i = u
	goto g
f:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	g = w
	goto u
n:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto o
}
func Fn984(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var B, b, C, D, E, F, G, k, H, I, J, f, K, L, N, O int32
	var P, Q, R, S, T, U, l, V, W, X, g, h, i, Y, Z int32
	var n, aa, ab, ac, ad, o, ae, af, ag, ah, ai, aj, ak, p, q, r int64
	var s, t, u, al, am, an, ao, ap, aq, v, w, ar, as, c, at, au int64
	var av, aw, ax, ay, e, az, aA, aB, aC, aD, aE, x, aF, aG, aH, aI int64
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, d, y, z, aU, aV int64
	var aW, A, j, aX, aY, aZ, a0 float64
	B = m.G0
	b = B - 2816
	m.G0 = b
	if 33030144 <= uint32(b+768) {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(C-(b+768)) < 131073 {
		goto c
	}
	Fn1428(m, b+768)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
c:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = n
	aa = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ab
	Fn3808(m, b+752, b+448, 193528, 1450448)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+760))
	if F != 0 {
		goto d
	}
	aW = *(*float64)(unsafe.Add(a, uint32(b)+752))
	if base.I32_trunc_sat_f64_u(aW) != 0 {
		goto d
	}
	ac = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ad
	Fn3808(m, b+720, b+304, 87680, 1450520)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = o
	ae = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ae
	k = base.I32_wrap_i64(o)
	if k != 33 {
		goto g
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ag
	Fn1897(m, b+704, b+288)
	a = m.M
	ah = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ai
	H = Fn3788(m, b+272, 26696, 8)
	a = m.M
	j = base.F64_convert_i32_s(H)
h:
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = j
	if base.F64_ne(j, float64(0)) != 0 {
		goto i
	}
	aj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ak
	Fn2041(m, b+720, b+256)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = q
	r = 4676955227675426816
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = r
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = p
	Fn1661(m, l4, b+240, b+224)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if f < 6 {
		goto b
	}
	aX = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.B2i32(f == 7)&base.B2i32(base.I32_trunc_sat_f64_u(aX) == 0) != 0 {
		goto b
	}
	if f|128 == 195 {
		goto b
	}
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = t
	u = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = u
	al = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	am = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = al
	Fn1766(m, b+720, b+208, b+192)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ao
j:
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = v
	w = 4686128178308055040
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = v
	ar = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = as
	Fn1711(m, b+736, b+176, b+160)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	at = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = au
	Fn1510(m, b+560, b+144, b+128, b+112, b+96)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aw
	Fn3694(m, b+80)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
i:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = d
	y = 4686126254162706432
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = y
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	Fn1510(m, b+688, b+64, b+48, b+32, b+16)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b))) = aV
	Fn3694(m, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ay
	Fn731(m, l4, l1, b+432)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if Q != 7 {
		goto k
	}
	aY = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(aY) == 0 {
		goto l
	}
k:
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[47]))
	T = Fn3676(m, R, 6)
	a = m.M
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	l = T + U
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(l))) = S + 196
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = e
	az = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aC
	Fn964(m, b+496, b+416, l1, b+400, b+384, b+368)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aE
m:
	x = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = x
	aF = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(l4))) = aF
	if base.I32_wrap_i64(x) != 7 {
		goto e
	}
	aZ = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(aZ) != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = 0
n:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(l4))) = aL
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if X == 0 {
		goto o
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aP
	g = b + 336
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if h < 6 {
		goto f
	}
	if h&2147483519 == 67 {
		goto f
	}
	a0 = *(*float64)(unsafe.Add(a, uint32(g)))
	if base.B2i32(h != 7)|base.B2i32(base.I32_trunc_sat_f64_u(a0) != 0) != 0 {
		i = g
		goto p
	}
f:
	i = b + 320
p:
	aQ = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aR
q:
	m.G0 = b + 2816
	return
g:
	if k == 6 {
		goto r
	}
	A = float64(0)
s:
	j = A
	goto h
r:
	A = float64(1)
	goto s
b:
	ap = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aq
	goto j
l:
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = 0
	goto m
e:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aH
	Fn3808(m, b+736, b+352, 146200, 1452104)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aJ
	goto n
o:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aT
	goto q
}
func Fn1006(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var V, b, W, X, Y, p, q, h, f, Z, aa, ab, ac, c, ad, g int32
	var r, s, ae, t, af, u, i, ag, ah, v, ai, d, aj, ak, j, al int32
	var am, an, w, x, ao, y, ap, aq, ar, z, as, A, at, au, av, B int32
	var aw, C, ax, ay, az, aA, D, aB, E, aC, aD, aE, aF, aG int32
	var e, F, G, H, I, aH, aI, aJ, aK, J, aL, aM, aN, aO, aP, aQ int64
	var k, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5 int64
	var a6, a7, l, K, a8, a9, L, ba, bb, bc, bd, be, N, bf, n, bg int64
	var bh, bi, bj, bk, bl, bm, bn, bo, O int64
	var bp, bq, br, bs, P, o, bt, bu, Q, R, S, T, U float64
	V = m.G0
	b = V - 2432
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(W-(b+384)) < 131073 {
		goto d
	}
	Fn1428(m, b+384)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
d:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = e
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	p = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(p<<1)+uint32(_consts[56]))))
	h = p * 12
	f = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[57])))
	Z = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[58])))
	if uint32(Z) <= uint32(f) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[57]))) = f + q
	aa = *(*int32)(unsafe.Add(a, _consts[59]))
	ab = 37
	*(*uint8)(unsafe.Add(a, uint32(aa+int32(uint32(f)>>4)))) = uint8(ab)
	c = f
g:
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ad+c))) = l1
	g = c + 32
	r = 0
h:
	s = 0
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	t = ae + g
	*(*uint8)(unsafe.Add(a, uint32(t+-16))) = uint8(s)
	F = 0
	*(*int64)(unsafe.Add(a, uint32(t+-24))) = F
	af = *(*int32)(unsafe.Add(a, _consts[0]))
	u = af + g
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(s)
	*(*int64)(unsafe.Add(a, uint32(u+-8))) = F
	i = r + 2
	if 4 != i {
		g = g + 32
		r = i
		goto h
	}
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	v = ah + c + i<<4
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(v)+16)) = uint8(ag)
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ai+c)+4)) = 5
	d = Y + c
	bp = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(d)+72)) = bp
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+80)) = uint8(G)
	if uint32(base.I32_wrap_i64(G)) < 3 {
		goto i
	}
	Fn3725(m, c)
	a = m.M
i:
	bq = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = bq
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(H)
	if uint32(base.I32_wrap_i64(H)) < 3 {
		goto j
	}
	Fn3725(m, c)
	a = m.M
j:
	br = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = br
	I = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(I)
	if uint32(base.I32_wrap_i64(I)) < 3 {
		goto k
	}
	Fn3725(m, c)
	a = m.M
k:
	aH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aI
	Fn3808(m, b+368, b+240, 87728, 1350584)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aK
	Fn3808(m, b+352, b+224, 176776, 1350656)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	bs = *(*float64)(unsafe.Add(a, uint32(b)+352))
	J = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(J)
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = bs
	j = base.I32_wrap_i64(J)
	if uint32(j) < 3 {
		goto e
	}
	Fn3725(m, c)
	a = m.M
	if j != 33 {
		goto e
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aM
	Fn1897(m, b+288, b+208)
	a = m.M
	aN = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aO
	al = Fn3788(m, b+192, 26696, 8)
	a = m.M
	o = base.F64_convert_i32_s(al)
l:
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = o
	if base.F64_eq(o, float64(0)) != 0 {
		goto m
	}
	aP = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aQ
	Fn3808(m, b+272, b+176, 3152, 1350728)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = k
	aR = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aR
	bt = *(*float64)(unsafe.Add(a, uint32(b)+352))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(k)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = bt
	if uint32(base.I32_wrap_i64(k)) < 3 {
		goto n
	}
	Fn3725(m, c)
	a = m.M
n:
	aS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aT
	an = 0
	w = *(*int32)(unsafe.Add(a, _consts[47]))
	x = Fn3676(m, an, 6)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, _consts[0]))
	y = x + ao
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(y))) = w + 681
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(x)
	ap = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if ap == 0 {
		goto o
	}
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aX
	Fn1560(m, b+320, b+160, 146016, b+144, 1350800, 1)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aZ
	ar = 0
	z = Fn3676(m, ar, 6)
	a = m.M
	as = *(*int32)(unsafe.Add(a, _consts[0]))
	A = z + as
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(A))) = w + 682
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(z)
	at = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if at == 0 {
		goto p
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a3
	Fn1560(m, b+272, b+128, 84320, b+112, 1351520, 1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a5
m:
	a6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a7
	Fn3808(m, b+272, b+96, 146200, 1351592)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = l
	K = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = K
	if base.I32_wrap_i64(l) == 7 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = 4607182418800017408
r:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a9
	Fn3808(m, b+272, b+80, 176808, 1351664)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = L
	ba = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ba
	C = base.I32_wrap_i64(L)
	if C != 33 {
		goto s
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bc
	Fn1897(m, b+256, b+64)
	a = m.M
	bd = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = be
	ax = Fn3788(m, b+48, 26696, 8)
	a = m.M
	S = base.F64_convert_i32_s(ax)
t:
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = S
	N = 2
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = N
	bf = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bf
u:
	n = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = n
	bg = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bg
	if 1 < uint64(n+-1) {
		goto v
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+368))
	U = float64(0)
	if base.F64_gt(T, U)|base.F64_lt(T, U) == 1 {
		goto b
	}
c:
	O = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(l0))) = O
	m.G0 = b + 2432
	return
a:
	return
f:
	ac = Fn3698(m, q, 37)
	a = m.M
	c = ac
	goto g
e:
	if j == 6 {
		goto w
	}
	P = float64(0)
x:
	o = P
	goto l
w:
	P = float64(1)
	goto x
y:
	Fn3696(m, 42, 84208)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn3696(m, 42, 84208)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn3696(m, 42, 84208)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = 2
	bu = *(*float64)(unsafe.Add(a, uint32(b)+304))
	B = base.I32_trunc_sat_f64_u(bu)
	if B != 0 {
		goto z
	}
	Q = float64(0)
A:
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = Q
	if B == 0 {
		goto u
	}
	goto r
z:
	Q = float64(1)
	goto A
s:
	if C == 6 {
		goto B
	}
	R = float64(0)
C:
	S = R
	goto t
B:
	R = float64(1)
	goto C
b:
	bj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bk
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[47]))
	D = Fn3676(m, az, 6)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, _consts[0]))
	E = D + aB
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(E))) = aA + 683
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(D)
	aC = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if aC == 0 {
		goto y
	}
	bl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b))) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bo
	Fn1560(m, b+272, b+16, 84320, b, 1352024, 1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto c
v:
	if n == 0 {
		goto c
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bi
	ay = Fn3682(m, b+32)
	a = m.M
	if ay == 0 {
		goto c
	}
	goto b
	goto b
}
func Fn1015(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var H, a, I, J, g, o, h, K, L, N, O, P, Q, R, S, T int32
	var U, V, W, X, Y, p, d, Z, q, aa, ab, ac, ad int32
	var c, ae, af, r, s, ag, ah, i, ai, aj, t, u, v, w, e, ak int64
	var al, am, an, ao, x, j, ap, aq, y, z, ar, as, at, au, av, aw int64
	var ax, ay, az, aA, aB, A, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL int64
	var aM, aN, aO, B int64
	var k, C, l, D, aP, E, F, aQ, n, aR, f, G, aS, aT float64
	H = m.G0
	a = H - 2576
	m.G0 = a
	if 33030144 <= uint32(a+512) {
		goto e
	}
	I = *(*int32)(unsafe.Add(b, _consts[5]))
	if uint32(I-(a+512)) < 131073 {
		goto e
	}
	Fn1428(m, a+512)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = c
	g = *(*int32)(unsafe.Add(b, _consts[0]))
	o = g + l1
	h = int32(*(*uint8)(unsafe.Add(b, uint32(o)+32)))
	k = *(*float64)(unsafe.Add(b, uint32(o)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+2560)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = base.I64_extend_i32_u(h) & 255
	if 1 < uint32((h+-1)&255) {
		goto i
	}
	C = float64(0)
	if base.F64_gt(k, C)|base.F64_lt(k, C) != 1 {
		goto c
	}
b:
	ad = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if ad == 0 {
		goto j
	}
	aN = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = aO
k:
	m.G0 = a + 2576
	return
a:
	return
c:
	r = 195
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = r
	s = 4686236755081297920
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = r
	Fn1979(m, a+496, a+304, -731454806)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = ah
	Fn3808(m, a+2560, a+288, 111144, 1461104)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	l = *(*float64)(unsafe.Add(b, uint32(a)+2560))
	i = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = i
	*(*float64)(unsafe.Add(b, uint32(a)+2560)) = l
	if 1 < uint64(i+-1) {
		goto l
	}
	D = float64(0)
	if base.F64_gt(l, D)|base.F64_lt(l, D) != 1 {
		goto d
	}
	goto b
i:
	if h&255 == 0 {
		goto c
	}
	ae = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = af
	K = Fn3682(m, a+320)
	b = m.M
	if K != 0 {
		goto b
	}
	goto c
d:
	t = 4686236755081297920
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = t
	u = 195
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = u
	Fn1979(m, a+2560, a+256, -731454806)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = v
	Fn3808(m, a+2560, a+240, 203816, 1461176)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	aP = *(*float64)(unsafe.Add(b, uint32(a)+2560))
	*(*float64)(unsafe.Add(b, uint32(a)+480)) = aP
	e = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = e
	ak = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = ak
	if 1 < uint64(e+-1) {
		goto m
	}
	E = *(*float64)(unsafe.Add(b, uint32(a)+480))
	F = float64(0)
	if base.F64_gt(E, F)|base.F64_lt(E, F) == 1 {
		goto f
	}
g:
	aR = *(*float64)(unsafe.Add(b, uint32(a)+496))
	f = aR
n:
	j = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = j
	*(*float64)(unsafe.Add(b, uint32(a)+2560)) = f
	if 1 < uint64(j+-1) {
		goto o
	}
	G = float64(0)
	if base.F64_gt(f, G)|base.F64_lt(f, G) == 1 {
		goto h
	}
	goto b
l:
	if i == 0 {
		goto d
	}
	ai = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = aj
	O = Fn3682(m, a+272)
	b = m.M
	if O != 0 {
		goto b
	}
	goto d
f:
	an = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = an
	ao = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = ao
	Fn3808(m, a+2560, a+208, 138112, 1461248)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	if base.B2i32(x == 0) == 0 {
		goto p
	}
	n = float64(0)
q:
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = 2
	*(*float64)(unsafe.Add(b, uint32(a)+496)) = n
	f = n
	goto n
m:
	if e == 0 {
		goto g
	}
	al = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = al
	am = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = am
	R = Fn3682(m, a+224)
	b = m.M
	if R == 0 {
		goto g
	}
	goto f
p:
	aQ = *(*float64)(unsafe.Add(b, uint32(a)+2560))
	n = base.F64_convert_i32_u(base.B2i32(x != 7) | base.B2i32(base.I32_trunc_sat_f64_u(aQ) != 0))
	goto q
h:
	y = 195
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = y
	z = 4686236755081297920
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = y
	Fn1979(m, a+464, a+176, -731454806)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = as
	Fn3808(m, a+448, a+160, 203648, 1461320)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = at
	au = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = au
	Fn3808(m, a+432, a+144, 138112, 1461392)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = aw
	Fn3808(m, a+416, a+128, 203832, 1461464)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = aA
	Fn2476(m, a+2560, a+112, a+96)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aS = *(*float64)(unsafe.Add(b, uint32(a)+2560))
	aB = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	p = 3
	Fn1512(m, a+400, p)
	b = m.M
	aT = *(*float64)(unsafe.Add(b, uint32(a)+400))
	d = g + base.I32_trunc_sat_f64_u(aT)
	*(*uint8)(unsafe.Add(b, uint32(d)+16)) = uint8(aB)
	Z = 50115
	*(*uint16)(unsafe.Add(b, uint32(d)+17)) = uint16(Z)
	*(*float64)(unsafe.Add(b, uint32(d)+24)) = aS
	*(*int64)(unsafe.Add(b, uint32(d)+32)) = 4686238404348739584
	*(*int64)(unsafe.Add(b, uint32(d)+40)) = 4686244176784785408
	*(*uint16)(unsafe.Add(b, uint32(d))) = uint16(p)
	q = *(*int32)(unsafe.Add(b, uint32(g)+uint32(_consts[70])))
	if q != 0 {
		goto r
	}
	aa = Fn3776(m, 203880)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+336)) = base.F64_convert_i32_u(aa)
	A = 72
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = A
	aC = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = aE
	Fn2021(m, a+2560, a+80, 1078424, a+64)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
s:
	aF = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a))) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aM
	Fn2470(m, a+2560, a+48, a+32, a+16, a)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
o:
	if j == 0 {
		goto b
	}
	ap = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = aq
	T = Fn3682(m, a+192)
	b = m.M
	if T == 0 {
		goto b
	}
	goto h
r:
	*(*uint16)(unsafe.Add(b, uint32(d)+6)) = uint16(q)
	goto s
j:
	B = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = B
	*(*int64)(unsafe.Add(b, uint32(l0))) = B
	goto k
}
func Fn1067(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var O, b, P, Q, R, S, p, T, q, U, V, r, i, W, X, Y int32
	var s, t, u, n, j, Z, aa, ab, f, k, v, ac, ad, ae, af, ag int32
	var ah, ai, aj, ak int32
	var c, w, d, al, am, an, g, ao, ap, l, x, aq, ar, y, as, at int64
	var z, A, B, au, av, aw, ax, ay, e, C, az, aA, aB, aC, aD, aE int64
	var aF, aG, aH, aI, aJ, aK, D, E, aL, aM, aN, aO, aP, aQ, aR, aS int64
	var aT, aU, F, G, H, I, aV, aW, aX, aY, aZ, a0, a1, a2, J int64
	var h, K, o, a3, L, N, a4, a5 float64
	O = m.G0
	b = O - 2800
	m.G0 = b
	if 33030144 <= uint32(b+736) {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(P-(b+736)) < 131073 {
		goto e
	}
	Fn1428(m, b+736)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = c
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
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[47]))
	p = Fn3676(m, R, 6)
	a = m.M
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	q = p + T
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(q))) = S + 211
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(p)
	w = 6
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = w
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	al = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = an
	Fn66(m, b+2784, b+480, l1, b+464, b+448, b+432)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+2784))
	g = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = h
	if 1 < uint64(g+-1) {
		goto h
	}
	K = float64(0)
	if base.F64_gt(h, K)|base.F64_lt(h, K) != 1 {
		goto b
	}
	o = h
	l = g
f:
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = o
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	i = r + l1
	a3 = *(*float64)(unsafe.Add(a, uint32(i)+uint32(_consts[71])))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = l
	x = int64(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[72]))))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = x
	aq = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = x
	ar = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ar
	Fn2472(m, b+672, b+400, b+384)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if 1 < uint64(y+-1) {
		goto i
	}
	L = *(*float64)(unsafe.Add(a, uint32(b)+672))
	N = float64(0)
	if base.F64_gt(L, N)|base.F64_lt(L, N) != 1 {
		goto c
	}
d:
	ak = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ak == 0 {
		goto j
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a2
k:
	m.G0 = b + 2800
	return
a:
	return
b:
	o = float64(90208)
	l = 195
	goto f
h:
	if g == 0 {
		goto b
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ap
	V = Fn3682(m, b+416)
	a = m.M
	if V != 0 {
		o = h
		l = g
		goto f
	}
	goto b
c:
	a4 = *(*float64)(unsafe.Add(a, uint32(i)+uint32(_consts[71])))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = a4
	z = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = z
	A = 2
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = A
	B = int64(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[72]))))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = B
	au = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = A
	aw = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aw
	Fn2467(m, b+2784, b+352, b+336, b+320)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	t = 72
	u = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[56]))))
	n = s * 12
	j = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[57])))
	Z = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[58])))
	if uint32(Z) <= uint32(j) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[57]))) = j + u
	aa = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*uint8)(unsafe.Add(a, uint32(aa+int32(uint32(j)>>4)))) = uint8(t)
	f = j
m:
	k = r + f
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = f + 16
	v = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = v
	ax = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ay
	Fn3770(m, f, v, b+304)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(f)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	az = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	aA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = C
	aB = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = az
	Fn1658(m, b+2784, b+288, b+272, b+256, b+240)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(l5))) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aF
	Fn3808(m, b+2784, b+224, 87488, 1379168)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	if aG != 1 {
		goto g
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+2784))
	if base.F64_ne(a5, float64(3)) != 0 {
		goto g
	}
	aH = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aH
	aI = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aI
	Fn3808(m, b+640, b+208, 84800, 1379240)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aK
	Fn3808(m, b+624, b+192, 84816, 1379312)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = D
	E = 4685594365412769792
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = D
	aL = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aQ
	Fn2470(m, b+2784, b+176, b+160, b+144, b+128)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto d
i:
	if y == 0 {
		goto c
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = at
	X = Fn3682(m, b+368)
	a = m.M
	if X != 0 {
		goto d
	}
	goto c
l:
	ab = Fn3698(m, u, t)
	a = m.M
	f = ab
	goto m
g:
	aR = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aR
	aS = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aS
	Fn3808(m, b+640, b+112, 84800, 1379384)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aU
	Fn3808(m, b+624, b+96, 84816, 1379456)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = F
	G = 4685596564436025344
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = F
	H = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = I
	aV = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	Fn2508(m, b+2784, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto d
j:
	J = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
	goto k
}
func Fn1079(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var P, b, Q, R, d, e, c, S, T, U, g, V, W, X, h, Y int32
	var Z, i, aa, ab, j, ac, ad, ae, af, k, ag, ah, ai, l, aj, n int32
	var ak, al, am, an, o, ao, ap, aq, p, ar, q, as, at, au, r, av int32
	var aw, s, ax int32
	var f, t, u, ay, az, v, w, aA, aB, x, y, aC, aD, z, A, aE int64
	var aF, B, C, aG, aH, D, E, aI, aJ, aK, aL, aM, aN, aO, aP, aQ int64
	var F, G, aR, aS, H, I, aT, aU, aV, aW, aX, aY, aZ, a0, a1, J int64
	var K, a2, a3, L, N, a4, a5, O int64
	var a6, a7, a8 float64
	P = m.G0
	b = P - 2672
	m.G0 = b
	if 33030144 <= uint32(b+624) {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(Q-(b+624)) < 131073 {
		goto d
	}
	Fn1428(m, b+624)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
d:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = f
	d = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if d|128 != 195 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	a6 = *(*float64)(unsafe.Add(a, uint32(l2)))
	c = e + base.I32_trunc_sat_f64_u(a6)
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	switch S + -7 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto l
	case 4:
		goto m
	default:
	case 10:
		goto n
	case 11:
		goto o
	}
a:
	O = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(l0))) = O
	m.G0 = b + 2672
	return
b:
	return
c:
	Fn3725(m, l1)
	a = m.M
	goto a
e:
	s = e + l1
	ax = 7
	*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[76]))) = uint8(ax)
	*(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[77]))) = 0
	goto c
p:
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = L
	N = 4684528938645454848
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = N
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = L
	aw = Fn3789(m, b+80, b+64)
	a = m.M
	if aw == 0 {
		goto a
	}
	goto e
f:
	r = e + l1
	av = 7
	*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[74]))) = uint8(av)
	*(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[75]))) = 0
	goto c
q:
	J = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = J
	K = 4684526739622199296
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = K
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = J
	au = Fn3789(m, b+48, b+32)
	a = m.M
	if au == 0 {
		goto a
	}
	goto f
g:
	q = e + l1
	aV = int64(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[78]))))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aV
	a8 = *(*float64)(unsafe.Add(a, uint32(q)+uint32(_consts[79])))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = a8
	aW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aX
	Fn3808(m, b+592, b+336, 137168, 1208024)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a1
	Fn2499(m, b+416, b+320, b+304)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	goto a
o:
	if d != 195 {
		goto r
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	p = ap
s:
	if p != 108 {
		goto a
	}
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = H
	I = 4684576217645449216
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = I
	aT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = H
	ar = Fn3789(m, b+400, b+384)
	a = m.M
	if ar == 0 {
		goto a
	}
	goto g
n:
	if d != 195 {
		goto t
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	o = am
u:
	if o != 103 {
		goto a
	}
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = F
	G = 4684575393011728384
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = G
	aR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = F
	ao = Fn3789(m, b+368, b+352)
	a = m.M
	if ao != 0 {
		goto g
	}
	goto a
h:
	n = e + l1
	aK = int64(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[80]))))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aK
	a7 = *(*float64)(unsafe.Add(a, uint32(n)+uint32(_consts[81])))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = a7
	aL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aM
	Fn3808(m, b+592, b+224, 137168, 1207952)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aQ
	Fn2499(m, b+416, b+208, b+192)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	goto a
l:
	if d != 195 {
		goto v
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	l = ah
w:
	if l != 112 {
		goto a
	}
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = D
	E = 4684539658883825664
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = E
	aI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = D
	aj = Fn3789(m, b+288, b+272)
	a = m.M
	if aj == 0 {
		goto a
	}
	goto h
m:
	if d != 195 {
		goto x
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	k = ae
y:
	if k != 112 {
		goto a
	}
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = B
	C = 4684523441087315968
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = C
	aG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = B
	ag = Fn3789(m, b+256, b+240)
	a = m.M
	if ag != 0 {
		goto h
	}
	goto a
k:
	if d != 195 {
		goto z
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	i = Y
A:
	switch i&65535 + -100 {
	case 0:
		goto B
	default:
		goto a
	case 9:
		goto C
	}
j:
	if d != 195 {
		goto D
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	h = W
E:
	switch h&65535 + -102 {
	case 0:
		goto q
	default:
		goto a
	case 7:
		goto p
	}
i:
	if d != 195 {
		goto F
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	g = T
G:
	if g != 102 {
		goto a
	}
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = t
	u = 4684530038157082624
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = u
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = az
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	V = Fn3789(m, b+16, b)
	a = m.M
	if V != 0 {
		goto f
	}
	goto a
F:
	U = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	g = U
	goto G
D:
	X = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	h = X
	goto E
z:
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	i = Z
	goto A
C:
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = z
	A = 4684535535715221504
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = A
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = z
	ad = Fn3789(m, b+176, b+160)
	a = m.M
	if ad != 0 {
		goto e
	}
	goto a
B:
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = v
	w = 4684534436203593728
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = w
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	aa = Fn3789(m, b+144, b+128)
	a = m.M
	if aa != 0 {
		goto H
	}
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = x
	y = 4684534985959407616
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = y
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = x
	ab = Fn3789(m, b+112, b+96)
	a = m.M
	if ab == 0 {
		goto a
	}
H:
	j = e + l1
	ac = 7
	*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[82]))) = uint8(ac)
	*(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[83]))) = 0
	goto c
x:
	af = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	k = af
	goto y
v:
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	l = ai
	goto w
t:
	an = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	o = an
	goto u
r:
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	p = aq
	goto s
}
func Fn1213(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var B, b, C, D, E, F, G, H, I, J, K, h, i, j, L, N int32
	var e, O, P, Q, R, S, T, U, V, W, X, o, Y, Z, aa, k int32
	var l, n int32
	var c, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int64
	var aq, ar, as, at, au, av, aw, p, f, ax, ay, az, q, aA, aB, aC int64
	var aD, aE, g, aF, aG, aH, aI, aJ, aK, r, s, t, u, aL, aM, aN int64
	var aO, aP, v, w, aQ, aR, d, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int64
	var a1, x, y, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd int64
	var be, bf, bg, bh, bi, z, A, bj, bk, bl float64
	B = m.G0
	b = B - 2800
	m.G0 = b
	if 33030144 <= uint32(b+752) {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(C-(b+752)) < 131073 {
		goto c
	}
	Fn1428(m, b+752)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
c:
	c = 0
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
	ab = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ac
	E = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if E != 72 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 1
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	be = *(*float64)(unsafe.Add(a, uint32(l6)))
	G = *(*int32)(unsafe.Add(a, uint32(F+base.I32_trunc_sat_f64_u(be))))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(G)
k:
	af = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if af != 1 {
		goto d
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+728))
	if ag != 1 {
		goto d
	}
	bf = *(*float64)(unsafe.Add(a, uint32(l7)))
	bg = *(*float64)(unsafe.Add(a, uint32(b)+720))
	if base.F64_ge(bf, bg) != 0 {
		goto e
	}
l:
	at = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aw
	Fn2472(m, b+704, b+416, b+400)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	e = N + l2
	p = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	bi = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(l2)
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = p
	ax = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = az
	Fn2465(m, b+608, b+384, b+368, b+352)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if 1 < uint64(q+-1) {
		goto m
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+608))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) == 1 {
		goto f
	}
g:
	aE = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aE
	bj = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = bj
	Fn1512(m, b+640, 2)
	a = m.M
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = g
	aF = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aK
	Fn2470(m, b+672, b+304, b+288, b+272, b+256)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
n:
	r = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = r
	t = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = u
	aL = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = t
	Fn2472(m, b+624, b+240, b+224)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if aP != 1 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 1
	bk = *(*float64)(unsafe.Add(a, uint32(l7)))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_add(bk, float64(1))
p:
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[47]))
	W = Fn3676(m, U, 6)
	a = m.M
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	o = W + X
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(o))) = V + 174
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	aS = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l6)))
	aX = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	aY = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aW
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a1
	Fn1213(m, b+544, b+176, l2, b+160, b+144, b+128, b+112, b+96, b+80)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = y
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = x
	Fn2467(m, b+544, b+64, b+48, b+32)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa == 0 {
		goto q
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a9
	k = b + 16
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if l < 6 {
		goto h
	}
	if l&2147483519 == 67 {
		goto h
	}
	bl = *(*float64)(unsafe.Add(a, uint32(k)))
	if base.B2i32(l != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bl) != 0) != 0 {
		n = k
		goto r
	}
h:
	n = b
r:
	ba = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bb
b:
	m.G0 = b + 2800
	return
a:
	return
j:
	ad = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ae
	Fn2466(m, b+720, b+496)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto k
e:
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K == 0 {
		goto s
	}
	al = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ao
	h = b + 448
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if i < 6 {
		goto i
	}
	if i&2147483519 == 67 {
		goto i
	}
	bh = *(*float64)(unsafe.Add(a, uint32(h)))
	if base.B2i32(i != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bh) != 0) != 0 {
		j = h
		goto t
	}
i:
	j = b + 432
t:
	ap = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aq
	goto b
d:
	ah = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ak
	I = Fn3802(m, b+480, b+464)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if 1 < uint32(I) {
		goto l
	}
	goto e
s:
	ar = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = as
	goto b
f:
	aC = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aD
	Fn2474(m, b+672, b+320)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto n
m:
	if q == 0 {
		goto g
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aB
	P = Fn3682(m, b+336)
	a = m.M
	if P == 0 {
		goto g
	}
	goto f
o:
	v = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = v
	w = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = w
	aQ = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = v
	Fn1975(m, b+656, b+208, b+192)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto p
q:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bd
	goto b
}
func Fn1314(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var o, b, p, q, r, s, t, u, e, f, c, v, w, x, y, z int32
	var A, B, C, D, E int32
	var F, G, H, I, J, K, L, N, g, h, O, P, Q, R, S, T int64
	var U, V, d, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, i int64
	var j, ai, aj, ak, al, k, l, am, an, ao, ap, aq, ar, as, at, au int64
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, n int64
	var aG, aH float64
	o = m.G0
	b = o - 2560
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(p-(b+512)) < 131073 {
		goto g
	}
	Fn1428(m, b+512)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
g:
	F = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = I
	Fn2499(m, b+496, b+384, b+368)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = N
	Fn3808(m, b+480, b+352, 156944, 1649672)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = g
	h = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = g
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = R
	Fn2465(m, b+448, b+336, b+320, b+304)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l2))) = T
	u = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if u != 7 {
		goto h
	}
	aG = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(aG) != 0 {
		goto h
	}
	e = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	switch e {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	case 3, 4, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66:
		goto n
	case 5:
		goto o
	case 6:
		goto p
	case 33:
		goto q
	case 67:
		goto i
	default:
	}
	if e == 195 {
		goto i
	}
n:
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = 4673071752606121984
b:
	as = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = at
	B = Fn3788(m, b+96, 536, 9)
	a = m.M
	if B != 0 {
		goto e
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = av
	C = Fn3788(m, b+80, 26696, 8)
	a = m.M
	if C != 0 {
		goto e
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ax
	D = Fn3788(m, b+64, 84144, 6)
	a = m.M
	if D != 0 {
		goto e
	}
d:
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aF
	Fn1309(m, b+448, l1, b+48, b+32, b+16, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
e:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(l0))) = n
	m.G0 = b + 2560
	return
a:
	return
i:
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = 4658498825491578880
	goto b
h:
	d = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if d == 0 {
		goto d
	}
	aH = *(*float64)(unsafe.Add(a, uint32(l5)))
	f = base.I32_trunc_sat_f64_u(aH)
	if d != 7 {
		goto r
	}
	if f == 0 {
		goto d
	}
r:
	c = base.I32_wrap_i64(d)
	switch c {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	case 3, 4, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66:
		goto v
	case 5:
		goto w
	case 6:
		goto x
	case 33:
		goto y
	case 67:
		goto j
	default:
	}
	if c == 195 {
		goto j
	}
v:
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = 4673071752606121984
c:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = Z
	v = Fn3788(m, b+272, 26696, 8)
	a = m.M
	if v != 0 {
		goto d
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ab
	w = Fn3788(m, b+256, 84144, 6)
	a = m.M
	if w != 0 {
		goto d
	}
	ac = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = af
	Fn428(m, b+448, l1, b+240, b+224)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ah
	if c < 6 {
		goto f
	}
	if f != 0 {
		goto z
	}
	if c == 7 {
		goto f
	}
z:
	if c|128 == 195 {
		goto f
	}
	i = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = i
	j = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = j
	ai = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	Fn1766(m, b+464, b+208, b+192)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
A:
	k = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = k
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = k
	am = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = an
	Fn1711(m, b+416, b+176, b+160)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ar
	A = Fn3806(m, b+144, b+128)
	a = m.M
	if A != 0 {
		goto e
	}
	goto d
q:
	U = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = V
	Fn1897(m, b+496, b+112)
	a = m.M
	goto b
o:
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = 4680518744861048832
	goto b
p:
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = 4673067354559610880
	goto b
k:
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = 4647925921678884864
	goto b
m:
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = 4680517645349421056
	goto b
l:
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = 4641803840935428096
	goto b
j:
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = 4658498825491578880
	goto c
y:
	W = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = X
	Fn1897(m, b+496, b+288)
	a = m.M
	goto c
w:
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = 4680518744861048832
	goto c
x:
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = 4673067354559610880
	goto c
s:
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = 4647925921678884864
	goto c
u:
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = 4680517645349421056
	goto c
t:
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = 4641803840935428096
	goto c
f:
	ak = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = al
	goto A
}
func Fn1564(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ad, ae, b, s, i, k, af, ag, B, ah, l, ai, aj, C, n, ak int32
	var al, c, D, t, am, an, ao, E, ap, o, u, aq, d, F, ar, G int32
	var v, as, at, au, av, aw, ax, ay, az, aA, aB, aC, w, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, aL int32
	var j, aM, aN, H, e, I, aO, aP, f, aQ, p, x, aR, aS, J, g int64
	var K, L, aT, aU, aV, aW, aX, N, h, O, P, Q, R, S, aY, aZ int64
	var y, T, U, V, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb int64
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, W, X, Y, bn, bo int64
	var z, Z, bp, q, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB int64
	var bC, bD, bE, bF int64
	var bG, bH, r, A, bI, bJ, bK, bL, bM, aa, ab, ac float64
	ad = 0
	j = 0
	ae = m.G0
	b = ae - 608
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = j
	aM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aN
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	bG = *(*float64)(unsafe.Add(a, uint32(l1)))
	i = s + base.I32_trunc_sat_f64_u(bG)
	k = *(*int32)(unsafe.Add(a, uint32(i)))
	if k == ad {
		goto m
	}
	af = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if af != 0 {
		goto n
	}
m:
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = H
	l = k
c:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aP
	if uint32(l) < 2 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(ai) < 2 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	f = *(*int64)(unsafe.Add(a, uint32(s+aj)+8))
	if f == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(f) {
		goto o
	}
	A = base.F64_reinterpret_i64(f)
	x = 1
h:
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = A
	aR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aS
	n = b + 592
	ak = 0
	al = m.G0
	c = al - 48
	m.G0 = c
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	bI = *(*float64)(unsafe.Add(a, uint32(b+432)))
	t = D + base.I32_trunc_sat_f64_u(bI)
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if am == ak {
		goto p
	}
	an = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if an != 0 {
		goto q
	}
p:
	J = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = J
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = J
d:
	L = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = L
	aT = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aT
	E = base.I32_wrap_i64(L)
	if E == 33 {
		goto r
	}
	if E != 6 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(n))) = 4607182418800017408
i:
	m.G0 = c + 48
	bJ = *(*float64)(unsafe.Add(a, uint32(b)+592))
	if base.F64_eq(bJ, float64(0)) != 0 {
		goto t
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ap == 0 {
		goto u
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aX
	o = b + 592
	u = b + 416
	aq = m.G0
	d = aq - 48
	m.G0 = d
	F = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if F == 6 {
		goto v
	}
	if F != 33 {
		goto w
	}
	ar = 0
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	bK = *(*float64)(unsafe.Add(a, uint32(u)))
	v = G + base.I32_trunc_sat_f64_u(bK)
	as = *(*int32)(unsafe.Add(a, uint32(v)))
	if as == ar {
		goto x
	}
	at = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if at != 0 {
		goto y
	}
x:
	N = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = N
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = N
e:
	P = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = Q
	*(*int64)(unsafe.Add(a, uint32(d))) = Q
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = P
	Fn1892(m, o, d)
	a = m.M
j:
	m.G0 = d + 48
	bM = *(*float64)(unsafe.Add(a, uint32(b)+592))
	if base.F64_eq(bM, float64(0)) != 0 {
		goto z
	}
	R = 4673001383861944320
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = R
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = S
	aY = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = S
	Fn1888(m, b+592, b+400, b+384)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	aa = *(*float64)(unsafe.Add(a, uint32(b)+592))
	y = *(*int64)(unsafe.Add(a, uint32(b)+600))
	T = y & 4294967295
	if T != 0 {
		goto k
	}
	if base.I32_trunc_sat_f64_u(aa) != 0 {
		goto k
	}
	Fn1512(m, b+528, 4)
	a = m.M
	U = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = U
	V = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = V
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = U
	Fn1778(m, b+512, b+288, b+272, 132808088)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a5
	Fn1787(m, b+592, b+256, b+240)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bb = *(*int64)(unsafe.Add(a, uint32(l3)))
	bc = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ba
	Fn3641(m, l0, b+224, b+208, b+192, b+176)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
f:
	m.G0 = b + 608
	return
n:
	ag = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e = *(*int64)(unsafe.Add(a, uint32(s+ag)))
	if e == 0 {
		I = 0
		*(*int64)(unsafe.Add(a, uint32(b)+600)) = I
		*(*int64)(unsafe.Add(a, uint32(b)+592)) = I
		l = k
		goto c
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(b)+600)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+592)) = e
		l = k
		goto c
	}
	if e&4398046511104 != 0 {
		B = b + 592
		*(*int64)(unsafe.Add(a, uint32(B)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(B))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		ah = *(*int32)(unsafe.Add(a, uint32(i)))
		l = ah
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	l = k
	goto c
A:
	Fn3696(m, 42, 26472)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn3696(m, 42, 26544)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn3696(m, 42, 26472)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn3696(m, 42, 26384)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn3696(m, 42, 26344)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn3696(m, 42, 26296)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	if f&4398046511104 == 0 {
		goto C
	}
	C = b + 592
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(C))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+600))
	bH = *(*float64)(unsafe.Add(a, uint32(b)+592))
	r = bH
	p = aQ
D:
	if p == 0 {
		goto b
	}
	if p != 7 {
		A = r
		x = p
		goto h
	}
	if base.I32_trunc_sat_f64_u(r) == 0 {
		goto b
	}
	A = r
	x = p
	goto h
C:
	r = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	p = int64(uint64(f)>>43) & 255
	goto D
q:
	ao = *(*int32)(unsafe.Add(a, uint32(t)+4))
	g = *(*int64)(unsafe.Add(a, uint32(D+ao)))
	if g == 0 {
		K = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = K
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = K
		goto d
	}
	if !(18444492273895866367 < uint64(g)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = g
		goto d
	}
	if g&4398046511104 != 0 {
		Fn3677(m, c+32, g)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto d
s:
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(n))) = 0
	goto i
r:
	aU = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = aV
	Fn1896(m, n, c)
	a = m.M
	goto i
u:
	X = 4673038767257288704
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = X
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = Y
	bn = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Y
	Fn1888(m, b+592, b+160, b+144)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	ac = *(*float64)(unsafe.Add(a, uint32(b)+592))
	z = *(*int64)(unsafe.Add(a, uint32(b)+600))
	Z = z & 4294967295
	if Z != 0 {
		goto l
	}
	if base.I32_trunc_sat_f64_u(ac) != 0 {
		goto l
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bp
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = q
	bq = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = br
	bt = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bu
	Fn3641(m, l0, b+48, b+32, b+16, b)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto f
v:
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 2
	av = *(*int32)(unsafe.Add(a, _consts[0]))
	bL = *(*float64)(unsafe.Add(a, uint32(u)))
	aw = *(*int32)(unsafe.Add(a, uint32(av+base.I32_trunc_sat_f64_u(bL))))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+uint32(_consts[84]))))
	*(*float64)(unsafe.Add(a, uint32(o))) = base.F64_convert_i32_u(int32(uint32(ax)>>4) & 1)
	goto j
w:
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(o))) = 0
	goto j
y:
	au = *(*int32)(unsafe.Add(a, uint32(v)+4))
	h = *(*int64)(unsafe.Add(a, uint32(G+au)))
	if h == 0 {
		O = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = O
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = O
		goto e
	}
	if !(18444492273895866367 < uint64(h)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = h
		goto e
	}
	if h&4398046511104 != 0 {
		Fn3677(m, d+32, h)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto e
a:
	return
k:
	if T != 6 {
		goto B
	}
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = aa
	be = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = y
	bg = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bm
	Fn3635(m, b+528, b+368, b+352, b+336, b+320, b+304)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+536))
	w = base.I32_wrap_i64(W)
	if w&-129 == 67 {
		goto g
	}
	if w < 6 {
		goto g
	}
	ab = *(*float64)(unsafe.Add(a, uint32(b)+528))
	if base.B2i32(w == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ab) == 0) != 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
	*(*float64)(unsafe.Add(a, uint32(l0))) = ab
	goto f
l:
	if Z != 6 {
		goto A
	}
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = ac
	bv = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = z
	bx = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bD
	Fn3635(m, b+528, b+128, b+112, b+96, b+80, b+64)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bF
	goto f
}
func Fn1614(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, r, G, ax, ay, H, s, c, g, I, az, aA, aB, J, aC, aD int64
	var K, L, aE, aF, aG, aH, aI, aJ, aK, q, aL, aM, N, O, P, Q int64
	var aN, z, h, R, aO, aP, aQ, S, aR, aS, aT, aU, i, t int64
	var aV, b, T, U, aW, aX, aY, V, A, j, W, aZ, n, X, f, B int32
	var a0, Y, o, a1, a2, a3, Z, a4, aa, a5, ab, a6, ac, a7, a8, ad int32
	var ae, af, ag, ah, a9, ai, aj, ak, ba, al, am, an, C, u, bb, bc int32
	var bd, be, v, bf, ao, w, ap, aq, p, bg, bh, bi, ar, bj, as, D int32
	var bk int32
	var bl, bm, bn, at, au, k, d, av, E, F, x, l, aw, y float64
	_, _, _ = a0, a7, a8
	e = 0
	aV = m.G0
	b = aV - 368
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
	G = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	bl = *(*float64)(unsafe.Add(a, uint32(l1)))
	ax = *(*int64)(unsafe.Add(a, uint32(l1)))
	ay = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ax
	T = Fn3803(m, b+224, b+208)
	a = m.M
	if T != 2 {
		V = T
		goto i
	}
	if G == 2 {
		goto b
	}
	if G&4294967167 != 67 {
		goto b
	}
	U = base.I32_trunc_sat_f64_u(bl)
	if U != 0 {
		goto r
	}
	t = r
	y = float64(0)
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
	*(*float64)(unsafe.Add(a, uint32(l0))) = y
	m.G0 = b + 368
	return
b:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 72
	bm = *(*float64)(unsafe.Add(a, uint32(l1)))
	A = base.I32_trunc_sat_f64_u(bm)
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(A)
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	W = j + A
	aZ = *(*int32)(unsafe.Add(a, uint32(W)))
	if aZ != 0 {
		goto s
	}
	t = 1
	y = float64(0)
	goto c
i:
	if V == 0 {
		goto b
	}
	t = r
	y = float64(0)
	goto c
r:
	aW = 0
	aX = *(*int32)(unsafe.Add(a, _consts[0]))
	aY = *(*int32)(unsafe.Add(a, uint32(aX+U)))
	V = base.B2i32(aY == aW)
	goto i
s:
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	n = j + A
	s = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bn = *(*float64)(unsafe.Add(a, uint32(l2)))
	X = base.I32_trunc_sat_f64_u(bn)
	at = *(*float64)(unsafe.Add(a, uint32(l3)))
	au = float64(0)
	f = 0
	c = 1
	k = au
	d = au
	B = W
t:
	a0 = base.B2i32(-1 < f)
	if -1 < f {
		o = f
		goto u
	}
	if base.F64_gt(k, float64(0)) != 0 {
		goto v
	}
	Y = 0
w:
	o = Y
u:
	if 2147483646 < uint32(o) {
		goto j
	}
	if base.F64_ne(k, base.F64_convert_i32_u(o)) != 0 {
		goto j
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(a1) <= uint32(o) {
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(a2) <= uint32(o) {
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	g = *(*int64)(unsafe.Add(a, uint32(j+a3+o<<3)))
	if g == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(g) {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = g
e:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aD
y:
	K = 1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = K
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = L
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = K
	aa = Fn3803(m, b+160, b+144)
	a = m.M
	if aa != 2 {
		ab = aa
		goto z
	}
	if base.B2i32(base.I32_wrap_i64(H) != 2)&base.B2i32(H&4294967167 == 67) == 0 {
		goto k
	}
	if X == 0 {
		goto A
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(j+X)))
	ab = base.B2i32(a5 == 0)
z:
	if ab == 0 {
		goto k
	}
A:
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = 0
B:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aK
	q = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = q
	aL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aM
	av = *(*float64)(unsafe.Add(a, uint32(b)+256))
	ac = Fn3803(m, b+96, b+80)
	a = m.M
	if ac != 2 {
		ai = ac
		goto l
	}
	a7 = base.B2i32(s&4294967295 == 2)
	if s&4294967295 == 2 {
		goto C
	}
	E = at
D:
	a8 = base.B2i32(base.I32_wrap_i64(q) == 2)
	if base.I32_wrap_i64(q) == 2 {
		goto E
	}
	F = av
F:
	if s&4294967295 == 2 {
		goto G
	}
	N = s
H:
	ad = base.I32_wrap_i64(N)
	if base.I32_wrap_i64(q) == 2 {
		goto I
	}
	O = q
J:
	ae = base.I32_wrap_i64(O)
	if ae&-129 != 67 {
		goto m
	}
	if ad != 1 {
		goto m
	}
	if base.F64_ne(E, float64(0)) != 0 {
		i = c
		l = d
		goto a
	}
	af = base.I32_trunc_sat_f64_u(F)
	if af != 0 {
		ah = af
		goto n
	}
o:
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = P
	Q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = P
	aN = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aN
	aj = Fn3803(m, b+64, b+48)
	a = m.M
	if aj != 2 {
		al = aj
		goto K
	}
	if c&4294967167 != 67 {
		z = c
		x = d
		goto p
	}
	ak = base.I32_trunc_sat_f64_u(d)
	if ak == 0 {
		goto L
	}
	ba = *(*int32)(unsafe.Add(a, uint32(j+ak)))
	al = base.B2i32(ba == 0)
K:
	if al == 0 {
		z = c
		x = d
		goto p
	}
L:
	am = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	an = int32(*(*uint16)(unsafe.Add(a, uint32(am<<1)+uint32(_consts[56]))))
	C = am * 12
	u = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[57])))
	bb = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[58])))
	if uint32(bb) <= uint32(u) {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[57]))) = u + an
	bc = *(*int32)(unsafe.Add(a, _consts[59]))
	bd = 72
	*(*uint8)(unsafe.Add(a, uint32(bc+int32(uint32(u)>>4)))) = uint8(bd)
	v = u
N:
	bf = 0
	ao = *(*int32)(unsafe.Add(a, _consts[0]))
	w = ao + v
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = bf
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 4
	ap = v + 16
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	base.MemoryFill(m, ao+ap, int32(0), int32(32))
	z = 72
	x = base.F64_convert_i32_u(v)
p:
	if -1 < f {
		p = f
		goto O
	}
	if base.F64_gt(k, float64(0)) != 0 {
		goto P
	}
	aq = 0
Q:
	p = aq
O:
	if 2147483646 < uint32(p) {
		goto q
	}
	if base.F64_ne(k, base.F64_convert_i32_u(p)) != 0 {
		goto q
	}
	bg = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(bg) <= uint32(p) {
		goto f
	}
	bh = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(bh) <= uint32(p) {
		goto f
	}
	bi = *(*int32)(unsafe.Add(a, uint32(n)+4))
	h = *(*int64)(unsafe.Add(a, uint32(j+bi+p<<3)))
	if h == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(h) {
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = h
g:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aS
S:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b))) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aU
	Fn3781(m, b+352, base.I32_trunc_sat_f64_u(x), b)
	a = m.M
	i = z
	l = x
a:
	as = f + 1
	if as < f {
		goto T
	}
	D = as
U:
	aw = base.F64_convert_i32_s(D)
	bk = *(*int32)(unsafe.Add(a, uint32(n)))
	if base.F64_lt(aw, base.F64_convert_i32_u(bk)) != 0 {
		f = D
		c = i
		k = aw
		d = l
		B = n
		goto t
	}
	t = i
	y = l
	goto c
v:
	Y = -1
	goto w
d:
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = J
	goto e
j:
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = k
	I = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = I
	az = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = I
	aB = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aB
	Fn1760(m, b+304, b+192, b+176)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto h
	}
	goto y
x:
	if g&4398046511104 != 0 {
		Z = b + 352
		*(*int64)(unsafe.Add(a, uint32(Z)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(Z))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto e
h:
	return
k:
	aG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aJ
	Fn2172(m, b+256, b+128, b+112)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto h
	}
	goto B
l:
	if ai == 0 {
		i = c
		l = d
		goto a
	}
	goto o
C:
	E = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(at))
	goto D
E:
	F = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(av))
	goto F
G:
	N = 1
	goto H
n:
	a9 = *(*int32)(unsafe.Add(a, uint32(j+ah)))
	ai = base.B2i32(a9 == 0)
	goto l
m:
	if ae != 1 {
		i = c
		l = d
		goto a
	}
	if ad&-129 != 67 {
		i = c
		l = d
		goto a
	}
	if base.F64_ne(F, float64(0)) != 0 {
		i = c
		l = d
		goto a
	}
	ag = base.I32_trunc_sat_f64_u(E)
	if ag == 0 {
		goto o
	}
	ah = ag
	goto n
I:
	O = 1
	goto J
M:
	be = Fn3698(m, an, 72)
	a = m.M
	v = be
	goto N
P:
	aq = -1
	goto Q
f:
	S = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = S
	goto g
q:
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = k
	R = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = R
	aO = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = R
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aQ
	Fn1760(m, b+288, b+32, b+16)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto h
	}
	goto S
R:
	if h&4398046511104 != 0 {
		ar = b + 352
		*(*int64)(unsafe.Add(a, uint32(ar)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ar))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto g
T:
	D = 2147483647
	goto U
}
func Fn1688(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var gp, l, c, aQ, cr, cs, gq, ct, ah, gr, ai, aj, cu, L, cv, cw int32
	var N, aR, gs, aS, aT, gt, cx, r, ak, cy, cz, gu, C, O, gv, gw int32
	var gx, aU, gy, cA, aV, al, gz, gA, cB, gB, gC, gD, gE, cC, cD, aW int32
	var am, gF, gG, gH, cE, gI, D, P, gJ, gK, gL, aX, gM, cF, aY, an int32
	var gN, gO, cG, gP, gQ, gR, gS, s, t, gT, f, cH, cI, cJ, cK, gU int32
	var gV, gW, cL, cM, gX, gY, gZ, cN, cO, aZ, i, ao, cP, cQ, cR, cS int32
	var cT, ap, a0, cU, g0, cV, cW, cX, a1, cY, a2, a3, a4, cZ, c0, c1 int32
	var c2, a5, a6, a7, c3, c4, c5, c6, c7, c8, g1, g, c9, da, db, dc int32
	var g2, g3, g4, dd, de, g5, g6, g7, df, dg, a8, j, aq, dh, di, dj int32
	var dk, dl, ar, a9, x, dm, dn, do, dp, ba, dq, Q, dr, n, ds, bb int32
	var bc, b, h, y, g8, g9, d, dt, du, dv, dw, dx, dy, bd, dz, dA int32
	var as, be, bf, E, dB, dC, at, R, au, S, dD, T, z, av, bg, bh int32
	var dE, bi, dF, bj, dG, dH, dI, dJ, dK, bk, bl, dL, bm, dM, dN, dO int32
	var bn, bo, dP, bp, dQ, dR, dS, dT, dU, dV, aw, F, bq, br, dW, bs int32
	var dX, bt, dY, dZ, d0, d1, d2, bu, bv, d3, bw, d4, d5, d6, bx, by int32
	var d7, bz, d8, d9, ea, eb, ec, ed, ee, ax, ef, U, V, eg, W, A int32
	var ay, bA, bB, eh, bC, ei, bD, ej, ek, el, em, en, bE, bF, eo, bG int32
	var ep, eq, er, bH, bI, es, bJ, et, eu, ev, ew, ex, ey, az, bK, bL int32
	var ez, bM, eA, bN, eB, eC, eD, eE, eF, bO, eG, bP, bQ, eH, eI, eJ int32
	var bR, bS, eK, bT, eL, eM, eN, eO, eP, eQ, bU, eR, eS, eT, eU, bV int32
	var eV, e, X, ha, bW, hb, eW, hc, eX, eY, eZ, e0, e1, e2, e3, e4 int32
	var hd, e5, bX, bY, e6, bZ, b0, he, aA, b1, hf, hg, e7, e8, aB, e9 int32
	var b2, hh, b3, hi, hj, Y, fa, u, G, fb, fc, fd, fe, ff, fg, hk int32
	var H, Z, hl, hm, hn, b4, ho, fh, b5, aC, hp, hq, fi, hr, hs, ht int32
	var hu, fj, fk, b6, aD, hv, hw, hx, fl, hy, I, aa, hz, hA, hB, b7 int32
	var hC, fm, b8, aE, hD, hE, fn, hF, hG, hH, hI, aF, b9, fo, ab, fp int32
	var hJ, ca, cb, ac, fq, hK, fr, cc, fs, ft, fu, fv, fw, fx, fy, fz int32
	var fA, hL, hM, o, p, v, fB, cd, fC, fD int32
	var hN, aG, hO, aH, w, ce, ad, aI, ae, af, aJ, ag, k, J, hP, B float64
	var hQ, hR, fE, fF, hS, fG, K, q, fH, fI float64
	var hT, hU, hV, fJ, hW, hX, fK, cf, hY, hZ, fL, fM, cg, fN, ch, fO int64
	var fP, aK, fQ, fR, fS, h0, h1, h2, fT, ci, h3, h4, fU, fV, cj, fW int64
	var ck, fX, fY, aL, fZ, f0, f1, h5, aM, f2, f3, h6, aN, f4, f5, h7 int64
	var h8, h9, ia, ib, f6, cl, ic, id, f7, f8, cm, f9, cn, ga, gb, aO int64
	var gc, gd, ge, ie, ig, ih, gf, co, ii, ij, gg, gh, cp, gi, cq, gj int64
	var gk, aP, gl, gm, gn, ik int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gw, gB, gE, gK, gP, gS, hb, hc, he, hm, hr, hu, hA, hF, hI
	gp = m.G0
	l = gp - 48
	m.G0 = l
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	hN = *(*float64)(unsafe.Add(a, uint32(l1)))
	aQ = base.I32_trunc_sat_f64_u(hN)
	cr = *(*int32)(unsafe.Add(a, uint32(c+aQ)))
	if cr != -1 {
		r = cr
		goto I
	}
	hT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = hU
	cs = l + 16
	aG = float64(0)
	gq = 0
	ct = *(*int32)(unsafe.Add(a, _consts[0]))
	hO = *(*float64)(unsafe.Add(a, uint32(cs)))
	ah = ct + base.I32_trunc_sat_f64_u(hO)
	gr = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(ct+(gr-ai)+-4)))
	if aj < gq {
		w = aG
		goto e
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ah)))
	if -1 < cu {
		aT = cu
		goto o
	}
	hV = *(*int64)(unsafe.Add(a, uint32(cs)+8))
	L = base.I32_wrap_i64(hV)
	if 83 <= L {
		goto J
	}
	N = 1
h:
	aR = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	if -1 < aR {
		goto K
	}
	if aj < ai {
		w = aG
		goto e
	}
	aH = base.F64_floor(base.F64_div(base.F64_convert_i32_s(aj-ai), base.F64_convert_i32_u(N)))
	if base.F64_gt(aH, float64(-2.147483649e+09)) == 0 {
		goto p
	}
	if base.F64_lt(aH, float64(2.147483648e+09)) == 0 {
		goto p
	}
	aS = base.I32_trunc_sat_f64_s(aH)
L:
	if aS < 0 {
		w = aG
		goto e
	}
	aT = aS
o:
	w = base.F64_convert_i32_u(aT)
e:
	if base.F64_gt(w, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(w, float64(2.147483648e+09)) == 0 {
		goto q
	}
	cx = base.I32_trunc_sat_f64_s(w)
M:
	r = cx
I:
	fJ = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	ak = r << 1
	cy = ak + 6
	if uint32(cy) < 8193 {
		goto N
	}
	cz = 67
	gu = m.G0
	C = gu - 32
	m.G0 = C
	O = cy
r:
	gv = *(*int32)(unsafe.Add(a, _consts[85]))
	if gv != 0 {
		goto O
	}
	Fn3700(m)
	a = m.M
	goto r
J:
	if !(85 <= uint32(L)) {
		N = 2
		goto h
	}
	if !(87 <= uint32(L)) {
		N = 4
		goto h
	}
	if L == 90 {
		goto P
	}
	cv = 8
Q:
	if L == 89 {
		goto R
	}
	cw = cv
S:
	N = cw
	goto h
P:
	cv = 4
	goto Q
R:
	cw = 2
	goto S
p:
	gs = Fn3685(m, aH)
	a = m.M
	aS = gs
	goto L
K:
	if aR*N+ai <= aj {
		aT = aR
		goto o
	}
	w = aG
	goto e
q:
	gt = Fn3685(m, w)
	a = m.M
	cx = gt
	goto M
i:
	if uint32(aQ) < 2147483647 {
		goto T
	}
	t = 2147483647
U:
	ce = base.F64_convert_i32_u(s)
	if fJ == 67 {
		goto V
	}
	gT = m.G0
	f = gT - 64
	m.G0 = f
	if l2 != 0 {
		goto W
	}
	cH = 34166976
X:
	aM = *(*int64)(unsafe.Add(a, uint32(cH)))
	if l2 != 0 {
		goto Y
	}
	cI = 34166968
Z:
	ad = *(*float64)(unsafe.Add(a, uint32(cI)))
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = ad
	f2 = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = f2
	f3 = 1
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = f3
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aM
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = aM
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = f3
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = f2
	h6 = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = h6
	cJ = Fn3803(m, f+16, f)
	a = m.M
	if cJ != 2 {
		cL = cJ
		goto aa
	}
	if base.I32_wrap_i64(aM) == 2 {
		ae = ad
		goto c
	}
	if aM&4294967167 != 67 {
		ae = ad
		goto c
	}
	cK = base.I32_trunc_sat_f64_u(ad)
	if cK == 0 {
		goto ab
	}
	gU = 0
	gV = *(*int32)(unsafe.Add(a, _consts[0]))
	gW = *(*int32)(unsafe.Add(a, uint32(gV+cK)))
	cL = base.B2i32(gW == gU)
aa:
	if cL == 0 {
		ae = ad
		goto c
	}
ab:
	if l2 != 0 {
		goto ac
	}
	cM = 3
ad:
	gX = 0
	gY = *(*int32)(unsafe.Add(a, _consts[0]))
	gZ = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	cN = Fn3676(m, gZ, gX)
	a = m.M
	cO = 2147483647
	if uint32(cN) < uint32(cO) {
		goto ae
	}
	aZ = cO
af:
	i = 0
	ao = gY + aZ
ag:
	if 127 < uint32(i) {
		goto ah
	}
	if l2 != 0 {
		goto ai
	}
	if uint32(i+-65) < 26 {
		goto aj
	}
	cP = i
ak:
	cT = cP
al:
	*(*uint16)(unsafe.Add(a, uint32(ao))) = uint16(cT)
am:
	i = i + 1
	ao = ao + 2
	goto ag
N:
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ak+13)>>3))+uint32(_consts[87]))))
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(cC<<1)+uint32(_consts[56]))))
	aW = cC * 12
	am = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[57])))
	gF = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[58])))
	if uint32(gF) <= uint32(am) {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[57]))) = am + cD
	gG = *(*int32)(unsafe.Add(a, _consts[59]))
	gH = 67
	*(*uint8)(unsafe.Add(a, uint32(gG+int32(uint32(am)>>4)))) = uint8(gH)
	s = am
	goto i
ao:
	s = cB
	goto i
ap:
	gB = 0
	gC = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, uint32(C+16))) = gC
	*(*int32)(unsafe.Add(a, uint32(C))) = O
	h0 = *(*int64)(unsafe.Add(a, _consts[89]))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = int64(uint64(h0) >> 20)
	gD = *(*int32)(unsafe.Add(a, _consts[90]))
	gE = Fn3670(m, gD, 33562026, C)
	a = m.M
	Fn2090(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	m.G0 = C + 32
	goto ao
aq:
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[57]))) = al + cA
	gA = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*uint8)(unsafe.Add(a, uint32(gA+int32(uint32(al)>>4)))) = uint8(cz)
	cB = al
	goto s
O:
	gw = 0
	hW = *(*int64)(unsafe.Add(a, _consts[91]))
	hX = *(*int64)(unsafe.Add(a, _consts[92]))
	fK = hW + hX
	cf = int64(*(*uint32)(unsafe.Add(a, _consts[93])))
	hY = *(*int64)(unsafe.Add(a, _consts[94]))
	if hY < 51 {
		ch = cf
		goto ar
	}
	hZ = *(*int64)(unsafe.Add(a, _consts[95]))
	fL = hZ << 1
	fM = 134217728
	if fL < fM {
		goto as
	}
	cg = fM
at:
	if cf < cg {
		goto au
	}
	fN = cf
av:
	ch = fN
ar:
	fO = 134217728
	fP = int64(*(*uint32)(unsafe.Add(a, _consts[88])))
	if uint64(fP) < uint64(fO) {
		goto aw
	}
	aK = 0
ax:
	fQ = 1048576
	if uint64(fQ) < uint64(aK) {
		goto ay
	}
	fR = fQ
az:
	if uint64(aK) < uint64(ch) {
		goto aA
	}
	fS = ch
aB:
	if fK < fS {
		goto aC
	}
	*(*int64)(unsafe.Add(a, _consts[91])) = 0
	Fn3719(m, fK)
	a = m.M
aC:
	if uint32(O) < 8193 {
		goto aD
	}
	gx = Fn3720(m, O, cz)
	a = m.M
	cB = gx
	goto s
as:
	cg = fL
	goto at
au:
	fN = cg
	goto av
aw:
	aK = int64(uint64(fO-fP) >> 2)
	goto ax
ay:
	fR = aK
	goto az
aA:
	fS = fR
	goto aB
aD:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(O+7)>>3))+uint32(_consts[87]))))
	gy = Fn3718(m, aU)
	a = m.M
	if gy == 0 {
		goto ap
	}
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(aU<<1)+uint32(_consts[56]))))
	aV = aU * 12
	al = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[57])))
	gz = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[58])))
	if uint32(gz) <= uint32(al) {
		O = cA
		goto r
	}
	goto aq
an:
	cE = 67
	gI = m.G0
	D = gI - 32
	m.G0 = D
	P = cD
t:
	gJ = *(*int32)(unsafe.Add(a, _consts[85]))
	if gJ != 0 {
		goto aE
	}
	Fn3700(m)
	a = m.M
	goto t
aF:
	s = cG
	goto i
aG:
	gP = 0
	gQ = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, uint32(D+16))) = gQ
	*(*int32)(unsafe.Add(a, uint32(D))) = P
	h5 = *(*int64)(unsafe.Add(a, _consts[89]))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = int64(uint64(h5) >> 20)
	gR = *(*int32)(unsafe.Add(a, _consts[90]))
	gS = Fn3670(m, gR, 33562026, D)
	a = m.M
	Fn2090(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	m.G0 = D + 32
	goto aF
aH:
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[57]))) = an + cF
	gO = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*uint8)(unsafe.Add(a, uint32(gO+int32(uint32(an)>>4)))) = uint8(cE)
	cG = an
	goto u
aE:
	gK = 0
	h1 = *(*int64)(unsafe.Add(a, _consts[91]))
	h2 = *(*int64)(unsafe.Add(a, _consts[92]))
	fT = h1 + h2
	ci = int64(*(*uint32)(unsafe.Add(a, _consts[93])))
	h3 = *(*int64)(unsafe.Add(a, _consts[94]))
	if h3 < 51 {
		ck = ci
		goto aI
	}
	h4 = *(*int64)(unsafe.Add(a, _consts[95]))
	fU = h4 << 1
	fV = 134217728
	if fU < fV {
		goto aJ
	}
	cj = fV
aK:
	if ci < cj {
		goto aL
	}
	fW = ci
aM:
	ck = fW
aI:
	fX = 134217728
	fY = int64(*(*uint32)(unsafe.Add(a, _consts[88])))
	if uint64(fY) < uint64(fX) {
		goto aN
	}
	aL = 0
aO:
	fZ = 1048576
	if uint64(fZ) < uint64(aL) {
		goto aP
	}
	f0 = fZ
aQ:
	if uint64(aL) < uint64(ck) {
		goto aR
	}
	f1 = ck
aS:
	if fT < f1 {
		goto aT
	}
	*(*int64)(unsafe.Add(a, _consts[91])) = 0
	Fn3719(m, fT)
	a = m.M
aT:
	if uint32(P) < 8193 {
		goto aU
	}
	gL = Fn3720(m, P, cE)
	a = m.M
	cG = gL
	goto u
aJ:
	cj = fU
	goto aK
aL:
	fW = cj
	goto aM
aN:
	aL = int64(uint64(fX-fY) >> 2)
	goto aO
aP:
	f0 = aL
	goto aQ
aR:
	f1 = f0
	goto aS
aU:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(P+7)>>3))+uint32(_consts[87]))))
	gM = Fn3718(m, aX)
	a = m.M
	if gM == 0 {
		goto aG
	}
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(aX<<1)+uint32(_consts[56]))))
	aY = aX * 12
	an = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[57])))
	gN = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[58])))
	if uint32(gN) <= uint32(an) {
		P = cF
		goto t
	}
	goto aH
T:
	t = aQ
	goto U
v:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(l0))) = fI
	m.G0 = l + 48
	return
w:
	if r <= Q {
		fC = Q
		fH = ce
		goto aV
	}
	if l2 != 0 {
		goto aW
	}
	n = 3
aX:
	if l2 != 0 {
		goto aY
	}
	ds = 25160
aZ:
	bb = c + ds
	bc = c + t
	b = Q
	h = Q
	k = ce
	y = r
a0:
	if fJ != 67 {
		goto a1
	}
	g8 = int32(*(*uint16)(unsafe.Add(a, uint32(bc+h<<1)+4)))
	d = g8
a2:
	if 127 < uint32(d) {
		goto a3
	}
	if l2 == 0 {
		goto a4
	}
	if uint32(d+-97) < 26 {
		goto a5
	}
	dt = d
a6:
	dv = dt
a7:
	dw = 1
	*(*uint16)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(k)+b<<(uint(dw)%32))+4)) = uint16(dv)
	dx = b + dw
	if dx < b {
		goto a8
	}
	dy = dx
a9:
	o = dy
	p = h
	q = k
	v = y
a:
	fB = p + 1
	if fB < p {
		goto ba
	}
	cd = fB
bb:
	if cd < r {
		b = o
		h = cd
		k = q
		y = v
		goto a0
	}
	fC = o
	fH = q
aV:
	fD = base.I32_trunc_sat_f64_u(fH)
	*(*int32)(unsafe.Add(a, uint32(c+fD))) = fC
	fI = base.F64_convert_i32_u(fD)
	goto v
V:
	if ak < 1 {
		goto x
	}
	ap = ak + t
	a0 = t
	cU = 0
bc:
	g0 = int32(*(*uint16)(unsafe.Add(a, uint32(c+4+a0))))
	cV = cU | g0
	cW = a0 + 2
	if cW < ap {
		a0 = cW
		cU = cV
		goto bc
	}
	if 127 < cV {
		goto bd
	}
	cX = 2147483647
	if uint32(s) < uint32(cX) {
		goto be
	}
	a1 = cX
bf:
	if l2 == 0 {
		goto bg
	}
	cY = c + 4
	a2 = cY + a1
	a3 = t
bh:
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(cY+a3))))
	if uint32((a4+-97)&65535) < 26 {
		goto bi
	}
	cZ = a4
bj:
	*(*uint16)(unsafe.Add(a, uint32(a2))) = uint16(cZ)
	c0 = 2
	c1 = a3 + c0
	if c1 < ap {
		a2 = a2 + c0
		a3 = c1
		goto bh
	}
x:
	*(*int32)(unsafe.Add(a, uint32(c+s))) = r
	fI = ce
	goto v
bk:
	Q = 0
	dr = base.I32_trunc_sat_f64_u(ae)
	goto w
W:
	cH = 34166960
	goto X
Y:
	cI = 34166952
	goto Z
c:
	m.G0 = f + 64
	goto bk
ac:
	cM = 2
	goto ad
ae:
	aZ = cN
	goto af
ah:
	cR = Fn2058(m, cM, i)
	a = m.M
	if 1114111 < cR {
		goto bl
	}
	cS = cR
bm:
	*(*uint16)(unsafe.Add(a, uint32(ao))) = uint16(cS)
	if i != 1535 {
		goto am
	}
	aI = base.F64_convert_i32_u(aZ)
	if l2 == 0 {
		goto bn
	}
	*(*int64)(unsafe.Add(a, _consts[96])) = 195
	*(*float64)(unsafe.Add(a, _consts[97])) = aI
	ae = aI
	goto c
ai:
	if uint32(i+-97) < 26 {
		goto bo
	}
	cQ = i
bp:
	cT = cQ
	goto al
aj:
	cP = i + 32
	goto ak
bo:
	cQ = i + -32
	goto bp
bl:
	cS = 0
	goto bm
bn:
	*(*int64)(unsafe.Add(a, _consts[98])) = 195
	*(*float64)(unsafe.Add(a, _consts[99])) = aI
	ae = aI
	goto c
bd:
	c6 = c + 4
	c7 = 2147483647
	if uint32(s) < uint32(c7) {
		goto bq
	}
	c8 = c7
br:
	g1 = m.G0
	g = g1 - 64
	m.G0 = g
	if l2 != 0 {
		goto bs
	}
	c9 = 34166976
bt:
	aN = *(*int64)(unsafe.Add(a, uint32(c9)))
	if l2 != 0 {
		goto bu
	}
	da = 34166968
bv:
	af = *(*float64)(unsafe.Add(a, uint32(da)))
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = af
	f4 = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = f4
	f5 = 1
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = f5
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = aN
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = aN
	*(*int64)(unsafe.Add(a, uint32(g)+56)) = f5
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = f4
	h7 = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = h7
	db = Fn3803(m, g+16, g)
	a = m.M
	if db != 2 {
		dd = db
		goto bw
	}
	if base.I32_wrap_i64(aN) == 2 {
		ag = af
		goto d
	}
	if aN&4294967167 != 67 {
		ag = af
		goto d
	}
	dc = base.I32_trunc_sat_f64_u(af)
	if dc == 0 {
		goto bx
	}
	g2 = 0
	g3 = *(*int32)(unsafe.Add(a, _consts[0]))
	g4 = *(*int32)(unsafe.Add(a, uint32(g3+dc)))
	dd = base.B2i32(g4 == g2)
bw:
	if dd == 0 {
		ag = af
		goto d
	}
bx:
	if l2 != 0 {
		goto by
	}
	de = 3
bz:
	g5 = 0
	g6 = *(*int32)(unsafe.Add(a, _consts[0]))
	g7 = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	df = Fn3676(m, g7, g5)
	a = m.M
	dg = 2147483647
	if uint32(df) < uint32(dg) {
		goto bA
	}
	a8 = dg
bB:
	j = 0
	aq = g6 + a8
bC:
	if 127 < uint32(j) {
		goto bD
	}
	if l2 != 0 {
		goto bE
	}
	if uint32(j+-65) < 26 {
		goto bF
	}
	dh = j
bG:
	dl = dh
bH:
	*(*uint16)(unsafe.Add(a, uint32(aq))) = uint16(dl)
bI:
	j = j + 1
	aq = aq + 2
	goto bC
be:
	a1 = s
	goto bf
bg:
	c2 = c + 4
	a5 = c2 + a1
	a6 = t
bJ:
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(c2+a6))))
	if uint32((a7+-65)&65535) < 26 {
		goto bK
	}
	c3 = a7
bL:
	*(*uint16)(unsafe.Add(a, uint32(a5))) = uint16(c3)
	c4 = 2
	c5 = a6 + c4
	if c5 < ap {
		a5 = a5 + c4
		a6 = c5
		goto bJ
	}
	goto x
bi:
	cZ = a4 + -32
	goto bj
bK:
	c3 = a7 | 32
	goto bL
bq:
	c8 = s
	goto br
bM:
	ar = t
	a9 = c6 + c8
bN:
	x = int32(*(*uint16)(unsafe.Add(a, uint32(c6+ar))))
	if 127 < uint32(x) {
		dq = ar
		goto bO
	}
	if l2 == 0 {
		goto bP
	}
	if uint32((x+-97)&65535) < 26 {
		goto bQ
	}
	dm = x
bR:
	do = dm
bS:
	*(*uint16)(unsafe.Add(a, uint32(a9))) = uint16(do)
	dp = 2
	ba = ar + dp
	if ba < ap {
		ar = ba
		a9 = a9 + dp
		goto bN
	}
	dq = ba
bO:
	Q = (dq - t) >> 1
	dr = base.I32_trunc_sat_f64_u(ag)
	goto w
bs:
	c9 = 34166960
	goto bt
bu:
	da = 34166952
	goto bv
d:
	m.G0 = g + 64
	goto bM
by:
	de = 2
	goto bz
bA:
	a8 = df
	goto bB
bD:
	dj = Fn2058(m, de, j)
	a = m.M
	if 1114111 < dj {
		goto bT
	}
	dk = dj
bU:
	*(*uint16)(unsafe.Add(a, uint32(aq))) = uint16(dk)
	if j != 1535 {
		goto bI
	}
	aJ = base.F64_convert_i32_u(a8)
	if l2 == 0 {
		goto bV
	}
	*(*int64)(unsafe.Add(a, _consts[96])) = 195
	*(*float64)(unsafe.Add(a, _consts[97])) = aJ
	ag = aJ
	goto d
bE:
	if uint32(j+-97) < 26 {
		goto bW
	}
	di = j
bX:
	dl = di
	goto bH
bF:
	dh = j + 32
	goto bG
bW:
	di = j + -32
	goto bX
bT:
	dk = 0
	goto bU
bV:
	*(*int64)(unsafe.Add(a, _consts[98])) = 195
	*(*float64)(unsafe.Add(a, _consts[99])) = aJ
	ag = aJ
	goto d
bP:
	if uint32((x+-65)&65535) < 26 {
		goto bY
	}
	dn = x
bZ:
	do = dn
	goto bS
bQ:
	dm = x + -32
	goto bR
bY:
	dn = x | 32
	goto bZ
aW:
	n = 2
	goto aX
aY:
	ds = 24336
	goto aZ
a1:
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(bc+h)+4)))
	d = g9
	goto a2
a3:
	if 1535 < uint32(d) {
		goto b0
	}
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(c+dr+d<<1))))
	if l2 != 0 {
		goto y
	}
	if d != 931 {
		goto y
	}
	h8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l))) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = h9
	dz = l + 32
	J = float64(0)
	dA = h + -1
	if dA < 0 {
		B = J
		goto b
	}
	as = *(*int32)(unsafe.Add(a, _consts[0]))
	hP = *(*float64)(unsafe.Add(a, uint32(l)))
	be = base.I32_trunc_sat_f64_u(hP)
	bf = *(*int32)(unsafe.Add(a, uint32(as+be)))
	E = as + 23340
	dB = 2147483647
	if uint32(be) < uint32(dB) {
		goto b1
	}
	dC = dB
b2:
	at = as + dC
	R = dA
b3:
	au = R + -1
	S = int32(*(*uint16)(unsafe.Add(a, uint32(at+R<<1)+4)))
	if R != 0 {
		goto b4
	}
	T = au
	z = S
j:
	av = 0
	*(*int32)(unsafe.Add(a, _consts[100])) = av
	bg = av
	bh = av
	dE = av
b5:
	bi = bg + 1
	dF = int32(*(*int8)(unsafe.Add(a, uint32(E+bg))))
	bj = int32(int64(dF&127<<(uint(bh)%32)) | int64(dE))
	if dF < 0 {
		bg = bi
		bh = bh + 7
		dE = bj
		goto b5
	}
	*(*int32)(unsafe.Add(a, _consts[100])) = bi
	if bj < 1 {
		goto z
	}
	dG = 0
	dH = bi
	dI = dG
	dJ = dG
b6:
	dK = 0
	bk = dH
	bl = dK
	dL = dK
b7:
	bm = bk + 1
	dM = int32(*(*int8)(unsafe.Add(a, uint32(E+bk))))
	dN = int32(int64(dM&127<<(uint(bl)%32)) | int64(dL))
	if dM < 0 {
		bk = bm
		bl = bl + 7
		dL = dN
		goto b7
	}
	dO = 0
	*(*int32)(unsafe.Add(a, _consts[100])) = bm
	bn = bm
	bo = dO
	dP = dO
b8:
	bp = bn + 1
	dQ = int32(*(*int8)(unsafe.Add(a, uint32(E+bn))))
	dR = int32(int64(dQ&127<<(uint(bo)%32)) | int64(dP))
	if dQ < 0 {
		bn = bp
		bo = bo + 7
		dP = dR
		goto b8
	}
	*(*int32)(unsafe.Add(a, _consts[100])) = bp
	dS = dN + dJ
	if z < dS {
		goto z
	}
	dT = dR + dS
	if z <= dT {
		goto b9
	}
	dU = 1
	dV = dI + dU
	if dV != bj {
		dH = bp
		dI = dV
		dJ = dT + dU
		goto b6
	}
z:
	aw = 0
	*(*int32)(unsafe.Add(a, _consts[100])) = aw
	F = as + 22980
	bq = aw
	br = aw
	dW = aw
ca:
	bs = bq + 1
	dX = int32(*(*int8)(unsafe.Add(a, uint32(F+bq))))
	bt = int32(int64(dX&127<<(uint(br)%32)) | int64(dW))
	if dX < 0 {
		bq = bs
		br = br + 7
		dW = bt
		goto ca
	}
	*(*int32)(unsafe.Add(a, _consts[100])) = bs
	if bt < 1 {
		B = J
		goto b
	}
	dY = 0
	dZ = bs
	d0 = dY
	d1 = dY
cb:
	d2 = 0
	bu = dZ
	bv = d2
	d3 = d2
cc:
	bw = bu + 1
	d4 = int32(*(*int8)(unsafe.Add(a, uint32(F+bu))))
	d5 = int32(int64(d4&127<<(uint(bv)%32)) | int64(d3))
	if d4 < 0 {
		bu = bw
		bv = bv + 7
		d3 = d5
		goto cc
	}
	d6 = 0
	*(*int32)(unsafe.Add(a, _consts[100])) = bw
	bx = bw
	by = d6
	d7 = d6
cd:
	bz = bx + 1
	d8 = int32(*(*int8)(unsafe.Add(a, uint32(F+bx))))
	d9 = int32(int64(d8&127<<(uint(by)%32)) | int64(d7))
	if d8 < 0 {
		bx = bz
		by = by + 7
		d7 = d9
		goto cd
	}
	*(*int32)(unsafe.Add(a, _consts[100])) = bz
	ea = d5 + d1
	if z < ea {
		B = J
		goto b
	}
	eb = d9 + ea
	if z <= eb {
		goto ce
	}
	ec = 1
	ed = d0 + ec
	if ed != bt {
		dZ = bz
		d0 = ed
		d1 = eb + ec
		goto cb
	}
	B = J
b:
	*(*int64)(unsafe.Add(a, uint32(dz)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(dz))) = B
	hQ = *(*float64)(unsafe.Add(a, uint32(l)+32))
	if base.F64_ne(hQ, float64(0)) != 0 {
		eR = 962
		goto cf
	}
y:
	if bd != 0 {
		goto cg
	}
	bU = 1114112
ch:
	if 1535 < uint32(bU) {
		fa = d
		u = h
		G = bU
		goto A
	}
	eR = bd
cf:
	eS = 1
	*(*uint16)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(k)+b<<(uint(eS)%32))+4)) = uint16(eR)
	eT = b + eS
	if eT < b {
		goto ci
	}
	eU = eT
cj:
	o = eU
	p = h
	q = k
	v = y
	goto a
a4:
	if uint32(d+-65) < 26 {
		goto ck
	}
	du = d
cl:
	dv = du
	goto a7
a5:
	dt = d + -32
	goto a6
ck:
	du = d | 32
	goto cl
a8:
	dy = 2147483647
	goto a9
cm:
	fA = c + base.I32_trunc_sat_f64_u(k) + b<<1
	hL = G&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(fA)+6)) = uint16(hL)
	hM = int32(uint32(G+67043328)>>10) + -10240
	*(*uint16)(unsafe.Add(a, uint32(fA)+4)) = uint16(hM)
	o = b + 2
	p = u
	q = k
	v = y
	goto a
B:
	fx = 1
	*(*uint16)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(k)+b<<(uint(fx)%32))+4)) = uint16(fv)
	fy = b + fx
	if fy < b {
		goto cn
	}
	fz = fy
co:
	o = fz
	p = fw
	q = k
	v = y
	goto a
A:
	if G < 1114112 {
		goto cp
	}
	fb = r + (u ^ -1)
	fc = b + 3
	if y < fb+fc {
		goto cq
	}
	K = k
	ab = y
	fp = b << 1
cr:
	hJ = *(*int32)(unsafe.Add(a, uint32(bb)))
	ca = hJ >> 2
	if ca < 1 {
		goto k
	}
	cb = bb + 4
	ac = bb + 8 + ca<<1
	fq = ca
cs:
	hK = int32(*(*uint16)(unsafe.Add(a, uint32(cb))))
	if fa != hK {
		goto ct
	}
	fr = int32(*(*uint16)(unsafe.Add(a, uint32(ac+-4))))
	if fr == 0 {
		goto k
	}
	cc = c + base.I32_trunc_sat_f64_u(K) + fp + 4
	*(*uint16)(unsafe.Add(a, uint32(cc))) = uint16(fr)
	fs = int32(*(*uint16)(unsafe.Add(a, uint32(ac+-2))))
	if fs != 0 {
		goto cu
	}
	o = 1 + b
	p = u
	q = K
	v = ab
	goto a
b0:
	bV = h + 1
	if bV < r {
		goto cv
	}
	e = d
	X = h
l:
	if e&-2048 != 55296 {
		goto cw
	}
	fv = e
	fw = X
	goto B
b1:
	dC = be
	goto b2
cx:
	B = J
	goto b
b4:
	if S&64512 != 56320 {
		T = au
		z = S
		goto j
	}
	dD = int32(*(*uint16)(unsafe.Add(a, uint32(at+au<<1)+4)))
	if dD&64512 != 55296 {
		T = au
		z = S
		goto j
	}
	T = R + -2
	z = S + dD<<10 + -56613888
	goto j
b9:
	if 0 <= T {
		R = T
		goto b3
	}
	goto cx
ce:
	ee = h + 1
	if bf <= ee {
		goto f
	}
	ax = ee
cy:
	ef = 1
	U = int32(*(*uint16)(unsafe.Add(a, uint32(at+ax<<(uint(ef)%32))+4)))
	V = ax + ef
	if V < bf {
		goto cz
	}
	W = V
	A = U
m:
	ay = 0
	*(*int32)(unsafe.Add(a, _consts[100])) = ay
	bA = ay
	bB = ay
	eh = ay
cA:
	bC = bA + 1
	ei = int32(*(*int8)(unsafe.Add(a, uint32(E+bA))))
	bD = int32(int64(ei&127<<(uint(bB)%32)) | int64(eh))
	if ei < 0 {
		bA = bC
		bB = bB + 7
		eh = bD
		goto cA
	}
	*(*int32)(unsafe.Add(a, _consts[100])) = bC
	if bD < 1 {
		goto C
	}
	ej = 0
	ek = bC
	el = ej
	em = ej
cB:
	en = 0
	bE = ek
	bF = en
	eo = en
cC:
	bG = bE + 1
	ep = int32(*(*int8)(unsafe.Add(a, uint32(E+bE))))
	eq = int32(int64(ep&127<<(uint(bF)%32)) | int64(eo))
	if ep < 0 {
		bE = bG
		bF = bF + 7
		eo = eq
		goto cC
	}
	er = 0
	*(*int32)(unsafe.Add(a, _consts[100])) = bG
	bH = bG
	bI = er
	es = er
cD:
	bJ = bH + 1
	et = int32(*(*int8)(unsafe.Add(a, uint32(E+bH))))
	eu = int32(int64(et&127<<(uint(bI)%32)) | int64(es))
	if et < 0 {
		bH = bJ
		bI = bI + 7
		es = eu
		goto cD
	}
	*(*int32)(unsafe.Add(a, _consts[100])) = bJ
	ev = eq + em
	if A < ev {
		goto C
	}
	ew = eu + ev
	if A <= ew {
		goto cE
	}
	ex = 1
	ey = el + ex
	if ey != bD {
		ek = bJ
		el = ey
		em = ew + ex
		goto cB
	}
C:
	az = 0
	*(*int32)(unsafe.Add(a, _consts[100])) = az
	bK = az
	bL = az
	ez = az
cF:
	bM = bK + 1
	eA = int32(*(*int8)(unsafe.Add(a, uint32(F+bK))))
	bN = int32(int64(eA&127<<(uint(bL)%32)) | int64(ez))
	if eA < 0 {
		bK = bM
		bL = bL + 7
		ez = bN
		goto cF
	}
	*(*int32)(unsafe.Add(a, _consts[100])) = bM
	if bN < 1 {
		goto f
	}
	eB = 0
	eC = bM
	eD = eB
	eE = eB
cG:
	eF = 0
	bO = eC
	eG = eF
	bP = eF
cH:
	bQ = bO + 1
	eH = int32(*(*int8)(unsafe.Add(a, uint32(F+bO))))
	eI = int32(int64(eH&127<<(uint(bP)%32)) | int64(eG))
	if eH < 0 {
		bO = bQ
		eG = eI
		bP = bP + 7
		goto cH
	}
	eJ = 0
	*(*int32)(unsafe.Add(a, _consts[100])) = bQ
	bR = bQ
	bS = eJ
	eK = eJ
cI:
	bT = bR + 1
	eL = int32(*(*int8)(unsafe.Add(a, uint32(F+bR))))
	eM = int32(int64(eL&127<<(uint(bS)%32)) | int64(eK))
	if eL < 0 {
		bR = bT
		bS = bS + 7
		eK = eM
		goto cI
	}
	*(*int32)(unsafe.Add(a, _consts[100])) = bT
	eN = eI + eE
	if A < eN {
		goto f
	}
	eO = eM + eN
	if A <= eO {
		B = J
		goto b
	}
	eP = 1
	eQ = eD + eP
	if eQ != bN {
		eC = bT
		eD = eQ
		eE = eO + eP
		goto cG
	}
f:
	B = float64(1)
	goto b
cz:
	if U&64512 != 55296 {
		W = V
		A = U
		goto m
	}
	eg = int32(*(*uint16)(unsafe.Add(a, uint32(at+V<<1)+4)))
	if eg&64512 != 56320 {
		W = V
		A = U
		goto m
	}
	W = ax + 2
	A = U<<10 + eg + -56613888
	goto m
cE:
	if W < bf {
		ax = W
		goto cy
	}
	goto f
cg:
	bU = bd
	goto ch
ci:
	eU = 2147483647
	goto cj
cv:
	if d&64512 != 55296 {
		e = d
		X = h
		goto l
	}
	eV = int32(*(*uint16)(unsafe.Add(a, uint32(bc+bV<<1)+4)))
	if eV&64512 != 56320 {
		e = d
		X = h
		goto l
	}
	e = d<<10 + eV + -56613888
	X = bV
	goto l
cw:
	ha = m.G0
	bW = ha - 16
	m.G0 = bW
	Fn1617(m, bW, n)
	a = m.M
	hb = base.B2i32(n == 2)
	if n == 2 {
		goto cJ
	}
	eW = 34167032
cK:
	hc = base.B2i32(n == 1)
	if n == 1 {
		goto cL
	}
	eX = eW
cM:
	if n != 0 {
		goto cN
	}
	eY = 34166984
cO:
	hR = *(*float64)(unsafe.Add(a, uint32(eY)))
	eZ = base.I32_trunc_sat_f64_u(hR)
	if n == 2 {
		goto cP
	}
	e0 = 34169448
cQ:
	if n == 1 {
		goto cR
	}
	e1 = e0
cS:
	if n != 0 {
		goto cT
	}
	e2 = 34169436
cU:
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = e3 + -1
	if e4 < 1 {
		goto cV
	}
	hd = 0
	e5 = *(*int32)(unsafe.Add(a, _consts[0]))
	bX = hd
	bY = e4
cW:
	e6 = 1
	bZ = int32(uint32(bY+bX+e6) >> (uint(e6) % 32))
	b0 = *(*int32)(unsafe.Add(a, uint32(e5+eZ+bZ<<4)))
	he = base.B2i32(e < b0)
	if e < b0 {
		goto cX
	}
	aA = bZ
cY:
	if e < b0 {
		goto cZ
	}
	b1 = bY
c0:
	if aA < b1 {
		bX = aA
		bY = b1
		goto cW
	}
	e7 = aA << 4
	e8 = e5
c1:
	aB = e8 + eZ + e7
	e9 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if e < e9 {
		Y = e
		goto g
	}
	b2 = e - e9
	fE = base.F64_convert_i32_s(b2)
	hh = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	fF = base.F64_convert_i32_s(b3)
	if b2 < 1 {
		goto D
	}
	if b3 < 1 {
		goto D
	}
	hi = base.I32_rem_u_s(b2, b3)
	fG = base.F64_convert_i32_u(hi)
c2:
	if base.F64_ne(fG, float64(0)) != 0 {
		Y = e
		goto g
	}
	if base.F64_ge(base.F64_div(fE, fF), base.F64_convert_i32_s(hh)) != 0 {
		Y = e
		goto g
	}
	hj = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	Y = hj + e
g:
	m.G0 = bW + 16
	fa = e
	u = X
	G = Y
	goto A
cJ:
	eW = 34167016
	goto cK
cL:
	eX = 34167000
	goto cM
cN:
	eY = eX
	goto cO
cV:
	if e3 == 0 {
		Y = e
		goto g
	}
	hf = 0
	hg = *(*int32)(unsafe.Add(a, _consts[0]))
	e7 = hf
	e8 = hg
	goto c1
cP:
	e0 = 34169444
	goto cQ
cR:
	e1 = 34169440
	goto cS
cT:
	e2 = e1
	goto cU
cX:
	aA = bX
	goto cY
cZ:
	b1 = bZ + -1
	goto c0
D:
	hS = Fn3845(m, fE, fF)
	a = m.M
	fG = hS
	goto c2
cp:
	if 65536 <= G {
		goto cm
	}
	fv = G
	fw = u
	goto B
cq:
	fd = fb*3 + fc
	fe = fd << 1
	ff = fe + 6
	if uint32(ff) < 8193 {
		goto c3
	}
	fg = 67
	hk = m.G0
	H = hk - 32
	m.G0 = H
	Z = ff
E:
	hl = *(*int32)(unsafe.Add(a, _consts[85]))
	if hl != 0 {
		goto c4
	}
	Fn3700(m)
	a = m.M
	goto E
n:
	b9 = b << 1
	if b9 == 0 {
		goto c5
	}
	fo = 4
	base.MemoryCopy(m, c+aF+fo, c+base.I32_trunc_sat_f64_u(k)+fo, b9)
c5:
	K = base.F64_convert_i32_u(aF)
	ab = fd
	fp = b9
	goto cr
c3:
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(fe+13)>>3))+uint32(_consts[87]))))
	fk = int32(*(*uint16)(unsafe.Add(a, uint32(fj<<1)+uint32(_consts[56]))))
	b6 = fj * 12
	aD = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[57])))
	hv = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[58])))
	if uint32(hv) <= uint32(aD) {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[57]))) = aD + fk
	hw = *(*int32)(unsafe.Add(a, _consts[59]))
	hx = 67
	*(*uint8)(unsafe.Add(a, uint32(hw+int32(uint32(aD)>>4)))) = uint8(hx)
	aF = aD
	goto n
c7:
	aF = fi
	goto n
c8:
	hr = 0
	hs = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, uint32(H+16))) = hs
	*(*int32)(unsafe.Add(a, uint32(H))) = Z
	ie = *(*int64)(unsafe.Add(a, _consts[89]))
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = int64(uint64(ie) >> 20)
	ht = *(*int32)(unsafe.Add(a, _consts[90]))
	hu = Fn3670(m, ht, 33562026, H)
	a = m.M
	Fn2090(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	m.G0 = H + 32
	goto c7
c9:
	*(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[57]))) = aC + fh
	hq = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*uint8)(unsafe.Add(a, uint32(hq+int32(uint32(aC)>>4)))) = uint8(fg)
	fi = aC
	goto F
c4:
	hm = 0
	ia = *(*int64)(unsafe.Add(a, _consts[91]))
	ib = *(*int64)(unsafe.Add(a, _consts[92]))
	f6 = ia + ib
	cl = int64(*(*uint32)(unsafe.Add(a, _consts[93])))
	ic = *(*int64)(unsafe.Add(a, _consts[94]))
	if ic < 51 {
		cn = cl
		goto da
	}
	id = *(*int64)(unsafe.Add(a, _consts[95]))
	f7 = id << 1
	f8 = 134217728
	if f7 < f8 {
		goto db
	}
	cm = f8
dc:
	if cl < cm {
		goto dd
	}
	f9 = cl
de:
	cn = f9
da:
	ga = 134217728
	gb = int64(*(*uint32)(unsafe.Add(a, _consts[88])))
	if uint64(gb) < uint64(ga) {
		goto df
	}
	aO = 0
dg:
	gc = 1048576
	if uint64(gc) < uint64(aO) {
		goto dh
	}
	gd = gc
di:
	if uint64(aO) < uint64(cn) {
		goto dj
	}
	ge = cn
dk:
	if f6 < ge {
		goto dl
	}
	*(*int64)(unsafe.Add(a, _consts[91])) = 0
	Fn3719(m, f6)
	a = m.M
dl:
	if uint32(Z) < 8193 {
		goto dm
	}
	hn = Fn3720(m, Z, fg)
	a = m.M
	fi = hn
	goto F
db:
	cm = f7
	goto dc
dd:
	f9 = cm
	goto de
df:
	aO = int64(uint64(ga-gb) >> 2)
	goto dg
dh:
	gd = aO
	goto di
dj:
	ge = gd
	goto dk
dm:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Z+7)>>3))+uint32(_consts[87]))))
	ho = Fn3718(m, b4)
	a = m.M
	if ho == 0 {
		goto c8
	}
	fh = int32(*(*uint16)(unsafe.Add(a, uint32(b4<<1)+uint32(_consts[56]))))
	b5 = b4 * 12
	aC = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[57])))
	hp = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[58])))
	if uint32(hp) <= uint32(aC) {
		Z = fh
		goto E
	}
	goto c9
c6:
	fl = 67
	hy = m.G0
	I = hy - 32
	m.G0 = I
	aa = fk
G:
	hz = *(*int32)(unsafe.Add(a, _consts[85]))
	if hz != 0 {
		goto dn
	}
	Fn3700(m)
	a = m.M
	goto G
do:
	aF = fn
	goto n
dp:
	hF = 0
	hG = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, uint32(I+16))) = hG
	*(*int32)(unsafe.Add(a, uint32(I))) = aa
	ik = *(*int64)(unsafe.Add(a, _consts[89]))
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = int64(uint64(ik) >> 20)
	hH = *(*int32)(unsafe.Add(a, _consts[90]))
	hI = Fn3670(m, hH, 33562026, I)
	a = m.M
	Fn2090(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	m.G0 = I + 32
	goto do
dq:
	*(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[57]))) = aE + fm
	hE = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*uint8)(unsafe.Add(a, uint32(hE+int32(uint32(aE)>>4)))) = uint8(fl)
	fn = aE
	goto H
dn:
	hA = 0
	ig = *(*int64)(unsafe.Add(a, _consts[91]))
	ih = *(*int64)(unsafe.Add(a, _consts[92]))
	gf = ig + ih
	co = int64(*(*uint32)(unsafe.Add(a, _consts[93])))
	ii = *(*int64)(unsafe.Add(a, _consts[94]))
	if ii < 51 {
		cq = co
		goto dr
	}
	ij = *(*int64)(unsafe.Add(a, _consts[95]))
	gg = ij << 1
	gh = 134217728
	if gg < gh {
		goto ds
	}
	cp = gh
dt:
	if co < cp {
		goto du
	}
	gi = co
dv:
	cq = gi
dr:
	gj = 134217728
	gk = int64(*(*uint32)(unsafe.Add(a, _consts[88])))
	if uint64(gk) < uint64(gj) {
		goto dw
	}
	aP = 0
dx:
	gl = 1048576
	if uint64(gl) < uint64(aP) {
		goto dy
	}
	gm = gl
dz:
	if uint64(aP) < uint64(cq) {
		goto dA
	}
	gn = cq
dB:
	if gf < gn {
		goto dC
	}
	*(*int64)(unsafe.Add(a, _consts[91])) = 0
	Fn3719(m, gf)
	a = m.M
dC:
	if uint32(aa) < 8193 {
		goto dD
	}
	hB = Fn3720(m, aa, fl)
	a = m.M
	fn = hB
	goto H
ds:
	cp = gg
	goto dt
du:
	gi = cp
	goto dv
dw:
	aP = int64(uint64(gj-gk) >> 2)
	goto dx
dy:
	gm = aP
	goto dz
dA:
	gn = gm
	goto dB
dD:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aa+7)>>3))+uint32(_consts[87]))))
	hC = Fn3718(m, b7)
	a = m.M
	if hC == 0 {
		goto dp
	}
	fm = int32(*(*uint16)(unsafe.Add(a, uint32(b7<<1)+uint32(_consts[56]))))
	b8 = b7 * 12
	aE = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[57])))
	hD = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[58])))
	if uint32(hD) <= uint32(aE) {
		aa = fm
		goto G
	}
	goto dq
k:
	o = 0 + b
	p = u
	q = K
	v = ab
	goto a
ct:
	fu = fq + -1
	if fu != 0 {
		cb = cb + 2
		ac = ac + 6
		fq = fu
		goto cs
	}
	goto k
cu:
	*(*uint16)(unsafe.Add(a, uint32(cc)+2)) = uint16(fs)
	ft = int32(*(*uint16)(unsafe.Add(a, uint32(ac))))
	if ft == 0 {
		o = 2 + b
		p = u
		q = K
		v = ab
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(cc)+4)) = uint16(ft)
	o = 3 + b
	p = u
	q = K
	v = ab
	goto a
cn:
	fz = 2147483647
	goto co
ba:
	cd = 2147483647
	goto bb
}
func Fn1789(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, d, R, h, o, t, e, u, S, T, v, w, U, V, p, x int64
	var W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, y, ah, ai, i, aj int64
	var ak, z, al, am, an, ao, A, ap, aq, ar, as, at, au, av, aw, ax int64
	var ay, B, az, aA, q, C, D, aB, aC int64
	var aD, b, j, g, aE, aF, aG, E, aH, aI, aJ, F, aK, aL, aM, aN int32
	var aO, aP, l, c, aQ, aR, aS, G, aT, aU, aV, H, I, aW, aX, aY int32
	var aZ, a0 int32
	var a1, a2, n, r, J, K, L, s, N, O, a3, k, P, a4, a5, Q float64
	var a6 float64
	f = 0
	aD = m.G0
	b = aD - 400
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	a1 = *(*float64)(unsafe.Add(a, uint32(l1)))
	g = j + base.I32_trunc_sat_f64_u(a1)
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(aE) < 2 {
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(aF) < 2 {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = *(*int64)(unsafe.Add(a, uint32(j+aG)+8))
	if d == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(d) {
		goto p
	}
	r = base.F64_reinterpret_i64(d)
	o = 1
g:
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = r
	aH = *(*int32)(unsafe.Add(a, uint32(g)))
	if aH == 0 {
		goto q
	}
	aI = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if aI != 0 {
		goto r
	}
q:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = t
c:
	S = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = T
	v = 4677323564070731776
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = v
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = w
	U = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = w
	Fn1888(m, b+384, b+240, b+224)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	J = *(*float64)(unsafe.Add(a, uint32(b)+384))
	p = *(*int64)(unsafe.Add(a, uint32(b)+392))
	x = p & 4294967295
	if x != 0 {
		goto h
	}
	if base.I32_trunc_sat_f64_u(J) != 0 {
		goto h
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Z
	Fn1800(m, l0, b+16, b)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
d:
	m.G0 = b + 400
	return
s:
	Fn3696(m, 42, 62208)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn3696(m, 42, 5120)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	s = *(*float64)(unsafe.Add(a, uint32(b)+320))
	l = base.I32_trunc_sat_f64_u(s)
	i = *(*int64)(unsafe.Add(a, uint32(b)+328))
	c = base.I32_wrap_i64(i)
	if c&-129 == 67 {
		goto e
	}
	if c < 6 {
		goto e
	}
	if base.B2i32(c == 7)&base.B2i32(l == 0) != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = s
	if c == 7 {
		G = l
		goto k
	}
	if c != 33 {
		goto t
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ak
	Fn1818(m, b+384, b+128)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if 1 < uint64(z+-1) {
		goto u
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+384))
	O = float64(0)
	k = base.F64_convert_i32_u(base.F64_gt(N, O) | base.F64_lt(N, O) ^ 1)
f:
	P = float64(0)
	if base.F64_gt(k, P)|base.F64_lt(k, P) != 1 {
		goto l
	}
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ar
v:
	if i != 7 {
		goto w
	}
	if l == 0 {
		goto i
	}
w:
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = s
	if c == 7 {
		H = l
		goto m
	}
	if c != 33 {
		goto x
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = av
	Fn1770(m, b+352, b+80)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+360))
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+352))
	q = aw
	Q = a4
y:
	if base.I32_wrap_i64(q) == 0 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = Q
z:
	C = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = D
	aB = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	Fn1676(m, b+384, b+48, b+32)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+384))
	if base.F64_eq(a6, float64(0)) != 0 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto d
A:
	Fn3696(m, 42, 62136)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn3696(m, 42, 26296)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	if d&4398046511104 == 0 {
		goto B
	}
	E = b + 384
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(E))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
	R = *(*int64)(unsafe.Add(a, uint32(b)+392))
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+384))
	n = a2
	h = R
C:
	if h == 0 {
		goto b
	}
	if h != 7 {
		r = n
		o = h
		goto g
	}
	if base.I32_trunc_sat_f64_u(n) == 0 {
		goto b
	}
	r = n
	o = h
	goto g
B:
	n = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	h = int64(uint64(d)>>43) & 255
	goto C
r:
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = *(*int64)(unsafe.Add(a, uint32(j+aJ)))
	if e == 0 {
		u = 0
		*(*int64)(unsafe.Add(a, uint32(b)+392)) = u
		*(*int64)(unsafe.Add(a, uint32(b)+384)) = u
		goto c
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(b)+392)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+384)) = e
		goto c
	}
	if e&4398046511104 != 0 {
		F = b + 384
		*(*int64)(unsafe.Add(a, uint32(F)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(F))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto c
a:
	return
h:
	if x != 6 {
		goto A
	}
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = p
	aa = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ag
	Fn2470(m, b+304, b+208, b+192, b+176, b+160)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if 1 < uint64(y+-1) {
		goto D
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+304))
	L = float64(0)
	if base.F64_gt(K, L)|base.F64_lt(K, L) == 1 {
		goto j
	}
o:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto d
D:
	if y == 0 {
		goto o
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ai
	aN = Fn3682(m, b+144)
	a = m.M
	if aN != 0 {
		goto j
	}
	goto o
e:
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = at
	if i == 0 {
		goto i
	}
	goto v
l:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto d
k:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(j+G)+4)))
	k = base.F64_convert_i32_u(aT & 1)
	goto f
t:
	an = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ao
	Fn1768(m, b+368, b+96)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = A
	ap = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ap
	if base.I32_wrap_i64(A) != 7 {
		goto l
	}
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+352))
	G = base.I32_trunc_sat_f64_u(a3)
	goto k
u:
	if base.B2i32(z == 0) != 0 {
		k = base.F64_convert_i32_u(int32(1))
		goto f
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = am
	aR = Fn3682(m, b+112)
	a = m.M
	k = base.F64_convert_i32_u(base.B2i32(aR == 0))
	goto f
n:
	Fn1881(m, b+256, c)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto z
m:
	I = j + H
	aA = int64(*(*uint8)(unsafe.Add(a, uint32(I)+5)))
	aW = *(*int32)(unsafe.Add(a, uint32(I)+8))
	q = aA
	Q = base.F64_convert_i32_s(aW)
	goto y
x:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ay
	Fn1768(m, b+384, b+64)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = B
	az = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = az
	if base.I32_wrap_i64(B) != 7 {
		goto n
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+368))
	H = base.I32_trunc_sat_f64_u(a5)
	goto m
}
func Fn1807(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, X, Y, Z, a8, aa, u, a9, ba, bb, bc, ab, g, ac, ad, ae int64
	var af, h, ag, ah, ai, bd, be, aj, i, ak, al, am, e, bf, bg, an int64
	var ao, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv int64
	var bw, l, bx, ap, v, by, aq int64
	var bz, b, bA, w, ar, as, at, J, x, bB, bC, bD, K, n, L, au int32
	var av, aw, bE, d, bF, y, z, N, ax, O, ay, bG, bH, az, aA, P int32
	var A, bI, bJ, bK, bL, j, bM, aB, B, aC, aD, o, bN, bO, bP, aE int32
	var bQ, bR, bS, aF, q, Q, bT, c, aG, bU, aH, R, bV, bW, bX, bY int32
	var bZ, b0, aI, aJ, S, C, b1, b2, b3, b4, f, b5, aK, D, aL, aM int32
	var b6, r, aN, aO, T, E, b7, b8, b9, ca, k, cb, aP, cc, aQ, cd int32
	var aR, ce, cf, cg, aS, ch, aT, aU, aV, U, F, ci, cj, ck, cl, s int32
	var cm, aW, G, aX, aY, aZ, a0, V, H, cn, co, cp, I, W, a1, a2 int32
	var a3, cq, cr, cs, p, ct, cu, cv, a4, cw, cx, cy, a5, cz, cA, cB int32
	var cC, cD, cE, cF, cG, cH, a6, a7 float64
	t = 0
	bz = m.G0
	b = bz - 416
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = t
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bA != 6 {
		goto g
	}
	cC = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(cC) != 73768 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	ar = int32(*(*uint8)(unsafe.Add(a, _consts[101])))
	as = 32
	at = int32(*(*uint16)(unsafe.Add(a, uint32(ar<<1)+uint32(_consts[56]))))
	J = ar * 12
	x = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[57])))
	bB = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[58])))
	if uint32(bB) <= uint32(x) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[57]))) = x + at
	bC = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*uint8)(unsafe.Add(a, uint32(bC+int32(uint32(x)>>4)))) = uint8(as)
	K = x
j:
	n = w + K
	X = 0
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = X
	Y = -2251799813685248
	*(*int64)(unsafe.Add(a, uint32(n))) = Y
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = X
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+34)) = uint8(L)
	*(*uint8)(unsafe.Add(a, uint32(n)+32)) = uint8(L)
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = Y
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(K)
	Z = 32
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Z
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a8
	au = b + 384
	av = 48
	aw = b + av
	bE = m.G0
	d = bE - av
	m.G0 = d
	bF = *(*int32)(unsafe.Add(a, _consts[0]))
	y = Fn3775(m, L, 2)
	a = m.M
	z = bF + y
	cD = *(*float64)(unsafe.Add(a, uint32(aw)))
	*(*float64)(unsafe.Add(a, uint32(z)+24)) = cD
	aa = *(*int64)(unsafe.Add(a, uint32(aw)+8))
	*(*uint8)(unsafe.Add(a, uint32(z)+32)) = uint8(aa)
	if uint32(base.I32_wrap_i64(aa)) < 3 {
		goto k
	}
	Fn3725(m, y)
	a = m.M
k:
	N = 2
	*(*uint8)(unsafe.Add(a, uint32(z)+16)) = uint8(N)
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 0
	ax = 0
	O = Fn3767(m, ax, N)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, _consts[102]))
	bG = Fn3774(m, ay+N, y)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(bG)
	u = 6
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = u
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = u
	a9 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = a9
	Fn3773(m, O, ax, d+16)
	a = m.M
	bH = Fn3774(m, ay+3, y)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(bH)
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = u
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = u
	ba = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = ba
	Fn3773(m, O, 1, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(au)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(au))) = base.F64_convert_i32_u(O)
	m.G0 = d + 48
	cE = *(*float64)(unsafe.Add(a, uint32(b)+384))
	az = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(az<<1)+uint32(_consts[56]))))
	P = az * 12
	A = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[57])))
	bI = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[58])))
	if uint32(bI) <= uint32(A) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[57]))) = A + aA
	bJ = *(*int32)(unsafe.Add(a, _consts[59]))
	bK = 72
	*(*uint8)(unsafe.Add(a, uint32(bJ+int32(uint32(A)>>4)))) = uint8(bK)
	j = A
m:
	bM = 0
	aB = *(*int32)(unsafe.Add(a, _consts[0]))
	B = aB + j
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = bM
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 4
	aC = j + 16
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	base.MemoryFill(m, aB+aC, int32(0), int32(32))
	bb = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bc
	aD = 0
	Fn3773(m, j, aD, b+32)
	a = m.M
	o = w + base.I32_trunc_sat_f64_u(cE)
	bN = *(*int32)(unsafe.Add(a, uint32(o)))
	if bN == aD {
		goto n
	}
	bO = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if bO != 0 {
		goto o
	}
n:
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ab
c:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ad
	Fn3773(m, j, 1, b+16)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(bQ) < 2 {
		goto p
	}
	bR = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if 1 < uint32(bR) {
		goto q
	}
p:
	af = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = af
d:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ai
	*(*int64)(unsafe.Add(a, uint32(b))) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ah
	Fn3773(m, j, 2, b)
	a = m.M
	a7 = base.F64_convert_i32_u(j)
r:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = a7
	m.G0 = b + 416
	return
b:
	Fn3696(m, 42, 47280)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn3696(m, 42, 47328)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn3696(m, 42, 47128)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = be
	q = b + 400
	Q = b + 256
	bT = m.G0
	c = bT - 48
	m.G0 = c
	aG = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if aG == 6 {
		goto t
	}
	if aG != 33 {
		goto u
	}
	bU = 0
	aH = *(*int32)(unsafe.Add(a, _consts[0]))
	cF = *(*float64)(unsafe.Add(a, uint32(Q)))
	R = aH + base.I32_trunc_sat_f64_u(cF)
	bV = *(*int32)(unsafe.Add(a, uint32(R)))
	if bV == bU {
		goto v
	}
	bW = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if bW != 0 {
		goto w
	}
v:
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aj
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aj
f:
	al = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = al
	am = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = am
	*(*int64)(unsafe.Add(a, uint32(c))) = am
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = al
	Fn1892(m, q, c)
	a = m.M
h:
	m.G0 = c + 48
	cH = *(*float64)(unsafe.Add(a, uint32(b)+400))
	if base.F64_eq(cH, float64(0)) != 0 {
		goto s
	}
	aI = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(aI<<1)+uint32(_consts[56]))))
	S = aI * 12
	C = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[57])))
	b1 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[58])))
	if uint32(b1) <= uint32(C) {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[57]))) = C + aJ
	b2 = *(*int32)(unsafe.Add(a, _consts[59]))
	b3 = 72
	*(*uint8)(unsafe.Add(a, uint32(b2+int32(uint32(C)>>4)))) = uint8(b3)
	f = C
y:
	b5 = 0
	aK = *(*int32)(unsafe.Add(a, _consts[0]))
	D = aK + f
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = b5
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = 4
	aL = f + 16
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(D))) = 0
	base.MemoryFill(m, aK+aL, int32(0), int32(32))
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e
	aM = 1
	Fn3773(m, f, aM, b+240)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e
	Fn3773(m, f, 2, b+224)
	a = m.M
	b6 = 0
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	aN = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(aN<<1)+uint32(_consts[56]))))
	T = aN * 12
	E = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[57])))
	b7 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[58])))
	if uint32(b7) <= uint32(E) {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[57]))) = E + aO
	b8 = *(*int32)(unsafe.Add(a, _consts[59]))
	b9 = 37
	*(*uint8)(unsafe.Add(a, uint32(b8+int32(uint32(E)>>4)))) = uint8(b9)
	k = E
A:
	cb = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(cb+k))) = b6
	aP = 0
	cc = *(*int32)(unsafe.Add(a, _consts[0]))
	aQ = cc + k + aP
	*(*int64)(unsafe.Add(a, uint32(aQ)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(aQ)+16)) = uint8(aP)
	cd = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(cd+k)+4)) = aM
	aR = r + k
	ce = 72
	*(*uint8)(unsafe.Add(a, uint32(aR)+16)) = uint8(ce)
	a6 = base.F64_convert_i32_u(f)
	*(*float64)(unsafe.Add(a, uint32(aR)+8)) = a6
	Fn3725(m, k)
	a = m.M
	cf = 0
	cg = *(*int32)(unsafe.Add(a, _consts[102]))
	aS = Fn3676(m, cf, 6)
	a = m.M
	ch = *(*int32)(unsafe.Add(a, _consts[0]))
	aT = aS + ch
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(aT))) = cg + 4
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(aS)
	aU = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(aU<<1)+uint32(_consts[56]))))
	U = aU * 12
	F = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[57])))
	ci = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[58])))
	if uint32(ci) <= uint32(F) {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[57]))) = F + aV
	cj = *(*int32)(unsafe.Add(a, _consts[59]))
	ck = 72
	*(*uint8)(unsafe.Add(a, uint32(cj+int32(uint32(F)>>4)))) = uint8(ck)
	s = F
C:
	cm = 0
	aW = *(*int32)(unsafe.Add(a, _consts[0]))
	G = aW + s
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = cm
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = 4
	aX = s + 16
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(G))) = 0
	base.MemoryFill(m, aW+aX, int32(0), int32(32))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(s)
	bf = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bg
	Fn3773(m, s, 0, b+208)
	a = m.M
	aY = 7
	aZ = int32(*(*uint8)(unsafe.Add(a, _consts[104])))
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(aZ<<1)+uint32(_consts[56]))))
	V = aZ * 12
	H = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[57])))
	cn = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[58])))
	if uint32(cn) <= uint32(H) {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[57]))) = H + a0
	co = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*uint8)(unsafe.Add(a, uint32(co+int32(uint32(H)>>4)))) = uint8(aY)
	I = H
E:
	W = r + I
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(W))) = 281474976972800
	a1 = I + 16
	a2 = 2147483647
	if uint32(a1) < uint32(a2) {
		goto F
	}
	a3 = a2
G:
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 7
	an = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = an
	ao = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ao
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(I)
	bh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bi = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bh
	Fn1778(m, b+368, b+192, b+176, 132808088)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bm
	Fn1787(m, b+272, b+160, b+144)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(l1)))
	bo = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bp = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bn
	bq = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bs = *(*int64)(unsafe.Add(a, uint32(l1)))
	bt = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = br
	Fn3641(m, b+336, b+128, b+112, b+96, b+80)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bw
	Fn3773(m, f, 0, b+64)
	a = m.M
	p = r + f
	ct = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(ct) < 2 {
		goto b
	}
	cu = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(cu) < 2 {
		goto b
	}
	cv = *(*int32)(unsafe.Add(a, uint32(p)+4))
	l = *(*int64)(unsafe.Add(a, uint32(r+cv)+8))
	if l == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(l) {
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = l
	goto b
i:
	bD = Fn3698(m, at, as)
	a = m.M
	K = bD
	goto j
l:
	bL = Fn3698(m, aA, 72)
	a = m.M
	j = bL
	goto m
o:
	bP = *(*int32)(unsafe.Add(a, uint32(o)+4))
	g = *(*int64)(unsafe.Add(a, uint32(w+bP)))
	if g == 0 {
		ac = 0
		*(*int64)(unsafe.Add(a, uint32(b)+360)) = ac
		*(*int64)(unsafe.Add(a, uint32(b)+352)) = ac
		goto c
	}
	if !(18444492273895866367 < uint64(g)) {
		*(*int64)(unsafe.Add(a, uint32(b)+360)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+352)) = g
		goto c
	}
	if g&4398046511104 != 0 {
		aE = b + 352
		*(*int64)(unsafe.Add(a, uint32(aE)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aE))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto c
q:
	bS = *(*int32)(unsafe.Add(a, uint32(o)+4))
	h = *(*int64)(unsafe.Add(a, uint32(w+bS)+8))
	if h == 0 {
		ag = 0
		*(*int64)(unsafe.Add(a, uint32(b)+360)) = ag
		*(*int64)(unsafe.Add(a, uint32(b)+352)) = ag
		goto d
	}
	if !(18444492273895866367 < uint64(h)) {
		*(*int64)(unsafe.Add(a, uint32(b)+360)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+352)) = h
		goto d
	}
	if h&4398046511104 != 0 {
		aF = b + 352
		*(*int64)(unsafe.Add(a, uint32(aF)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aF))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto d
t:
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 2
	bY = *(*int32)(unsafe.Add(a, _consts[0]))
	cG = *(*float64)(unsafe.Add(a, uint32(Q)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY+base.I32_trunc_sat_f64_u(cG))))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(bZ)+uint32(_consts[84]))))
	*(*float64)(unsafe.Add(a, uint32(q))) = base.F64_convert_i32_u(int32(uint32(b0)>>4) & 1)
	goto h
u:
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(q))) = 0
	goto h
w:
	bX = *(*int32)(unsafe.Add(a, uint32(R)+4))
	i = *(*int64)(unsafe.Add(a, uint32(aH+bX)))
	if i == 0 {
		ak = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = ak
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = ak
		goto f
	}
	if !(18444492273895866367 < uint64(i)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = i
		goto f
	}
	if i&4398046511104 != 0 {
		Fn3677(m, c+32, i)
		a = m.M
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto f
x:
	b4 = Fn3698(m, aJ, 72)
	a = m.M
	f = b4
	goto y
z:
	ca = Fn3698(m, aO, 37)
	a = m.M
	k = ca
	goto A
B:
	cl = Fn3698(m, aV, 72)
	a = m.M
	s = cl
	goto C
D:
	cp = Fn3698(m, a0, aY)
	a = m.M
	I = cp
	goto E
F:
	a3 = a1
	goto G
a:
	return
H:
	if l&4398046511104 == 0 {
		goto I
	}
	a4 = b + 272
	*(*int64)(unsafe.Add(a, uint32(a4)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(a4))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
	bx = int64(*(*uint32)(unsafe.Add(a, uint32(b)+280)))
	ap = bx
J:
	if ap != 6 {
		goto b
	}
	cw = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(cw) < 3 {
		goto e
	}
	cx = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(cx) < 3 {
		goto e
	}
	cy = *(*int32)(unsafe.Add(a, uint32(p)+4))
	v = *(*int64)(unsafe.Add(a, uint32(r+cy)+16))
	if uint64(v) < 18444492273895866368 {
		goto e
	}
	if v&4398046511104 == 0 {
		goto K
	}
	a5 = b + 272
	*(*int64)(unsafe.Add(a, uint32(a5)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(a5))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(v)), float64(2.251799813685248e+15))
	by = int64(*(*uint32)(unsafe.Add(a, uint32(b)+280)))
	aq = by
L:
	if aq != 6 {
		goto e
	}
	a7 = a6
	goto r
I:
	ap = int64(uint64(l)>>43) & 255
	goto J
K:
	aq = int64(uint64(v)>>43) & 255
	goto L
}
func Fn2149(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, q, e, r, U, V, s, f, t, u, v, W, X, g, w, n int64
	var Y, Z, aa, x, y, z, ab, ac, ad, ae, h, A, B, C, af, ag int64
	var ah, ai, aj, ak, al, am, i, D, E, F, G, o, an, ao, ap, aq int64
	var H, ar, as, at, au int64
	var av, b, j, I, d, k, aw, ax, J, ay, l, K, az, aA, L, p int32
	var aB, aC, aD, aE, N, aF, aG, aH, aI, O, aJ, aK, aL, aM, P, aN int32
	var aO, aP, Q, R, aQ, S, T float64
	c = 0
	av = m.G0
	b = av - 352
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	aO = *(*float64)(unsafe.Add(a, uint32(l1)))
	I = base.I32_trunc_sat_f64_u(aO)
	d = j + I
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(k) < 3 {
		goto n
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 2 < uint32(aw) {
		goto o
	}
n:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = q
	l = k
a:
	U = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 72
	aP = *(*float64)(unsafe.Add(a, uint32(b)+320))
	K = base.I32_trunc_sat_f64_u(aP)
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(K)
	if uint32(l) < 4 {
		goto p
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 3 < uint32(az) {
		goto q
	}
p:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = s
b:
	u = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = u
	p = j + K
c:
	W = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = X
	Fn1682(m, b+288, b+160)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto j
	}
	aC = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(aC) < 3 {
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(aD) <= 2 {
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(p)+4))
	g = *(*int64)(unsafe.Add(a, uint32(j+aE)+16))
	if g == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(g) {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = g
e:
	n = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = n
	Y = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = Y
	if 1 < uint64(n+-1) {
		goto s
	}
	Q = *(*float64)(unsafe.Add(a, uint32(b)+320))
	R = float64(0)
	if base.F64_gt(Q, R)|base.F64_lt(Q, R) == 1 {
		goto k
	}
l:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ae
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(aG) < 5 {
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(aH) <= 4 {
		goto f
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = *(*int64)(unsafe.Add(a, uint32(j+aI)+32))
	if h == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(h) {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
g:
	B = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = C
	af = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	Fn2117(m, b+256, b+112, b+96, b+80, b+64)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto j
	}
	al = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = am
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(aK) < 5 {
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(aL) <= 4 {
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = *(*int64)(unsafe.Add(a, uint32(j+aM)+32))
	if i == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(i) {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = i
i:
	E = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = F
	G = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = G
	o = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	Fn3800(m, b+240, b+48, b+32)
	a = m.M
	an = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ao
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+320))
	Fn3773(m, base.I32_trunc_sat_f64_u(aQ), 4, b+16)
	a = m.M
	ap = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aq
	H = *(*int64)(unsafe.Add(a, uint32(b)+264))
	if uint64(o) < uint64(H+-1) {
		goto v
	}
	S = *(*float64)(unsafe.Add(a, uint32(b)+256))
	T = float64(0)
	if base.F64_gt(S, T)|base.F64_lt(S, T) != 1 {
		goto c
	}
m:
	at = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = au
w:
	m.G0 = b + 352
	return
o:
	ax = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = *(*int64)(unsafe.Add(a, uint32(j+ax)+16))
	if e == 0 {
		r = 0
		*(*int64)(unsafe.Add(a, uint32(b)+216)) = r
		*(*int64)(unsafe.Add(a, uint32(b)+208)) = r
		l = k
		goto a
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(b)+216)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
		l = k
		goto a
	}
	if e&4398046511104 != 0 {
		J = b + 208
		*(*int64)(unsafe.Add(a, uint32(J)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(J))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		ay = *(*int32)(unsafe.Add(a, uint32(d)))
		l = ay
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	l = k
	goto a
q:
	aA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = *(*int64)(unsafe.Add(a, uint32(j+aA)+24))
	if f == 0 {
		t = 0
		*(*int64)(unsafe.Add(a, uint32(b)+216)) = t
		*(*int64)(unsafe.Add(a, uint32(b)+208)) = t
		goto b
	}
	if !(18444492273895866367 < uint64(f)) {
		*(*int64)(unsafe.Add(a, uint32(b)+216)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+208)) = f
		goto b
	}
	if f&4398046511104 != 0 {
		L = b + 208
		*(*int64)(unsafe.Add(a, uint32(L)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(L))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto b
j:
	return
d:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = w
	goto e
r:
	if g&4398046511104 != 0 {
		N = b + 208
		*(*int64)(unsafe.Add(a, uint32(N)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(N))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto e
k:
	x = 1
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = x
	y = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = x
	Fn3773(m, I, 0, b+128)
	a = m.M
	z = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	goto w
s:
	if n == 0 {
		goto l
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aa
	aF = Fn3682(m, b+144)
	a = m.M
	if aF == 0 {
		goto l
	}
	goto k
f:
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = A
	goto g
t:
	if h&4398046511104 != 0 {
		O = b + 208
		*(*int64)(unsafe.Add(a, uint32(O)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(O))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto g
h:
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = D
	goto i
u:
	if i&4398046511104 != 0 {
		P = b + 208
		*(*int64)(unsafe.Add(a, uint32(P)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(P))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto i
v:
	if H == 0 {
		goto c
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b))) = as
	aN = Fn3682(m, b)
	a = m.M
	if aN == 0 {
		goto c
	}
	goto m
	goto m
}
func Fn2323(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var z, a, A, B, C, D, E, F, G, H, I, J, K, L, h, i int32
	var e, N, j, O, P, Q, R, S, T, U, V, W, g, k, d, l int32
	var X, Y, f, Z int32
	var c, n, o, aa, ab, ac, ad, ae, af, ag, ah, p, q, ai, aj, ak int64
	var al, am, an, ao, ap, aq, ar, r, as, at, au, av, aw, s, t, u int64
	var v, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL int64
	var aM, aN, aO, aP, aQ, w, x, aR, aS, aT, aU, aV, aW, aX, y, aY int64
	var aZ, a0, a1, a2 int64
	var a3, a4, a5, a6, a7, a8 float64
	z = m.G0
	a = z - 2640
	m.G0 = a
	if 33030144 <= uint32(a+592) {
		goto c
	}
	A = *(*int32)(unsafe.Add(b, _consts[5]))
	if uint32(A-(a+592)) < 131073 {
		goto c
	}
	Fn1428(m, a+592)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = c
	n = 195
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = n
	o = 4692246135882907648
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = o
	aa = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = o
	Fn2273(m, a+576, a+368, a+352)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = ad
	Fn3808(m, a+544, a+336, 494936, 1719520)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = af
	ag = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = ah
	Fn3808(m, a+512, a+320, 494944, 1719592)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = p
	q = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = p
	ai = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = aj
	Fn3808(m, a+512, a+304, 2856, 1719664)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(b, uint32(a)+520))
	if G != 72 {
		goto f
	}
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = 1
	H = *(*int32)(unsafe.Add(b, _consts[0]))
	a3 = *(*float64)(unsafe.Add(b, uint32(a)+512))
	I = *(*int32)(unsafe.Add(b, uint32(H+base.I32_trunc_sat_f64_u(a3))))
	*(*float64)(unsafe.Add(b, uint32(a)+496)) = base.F64_convert_i32_u(I)
g:
	am = *(*int64)(unsafe.Add(b, uint32(a)+552))
	if am != 1 {
		goto d
	}
	an = *(*int64)(unsafe.Add(b, uint32(a)+504))
	if an != 1 {
		goto d
	}
	a4 = *(*float64)(unsafe.Add(b, uint32(a)+544))
	a5 = *(*float64)(unsafe.Add(b, uint32(a)+496))
	if base.F64_ge(a4, a5) != 0 {
		goto e
	}
h:
	av = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = aw
	s = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = t
	Fn3808(m, a+400, a+208, 371096, 1719736)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = u
	ax = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = ay
	Fn3808(m, a+464, a+192, 2856, 1719808)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = aG
	Fn2470(m, a+448, a+176, a+160, a+144, a+128)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(b, uint32(a)+552))
	if T == 0 {
		goto i
	}
	aH = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = aK
	Fn1560(m, a+400, a+112, 494944, a+96, 1719880, 1)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = aQ
	Fn3808(m, a+400, a+80, 494944, 1719952)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = x
	aR = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = w
	Fn2402(m, a+480, a+64, a+48, a+32)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	g = 2
	Fn1512(m, a+400, g)
	b = m.M
	aV = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = aW
	k = *(*int32)(unsafe.Add(b, _consts[0]))
	a7 = *(*float64)(unsafe.Add(b, uint32(a)+464))
	d = k + base.I32_trunc_sat_f64_u(a7)
	a8 = *(*float64)(unsafe.Add(b, uint32(a)+480))
	*(*float64)(unsafe.Add(b, uint32(d)+24)) = a8
	aX = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*uint8)(unsafe.Add(b, uint32(d)+16)) = uint8(aX)
	*(*uint8)(unsafe.Add(b, uint32(d)+17)) = uint8(g)
	*(*int64)(unsafe.Add(b, uint32(d)+32)) = 0
	*(*uint16)(unsafe.Add(b, uint32(d))) = uint16(g)
	l = *(*int32)(unsafe.Add(b, uint32(k)+uint32(_consts[105])))
	if l != 0 {
		goto j
	}
	X = Fn3776(m, 495016)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+384)) = base.F64_convert_i32_u(X)
	y = 72
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = y
	aY = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a))) = a0
	Fn2021(m, a+400, a+16, 1703024, a)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	f = a + 464
b:
	a1 = *(*int64)(unsafe.Add(b, uint32(f)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(f)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = a2
	m.G0 = a + 2640
	return
a:
	return
f:
	ak = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = al
	Fn2466(m, a+496, a+288)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto g
i:
	Fn3696(m, 42, 363600)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	h = 2
	Fn1512(m, a+480, h)
	b = m.M
	i = *(*int32)(unsafe.Add(b, _consts[0]))
	a6 = *(*float64)(unsafe.Add(b, uint32(a)+480))
	e = i + base.I32_trunc_sat_f64_u(a6)
	N = 512
	*(*uint16)(unsafe.Add(b, uint32(e)+16)) = uint16(N)
	*(*int64)(unsafe.Add(b, uint32(e)+32)) = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(e)+24)) = 0
	*(*uint16)(unsafe.Add(b, uint32(e))) = uint16(h)
	j = *(*int32)(unsafe.Add(b, uint32(i)+uint32(_consts[106])))
	if j != 0 {
		goto k
	}
	O = Fn3776(m, 494984)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+416)) = base.F64_convert_i32_u(O)
	r = 72
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = r
	as = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = at
	au = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = au
	Fn2021(m, a+400, a+240, 1702952, a+224)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	f = a + 480
	goto b
d:
	ao = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = ar
	K = Fn3802(m, a+272, a+256)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if 1 < uint32(K) {
		goto h
	}
	goto e
k:
	*(*uint16)(unsafe.Add(b, uint32(e)+6)) = uint16(j)
	f = a + 480
	goto b
j:
	*(*uint16)(unsafe.Add(b, uint32(d)+6)) = uint16(l)
	f = a + 464
	goto b
}
func Fn2349(m *base.Module, l0 int32) {
	b := m.M
	var F, a, G, H, I, J, l, h, K, L, N, O, P, q, e, r int32
	var n, Q, R, S, s, T, U, V, W, X, t, Y, u, i, Z, aa int32
	var c, v, ab, ac, j, w, x, ad, ae, af, o, ag, ah, ai, aj, ak int64
	var f, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az int64
	var aA, y, z, aB, A, aC, aD, aE, B, aF, aG, C, aH, aI, D, aJ int64
	var aK, aL, aM, aN, E, aO, aP, aQ, aR, aS int64
	var d, aT, aU, p, aV, aW, g, k float64
	_ = K
	F = m.G0
	a = F - 2656
	m.G0 = a
	if 33030144 <= uint32(a+592) {
		goto f
	}
	G = *(*int32)(unsafe.Add(b, _consts[5]))
	if uint32(G-(a+592)) < 131073 {
		goto f
	}
	Fn1428(m, a+592)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
f:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = c
	v = 7
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = v
	ab = *(*int64)(unsafe.Add(b, _consts[107]))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = ab
	ac = *(*int64)(unsafe.Add(b, _consts[108]))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = c
	Fn2465(m, l0, a+368, a+352, a+336)
	b = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	j = 195
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = j
	w = 4690020724348289024
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = j
	x = 4691594125487636480
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = j
	Fn2241(m, a+560, a+320, a+304)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, _consts[0]))
	h = *(*int32)(unsafe.Add(b, uint32(a)+568))
	K = base.B2i32(h != 72)
	d = float64(0)
b:
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+576)) = d
	if h != 72 {
		goto l
	}
	aT = *(*float64)(unsafe.Add(b, uint32(a)+560))
	L = *(*int32)(unsafe.Add(b, uint32(l+base.I32_trunc_sat_f64_u(aT))))
	p = base.F64_convert_i32_u(L)
	o = 1
m:
	*(*float64)(unsafe.Add(b, uint32(a)+2640)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = o
	if o != 1 {
		goto n
	}
	if base.F64_lt(d, p) != 0 {
		goto g
	}
o:
	m.G0 = a + 2656
	return
a:
	return
l:
	ad = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = ae
	Fn2466(m, a+2640, a+288)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	aU = *(*float64)(unsafe.Add(b, uint32(a)+2640))
	p = aU
	o = af
	goto m
g:
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+544)) = d
	ak = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	aV = *(*float64)(unsafe.Add(b, uint32(l0)))
	if h != 72 {
		goto p
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto h
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto h
	}
	e = base.I32_trunc_sat_f64_u(d)
q:
	if 2147483646 < uint32(e) {
		goto i
	}
	if base.F64_ne(d, base.F64_convert_i32_u(e)) != 0 {
		goto i
	}
	aW = *(*float64)(unsafe.Add(b, uint32(a)+560))
	r = base.I32_trunc_sat_f64_u(aW)
	n = l + r
	Q = *(*int32)(unsafe.Add(b, uint32(n)))
	if uint32(Q) <= uint32(e) {
		goto c
	}
	R = *(*int32)(unsafe.Add(b, uint32(n)+8))
	if uint32(R) <= uint32(e) {
		goto c
	}
	S = *(*int32)(unsafe.Add(b, uint32(n)+4))
	f = *(*int64)(unsafe.Add(b, uint32(l+S+e<<3)))
	if f == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(f) {
		goto r
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = f
d:
	z = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = z
	aB = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = aB
	if base.I32_wrap_i64(z) != 0 {
		goto s
	}
	*(*float64)(unsafe.Add(b, uint32(a)+432)) = base.F64_convert_i32_u(r)
	A = 72
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = A
	aC = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = aC
	Fn2158(m, a+512, a+144, e)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
s:
	aD = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = aE
e:
	B = 1
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = B
	aF = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = aG
	C = 4625196817309499392
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = B
	g = Fn2237(m, a+128, a+112)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = 1
	k = base.F64_add(d, float64(1))
	*(*float64)(unsafe.Add(b, uint32(a)+512)) = k
	t = base.I32_wrap_i64(ak)
	if t == 72 {
		goto t
	}
	if t != 0 {
		goto u
	}
	Fn3696(m, 42, 363600)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	ag = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = aj
	O = Fn3802(m, a+272, a+256)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != -1 {
		goto o
	}
	goto g
c:
	y = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = y
	goto d
p:
	if h&-129 != 67 {
		goto v
	}
	ap = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = as
	Fn1680(m, a+2640, a+208, a+192)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = at
	au = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = au
	goto e
h:
	if base.F64_gt(d, float64(0)) != 0 {
		goto w
	}
	q = 0
x:
	e = q
	goto q
w:
	q = -1
	goto x
i:
	al = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = al
	am = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = am
	an = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = an
	ao = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = ao
	Fn2472(m, a+528, a+176, a+160)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto e
r:
	if f&4398046511104 != 0 {
		s = a + 2640
		*(*int64)(unsafe.Add(b, uint32(s)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(s))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2640)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto d
v:
	av = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = ay
	Fn2472(m, a+2640, a+240, a+224)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = aA
	goto e
u:
	E = 1
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = E
	*(*float64)(unsafe.Add(b, uint32(a)+384)) = g
	aO = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	aP = *(*int64)(unsafe.Add(b, uint32(l0)))
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = E
	aR = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a))) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = aO
	Fn1765(m, a+2640, a+32, a+16, a)
	b = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	d = k
	goto b
t:
	if base.F64_gt(g, float64(-1)) == 0 {
		goto j
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto j
	}
	i = base.I32_trunc_sat_f64_u(g)
y:
	if 2147483646 < uint32(i) {
		goto k
	}
	if base.F64_ne(g, base.F64_convert_i32_u(i)) != 0 {
		goto k
	}
	aH = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = aI
	Fn3773(m, base.I32_trunc_sat_f64_u(aV), i, a+48)
	b = m.M
	d = k
	goto b
j:
	if base.F64_gt(g, float64(0)) != 0 {
		goto z
	}
	u = 0
A:
	i = u
	goto y
z:
	u = -1
	goto A
k:
	D = 1
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = D
	*(*float64)(unsafe.Add(b, uint32(a)+400)) = g
	aJ = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	aK = *(*int64)(unsafe.Add(b, uint32(l0)))
	aL = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = D
	aM = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = aJ
	Fn1765(m, a+2640, a+96, a+80, a+64)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	d = k
	goto b
}
func Fn2397(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var B, b, C, D, e, E, F, k, G, H, I, J, K, L, N, O int32
	var P, Q, R, S, T, U, V, W, l, X, Y, Z, aa, ab, ac, ad int32
	var ae, n, af int32
	var c, ag, ah, ai, aj, ak, o, al, p, am, an, ao, ap, q, aq, ar int64
	var as, at, au, r, s, t, av, aw, ax, ay, az, aA, aB, f, aC, aD int64
	var aE, aF, aG, u, v, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, d int64
	var w, aR, aS, aT, aU, x, aV, aW, aX, aY, aZ, a0, a1, a2, y, a3 int64
	var a4, a5, a6 int64
	var g, a7, a8, a9, ba, bb, bc, h, bd, be, i, bf, bg, j, bh, bi float64
	var bj, z, bk, A float64
	B = m.G0
	b = B - 2480
	m.G0 = b
	if 33030144 <= uint32(b+416) {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(C-(b+416)) < 131073 {
		goto e
	}
	Fn1428(m, b+416)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e != 195 {
		goto c
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ag != 1 {
		goto c
	}
	g = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_ge(g, float64(0)) == 0 {
		goto c
	}
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	a7 = *(*float64)(unsafe.Add(a, uint32(l1)))
	k = F + base.I32_trunc_sat_f64_u(a7)
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	if base.F64_lt(g, base.F64_convert_i32_s(G)) == E {
		goto c
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(k+base.I32_trunc_sat_f64_u(g))+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(H)
i:
	o = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = o
	al = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = 4677832637954392064
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = p
	if o != p {
		goto j
	}
	a8 = *(*float64)(unsafe.Add(a, uint32(b)+384))
	if base.F64_ge(a8, float64(55296)) != 0 {
		goto f
	}
b:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a6
k:
	m.G0 = b + 2480
	return
a:
	return
c:
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ak
	Fn2463(m, b+384, b+320, b+304)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto i
f:
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = 4677973238003793920
	q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = q
	aq = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if aq != q {
		goto l
	}
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+384))
	if base.F64_le(a9, float64(56319)) == 0 {
		goto b
	}
m:
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if r != 1 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 1
	ba = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_add(ba, float64(1))
o:
	if e != 72 {
		goto p
	}
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	bb = *(*float64)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(P+base.I32_trunc_sat_f64_u(bb))))
	h = base.F64_convert_i32_u(Q)
	f = 1
q:
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = h
	aC = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if aC != 1 {
		goto g
	}
	if f != 1 {
		goto g
	}
	bd = *(*float64)(unsafe.Add(a, uint32(b)+384))
	if base.F64_lt(bd, h) == 0 {
		goto b
	}
r:
	if r != 1 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 1
	be = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_add(be, float64(1))
t:
	if e != 195 {
		goto d
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if aL != 1 {
		goto d
	}
	i = *(*float64)(unsafe.Add(a, uint32(b)+384))
	if base.F64_ge(i, float64(0)) == 0 {
		goto d
	}
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	bf = *(*float64)(unsafe.Add(a, uint32(l1)))
	l = W + base.I32_trunc_sat_f64_u(bf)
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if base.F64_lt(i, base.F64_convert_i32_s(X)) == V {
		goto d
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l+base.I32_trunc_sat_f64_u(i))+4)))
	j = base.F64_convert_i32_u(Y)
	d = 1
u:
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = 4677973375442747392
	w = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = w
	if d != w {
		goto v
	}
	bh = *(*float64)(unsafe.Add(a, uint32(b)+368))
	if base.F64_ge(bh, float64(56320)) == 0 {
		goto b
	}
w:
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = 4678113975492149248
	x = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = x
	aV = *(*int64)(unsafe.Add(a, uint32(b)+376))
	if aV != x {
		goto x
	}
	bi = *(*float64)(unsafe.Add(a, uint32(b)+368))
	if base.F64_le(bi, float64(57343)) == 0 {
		goto b
	}
h:
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if a0 == 1 {
		n = b + 400
		goto y
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a2
	Fn1524(m, b+2464, b+16)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	n = b + 2464
y:
	bj = *(*float64)(unsafe.Add(a, uint32(n)))
	z = base.F64_mul(base.F64_add(bj, float64(-55296)), float64(1024))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = z
	y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = y
	if d == y {
		A = j
		goto z
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b))) = a4
	Fn1524(m, b+2464, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	bk = *(*float64)(unsafe.Add(a, uint32(b)+2464))
	A = bk
z:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(base.F64_add(z, base.F64_add(A, float64(-56320))), float64(65536))
	goto k
j:
	am = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ap
	J = Fn3802(m, b+288, b+272)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if 1 < uint32(J) {
		goto b
	}
	goto f
l:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = au
	L = Fn3802(m, b+256, b+240)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 < L {
		goto b
	}
	goto m
n:
	s = 1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = s
	t = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = t
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = av
	Fn1975(m, b+2464, b+224, b+208)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ay
	goto o
p:
	az = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aA
	Fn2466(m, b+2464, b+192)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	bc = *(*float64)(unsafe.Add(a, uint32(b)+2464))
	h = bc
	f = aB
	goto q
g:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aG
	S = Fn3802(m, b+176, b+160)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != -1 {
		goto b
	}
	goto r
s:
	u = 1
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = u
	v = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = v
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aH
	Fn1975(m, b+2464, b+144, b+128)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aK
	goto t
d:
	aM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aP
	Fn2463(m, b+2464, b+112, b+96)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	bg = *(*float64)(unsafe.Add(a, uint32(b)+2464))
	j = bg
	d = aQ
	goto u
v:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aU
	aa = Fn3802(m, b+80, b+64)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if 1 < uint32(aa) {
		goto b
	}
	goto w
x:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aZ
	ac = Fn3802(m, b+48, b+32)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if 0 < ac {
		goto b
	}
	goto h
	goto h
}
