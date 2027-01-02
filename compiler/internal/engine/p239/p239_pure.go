package p239

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p238"
	"unsafe"
)

func Fn25(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var T, b, U, V, W, X, q, c, e, Y, f, k, Z, r, s, t int32
	var aa, ab, u, g, ac, h, l, ad, v, w, x, ae, af, ag, ah, ai int32
	var aj, y, i, ak, j, n, al, z, A, B, am, an, ao, ap int32
	var d, C, D, aq, ar, E, as, at, au, av, aw, ax, F, G, ay, az int64
	var aA, aB, aC, aD, H, I, aE, aF, J, K, aG, aH, L, N, aI, aJ int64
	var O, aK, aL, aM, aN, aO, aP, o, p, P, Q, aQ, aR, aS, aT, aU int64
	var aV int64
	var R, S, aW, aX, aY, aZ, a0, a1 float64
	T = m.G0
	b = T - 2512
	m.G0 = b
	if 33030144 <= uint32(b+464) {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(U-(b+464)) < 131073 {
		goto b
	}
	Fn8678(m, b+464)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	C = 4632655904192331776
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = C
	D = 1
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	aq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = C
	Fn9906(m, b+384, b+288, b+272)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if 1 < uint64(E+-1) {
		goto i
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+384))
	S = float64(0)
	if base.F64_gt(R, S)|base.F64_lt(R, S) == 1 {
		goto c
	}
d:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aV
j:
	m.G0 = b + 2512
	return
a:
	return
c:
	q = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	aW = *(*float64)(unsafe.Add(a, uint32(l1)))
	au = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if au == 7 {
		goto k
	}
	e = q
l:
	if e == 0 {
		f = q
		goto m
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = Y
m:
	if f == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[2])))
	if int32(uint32(k)>>16) != f {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	r = c + Z
	s = k & 65535
	t = s << 3
	av = int64(*(*uint8)(unsafe.Add(a, uint32(r+s+t&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = av
	aX = *(*float64)(unsafe.Add(a, uint32(r+t+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = aX
n:
	F = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = F
	ay = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = az
	Fn9881(m, b+448, b+224, b+208)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	u = 0
	aY = *(*float64)(unsafe.Add(a, uint32(l1)))
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aA == 7 {
		goto o
	}
	g = u
p:
	if g == 0 {
		h = u
		goto q
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = ac
q:
	if h == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[3])))
	if int32(uint32(l)>>16) != h {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	v = c + ad
	w = l & 65535
	x = w << 3
	aB = int64(*(*uint8)(unsafe.Add(a, uint32(v+w+x&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aB
	aZ = *(*float64)(unsafe.Add(a, uint32(v+x+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = aZ
r:
	H = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = H
	Fn10157(m, b+416, b+176, 3152, 3180984)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aF
	ag = Fn10129(m, b+160, 6352, 1)
	a = m.M
	J = int64(*(*uint32)(unsafe.Add(a, uint32(b)+456)))
	if ag == 0 {
		goto s
	}
	if J == 0 {
		goto t
	}
	K = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = K
	aG = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aH
	L = 4684826631418675200
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = K
	Fn9166(m, b+400, b+144, 139696, b+128, 3181056, 1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
u:
	aK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aL
	Fn9907(m, b+352, b+80)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	y = 0
	a0 = *(*float64)(unsafe.Add(a, uint32(l1)))
	aM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aM == 7 {
		goto v
	}
	i = y
w:
	if i == 0 {
		j = y
		goto x
	}
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = ak
x:
	if j == 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[4])))
	if int32(uint32(n)>>16) != j {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	z = c + al
	A = n & 65535
	B = A << 3
	aN = int64(*(*uint8)(unsafe.Add(a, uint32(z+A+B&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aN
	a1 = *(*float64)(unsafe.Add(a, uint32(z+B+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = a1
h:
	o = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = p
	P = 4681862348070191104
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = P
	Q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aT
	*(*int64)(unsafe.Add(a, uint32(b))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Q
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto j
i:
	if E == 0 {
		goto d
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = at
	X = Fn10003(m, b+256)
	a = m.M
	if X == 0 {
		goto d
	}
	goto c
k:
	e = base.I32_trunc_sat_f64_u(aW)
	goto l
e:
	aw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ax
	Fn9162(m, b+352, b+240, 244960, 3180840)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto n
o:
	g = base.I32_trunc_sat_f64_u(aY)
	goto p
f:
	aC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aD
	Fn9162(m, b+352, b+192, 245536, 3180912)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto r
y:
	Fn10017(m, 42, 96824)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn10017(m, 42, 96824)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	if J == 0 {
		goto y
	}
	N = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = N
	aI = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aJ
	O = 4684826081662861312
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = N
	Fn9166(m, b+400, b+112, 139696, b+96, 3181128, 1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto u
v:
	i = base.I32_trunc_sat_f64_u(a0)
	goto w
g:
	aO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aP
	Fn9162(m, b+352, b+64, 245008, 3181200)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn301(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var C, a, D, E, F, G, H, I, J, K, d, L, N, O, P, Q int32
	var R, S, T, i, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af int32
	var ag int32
	var c, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, j int64
	var av, aw, k, ax, ay, l, n, az, aA, aB, aC, aD, aE, aF, aG, o int64
	var p, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, e, aS, aT, aU int64
	var aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, q, a6, a7, a8, a9 int64
	var ba, bb, bc, bd, be, bf, bg, bh, bi, bj, r, s, f, bk, bl, bm int64
	var bn, g, bo, bp, bq, br, bs, bt, bu, bv, bw, t, u, bx, by, v int64
	var w, h, bz, bA, bB, bC int64
	var bD, x, y, bE, z, A, B, bF, bG, bH float64
	C = m.G0
	a = C - 3040
	m.G0 = a
	if 33030144 <= uint32(a+992) {
		goto e
	}
	D = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(D-(a+992)) < 131073 {
		goto e
	}
	Fn8678(m, a+992)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = c
	ah = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = aj
	ak = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = ak
	Fn2002(m, a+976, l1, a+688, a+672)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = al
	am = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = am
	Fn10157(m, a+960, a+656, 97528, 5311176)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = an
	ao = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = ao
	H = Fn10129(m, a+640, 104352, 7)
	b = m.M
	if H != 0 {
		goto j
	}
	ap = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = aq
	I = Fn10129(m, a+96, 102224, 10)
	b = m.M
	if I != 0 {
		goto k
	}
	ar = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = as
	J = Fn10129(m, a+80, 102328, 11)
	b = m.M
	if J == 0 {
		goto l
	}
k:
	at = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = at
	au = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(l0))) = au
b:
	m.G0 = a + 3040
	return
a:
	return
f:
	q = *(*int64)(unsafe.Add(b, uint32(a)+936))
	if 1 < uint64(q+-1) {
		goto m
	}
	z = *(*float64)(unsafe.Add(b, uint32(a)+928))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) == 1 {
		goto c
	}
g:
	bu = int64(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[5]))))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = bu
	bH = *(*float64)(unsafe.Add(b, uint32(d)+uint32(_consts[6])))
	*(*float64)(unsafe.Add(b, uint32(a)+944)) = bH
	bv = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = bw
	Fn10157(m, a+768, a+192, 128032, 5311680)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = t
	bx = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = by
	Fn10157(m, a+768, a+176, 3152, 5311752)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = w
	h = 0
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = h
	bz = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = bB
	bC = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = bC
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = w
	Fn9876(m, l0, a+160, a+144, a+128, a+112)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
h:
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = a5
	goto f
d:
	aY = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = aZ
	Fn10157(m, a+896, a+432, 3152, 5311392)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = a3
	Fn8800(m, a+912, a+416, a+400)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto h
l:
	T = *(*int32)(unsafe.Add(b, _consts[1]))
	i = T + l1
	aP = int64(*(*uint8)(unsafe.Add(b, uint32(i)+uint32(_consts[7]))))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = aP
	bE = *(*float64)(unsafe.Add(b, uint32(i)+uint32(_consts[8])))
	*(*float64)(unsafe.Add(b, uint32(a)+944)) = bE
	aQ = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = aR
	Fn10157(m, a+928, a+64, 128032, 5311824)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = e
	aS = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a))) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aX
	Fn9876(m, l0, a+48, a+32, a+16, a)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
j:
	K = *(*int32)(unsafe.Add(b, _consts[1]))
	d = K + l1
	j = int64(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[9]))))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = j
	bD = *(*float64)(unsafe.Add(b, uint32(d)+uint32(_consts[10])))
	*(*float64)(unsafe.Add(b, uint32(a)+944)) = bD
	if j != 9 {
		goto n
	}
	av = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = aw
	Fn8778(m, a+784, a+544)
	b = m.M
	k = *(*int64)(unsafe.Add(b, uint32(a)+792))
	if 1 < uint64(k+-1) {
		goto o
	}
	x = *(*float64)(unsafe.Add(b, uint32(a)+784))
	y = float64(0)
	if base.F64_gt(x, y)|base.F64_lt(x, y) == 1 {
		goto i
	}
	goto d
n:
	o = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = o
	p = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = o
	Fn10157(m, a+832, a+624, 97168, 6285048)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = aI
	Fn10157(m, a+816, a+608, 3152, 6285120)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = aO
	Fn9870(m, a+928, a+592, a+576, a+560)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto f
i:
	l = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = l
	n = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = l
	Fn10157(m, a+880, a+512, 97168, 5311248)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = aA
	Fn10157(m, a+864, a+496, 3152, 5311320)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = aG
	Fn9870(m, a+912, a+480, a+464, a+448)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto h
o:
	if k == 0 {
		goto d
	}
	ax = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = ay
	L = Fn10003(m, a+528)
	b = m.M
	if L == 0 {
		goto d
	}
	goto i
c:
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = 37
	B = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(b, uint32(a)+912)) = B
	a8 = int64(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[7]))))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = a8
	bF = *(*float64)(unsafe.Add(b, uint32(d)+uint32(_consts[8])))
	*(*float64)(unsafe.Add(b, uint32(a)+896)) = bF
	a9 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = ba
	Fn10157(m, a+768, a+368, 128032, 5311464)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = bc
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+864)) = B
	bd = int64(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[11]))))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = bd
	bG = *(*float64)(unsafe.Add(b, uint32(d)+uint32(_consts[12])))
	*(*float64)(unsafe.Add(b, uint32(a)+848)) = bG
	be = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = bf
	Fn10157(m, a+768, a+352, 128032, 5311536)
	b = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = bg
	bh = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = bi
	bj = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = bj
	Fn10157(m, a+768, a+336, 3152, 5311608)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = s
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = f
	bk = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = bn
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = s
	Fn9876(m, a+800, a+320, a+304, a+288, a+272)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	g = 0
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = g
	bo = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = bs
	bt = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = bt
	Fn9876(m, l0, a+256, a+240, a+224, a+208)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
m:
	if q == 0 {
		goto g
	}
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = a7
	Y = Fn10003(m, a+384)
	b = m.M
	if Y == 0 {
		goto g
	}
	goto c
	goto c
}
func Fn952(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aa, b, ab, ac, ad, ae, s, d, e, af, f, k, ag, t, u, v int32
	var ah, ai, w, g, aj, h, l, ak, x, y, z, al, am, A, an, ao int32
	var ap, aq, ar, as, at, au, av, aw, B, i, ax, j, n, ay, C, D int32
	var E, az, aA, aB int32
	var c, F, aC, aD, aE, aF, aG, aH, G, H, aI, aJ, aK, aL, aM, aN int64
	var I, J, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, o, p, K, L int64
	var aY, aZ, N, a0, a1, a2, O, a3, a4, a5, a6, P, Q, a7, a8, a9 int64
	var ba, bb, bc, bd, be, bf, bg, R, S, bh, bi, bj, bk, bl, bm, bn int64
	var bo, T, U, bp, bq, br, bs, bt, bu, bv, bw, V, W, bx, by, bz int64
	var bA, bB, bC, q, r, bD, bE, bF, bG, bH, bI, X int64
	var bJ, bK, bL, bM, bN, bO, Y, Z, bP, bQ float64
	aa = m.G0
	b = aa - 2816
	m.G0 = b
	if 33030144 <= uint32(b+768) {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ab-(b+768)) < 131073 {
		goto b
	}
	Fn8678(m, b+768)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
b:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = c
	F = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if F == c {
		goto c
	}
	if F != 7 {
		goto j
	}
	bJ = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(bJ) == 0 {
		goto c
	}
j:
	aC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aD
	Fn10157(m, b+736, b+528, 127936, 3847128)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aH
	Fn10157(m, b+624, b+512, 170264, 3847200)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = G
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aJ
	s = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	bK = *(*float64)(unsafe.Add(a, uint32(l3)))
	aK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aK == 7 {
		goto k
	}
	e = s
l:
	if e == 0 {
		f = s
		goto m
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = af
m:
	if f == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[13])))
	if int32(uint32(k)>>16) != f {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	t = d + ag
	u = k & 65535
	v = u << 3
	aL = int64(*(*uint8)(unsafe.Add(a, uint32(t+u+v&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aL
	bL = *(*float64)(unsafe.Add(a, uint32(t+v+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = bL
n:
	I = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = I
	aO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aP = *(*int64)(unsafe.Add(a, uint32(l3)))
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aO
	Fn9870(m, b+624, b+480, b+464, b+448)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aT
	w = 0
	bM = *(*float64)(unsafe.Add(a, uint32(l3)))
	aU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aU == 7 {
		goto o
	}
	g = w
p:
	if g == 0 {
		h = w
		goto q
	}
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(d+g)+6)))
	h = aj
q:
	if h == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(d+h<<2&28)+uint32(_consts[14])))
	if int32(uint32(l)>>16) != h {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d+g)+12))
	x = d + ak
	y = l & 65535
	z = y << 3
	aV = int64(*(*uint8)(unsafe.Add(a, uint32(x+y+z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aV
	bN = *(*float64)(unsafe.Add(a, uint32(x+z+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = bN
r:
	o = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = o
	K = 4630826316843712512
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = K
	L = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = p
	aY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = K
	Fn9870(m, b+624, b+416, b+400, b+384)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 37
	A = d + l1
	bO = *(*float64)(unsafe.Add(a, uint32(A)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = bO
	N = int64(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = N
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a0
	Fn10157(m, b+688, b+368, 445128, 3847416)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+696))
	if ao != 6 {
		goto s
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a2
	Fn8778(m, b+592, b+256)
	a = m.M
	O = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if 1 < uint64(O+-1) {
		goto t
	}
	Y = *(*float64)(unsafe.Add(a, uint32(b)+592))
	Z = float64(0)
	if base.F64_gt(Y, Z)|base.F64_lt(Y, Z) == 1 {
		goto f
	}
g:
	T = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = T
	U = 4630967054332067840
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = U
	bp = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bs = *(*int64)(unsafe.Add(a, uint32(l3)))
	bt = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = br
	Fn9876(m, b+624, b+128, b+112, b+96, b+80)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
h:
	bv = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bw
	Fn10157(m, b+624, b+64, 127912, 3847560)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = V
	bx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = by
	B = 0
	bP = *(*float64)(unsafe.Add(a, uint32(l3)))
	bz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bz == 7 {
		goto u
	}
	i = B
v:
	if i == 0 {
		j = B
		goto w
	}
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(d+i)+6)))
	j = ax
w:
	if j == 0 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(d+j<<2&28)+uint32(_consts[15])))
	if int32(uint32(n)>>16) != j {
		goto i
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d+i)+12))
	C = d + ay
	D = n & 65535
	E = D << 3
	bA = int64(*(*uint8)(unsafe.Add(a, uint32(C+D+E&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bA
	bQ = *(*float64)(unsafe.Add(a, uint32(C+E+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = bQ
x:
	q = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	bD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b))) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bG
	Fn9870(m, b+624, b+32, b+16, b)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aB == 0 {
		goto y
	}
	bH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bI
z:
	m.G0 = b + 2816
	return
a:
	return
c:
	Fn10017(m, 42, 96968)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	e = base.I32_trunc_sat_f64_u(bK)
	goto l
d:
	aM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aN
	Fn9162(m, b+624, b+496, 443768, 3847272)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto n
o:
	g = base.I32_trunc_sat_f64_u(bM)
	goto p
e:
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aX
	Fn9162(m, b+624, b+432, 444056, 3847344)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto r
s:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bg
	Fn10157(m, b+640, b+352, 96720, 6220392)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	R = 1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = R
	S = 4630967054332067840
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = S
	bh = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bm = *(*int64)(unsafe.Add(a, uint32(l3)))
	bn = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = S
	Fn9933(m, b+624, b+336, b+320, b+304, b+288, b+272)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto h
f:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a6
	Fn10157(m, b+672, b+224, 96720, 3847488)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	P = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = P
	Q = 4630967054332067840
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = Q
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bc = *(*int64)(unsafe.Add(a, uint32(l3)))
	bd = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	Fn9933(m, b+624, b+208, b+192, b+176, b+160, b+144)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto h
t:
	if O == 0 {
		goto g
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a4
	ap = Fn10003(m, b+240)
	a = m.M
	if ap == 0 {
		goto g
	}
	goto f
u:
	i = base.I32_trunc_sat_f64_u(bP)
	goto v
i:
	bB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bC
	Fn9162(m, b+624, b+48, 443768, 3847632)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto x
y:
	X = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(l0))) = X
	goto z
}
func Fn1135(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var V, b, W, X, h, d, Y, Z, aa, ab, t, ac, ad, u, ae, af int32
	var ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, v, w int32
	var au, x, y, e, z, A, av, aw int32
	var c, n, o, ax, ay, az, aA, aB, aC, i, aD, p, B, aE, aF, C int64
	var aG, j, aH, aI, aJ, aK, aL, aM, D, g, k, E, F, aN, aO, aP int64
	var aQ, aR, aS, aT, aU, aV, aW, G, H, I, aX, J, f, aY, aZ, a0 int64
	var a1, a2, K, a3, a4, a5, L, N, a6, a7, O, a8, P, Q, q, a9 int64
	var ba, R, bb, bc, bd int64
	var S, l, be, r, bf, s, bg, bh, bi, bj, bk, bl, bm, T, bn, U float64
	var bo, bp, bq float64
	V = m.G0
	b = V - 3024
	m.G0 = b
	if 33030144 <= uint32(b+976) {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(W-(b+976)) < 131073 {
		goto b
	}
	Fn8678(m, b+976)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = c
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	d = h + l1
	S = *(*float64)(unsafe.Add(a, uint32(d)+504))
	l = base.F64_convert_i32_u(l1)
	n = int64(*(*uint8)(unsafe.Add(a, uint32(d)+512)))
	if n != 7 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(S) == 0 {
		goto f
	}
e:
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = l
	o = 37
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = o
	be = *(*float64)(unsafe.Add(a, uint32(d)+24))
	ax = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ax
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = be
	ay = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ay
	Fn10157(m, b+880, b+496, 430584, 4636104)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aA
	Fn10157(m, b+864, b+480, 214592, 4636176)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aC
	Fn10157(m, b+848, b+464, 128032, 4636248)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+856))
	if i == 0 {
		goto g
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+848))
	if i != 7 {
		s = r
		p = i
		goto c
	}
	if base.I32_trunc_sat_f64_u(r) != 0 {
		s = r
		p = i
		goto c
	}
g:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	t = h + ab
	aD = int64(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[16]))))
	bf = *(*float64)(unsafe.Add(a, uint32(t)+uint32(_consts[17])))
	s = bf
	p = aD
c:
	B = int64(*(*uint8)(unsafe.Add(a, uint32(d)+512)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	bg = *(*float64)(unsafe.Add(a, uint32(d)+504))
	*(*float64)(unsafe.Add(a, uint32(l0))) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = B
	aE = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aE
	Fn10157(m, b+816, b+448, 430584, 4636320)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	u = h + ad
	aF = int64(*(*uint8)(unsafe.Add(a, uint32(u)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aF
	bh = *(*float64)(unsafe.Add(a, uint32(u)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = bh
	Fn9120(m, b+784, 2)
	a = m.M
	bi = *(*float64)(unsafe.Add(a, uint32(d)+504))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = bi
	C = int64(*(*uint8)(unsafe.Add(a, uint32(d)+512)))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = C
	aG = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aG
	Fn10157(m, b+752, b+432, 594416, 4636392)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = j
	aH = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aM
	Fn9876(m, b+736, b+416, b+400, b+384, b+368)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, _consts[18]))
	ah = Fn10113(m, ag+7523, l1)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(ah)
	D = 6
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = D
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = g
	k = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = k
	E = 4693568092456878080
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = k
	F = 4693421170215616512
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = F
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = g
	aN = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = E
	aS = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = F
	Fn2497(m, b+704, b+352, ai, b+336, b+320, b+304, b+288, b+272, b+256, b+240, b+224)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
f:
	aW = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	bj = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aW
	bk = *(*float64)(unsafe.Add(a, uint32(d)+520))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = bk
	G = 4683467085290930176
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = G
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = H
	I = int64(*(*uint8)(unsafe.Add(a, uint32(d)+528)))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	aX = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aX
	Fn9900(m, b+896, b+208, b+192)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, _consts[18]))
	am = Fn10113(m, al+7452, l1)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(am)
	J = 6
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = J
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = f
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f
	aY = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f
	Fn7139(m, b+544, b+176, an, b+160, b+144, b+128, b+112, b+96)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	bl = *(*float64)(unsafe.Add(a, uint32(d)+536))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = bl
	K = int64(*(*uint8)(unsafe.Add(a, uint32(d)+544)))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = K
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a3
	Fn10157(m, b+944, b+80, 111736, 4636464)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = a5
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = L
	N = 1
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = N
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = N
	Fn3499(m, b+544, aq, b+64)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = l
	O = int64(*(*uint8)(unsafe.Add(a, uint32(d)+528)))
	bm = *(*float64)(unsafe.Add(a, uint32(d)+520))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = O
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a8
	Fn10157(m, b+544, b+48, 214592, 4636536)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
	Fn10157(m, b+544, b+32, 128032, 4636608)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if q == 0 {
		goto d
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+544))
	if q != 7 {
		goto h
	}
	if base.I32_trunc_sat_f64_u(T) == 0 {
		goto d
	}
h:
	x = base.I32_wrap_i64(q)
	U = T
i:
	y = 5
	Fn9120(m, l0, y)
	a = m.M
	bo = *(*float64)(unsafe.Add(a, uint32(l0)))
	e = h + base.I32_trunc_sat_f64_u(bo)
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 4693384474015039488
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(a9)
	z = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(z)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4686656218767294464
	bp = *(*float64)(unsafe.Add(a, uint32(b)+928))
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = bp
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(z)
	bq = *(*float64)(unsafe.Add(a, uint32(b)+896))
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = bq
	ba = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(ba)
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(x)
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(y)
	*(*float64)(unsafe.Add(a, uint32(e)+56)) = U
	A = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[19])))
	if A != 0 {
		goto j
	}
	av = Fn10115(m, 619560)
	a = m.M
	R = 72
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = R
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(av)
	bb = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b))) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = R
	Fn9394(m, b+544, b+16, 2376312, b)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
k:
	m.G0 = b + 3024
	return
a:
	return
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 37
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(v)
	w = h + v
	au = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[16]))))
	bn = *(*float64)(unsafe.Add(a, uint32(w)+uint32(_consts[17])))
	x = au
	U = bn
	goto i
j:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(A)
	goto k
}
func Fn1452(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var S, b, T, U, g, o, e, d, V, p, W, X, q, r, Y, Z int32
	var aa, ab, ac, ad, ae, af, s, t, ag, ah, ai, aj, ak, h, i, u int32
	var al, am, an, ao, ap, aq, ar, as, at, au int32
	var c, v, l, w, av, x, y, aw, ax, ay, az, aA, aB, aC, aD, aE int64
	var z, A, j, aF, aG, aH, aI, aJ, aK, aL, B, C, D, E, f, F int64
	var G, aM, aN, H, aO, aP, n, aQ, aR, aS, aT, I, J, aU, aV, K int64
	var L, k, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, N int64
	var a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo int64
	var bp, O, P, bq, br, bs, bt, Q int64
	var bu, bv, bw, bx, by, R, bz float64
	S = m.G0
	b = S - 2864
	m.G0 = b
	if 33030144 <= uint32(b+816) {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(T-(b+816)) < 131073 {
		goto b
	}
	Fn8678(m, b+816)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = c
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
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	o = 3
	e = Fn10114(m, l1, o)
	a = m.M
	d = g + e
	bu = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = bu
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(v)
	if uint32(base.I32_wrap_i64(v)) < uint32(o) {
		goto e
	}
	Fn10056(m, e)
	a = m.M
e:
	bv = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = bv
	l = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(l)
	if uint32(base.I32_wrap_i64(l)) < 3 {
		goto f
	}
	Fn10056(m, e)
	a = m.M
f:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	p = g + V
	w = int64(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[20]))))
	bw = *(*float64)(unsafe.Add(a, uint32(p)+uint32(_consts[21])))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = w
	av = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = av
	Fn10157(m, b+768, b+512, 127168, 5553384)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = x
	aw = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aB
	Fn9876(m, b+656, b+496, b+480, b+464, b+448)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 37
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(q)
	r = g + q
	aC = int64(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[22]))))
	bx = *(*float64)(unsafe.Add(a, uint32(r)+uint32(_consts[23])))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aE
	Fn10157(m, b+656, b+432, 722640, 5553456)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = A
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = j
	aF = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = z
	Fn9870(m, b+752, b+416, b+400, b+384)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+760))
	if aH&4294967167 != 67 {
		goto g
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aJ
h:
	B = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = C
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = 4694694267241627648
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = 4664559333583880192
	Fn10143(m, b+704, 3, b+592)
	a = m.M
	E = 6
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = E
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = f
	F = 7
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = f
	G = 4680774381314506752
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f
	aM = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aN
	Fn9511(m, b+736, b+352, b+336, b+320, b+304)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	by = *(*float64)(unsafe.Add(a, uint32(b)+736))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = by
	H = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(H)
	if uint32(base.I32_wrap_i64(H)) < 3 {
		goto i
	}
	Fn10056(m, e)
	a = m.M
i:
	aO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aP
	Fn10157(m, b+800, b+288, 137896, 5553528)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+808))
	if n == 0 {
		goto c
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+800))
	if n != 7 {
		goto j
	}
	if base.I32_trunc_sat_f64_u(R) == 0 {
		goto c
	}
j:
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = R
k:
	aU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aV
	Fn10157(m, b+656, b+240, 721928, 5553672)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = K
	Fn10157(m, b+784, b+224, 747752, 5553744)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = k
	aW = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aW
	if k == 0 {
		goto d
	}
	bz = *(*float64)(unsafe.Add(a, uint32(b)+768))
	s = base.I32_trunc_sat_f64_u(bz)
	if k != 7 {
		goto l
	}
	if s == 0 {
		goto d
	}
l:
	t = *(*int32)(unsafe.Add(a, _consts[18]))
	ag = Fn10113(m, t+6136, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(ag)
	if base.I32_wrap_i64(k) != 72 {
		goto m
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g+s)+12))
	if ah == 0 {
		goto n
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aY
	Fn10157(m, b+688, b+144, 111680, 5554176)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a4
	Fn9870(m, b+656, b+128, b+112, b+96)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = a6
o:
	be = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bf
p:
	bo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bp
	Fn10157(m, b+656, b+32, 721928, 5554248)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = O
	ap = Fn10113(m, t+6137, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(ap)
	aq = *(*int32)(unsafe.Add(a, uint32(b)+792))
	if aq == 0 {
		goto q
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b))) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bt
	Fn9166(m, b+656, b+16, 721656, b, 5555112, 1)
	a = m.M
	ar = m.ExcPending
	if ar == 0 {
		Q = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
		*(*int64)(unsafe.Add(a, uint32(l0))) = Q
		m.G0 = b + 2864
		return
	}
a:
	return
g:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aL
	Fn9072(m, b+656, b+368)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto h
q:
	Fn10017(m, 42, 96824)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn10017(m, 42, 97192)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn10017(m, 42, 96824)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if l&4294967295 == 0 {
		goto r
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aT
	Fn9166(m, b+656, b+272, 137896, b+256, 5553600, 1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = I
	goto k
m:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bh
	Fn10157(m, b+672, b+208, 111680, 6298728)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bn
	Fn9870(m, b+720, b+192, b+176, b+160)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto p
n:
	ak = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	h = Fn10049(m, ak, 72)
	a = m.M
	i = g + h
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = h + 16
	u = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a8
	Fn10109(m, h, u, b+80)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(h)
	N = 72
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = N
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bb
	Fn9301(m, b+656, b+64, b+48)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bd
	goto o
}
func Fn1461(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var X, b, Y, Z, f, r, g, u, aa, v, w, ab, x, j, ac, y int32
	var ad, ae, af, ag, z, e, ah, A, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar, as, at, h, k, au, d, B, av, aw, ax, ay, az, aA, aB int32
	var aC, aD, aE int32
	var c, s, aF, aG, C, l, aH, aI, aJ, D, E, aK, n, F, aL, aM int64
	var aN, o, aO, aP, aQ, aR, aS, aT, aU, G, H, I, aV, aW, aX, p int64
	var aY, aZ, a0, a1, a2, a3, q, a4, a5, a6, a7, a8, a9, J, ba, bb int64
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, K int64
	var br, bs, bt, bu, bv, bw, bx, by, L, N, O, P, bz, t, bA, bB int64
	var bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL int64
	var Q, bM, R, S, bN, bO, bP, T, bQ, U, bR, bS, V, W, i float64
	X = m.G0
	b = X - 2992
	m.G0 = b
	if 33030144 <= uint32(b+944) {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(Y-(b+944)) < 131073 {
		goto c
	}
	Fn8678(m, b+944)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = c
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	r = Fn10114(m, l1, 1)
	a = m.M
	g = f + r
	Q = *(*float64)(unsafe.Add(a, uint32(l6)))
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = Q
	s = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(s)
	u = base.I32_wrap_i64(s)
	if uint32(u) < 3 {
		goto h
	}
	Fn10056(m, r)
	a = m.M
h:
	aa = *(*int32)(unsafe.Add(a, uint32(l7)+8))
	if aa != 0 {
		goto i
	}
	Fn9120(m, b+928, 2)
	a = m.M
	aF = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(l7)+8)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(l7))) = aG
i:
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 37
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_u(v)
	w = f + v
	C = int64(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[25]))))
	bM = *(*float64)(unsafe.Add(a, uint32(w)+uint32(_consts[26])))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = bM
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = l
	aH = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aJ
	Fn9870(m, b+912, b+552, b+536, b+520)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	D = 37
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = D
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	R = base.F64_convert_i32_u(x)
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = R
	j = f + x
	E = int64(*(*uint8)(unsafe.Add(a, uint32(j)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = E
	S = *(*float64)(unsafe.Add(a, uint32(j)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = S
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = S
	aK = int64(*(*uint8)(unsafe.Add(a, uint32(j)+1600)))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aK
	bN = *(*float64)(unsafe.Add(a, uint32(j)+1592))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = bN
	Fn9120(m, b+816, 2)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	y = f + ac
	bO = *(*float64)(unsafe.Add(a, uint32(y)+uint32(_consts[26])))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = bO
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = n
	F = int64(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[25]))))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = n
	aL = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aN
	Fn9870(m, b+784, b+504, b+488, b+472)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = o
	aO = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aT
	Fn9876(m, b+768, b+456, b+440, b+424, b+408)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	bP = *(*float64)(unsafe.Add(a, uint32(l5)))
	G = s & 4294967295
	if u == 6 {
		T = Q
		H = G
		goto j
	}
	af = *(*int32)(unsafe.Add(a, _consts[18]))
	ag = Fn10113(m, af+6828, r)
	a = m.M
	T = base.F64_convert_i32_u(ag)
	H = 6
j:
	z = 4
	Fn9120(m, b+752, z)
	a = m.M
	bQ = *(*float64)(unsafe.Add(a, uint32(b)+752))
	e = f + base.I32_trunc_sat_f64_u(bQ)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(aU)
	ah = 50115
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(ah)
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(H)
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4694445983772180480
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = bP
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = T
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(z)
	A = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[27])))
	if A != 0 {
		goto k
	}
	ai = Fn10115(m, 723408)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(ai)
	I = 72
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = I
	aV = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aX
	Fn9394(m, b+640, b+392, 2478696, b+376)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
l:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = p
	aY = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = p
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a3
	Fn9876(m, b+736, b+360, b+344, b+328, b+312)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = q
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a9
	Fn9876(m, b+880, b+296, b+280, b+264, b+248)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if G != 33 {
		goto m
	}
	am = *(*int32)(unsafe.Add(a, _consts[28]))
	if am != 0 {
		U = float64(87864)
		goto n
	}
	an = Fn9372(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	U = base.F64_convert_i32_u(an)
n:
	J = 6
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = J
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = U
	ba = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = J
	Fn9164(m, b+640, b+216, b+200)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
o:
	bR = *(*float64)(unsafe.Add(a, uint32(b)+640))
	if base.F64_eq(bR, float64(0)) != 0 {
		goto p
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+888))
	if as == 0 {
		goto q
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bi
	Fn9166(m, b+640, b+184, 137896, b+168, 5489880, 1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
p:
	bj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bm
	h = b + 576
	k = b + 152
	au = m.G0
	d = au - 48
	m.G0 = d
	B = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if B == 6 {
		goto r
	}
	if B != 33 {
		goto s
	}
	bn = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bo
	Fn8721(m, d+32, d+16)
	a = m.M
	bp = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = bq
	Fn8779(m, h, d)
	a = m.M
d:
	m.G0 = d + 48
	K = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if 1 < uint64(K+-1) {
		goto t
	}
	V = *(*float64)(unsafe.Add(a, uint32(b)+576))
	W = float64(0)
	if base.F64_gt(V, W)|base.F64_lt(V, W) == 1 {
		goto e
	}
f:
	Fn10017(m, 42, 243456)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
k:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(A)
	goto l
m:
	bd = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = be
	aq = *(*int32)(unsafe.Add(a, _consts[29]))
	Fn9034(m, b+640, b+232, 9, aq)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto o
q:
	Fn10017(m, 42, 96824)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	av = *(*int32)(unsafe.Add(a, _consts[1]))
	bS = *(*float64)(unsafe.Add(a, uint32(k)))
	aw = *(*int32)(unsafe.Add(a, uint32(av+base.I32_trunc_sat_f64_u(bS))))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+uint32(_consts[30]))))
	*(*float64)(unsafe.Add(a, uint32(h))) = base.F64_convert_i32_u(int32(uint32(ax)>>4) & 1)
	goto d
s:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	goto d
e:
	Fn9120(m, b+896, 4)
	a = m.M
	bt = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bu
	Fn10157(m, b+864, b+120, 376, 5489952)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = by
	Fn9306(m, b+640, b+104, b+88)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	i = *(*float64)(unsafe.Add(a, uint32(b)+880))
	L = *(*int64)(unsafe.Add(a, uint32(b)+888))
	N = L + -1
	if 3 < uint64(N) {
		goto b
	}
	switch base.I32_wrap_i64(N) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto u
	}
	O = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(O) {
		goto v
	}
	P = O
w:
	t = P
g:
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = t
	bA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bF
	Fn9895(m, b+720, b+72, b+56, b+40, 1, b+568)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aC == 0 {
		goto x
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bJ
	Fn10004(m, l0, b+24, b+8)
	a = m.M
y:
	m.G0 = b + 2992
	return
t:
	if K == 0 {
		goto f
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bs
	ay = Fn10003(m, b+136)
	a = m.M
	if ay == 0 {
		goto f
	}
	goto e
b:
	t = L<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto g
u:
	if base.F64_ge(i, float64(0)) == 0 {
		goto z
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto b
	}
z:
	bz = Fn9997(m, i)
	a = m.M
	t = bz
	goto g
v:
	P = 9221120237041090560
	goto w
x:
	bK = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bL
	goto y
}
func Fn1762(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var au, b, av, aw, z, c, d, ax, e, s, ay, A, B, C, az, aA int32
	var D, f, aB, g, t, aC, E, F, G, aD, aE, H, h, aF, i, u int32
	var aG, I, J, K, aH, aI, L, j, aJ, k, v, aK, N, O, P, aL int32
	var aM, Q, l, aN, n, w, aO, R, S, T, aP, aQ, aR, U, o, aS int32
	var p, x, aT, V, W, X, aU, aV, Y, q, aW, r, y, aX, Z, aa int32
	var ab, aY, aZ, a0, a1 int32
	var ac, a2, a3, a4, a5, a6, a7, ad, ae, af, ag, a8, a9, ba, bb, bc int64
	var bd, ah, ai, be, bf, bg, bh, bi, bj, bk, bl, aj, ak, al, am, bm int64
	var bn, bo, bp, bq, br, an, ao, bs, bt, bu, bv, bw, bx, by, bz, bA int64
	var bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, ap, aq, bO int64
	var bP, bQ, bR, bS, bT, bU, bV, bW, bX, ar, as, bY, bZ, b0, b1, b2 int64
	var b3, at int64
	var b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch float64
	au = m.G0
	b = au - 2576
	m.G0 = b
	if 33030144 <= uint32(b+528) {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(av-(b+528)) < 131073 {
		goto b
	}
	Fn8678(m, b+528)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
b:
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ac
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a3
	z = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	b4 = *(*float64)(unsafe.Add(a, uint32(l2)))
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a4 == 7 {
		goto j
	}
	d = z
k:
	if d == 0 {
		e = z
		goto l
	}
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = ax
l:
	if e == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[31])))
	if int32(uint32(s)>>16) != e {
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	A = c + ay
	B = s & 65535
	C = B << 3
	a5 = int64(*(*uint8)(unsafe.Add(a, uint32(A+B+C&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a5
	b5 = *(*float64)(unsafe.Add(a, uint32(A+C+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = b5
m:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ae
	af = 4683893146046693376
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = af
	ag = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ad
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a8
	Fn9870(m, b+464, b+400, b+384, b+368)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	D = 0
	b6 = *(*float64)(unsafe.Add(a, uint32(l2)))
	ba = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ba == 7 {
		goto n
	}
	f = D
o:
	if f == 0 {
		g = D
		goto p
	}
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = aB
p:
	if g == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[32])))
	if int32(uint32(t)>>16) != g {
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	E = c + aC
	F = t & 65535
	G = F << 3
	bb = int64(*(*uint8)(unsafe.Add(a, uint32(E+F+G&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bb
	b7 = *(*float64)(unsafe.Add(a, uint32(E+G+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = b7
q:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ah
	be = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bf
	Fn9881(m, b+464, b+336, b+320)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bh
	H = 0
	b8 = *(*float64)(unsafe.Add(a, uint32(l2)))
	bi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bi == 7 {
		goto r
	}
	h = H
s:
	if h == 0 {
		i = H
		goto t
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = aF
t:
	if i == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[33])))
	if int32(uint32(u)>>16) != i {
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	I = c + aG
	J = u & 65535
	K = J << 3
	bj = int64(*(*uint8)(unsafe.Add(a, uint32(I+J+K&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bj
	b9 = *(*float64)(unsafe.Add(a, uint32(I+K+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = b9
u:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ak
	al = 4684027286465282048
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = al
	am = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aj
	bm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bm
	Fn9870(m, b+464, b+288, b+272, b+256)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	L = 0
	ca = *(*float64)(unsafe.Add(a, uint32(l2)))
	bo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bo == 7 {
		goto v
	}
	j = L
w:
	if j == 0 {
		k = L
		goto x
	}
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = aJ
x:
	if k == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[34])))
	if int32(uint32(v)>>16) != k {
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	N = c + aK
	O = v & 65535
	P = O << 3
	bp = int64(*(*uint8)(unsafe.Add(a, uint32(N+O+P&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bp
	cb = *(*float64)(unsafe.Add(a, uint32(N+P+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = cb
y:
	an = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = an
	bs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bt
	Fn9881(m, b+464, b+224, b+208)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bv
	Q = 0
	cc = *(*float64)(unsafe.Add(a, uint32(l2)))
	bw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bw == 7 {
		goto z
	}
	l = Q
A:
	if l == 0 {
		n = Q
		goto B
	}
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = aN
B:
	if n == 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[35])))
	if int32(uint32(w)>>16) != n {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	R = c + aO
	S = w & 65535
	T = S << 3
	bx = int64(*(*uint8)(unsafe.Add(a, uint32(R+S+T&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bx
	cd = *(*float64)(unsafe.Add(a, uint32(R+T+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = cd
C:
	bA = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bD
	Fn10157(m, b+480, b+176, 111736, 3925464)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bH = *(*int64)(unsafe.Add(a, uint32(l2)))
	bI = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bG
	Fn9870(m, b+464, b+160, b+144, b+128)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	U = 0
	ce = *(*float64)(unsafe.Add(a, uint32(l2)))
	bK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bK == 7 {
		goto D
	}
	o = U
E:
	if o == 0 {
		p = U
		goto F
	}
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = aS
F:
	if p == 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[36])))
	if int32(uint32(x)>>16) != p {
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	V = c + aT
	W = x & 65535
	X = W << 3
	bL = int64(*(*uint8)(unsafe.Add(a, uint32(V+W+X&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bL
	cf = *(*float64)(unsafe.Add(a, uint32(V+X+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = cf
G:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ap
	bO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bP
	Fn9881(m, b+464, b+96, b+80)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	Y = 0
	cg = *(*float64)(unsafe.Add(a, uint32(l2)))
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bQ == 7 {
		goto H
	}
	q = Y
I:
	if q == 0 {
		r = Y
		goto J
	}
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = aW
J:
	if r == 0 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[37])))
	if int32(uint32(y)>>16) != r {
		goto i
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	Z = c + aX
	aa = y & 65535
	ab = aa << 3
	bR = int64(*(*uint8)(unsafe.Add(a, uint32(Z+aa+ab&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bR
	ch = *(*float64)(unsafe.Add(a, uint32(Z+ab+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = ch
K:
	bU = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bX
	Fn10157(m, b+464, b+48, 127048, 3925680)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = as
	bY = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b0
	Fn9870(m, b+464, b+32, b+16, b)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if a1 == 0 {
		goto L
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b3
M:
	m.G0 = b + 2576
	return
a:
	return
j:
	d = base.I32_trunc_sat_f64_u(b4)
	goto k
c:
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a7
	Fn9162(m, b+464, b+416, 444072, 3925104)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto m
n:
	f = base.I32_trunc_sat_f64_u(b6)
	goto o
d:
	bc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bd
	Fn9162(m, b+464, b+352, 444040, 3925176)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto q
r:
	h = base.I32_trunc_sat_f64_u(b8)
	goto s
e:
	bk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bl
	Fn9162(m, b+464, b+304, 444072, 3925248)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto u
v:
	j = base.I32_trunc_sat_f64_u(ca)
	goto w
f:
	bq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = br
	Fn9162(m, b+464, b+240, 444040, 3925320)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto y
z:
	l = base.I32_trunc_sat_f64_u(cc)
	goto A
g:
	by = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bz
	Fn9162(m, b+464, b+192, 443768, 3925392)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto C
D:
	o = base.I32_trunc_sat_f64_u(ce)
	goto E
h:
	bM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bN
	Fn9162(m, b+464, b+112, 444040, 3925536)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto G
H:
	q = base.I32_trunc_sat_f64_u(cg)
	goto I
i:
	bS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bT
	Fn9162(m, b+464, b+64, 443768, 3925608)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto K
L:
	at = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = at
	*(*int64)(unsafe.Add(a, uint32(l0))) = at
	goto M
}
func Fn2031(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ay, b, az, aA, z, c, d, aB, e, s, aC, A, B, C, aD, aE int32
	var D, f, aF, g, t, aG, E, F, G, aH, aI, H, h, aJ, i, u int32
	var aK, I, J, K, aL, aM, L, j, aN, k, v, aO, N, O, P, aP int32
	var aQ, Q, l, aR, n, w, aS, R, S, T, aT, aU, U, o, aV, p int32
	var x, aW, V, W, X, aX, aY, aZ, Y, q, a0, r, y, a1, Z, aa int32
	var ab, a2, a3, a4 int32
	var ac, a5, a6, a7, a8, a9, ba, ad, ae, af, ag, bb, bc, bd, be, bf int64
	var bg, ah, ai, bh, bi, bj, bk, bl, bm, aj, ak, al, am, bn, bo, bp int64
	var bq, br, bs, bt, bu, an, ao, ap, aq, bv, bw, bx, by, bz, bA, ar int64
	var as, at, au, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN int64
	var bO, bP, bQ, bR, bS, bT, bU, bV, bW, av, aw, bX, bY, bZ, b0, ax int64
	var b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce float64
	ay = m.G0
	b = ay - 2608
	m.G0 = b
	if 33030144 <= uint32(b+560) {
		goto b
	}
	az = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(az-(b+560)) < 131073 {
		goto b
	}
	Fn8678(m, b+560)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
b:
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ac
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a6
	z = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	b1 = *(*float64)(unsafe.Add(a, uint32(l2)))
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a7 == 7 {
		goto j
	}
	d = z
k:
	if d == 0 {
		e = z
		goto l
	}
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = aB
l:
	if e == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[38])))
	if int32(uint32(s)>>16) != e {
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	A = c + aC
	B = s & 65535
	C = B << 3
	a8 = int64(*(*uint8)(unsafe.Add(a, uint32(A+B+C&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a8
	b2 = *(*float64)(unsafe.Add(a, uint32(A+C+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = b2
m:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ae
	af = 4683893146046693376
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = af
	ag = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ad
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bb
	Fn9870(m, b+496, b+400, b+384, b+368)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	D = 0
	b3 = *(*float64)(unsafe.Add(a, uint32(l2)))
	bd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bd == 7 {
		goto n
	}
	f = D
o:
	if f == 0 {
		g = D
		goto p
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = aF
p:
	if g == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[39])))
	if int32(uint32(t)>>16) != g {
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	E = c + aG
	F = t & 65535
	G = F << 3
	be = int64(*(*uint8)(unsafe.Add(a, uint32(E+F+G&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = be
	b4 = *(*float64)(unsafe.Add(a, uint32(E+G+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = b4
q:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ah
	bh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bi
	Fn9881(m, b+496, b+336, b+320)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	H = 0
	b5 = *(*float64)(unsafe.Add(a, uint32(l2)))
	bj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bj == 7 {
		goto r
	}
	h = H
s:
	if h == 0 {
		i = H
		goto t
	}
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = aJ
t:
	if i == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[40])))
	if int32(uint32(u)>>16) != i {
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	I = c + aK
	J = u & 65535
	K = J << 3
	bk = int64(*(*uint8)(unsafe.Add(a, uint32(I+J+K&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bk
	b6 = *(*float64)(unsafe.Add(a, uint32(I+K+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = b6
u:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ak
	al = 4684027286465282048
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = al
	am = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aj
	bn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bn
	Fn9870(m, b+496, b+288, b+272, b+256)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bq
	L = 0
	b7 = *(*float64)(unsafe.Add(a, uint32(l2)))
	br = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if br == 7 {
		goto v
	}
	j = L
w:
	if j == 0 {
		k = L
		goto x
	}
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = aN
x:
	if k == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[41])))
	if int32(uint32(v)>>16) != k {
		goto f
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	N = c + aO
	O = v & 65535
	P = O << 3
	bs = int64(*(*uint8)(unsafe.Add(a, uint32(N+O+P&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bs
	b8 = *(*float64)(unsafe.Add(a, uint32(N+P+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = b8
y:
	an = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ao
	ap = 4631670741773844480
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ap
	aq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = an
	bv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bv
	Fn9870(m, b+496, b+224, b+208, b+192)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	Q = 0
	b9 = *(*float64)(unsafe.Add(a, uint32(l2)))
	bx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bx == 7 {
		goto z
	}
	l = Q
A:
	if l == 0 {
		n = Q
		goto B
	}
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = aR
B:
	if n == 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[42])))
	if int32(uint32(w)>>16) != n {
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	R = c + aS
	S = w & 65535
	T = S << 3
	by = int64(*(*uint8)(unsafe.Add(a, uint32(R+S+T&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = by
	ca = *(*float64)(unsafe.Add(a, uint32(R+T+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = ca
C:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = as
	at = 4681368117593505792
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = at
	au = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ar
	bB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bB
	Fn9870(m, b+496, b+160, b+144, b+128)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bE
	U = 0
	cb = *(*float64)(unsafe.Add(a, uint32(l2)))
	bF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bF == 7 {
		goto D
	}
	o = U
E:
	if o == 0 {
		p = U
		goto F
	}
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = aV
F:
	if p == 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[43])))
	if int32(uint32(x)>>16) != p {
		goto h
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	V = c + aW
	W = x & 65535
	X = W << 3
	bG = int64(*(*uint8)(unsafe.Add(a, uint32(V+W+X&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bG
	cc = *(*float64)(unsafe.Add(a, uint32(V+X+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = cc
G:
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bM
	Fn10157(m, b+512, b+96, 127912, 3926256)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	bR = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bP
	Fn9870(m, b+496, b+80, b+64, b+48)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	Y = 0
	cd = *(*float64)(unsafe.Add(a, uint32(l2)))
	bT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bT == 7 {
		goto H
	}
	q = Y
I:
	if q == 0 {
		r = Y
		goto J
	}
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = a0
J:
	if r == 0 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[44])))
	if int32(uint32(y)>>16) != r {
		goto i
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	Z = c + a1
	aa = y & 65535
	ab = aa << 3
	bU = int64(*(*uint8)(unsafe.Add(a, uint32(Z+aa+ab&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bU
	ce = *(*float64)(unsafe.Add(a, uint32(Z+ab+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = ce
K:
	av = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = av
	bX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bY
	Fn9881(m, b+496, b+16, b)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if a4 == 0 {
		goto L
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b0
M:
	m.G0 = b + 2608
	return
a:
	return
j:
	d = base.I32_trunc_sat_f64_u(b1)
	goto k
c:
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ba
	Fn9162(m, b+496, b+416, 444072, 3925824)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto m
n:
	f = base.I32_trunc_sat_f64_u(b3)
	goto o
d:
	bf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bg
	Fn9162(m, b+496, b+352, 444040, 3925896)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto q
r:
	h = base.I32_trunc_sat_f64_u(b5)
	goto s
e:
	bl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bm
	Fn9162(m, b+496, b+304, 444072, 3925968)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto u
v:
	j = base.I32_trunc_sat_f64_u(b7)
	goto w
f:
	bt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bu
	Fn9162(m, b+496, b+240, 444056, 3926040)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto y
z:
	l = base.I32_trunc_sat_f64_u(b9)
	goto A
g:
	bz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bA
	Fn9162(m, b+496, b+176, 444072, 3926112)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto C
D:
	o = base.I32_trunc_sat_f64_u(cb)
	goto E
h:
	bH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bI
	Fn9162(m, b+496, b+112, 443768, 3926184)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto G
H:
	q = base.I32_trunc_sat_f64_u(cd)
	goto I
i:
	bV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bW
	Fn9162(m, b+496, b+32, 268064, 3926328)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto K
L:
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ax
	*(*int64)(unsafe.Add(a, uint32(l0))) = ax
	goto M
}
func Fn2114(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ak, b, al, am, an, ao, t, d, u, ap, h, k, aq, c, v, ar int32
	var as, at, au, av, l, w, x, p, aw, ax, ay, y, az, z, q, aA int32
	var aB, aC, aD, aE, aF, aG, A, i, aH, n, r, aI, B, C, D, E int32
	var aJ, aK, aL, F, j, aM, o, s, aN, G, H, I, J, aO, aP, aQ int32
	var aR, aS, aT int32
	var e, K, aU, aV, aW, aX, L, aY, aZ, a0, a1, a2, a3, a4, a5, a6 int64
	var N, a7, a8, a9, ba, O, bb, bc, bd, be, bf, bg, bh, P, Q, bi int64
	var bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, R, S, bu, bv, bw int64
	var bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, T, U, f int64
	var V, bK, bL, bM, W, bN, bO, bP, bQ, bR, bS, bT, bU, X, Y, g int64
	var Z, bV, bW, bX, aa, bY, bZ, b0, b1 int64
	var ab, ac, ad, b2, ae, af, b3, ag, ah, ai, aj, b4, b5, b6, b7 float64
	ak = m.G0
	b = ak - 2816
	m.G0 = b
	if 33030144 <= uint32(b+752) {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(al-(b+752)) < 131073 {
		goto f
	}
	Fn8678(m, b+752)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
f:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = e
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(K+-1) {
		goto o
	}
	ab = *(*float64)(unsafe.Add(a, uint32(l2)))
	ac = float64(0)
	if base.F64_gt(ab, ac)|base.F64_lt(ab, ac) == 1 {
		goto g
	}
h:
	Fn10017(m, 42, 897376)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
g:
	aW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aX
	Fn8752(m, b+736, b+496)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	t = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	u = Fn10106(m, t, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+u))) = t
	ad = base.F64_convert_i32_u(u)
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = ad
	L = 72
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = L
	aY = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a0
	Fn9212(m, b+2800, b+480, b+464)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a2
	h = b + 672
	k = b + 448
	aq = m.G0
	c = aq - 48
	m.G0 = c
	v = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if v == 6 {
		goto p
	}
	if v != 33 {
		goto q
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = a4
	Fn8721(m, c+32, c+16)
	a = m.M
	a5 = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = a6
	Fn8779(m, h, c)
	a = m.M
i:
	m.G0 = c + 48
	N = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if 1 < uint64(N+-1) {
		goto r
	}
	ae = *(*float64)(unsafe.Add(a, uint32(b)+672))
	af = float64(0)
	if base.F64_gt(ae, af)|base.F64_lt(ae, af) == 1 {
		goto j
	}
k:
	Fn10017(m, 42, 243880)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	if K == 0 {
		goto h
	}
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aV
	an = Fn10003(m, b+512)
	a = m.M
	if an == 0 {
		goto h
	}
	goto g
p:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	ar = *(*int32)(unsafe.Add(a, _consts[1]))
	b2 = *(*float64)(unsafe.Add(a, uint32(k)))
	as = *(*int32)(unsafe.Add(a, uint32(ar+base.I32_trunc_sat_f64_u(b2))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as)+uint32(_consts[30]))))
	*(*float64)(unsafe.Add(a, uint32(h))) = base.F64_convert_i32_u(int32(uint32(at)>>4) & 1)
	goto i
q:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	goto i
j:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ba
	O = 72
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = O
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = ad
	bb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l2)))
	bf = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = O
	Fn9894(m, b+720, b+416, b+400, b+384, b+368)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bh
	l = *(*int32)(unsafe.Add(a, uint32(b)+728))
	if l < 6 {
		goto b
	}
	if l&2147483519 == 67 {
		goto b
	}
	b3 = *(*float64)(unsafe.Add(a, uint32(b)+720))
	w = 0
	if base.B2i32(l != 7)|base.B2i32(base.I32_trunc_sat_f64_u(b3) != w) == w {
		goto b
	}
	P = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ag = *(*float64)(unsafe.Add(a, uint32(l3)))
	ah = *(*float64)(unsafe.Add(a, uint32(b)+720))
	Q = *(*int64)(unsafe.Add(a, uint32(b)+728))
	if Q != 1 {
		goto s
	}
	if P != 1 {
		goto c
	}
	if base.F64_ne(ah, ag) != 0 {
		goto c
	}
b:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aE == 0 {
		goto t
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bJ
	T = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = T
	U = 6
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = U
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = f
	V = 7
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f
	Fn8869(m, b+2800, b+144, b+128, b+112)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bL
	aG = *(*int32)(unsafe.Add(a, uint32(b)+744))
	if aG == 0 {
		goto u
	}
	A = 0
	b4 = *(*float64)(unsafe.Add(a, uint32(b)+736))
	bM = *(*int64)(unsafe.Add(a, uint32(b)+744))
	if bM == 7 {
		goto v
	}
	i = A
w:
	if i == 0 {
		n = A
		goto x
	}
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(d+i)+6)))
	n = aH
x:
	if n == 0 {
		goto l
	}
	r = *(*int32)(unsafe.Add(a, uint32(d+n<<2&28)+uint32(_consts[45])))
	if int32(uint32(r)>>16) != n {
		goto l
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+728))
	aI = *(*int32)(unsafe.Add(a, uint32(d+i)+12))
	B = d + aI
	C = r & 65535
	D = 3
	E = C << (uint(D) % 32)
	b5 = *(*float64)(unsafe.Add(a, uint32(b)+720))
	*(*float64)(unsafe.Add(a, uint32(B+E+r&65528)+8)) = b5
	*(*uint8)(unsafe.Add(a, uint32(B+C+E&524224))) = uint8(W)
	if uint32(base.I32_wrap_i64(W)) < uint32(D) {
		goto m
	}
	Fn10056(m, i)
	a = m.M
m:
	bR = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bU
	X = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = X
	Y = 6
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = Y
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = g
	Z = 7
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	Fn8869(m, b+2800, b+64, b+48, b+32)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bW
	aL = *(*int32)(unsafe.Add(a, uint32(b)+744))
	if aL == 0 {
		goto y
	}
	F = 0
	b6 = *(*float64)(unsafe.Add(a, uint32(l0)))
	bX = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if bX == 7 {
		goto z
	}
	j = F
A:
	if j == 0 {
		o = F
		goto B
	}
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(d+j)+6)))
	o = aM
B:
	if o == 0 {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(d+o<<2&28)+uint32(_consts[46])))
	if int32(uint32(s)>>16) != o {
		goto n
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+728))
	aN = *(*int32)(unsafe.Add(a, uint32(d+j)+12))
	G = d + aN
	H = s & 65535
	I = 3
	J = H << (uint(I) % 32)
	b7 = *(*float64)(unsafe.Add(a, uint32(b)+720))
	*(*float64)(unsafe.Add(a, uint32(G+J+s&65528)+8)) = b7
	*(*uint8)(unsafe.Add(a, uint32(G+H+J&524224))) = uint8(aa)
	if uint32(base.I32_wrap_i64(aa)) < uint32(I) {
		goto e
	}
	Fn10056(m, j)
	a = m.M
e:
	m.G0 = b + 2816
	return
r:
	if N == 0 {
		goto k
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a8
	au = Fn10003(m, b+432)
	a = m.M
	if au == 0 {
		goto k
	}
	goto j
c:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = br
	Fn10157(m, b+704, b+288, 376, 6134352)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	y = l + -6
	if 27 < uint32(y) {
		goto d
	}
	if int32(1)<<(uint(y)%32)&134217731 == 0 {
		goto d
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bt
	Fn8763(m, b+640, b+272)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	ai = *(*float64)(unsafe.Add(a, uint32(b)+640))
	R = *(*int64)(unsafe.Add(a, uint32(b)+712))
	aj = *(*float64)(unsafe.Add(a, uint32(b)+704))
	S = *(*int64)(unsafe.Add(a, uint32(b)+648))
	if S != 1 {
		goto C
	}
	if R != 1 {
		goto b
	}
	if base.F64_eq(ai, aj) != 0 {
		goto d
	}
	goto b
s:
	x = base.I32_wrap_i64(P)
	p = base.I32_wrap_i64(Q)
	if p&-129 != 67 {
		goto D
	}
	if x&-129 == 67 {
		goto E
	}
D:
	if p != x {
		goto c
	}
	if p != 4 {
		goto F
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bl
	aw = Fn10146(m, b+352, b+336)
	a = m.M
	if aw != 0 {
		goto c
	}
	goto b
E:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bp
	ax = Fn10130(m, b+320, b+304)
	a = m.M
	if ax != 0 {
		goto b
	}
	goto c
F:
	if base.I32_trunc_sat_f64_u(ah) != base.I32_trunc_sat_f64_u(ag) {
		goto c
	}
	goto b
d:
	bC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bD
	Fn8763(m, b+624, b+192)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bH
	Fn9299(m, b+2800, b+176, b+160)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto b
C:
	z = base.I32_wrap_i64(R)
	q = base.I32_wrap_i64(S)
	if q&-129 != 67 {
		goto G
	}
	if z&-129 == 67 {
		goto H
	}
G:
	if q != z {
		goto b
	}
	if q != 4 {
		goto I
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bx
	aA = Fn10146(m, b+256, b+240)
	a = m.M
	if aA == 0 {
		goto d
	}
	goto b
H:
	by = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bB
	aB = Fn10130(m, b+224, b+208)
	a = m.M
	if aB == 0 {
		goto b
	}
	goto d
I:
	if base.I32_trunc_sat_f64_u(ai) == base.I32_trunc_sat_f64_u(aj) {
		goto d
	}
	goto b
y:
	Fn10017(m, 42, 96824)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn10017(m, 42, 96824)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn10017(m, 43, 262008)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	i = base.I32_trunc_sat_f64_u(b4)
	goto w
l:
	bN = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bQ
	Fn9166(m, b+2800, b+96, 897200, b+80, 6134424, 1)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto m
z:
	j = base.I32_trunc_sat_f64_u(b6)
	goto A
n:
	bY = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b))) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b1
	Fn9166(m, b+2800, b+16, 897232, b, 6134496, 1)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn2763(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ab, b, ac, ad, n, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int32
	var e, ap, d, o, aq, ar, p, as, at, au, q, av, aw, ax, r, ay int32
	var az, aA, f, aB, aC, g, aD, aE, s, aF, aG, aH, t, aI, aJ, aK int32
	var u int32
	var c, h, aL, aM, v, aN, aO, w, x, aP, aQ, y, z, aR, aS, aT int64
	var aU, aV, aW, A, B, aX, aY, aZ, a0, a1, a2, a3, a4, C, D, E int64
	var F, a5, a6, G, H, I, a7, a8, J, K, a9, ba, L, N, bb, bc int64
	var O, bd, be, i, bf, bg, bh, bi, bj, j, bk, bl, bm, bn, P, bo int64
	var bp, Q, bq, br, R, S, T, U, bs, bt, bu, bv, bw, bx int64
	var by, V, W, bz, bA, bB, bC, X, Y, k, Z, l, aa float64
	ab = m.G0
	b = ab - 2688
	m.G0 = b
	if 33030144 <= uint32(b+624) {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ac-(b+624)) < 131073 {
		goto e
	}
	Fn8678(m, b+624)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
e:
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
	h = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if h == c {
		goto c
	}
	by = *(*float64)(unsafe.Add(a, uint32(l1)))
	n = base.I32_trunc_sat_f64_u(by)
	if h != 7 {
		goto l
	}
	if n == 0 {
		goto c
	}
l:
	if base.I32_wrap_i64(h) != 72 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 1
	ae = *(*int32)(unsafe.Add(a, _consts[1]))
	af = *(*int32)(unsafe.Add(a, uint32(ae+n)))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(af)
n:
	v = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if 1 < uint64(v+-1) {
		goto o
	}
	V = *(*float64)(unsafe.Add(a, uint32(b)+608))
	W = float64(0)
	if base.F64_gt(V, W)|base.F64_lt(V, W) != 1 {
		goto c
	}
p:
	w = 1
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = w
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = x
	aP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = w
	Fn9878(m, b+592, b+400, b+384)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if y == 0 {
		goto q
	}
	if y != 7 {
		goto f
	}
	bz = *(*float64)(unsafe.Add(a, uint32(b)+592))
	if base.I32_trunc_sat_f64_u(bz) != 0 {
		goto f
	}
q:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = z
r:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aW
	ak = Fn10129(m, b+352, 97960, 17)
	a = m.M
	if ak != 0 {
		goto s
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if A == 0 {
		goto t
	}
	if A != 7 {
		goto g
	}
	bA = *(*float64)(unsafe.Add(a, uint32(b)+592))
	if base.I32_trunc_sat_f64_u(bA) != 0 {
		goto g
	}
t:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = B
u:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a2
	am = Fn10129(m, b+320, 97912, 20)
	a = m.M
	if am == 0 {
		goto v
	}
s:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a4
	Fn10157(m, b+2672, b+304, 127160, 3599016)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = C
v:
	E = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if E == 0 {
		goto w
	}
	if E != 7 {
		goto h
	}
	bB = *(*float64)(unsafe.Add(a, uint32(b)+592))
	if base.I32_trunc_sat_f64_u(bB) != 0 {
		goto h
	}
w:
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = F
x:
	e = *(*int32)(unsafe.Add(a, uint32(b)+616))
	if e|128 != 195 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, _consts[1]))
	bC = *(*float64)(unsafe.Add(a, uint32(b)+608))
	d = ap + base.I32_trunc_sat_f64_u(bC)
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	switch o + -10 {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto b
	case 3:
		goto A
	default:
	}
	if o != 20 {
		goto b
	}
	if e != 195 {
		goto B
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	s = aD
C:
	if s != 84 {
		goto b
	}
	P = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = P
	bo = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bp
	Q = 4689050267897823232
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = P
	aF = Fn10130(m, b+176, b+160)
	a = m.M
	if aF == 0 {
		goto b
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = br
	Fn10157(m, b+2672, b+144, 133880, 3599160)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = R
	Fn10157(m, b+2672, b+128, 97528, 3599232)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = T
	t = Fn10129(m, b+112, 102208, 10)
	a = m.M
	if t != 0 {
		u = t
		goto D
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bt
	Fn10157(m, b+544, b+96, 133880, 3599304)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bv
	Fn10157(m, b+528, b+80, 97528, 3599376)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bx
	aK = Fn10129(m, b+64, 102056, 14)
	a = m.M
	u = aK
D:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(u)
d:
	m.G0 = b + 2688
	return
a:
	return
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto d
m:
	aL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aM
	Fn9872(m, b+608, b+432)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto n
o:
	if v == 0 {
		goto c
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aO
	ah = Fn10003(m, b+416)
	a = m.M
	if ah != 0 {
		goto p
	}
	goto c
f:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aS
	Fn10157(m, b+576, b+368, 97528, 3598872)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aU
	goto r
g:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aY
	Fn10157(m, b+560, b+336, 97528, 3598944)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = a0
	goto u
h:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a6
	Fn10157(m, b+2672, b+288, 97528, 3599088)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = G
	goto x
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto d
y:
	if e != 195 {
		goto E
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	r = aw
F:
	if r != 73 {
		goto b
	}
	N = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = N
	bb = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bc
	O = 4681760093488807936
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = N
	ay = Fn10130(m, b+272, b+256)
	a = m.M
	if ay == 0 {
		goto b
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = be
	Fn10157(m, b+2672, b+240, 127912, 3599448)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = i
	bf = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bf
	if 1 < uint64(i+-1) {
		goto G
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+576))
	Y = float64(0)
	f = base.F64_gt(X, Y) | base.F64_lt(X, Y)
i:
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 2
	k = base.F64_convert_i32_s(f)
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = k
	Z = float64(0)
	if base.F64_gt(k, Z)|base.F64_lt(k, Z) != 0 {
		goto H
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bj
	Fn10157(m, b+2672, b+208, 128088, 3599520)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	l = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	j = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = l
	if 1 < uint64(j+-1) {
		goto I
	}
	aa = float64(0)
	g = base.F64_gt(l, aa) | base.F64_lt(l, aa)
j:
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_s(g)
H:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bn
	goto d
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto d
A:
	if e != 195 {
		goto J
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	q = at
K:
	if q != 83 {
		goto b
	}
	K = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = K
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ba
	L = 4682098193314349056
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = K
	av = Fn10130(m, b+48, b+32)
	a = m.M
	if av == 0 {
		goto b
	}
	goto k
z:
	if e != 195 {
		goto L
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	p = aq
M:
	if p != 82 {
		goto b
	}
	I = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = I
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a8
	J = 4681883788546932736
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = J
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	as = Fn10130(m, b+16, b)
	a = m.M
	if as != 0 {
		goto k
	}
	goto b
L:
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	p = ar
	goto M
J:
	au = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	q = au
	goto K
E:
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	r = ax
	goto F
G:
	if base.B2i32(i == 0) != 0 {
		f = 0
		goto i
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bh
	aA = Fn10003(m, b+224)
	a = m.M
	f = aA
	goto i
I:
	if base.B2i32(j == 0) != 0 {
		g = 0
		goto j
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bl
	aC = Fn10003(m, b+192)
	a = m.M
	g = aC
	goto j
B:
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	s = aE
	goto C
}
func Fn3171(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ah, b, ai, aj, y, c, e, ak, f, r, al, z, A, B, am, an int32
	var C, g, ao, h, s, ap, D, E, F, aq, G, i, ar, j, t, as int32
	var H, I, J, at, K, k, au, l, u, av, L, N, O, aw, ax, ay int32
	var P, n, az, o, v, aA, Q, R, S, aB, aC, aD, aE, aF, aG, aH int32
	var T, p, aI, q, w, aJ, U, V, W, aK, aL, aM, aN int32
	var d, aO, aP, aQ, aR, X, Y, Z, aa, aS, aT, aU, aV, aW, aX, aY int64
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, x, ba, bb, bc, bd int64
	var be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, ab int64
	var ac, bt, bu, bv, bw, bx, by, ad, ae, bz, bA, bB, bC, bD, bE, bF int64
	var bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, af, ag, bT int64
	var bU, bV, bW, bX, bY int64
	var bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb float64
	ah = m.G0
	b = ah - 2736
	m.G0 = b
	if 33030144 <= uint32(b+688) {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ai-(b+688)) < 131073 {
		goto b
	}
	Fn8678(m, b+688)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = d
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
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d
	y = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	bZ = *(*float64)(unsafe.Add(a, uint32(l1)))
	aO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aO == 7 {
		goto k
	}
	e = y
l:
	if e == 0 {
		f = y
		goto m
	}
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = ak
m:
	if f == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[47])))
	if int32(uint32(r)>>16) != f {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	z = c + al
	A = r & 65535
	B = A << 3
	aP = int64(*(*uint8)(unsafe.Add(a, uint32(z+A+B&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aP
	b0 = *(*float64)(unsafe.Add(a, uint32(z+B+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = b0
n:
	X = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = Y
	Z = 4686498713726615552
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = Z
	aa = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = Y
	aS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = Z
	aW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aX
	Fn9933(m, b+672, b+464, b+448, b+432, b+416, b+400)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aZ
	C = 0
	b1 = *(*float64)(unsafe.Add(a, uint32(l1)))
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a0 == 7 {
		goto o
	}
	g = C
p:
	if g == 0 {
		h = C
		goto q
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = ao
q:
	if h == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[48])))
	if int32(uint32(s)>>16) != h {
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	D = c + ap
	E = s & 65535
	F = E << 3
	a1 = int64(*(*uint8)(unsafe.Add(a, uint32(D+E+F&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a1
	b2 = *(*float64)(unsafe.Add(a, uint32(D+F+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = b2
r:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = a5
	G = 0
	b3 = *(*float64)(unsafe.Add(a, uint32(l1)))
	a6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a6 == 7 {
		goto s
	}
	i = G
t:
	if i == 0 {
		j = G
		goto u
	}
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = ar
u:
	if j == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[49])))
	if int32(uint32(t)>>16) != j {
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	H = c + as
	I = t & 65535
	J = I << 3
	a7 = int64(*(*uint8)(unsafe.Add(a, uint32(H+I+J&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a7
	b4 = *(*float64)(unsafe.Add(a, uint32(H+J+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = b4
v:
	x = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = x
	ba = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ba
	if x == 0 {
		goto f
	}
	if x != 7 {
		goto w
	}
	b5 = *(*float64)(unsafe.Add(a, uint32(b)+640))
	if base.I32_trunc_sat_f64_u(b5) == 0 {
		goto f
	}
w:
	K = 0
	b6 = *(*float64)(unsafe.Add(a, uint32(l1)))
	bb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bb == 7 {
		goto x
	}
	k = K
y:
	if k == 0 {
		l = K
		goto z
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = au
z:
	if l == 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[50])))
	if int32(uint32(u)>>16) != l {
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	L = c + av
	N = u & 65535
	O = N << 3
	bc = int64(*(*uint8)(unsafe.Add(a, uint32(L+N+O&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bc
	b7 = *(*float64)(unsafe.Add(a, uint32(L+O+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = b7
A:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bi
	Fn10157(m, b+608, b+336, 128016, 3327576)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bm = *(*int64)(unsafe.Add(a, uint32(l1)))
	bn = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bl
	Fn9870(m, b+592, b+320, b+304, b+288)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	P = 0
	b8 = *(*float64)(unsafe.Add(a, uint32(l1)))
	bp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bp == 7 {
		goto B
	}
	n = P
C:
	if n == 0 {
		o = P
		goto D
	}
	az = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = az
D:
	if o == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[51])))
	if int32(uint32(v)>>16) != o {
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	Q = c + aA
	R = v & 65535
	S = R << 3
	bq = int64(*(*uint8)(unsafe.Add(a, uint32(Q+R+S&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bq
	b9 = *(*float64)(unsafe.Add(a, uint32(Q+S+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = b9
E:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ab
	Fn10157(m, b+560, b+256, 128040, 3327720)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = by
	Fn9874(m, b+544, b+240, b+224, b+208)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	ad = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ad
	ae = 4684437129424535552
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ae
	bz = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	bE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bD
	bF = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bG
	Fn9933(m, b+512, b+192, b+176, b+160, b+144, b+128)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if aF == 0 {
		goto F
	}
	bH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bK
	Fn9166(m, b+672, b+112, 3152, b+96, 3327792, 1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bM
	Fn9907(m, b+512, b+80)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bO
	T = 0
	ca = *(*float64)(unsafe.Add(a, uint32(l1)))
	bP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bP == 7 {
		goto G
	}
	p = T
H:
	if p == 0 {
		q = T
		goto I
	}
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = aI
I:
	if q == 0 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[52])))
	if int32(uint32(w)>>16) != q {
		goto i
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	U = c + aJ
	V = w & 65535
	W = V << 3
	bQ = int64(*(*uint8)(unsafe.Add(a, uint32(U+V+W&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bQ
	cb = *(*float64)(unsafe.Add(a, uint32(U+W+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = cb
j:
	af = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	bT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bY
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	aL = m.ExcPending
	if aL == 0 {
		m.G0 = b + 2736
		return
	}
a:
	return
k:
	e = base.I32_trunc_sat_f64_u(bZ)
	goto l
c:
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aR
	Fn9162(m, b+672, b+480, 267784, 3327288)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto n
o:
	g = base.I32_trunc_sat_f64_u(b1)
	goto p
d:
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a3
	Fn9162(m, b+512, b+384, 267784, 3327360)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto r
s:
	i = base.I32_trunc_sat_f64_u(b3)
	goto t
e:
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a9
	Fn9162(m, b+512, b+368, 45304, 3327432)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto v
F:
	Fn10017(m, 42, 96824)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn10017(m, 42, 97192)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	k = base.I32_trunc_sat_f64_u(b6)
	goto y
g:
	bd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = be
	Fn9162(m, b+512, b+352, 262328, 3327504)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto A
B:
	n = base.I32_trunc_sat_f64_u(b8)
	goto C
h:
	br = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bs
	Fn9162(m, b+512, b+272, 245536, 3327648)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto E
G:
	p = base.I32_trunc_sat_f64_u(ca)
	goto H
i:
	bR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bS
	Fn9162(m, b+512, b+64, 245008, 3327864)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn3457(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ay, b, az, aA, I, c, aB, J, j, aC, k, v, aD, K, L, N int32
	var aE, O, P, l, aF, n, w, aG, Q, R, S, aH, T, o, aI, p int32
	var x, aJ, U, V, W, aK, aL, aM, aN, X, Y, q, aO, r, y, aP int32
	var Z, aa, ab, aQ, ac, s, aR, t, z, aS, ad, ae, af, aT, aU, h int32
	var u, aV, e, ag, aW, aX, aY, aZ, a0, a1, a2, a3 int32
	var d, a4, a5, a6, a7, a8, a9, A, ba, bb, bc, bd, B, be, bf, bg int64
	var bh, bi, C, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, D, bt, bu int64
	var bv, bw, ah, bx, by, bz, bA, bB, ai, bC, bD, bE, bF, bG, bH, E int64
	var bI, bJ, bK, bL, bM, bN, aj, bO, bP, bQ, bR, bS, bT, bU, bV, ak int64
	var al, am, bW, F, an, ao, ap, bX, G, aq, ar, as, bY, H, at, au int64
	var bZ, b0 int64
	var b1, b2, b3, i, b4, b5, b6, b7, b8, b9, av, ca, f, cb, cc, cd float64
	var ce, cf, cg, ch, g, ci, aw, ax float64
	ay = m.G0
	b = ay - 2544
	m.G0 = b
	if 33030144 <= uint32(b+496) {
		goto e
	}
	az = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(az-(b+496)) < 131073 {
		goto e
	}
	Fn8678(m, b+496)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
e:
	d = 0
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
	I = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	aB = *(*int32)(unsafe.Add(a, uint32(c+l1)))
	J = c + aB
	b1 = *(*float64)(unsafe.Add(a, uint32(J)+8))
	a4 = int64(*(*uint8)(unsafe.Add(a, uint32(J)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a4
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = b1
	b2 = *(*float64)(unsafe.Add(a, uint32(l2)))
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a5 == 7 {
		goto r
	}
	j = I
s:
	if j == 0 {
		k = I
		goto t
	}
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = aC
t:
	if k == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[53])))
	if int32(uint32(v)>>16) != k {
		goto f
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	K = c + aD
	L = v & 65535
	N = L << 3
	a6 = int64(*(*uint8)(unsafe.Add(a, uint32(K+L+N&524224))))
	O = K + N + v&65528 + 8
	A = a6
u:
	P = 0
	b3 = *(*float64)(unsafe.Add(a, uint32(l2)))
	ba = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ba == 7 {
		goto v
	}
	l = P
w:
	if l == 0 {
		n = P
		goto x
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = aF
x:
	i = *(*float64)(unsafe.Add(a, uint32(O)))
	if n == 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[54])))
	if int32(uint32(w)>>16) != n {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	Q = c + aG
	R = w & 65535
	S = R << 3
	bb = int64(*(*uint8)(unsafe.Add(a, uint32(Q+R+S&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bb
	b4 = *(*float64)(unsafe.Add(a, uint32(Q+S+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = b4
y:
	B = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = B
	be = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = be
	T = 0
	b5 = *(*float64)(unsafe.Add(a, uint32(l2)))
	bf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bf == 7 {
		goto z
	}
	o = T
A:
	if o == 0 {
		p = T
		goto B
	}
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = aI
B:
	b6 = *(*float64)(unsafe.Add(a, uint32(b)+464))
	if p == 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[55])))
	if int32(uint32(x)>>16) != p {
		goto h
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	U = c + aJ
	V = x & 65535
	W = V << 3
	bg = int64(*(*uint8)(unsafe.Add(a, uint32(U+V+W&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bg
	b7 = *(*float64)(unsafe.Add(a, uint32(U+W+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = b7
C:
	C = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = C
	bj = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bj
	if base.I32_wrap_i64(B) == 4 {
		goto D
	}
	if C&4294967295 != 4 {
		goto E
	}
D:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bn
	Fn9070(m, b+368, 1, b+216, b+200)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+376))
	b8 = *(*float64)(unsafe.Add(a, uint32(b)+368))
	D = bo
	f = b8
F:
	Y = 0
	cb = *(*float64)(unsafe.Add(a, uint32(l2)))
	bt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bt == 7 {
		goto G
	}
	q = Y
H:
	if q == 0 {
		r = Y
		goto I
	}
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = aO
I:
	if r == 0 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[56])))
	if int32(uint32(y)>>16) != r {
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	Z = c + aP
	aa = y & 65535
	ab = aa << 3
	bu = int64(*(*uint8)(unsafe.Add(a, uint32(Z+aa+ab&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bu
	cc = *(*float64)(unsafe.Add(a, uint32(Z+ab+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = cc
J:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ah
	bx = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bx
	ac = 0
	cd = *(*float64)(unsafe.Add(a, uint32(l2)))
	by = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if by == 7 {
		goto K
	}
	s = ac
L:
	if s == 0 {
		t = ac
		goto M
	}
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = aR
M:
	ce = *(*float64)(unsafe.Add(a, uint32(b)+432))
	if t == 0 {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[57])))
	if int32(uint32(z)>>16) != t {
		goto j
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	ad = c + aS
	ae = z & 65535
	af = ae << 3
	bz = int64(*(*uint8)(unsafe.Add(a, uint32(ad+ae+af&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bz
	cf = *(*float64)(unsafe.Add(a, uint32(ad+af+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = cf
N:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ai
	bC = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bC
	if ah != 1 {
		goto k
	}
	if ai != 1 {
		goto k
	}
	cg = *(*float64)(unsafe.Add(a, uint32(b)+416))
	E = 1
	g = base.F64_add(ce, cg)
O:
	bI = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bJ
	h = b + 336
	u = b + 120
	aV = m.G0
	e = aV - 48
	m.G0 = e
	ag = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if ag == 6 {
		goto P
	}
	if ag != 33 {
		goto Q
	}
	bK = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bL
	Fn8721(m, e+32, e+16)
	a = m.M
	bM = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e))) = bN
	Fn8779(m, h, e)
	a = m.M
l:
	m.G0 = e + 48
	aj = *(*int64)(unsafe.Add(a, uint32(b)+344))
	if 1 < uint64(aj+-1) {
		goto R
	}
	aw = *(*float64)(unsafe.Add(a, uint32(b)+336))
	ax = float64(0)
	if base.F64_gt(aw, ax)|base.F64_lt(aw, ax) == 1 {
		goto m
	}
n:
	Fn10017(m, 42, 243456)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
r:
	j = base.I32_trunc_sat_f64_u(b2)
	goto s
f:
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a8
	Fn9162(m, b+368, b+296, 125896, 3001128)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	O = b + 368
	A = a9
	goto u
v:
	l = base.I32_trunc_sat_f64_u(b3)
	goto w
g:
	bc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bd
	Fn9162(m, b+368, b+280, 125312, 3001200)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto y
z:
	o = base.I32_trunc_sat_f64_u(b5)
	goto A
h:
	bh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bi
	Fn9162(m, b+368, b+264, 125880, 3001272)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto C
E:
	if B == 1 {
		av = b6
		goto S
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bq
	Fn9067(m, b+368, b+248)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	b9 = *(*float64)(unsafe.Add(a, uint32(b)+368))
	av = b9
S:
	if C == 1 {
		X = b + 448
		goto T
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bs
	Fn9067(m, b+352, b+232)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	X = b + 352
T:
	ca = *(*float64)(unsafe.Add(a, uint32(X)))
	D = 1
	f = base.F64_sub(av, ca)
	goto F
G:
	q = base.I32_trunc_sat_f64_u(cb)
	goto H
i:
	bv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bw
	Fn9162(m, b+368, b+184, 125312, 3001344)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto J
K:
	s = base.I32_trunc_sat_f64_u(cd)
	goto L
j:
	bA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bB
	Fn9162(m, b+368, b+168, 262312, 3001416)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto N
k:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bG
	Fn9558(m, b+368, b+152, b+136)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+376))
	ch = *(*float64)(unsafe.Add(a, uint32(b)+368))
	E = bH
	g = ch
	goto O
P:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	aW = *(*int32)(unsafe.Add(a, _consts[1]))
	ci = *(*float64)(unsafe.Add(a, uint32(u)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW+base.I32_trunc_sat_f64_u(ci))))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+uint32(_consts[30]))))
	*(*float64)(unsafe.Add(a, uint32(h))) = base.F64_convert_i32_u(int32(uint32(aY)>>4) & 1)
	goto l
Q:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	goto l
m:
	Fn9120(m, b+400, 3)
	a = m.M
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bR
	Fn10157(m, b+384, b+88, 376, 3001488)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bV
	Fn9306(m, b+368, b+72, b+56)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	ak = A + -1
	if 3 < uint64(ak) {
		goto b
	}
	switch base.I32_wrap_i64(ak) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto U
	}
	al = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(al) {
		goto V
	}
	am = al
W:
	F = am
o:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = F
	an = D + -1
	if 3 < uint64(an) {
		goto c
	}
	switch base.I32_wrap_i64(an) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto X
	}
	ao = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(ao) {
		goto Y
	}
	ap = ao
Z:
	G = ap
p:
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = G
	aq = E + -1
	if 3 < uint64(aq) {
		goto d
	}
	switch base.I32_wrap_i64(aq) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto aa
	}
	ar = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(ar) {
		goto ab
	}
	as = ar
ac:
	H = as
q:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = H
	at = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = au
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = au
	Fn9895(m, l0, b+40, b+24, b+8, 3, b+312)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	m.G0 = b + 2544
	return
R:
	if aj == 0 {
		goto n
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bP
	aZ = Fn10003(m, b+104)
	a = m.M
	if aZ == 0 {
		goto n
	}
	goto m
b:
	F = A<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto o
U:
	if base.F64_ge(i, float64(0)) == 0 {
		goto ad
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto b
	}
ad:
	bW = Fn9997(m, i)
	a = m.M
	F = bW
	goto o
V:
	am = 9221120237041090560
	goto W
c:
	G = D<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto p
X:
	if base.F64_ge(f, float64(0)) == 0 {
		goto ae
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto c
	}
ae:
	bX = Fn9997(m, f)
	a = m.M
	G = bX
	goto p
Y:
	ap = 9221120237041090560
	goto Z
d:
	H = E<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto q
aa:
	if base.F64_ge(g, float64(0)) == 0 {
		goto af
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto d
	}
af:
	bY = Fn9997(m, g)
	a = m.M
	H = bY
	goto q
ab:
	as = 9221120237041090560
	goto ac
}
func Fn3496(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var O, b, P, Q, R, g, h, S, T, U, p, n, q, d, r, V int32
	var W, s, X, o, Y, Z, aa, t, ab, ac, ad, i, ae, af, ag, ah int32
	var ai, aj, ak, al, am, an, ao int32
	var c, u, v, ap, aq, ar, as, at, au, w, x, av, aw, ax, ay, e int64
	var az, aA, aB, aC, f, y, z, aD, aE, aF, aG, aH, A, B, C, aI int64
	var D, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, j, aU, aV, aW int64
	var aX, aY, aZ, a0, a1, a2, a3, E, a4, a5, a6, a7, F, G, a8, a9 int64
	var ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, k, bo int64
	var bp, bq, br, bs, bt, bu, bv, H, I, l, bw, bx, by, bz, bA, bB int64
	var bC, bD, bE, bF, bG, J, K, bH, L, N float64
	O = m.G0
	b = O - 2912
	m.G0 = b
	if 33030144 <= uint32(b+864) {
		goto j
	}
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(P-(b+864)) < 131073 {
		goto j
	}
	Fn8678(m, b+864)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
j:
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
	R = 0
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	h = g + l1
	u = int64(*(*uint8)(unsafe.Add(a, uint32(h)+256)))
	bC = *(*float64)(unsafe.Add(a, uint32(h)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = u
	v = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[58]))))
	bD = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[59])))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = u
	ap = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ar = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = v
	as = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aq
	Fn9876(m, b+816, b+544, b+528, b+512, b+496)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = au
	Fn9921(m, b+800, b+480)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = w
	x = int64(*(*uint32)(unsafe.Add(a, uint32(b)+808)))
	if x == 72 {
		goto m
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aw
	Fn9115(m, b+784, b+464)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ay
	Fn10116(m, b+448)
	a = m.M
m:
	bE = *(*float64)(unsafe.Add(a, uint32(b)+800))
	p = base.I32_trunc_sat_f64_u(bE)
	n = g + p
	bF = *(*float64)(unsafe.Add(a, uint32(l2)))
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	d = R
n:
	if x != 72 {
		goto o
	}
	r = *(*int32)(unsafe.Add(a, uint32(n)))
	if r <= d {
		goto b
	}
	if uint32(r) <= uint32(d) {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(V) <= uint32(d) {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(n)+4))
	e = *(*int64)(unsafe.Add(a, uint32(g+W+d<<3)))
	if e == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(e) {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = e
d:
	C = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = C
	aI = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aI
	if base.I32_wrap_i64(C) != 0 {
		goto q
	}
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(p)
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = D
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aJ
	Fn9424(m, b+752, b+384, d)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
q:
	i = d + 1
e:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aL
	if q == 81 {
		goto r
	}
	if q != 72 {
		goto s
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(bF))+12))
	if ae == 0 {
		goto t
	}
	aM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aN
	Fn10157(m, b+704, b+224, 296120, 5909640)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aR = *(*int64)(unsafe.Add(a, uint32(l2)))
	aS = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aQ
	Fn9870(m, b+720, b+208, b+192, b+176)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
u:
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = a1
k:
	H = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = I
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = l
	bw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	bA = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	Fn9876(m, b+656, b+48, b+32, b+16, b)
	a = m.M
	ao = m.ExcPending
	if ao == 0 {
		d = i
		goto n
	}
a:
	return
c:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = B
	goto d
b:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+792))
	if aF != 0 {
		goto v
	}
	bH = *(*float64)(unsafe.Add(a, uint32(b)+784))
	if base.I32_trunc_sat_f64_u(bH) == 0 {
		goto w
	}
v:
	Fn10117(m)
	a = m.M
	aG = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aH
	Fn9116(m, b+656, b+400)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
w:
	A = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
	m.G0 = b + 2912
	return
o:
	az = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aA
	Fn9207(m, b+656, b+432)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aC
	bG = *(*float64)(unsafe.Add(a, uint32(b)+784))
	o = g + base.I32_trunc_sat_f64_u(bG)
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(Y) < 3 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if uint32(Z) <= 2 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(o)+4))
	f = *(*int64)(unsafe.Add(a, uint32(g+aa)+16))
	if f == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(f) {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = f
g:
	z = *(*int64)(unsafe.Add(a, uint32(b)+632))
	if 1 < uint64(z+-1) {
		goto y
	}
	J = *(*float64)(unsafe.Add(a, uint32(b)+624))
	K = float64(0)
	if base.F64_gt(J, K)|base.F64_lt(J, K) != 1 {
		i = d
		goto e
	}
	goto b
p:
	if e&4398046511104 != 0 {
		s = b + 656
		*(*int64)(unsafe.Add(a, uint32(s)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(s))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto d
f:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = y
	goto g
x:
	if f&4398046511104 != 0 {
		t = b + 624
		*(*int64)(unsafe.Add(a, uint32(t)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(t))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto g
y:
	if z == 0 {
		i = d
		goto e
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aE
	ab = Fn10003(m, b+416)
	a = m.M
	if ab == 0 {
		i = d
		goto e
	}
	goto b
l:
	bu = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bv
	goto k
h:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = k
	bo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = k
	Fn9626(m, b+656, b+272, b+256, b+240)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bt
	goto l
s:
	be = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bf
	Fn10157(m, b+688, b+112, 296120, 6316440)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bj = *(*int64)(unsafe.Add(a, uint32(l2)))
	bk = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bi
	Fn9870(m, b+656, b+96, b+80, b+64)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bn
	goto k
r:
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a3
	Fn8778(m, b+592, b+368)
	a = m.M
	E = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if 1 < uint64(E+-1) {
		goto z
	}
	L = *(*float64)(unsafe.Add(a, uint32(b)+592))
	N = float64(0)
	if base.F64_gt(L, N)|base.F64_lt(L, N) == 1 {
		goto i
	}
	goto h
t:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = j
	aU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
	Fn8725(m, b+656, b+160, b+144, b+128)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aZ
	goto u
i:
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a7
	Fn10157(m, b+656, b+336, 296120, 5909712)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = F
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	ba = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a8
	Fn9870(m, b+656, b+320, b+304, b+288)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bd
	goto l
z:
	if E == 0 {
		goto h
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a5
	ai = Fn10003(m, b+352)
	a = m.M
	if ai == 0 {
		goto h
	}
	goto i
	goto i
}
func Fn4137(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var az, b, aA, aB, C, c, g, aC, h, t, aD, D, E, F, aE, aF int32
	var G, i, aG, j, u, aH, H, I, J, aI, aJ, K, k, aK, l, v int32
	var aL, L, N, O, aM, aN, P, n, aO, o, w, aP, Q, R, S, aQ int32
	var aR, aS, aT, T, d, aU, p, x, aV, U, V, W, X, aW, Y, q int32
	var aX, r, y, aY, Z, aa, ab, aZ, a0, a1, a2 int32
	var s, a3, a4, a5, a6, a7, a8, ac, ad, ae, af, a9, ba, bb, bc, bd int64
	var be, ag, ah, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, ai, bq int64
	var br, bs, aj, ak, al, am, bt, bu, an, ao, ap, aq, ar, bv, z, as int64
	var at, au, bw, A, B, bx, by, bz, bA, bB, bC, bD, av, bE, bF, bG int64
	var bH, bI, bJ, bK, bL, aw, ax, bM, bN, bO, bP, bQ, bR, ay int64
	var bS, bT, bU, bV, bW, bX, bY, e, bZ, f, b0, b1, b2, b3 float64
	az = m.G0
	b = az - 2576
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aA-(b+512)) < 131073 {
		goto d
	}
	Fn8678(m, b+512)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
d:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = s
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a4
	C = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	bS = *(*float64)(unsafe.Add(a, uint32(l2)))
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a5 == 7 {
		goto n
	}
	g = C
o:
	if g == 0 {
		h = C
		goto p
	}
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = aC
p:
	if h == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[60])))
	if int32(uint32(t)>>16) != h {
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	D = c + aD
	E = t & 65535
	F = E << 3
	a6 = int64(*(*uint8)(unsafe.Add(a, uint32(D+E+F&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = a6
	bT = *(*float64)(unsafe.Add(a, uint32(D+F+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = bT
q:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ad
	ae = 4630826316843712512
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ae
	af = 1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ac
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ba = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a9
	Fn9870(m, b+2560, b+320, b+304, b+288)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	G = 0
	bU = *(*float64)(unsafe.Add(a, uint32(l2)))
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bb == 7 {
		goto r
	}
	i = G
s:
	if i == 0 {
		j = G
		goto t
	}
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = aG
t:
	if j == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[61])))
	if int32(uint32(u)>>16) != j {
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	H = c + aH
	I = u & 65535
	J = I << 3
	bc = int64(*(*uint8)(unsafe.Add(a, uint32(H+I+J&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = bc
	bV = *(*float64)(unsafe.Add(a, uint32(H+J+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = bV
u:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ag
	bf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bg
	Fn9881(m, b+464, b+256, b+240)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	K = 0
	bW = *(*float64)(unsafe.Add(a, uint32(l2)))
	bh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bh == 7 {
		goto v
	}
	k = K
w:
	if k == 0 {
		l = K
		goto x
	}
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = aK
x:
	if l == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[62])))
	if int32(uint32(v)>>16) != l {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	L = c + aL
	N = v & 65535
	O = N << 3
	bi = int64(*(*uint8)(unsafe.Add(a, uint32(L+N+O&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = bi
	bX = *(*float64)(unsafe.Add(a, uint32(L+O+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = bX
y:
	bl = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bo
	Fn10157(m, b+2560, b+208, 124488, 3802488)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	P = 0
	bY = *(*float64)(unsafe.Add(a, uint32(l2)))
	bp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bp == 7 {
		goto z
	}
	n = P
A:
	if n == 0 {
		o = P
		goto B
	}
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = aO
B:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	e = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	if o == 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[63])))
	if int32(uint32(w)>>16) != o {
		goto h
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	Q = c + aP
	R = w & 65535
	S = R << 3
	bq = int64(*(*uint8)(unsafe.Add(a, uint32(Q+R+S&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = bq
	bZ = *(*float64)(unsafe.Add(a, uint32(Q+S+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = bZ
C:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ak
	al = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = al
	am = 4662254757212061696
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aj
	bt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bt
	Fn9870(m, b+2560, b+176, b+160, b+144)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	an = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	f = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	ap = ai + -1
	if 3 < uint64(ap) {
		goto b
	}
	switch base.I32_wrap_i64(ap) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto D
	}
	aq = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(aq) {
		goto E
	}
	ar = aq
F:
	z = ar
i:
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = z
	as = ao + -1
	if 3 < uint64(as) {
		goto c
	}
	switch base.I32_wrap_i64(as) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto G
	}
	at = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(at) {
		goto H
	}
	au = at
I:
	A = au
j:
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = -2234207627640831
	B = -2251799813685248
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = A
	bx = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bA = *(*int64)(unsafe.Add(a, uint32(l2)))
	bB = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bz
	Fn9895(m, b+2560, b+128, b+112, b+96, 6, b+352)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aT == 0 {
		goto J
	}
	T = 0
	b0 = *(*float64)(unsafe.Add(a, uint32(l2)))
	bD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bD == 7 {
		goto K
	}
	d = T
L:
	if d == 0 {
		p = T
		goto M
	}
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	p = aU
M:
	if p == 0 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[64])))
	if int32(uint32(x)>>16) != p {
		goto k
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+472))
	aV = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	U = c + aV
	V = x & 65535
	W = 3
	X = V << (uint(W) % 32)
	b1 = *(*float64)(unsafe.Add(a, uint32(b)+464))
	*(*float64)(unsafe.Add(a, uint32(U+X+x&65528)+8)) = b1
	*(*uint8)(unsafe.Add(a, uint32(U+V+X&524224))) = uint8(av)
	if uint32(base.I32_wrap_i64(av)) < uint32(W) {
		goto l
	}
	Fn10056(m, d)
	a = m.M
l:
	Y = 0
	b2 = *(*float64)(unsafe.Add(a, uint32(l2)))
	bI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bI == 7 {
		goto N
	}
	q = Y
O:
	if q == 0 {
		r = Y
		goto P
	}
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = aX
P:
	if r == 0 {
		goto m
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[65])))
	if int32(uint32(y)>>16) != r {
		goto m
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	Z = c + aY
	aa = y & 65535
	ab = aa << 3
	bJ = int64(*(*uint8)(unsafe.Add(a, uint32(Z+aa+ab&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = bJ
	b3 = *(*float64)(unsafe.Add(a, uint32(Z+ab+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = b3
Q:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aw
	bM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bP
	Fn9870(m, b+2560, b+32, b+16, b)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if a1 == 0 {
		goto R
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bR
S:
	m.G0 = b + 2576
	return
a:
	return
n:
	g = base.I32_trunc_sat_f64_u(bS)
	goto o
e:
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a8
	Fn9162(m, b+2560, b+336, 444056, 3802272)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto q
r:
	i = base.I32_trunc_sat_f64_u(bU)
	goto s
f:
	bd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = be
	Fn9162(m, b+2560, b+272, 444096, 3802344)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto u
v:
	k = base.I32_trunc_sat_f64_u(bW)
	goto w
g:
	bj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bk
	Fn9162(m, b+2560, b+224, 444120, 3802416)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto y
z:
	n = base.I32_trunc_sat_f64_u(bY)
	goto A
h:
	br = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bs
	Fn9162(m, b+2560, b+192, 444136, 3802560)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto C
b:
	z = ai<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto i
D:
	if base.F64_ge(e, float64(0)) == 0 {
		goto T
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto b
	}
T:
	bv = Fn9997(m, e)
	a = m.M
	z = bv
	goto i
E:
	ar = 9221120237041090560
	goto F
c:
	A = ao<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto j
G:
	if base.F64_ge(f, float64(0)) == 0 {
		goto U
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto c
	}
U:
	bw = Fn9997(m, f)
	a = m.M
	A = bw
	goto j
H:
	au = 9221120237041090560
	goto I
J:
	Fn10017(m, 42, 96824)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	d = base.I32_trunc_sat_f64_u(b0)
	goto L
k:
	bE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bH
	Fn9166(m, b+2560, b+80, 444168, b+64, 3802632, 1)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto l
N:
	q = base.I32_trunc_sat_f64_u(b2)
	goto O
m:
	bK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bL
	Fn9162(m, b+2560, b+48, 444200, 3802704)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto Q
R:
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ay
	*(*int64)(unsafe.Add(a, uint32(l0))) = ay
	goto S
}
func Fn4883(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var ac, a, ad, ae, af, w, o, h, j, ag, ah, ai, aj, ak, al, x int32
	var p, d, y, am, an, z, ao, ap, q, aq, ar, as, A, at, e, au int32
	var av, aw, ax, k, l, B, C, ay, az, aA, aB, aC, aD, aE, aF int32
	var c, D, E, F, aG, aH, G, aI, aJ, H, aK, aL, aM, aN, aO, aP int64
	var aQ, aR, I, aS, J, K, aT, aU, aV, aW, f, aX, r, L, aY, aZ int64
	var s, a0, a1, t, g, N, O, a2, a3, i, a4, P, a5, a6, Q, a7 int64
	var a8, a9, ba, bb, bc, bd, be, R, bf, bg, bh, bi, bj, S, bk, bl int64
	var T, U, bm, bn, V, W, bo, bp, bq, br, bs, bt, bu, bv, bw, bx int64
	var by, bz, bA, bB, bC, bD, bE int64
	var bF, bG, X, bH, u, v, bI, Y, Z, n, bJ, aa, ab, bK float64
	ac = m.G0
	a = ac - 2896
	m.G0 = a
	if 33030144 <= uint32(a+848) {
		goto h
	}
	ad = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(ad-(a+848)) < 131073 {
		goto h
	}
	Fn8678(m, a+848)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
h:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = c
	D = 6
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = D
	E = 4680774931070320640
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = E
	F = 7
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = c
	Fn8869(m, a+832, a+544, a+528, a+512)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	w = 0
	o = Fn10106(m, w, 2)
	b = m.M
	aG = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = aH
	Fn10109(m, o, w, a+496)
	b = m.M
	h = *(*int32)(unsafe.Add(b, _consts[1]))
	j = o + h
	*(*int32)(unsafe.Add(b, uint32(j))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = 72
	*(*float64)(unsafe.Add(b, uint32(a)+816)) = base.F64_convert_i32_u(o)
	ag = int32(*(*uint8)(unsafe.Add(b, _consts[24])))
l:
	ah = *(*int32)(unsafe.Add(b, uint32(j)+12))
	if ah == 0 {
		goto m
	}
	G = 195
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = G
	aI = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = aJ
	H = 4686542969069633536
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = G
	Fn9303(m, a+784, a+480, a+464, 394662465)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = aN
	Fn9881(m, a+800, a+448, a+432)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
n:
	I = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = I
	aS = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = aS
	J = 0
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = J
	K = I & 4294967295
	if K == 72 {
		goto o
	}
	aT = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = aU
	Fn9115(m, a+768, a+400)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = aW
	Fn10116(m, a+384)
	b = m.M
o:
	bF = *(*float64)(unsafe.Add(b, uint32(a)+784))
	x = base.I32_trunc_sat_f64_u(bF)
	p = h + x
	d = 0
b:
	if K != 72 {
		goto p
	}
	y = *(*int32)(unsafe.Add(b, uint32(p)))
	if y <= d {
		goto d
	}
	if uint32(y) <= uint32(d) {
		goto c
	}
	am = *(*int32)(unsafe.Add(b, uint32(p)+8))
	if uint32(am) <= uint32(d) {
		goto c
	}
	an = *(*int32)(unsafe.Add(b, uint32(p)+4))
	f = *(*int64)(unsafe.Add(b, uint32(h+an+d<<3)))
	if f == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(f) {
		goto q
	}
	s = 1
	u = base.F64_reinterpret_i64(f)
i:
	e = d + 1
	i = s
	n = u
e:
	*(*float64)(unsafe.Add(b, uint32(a)+752)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = i
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = a4
	Fn8719(m, a+656, a+272)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	bJ = *(*float64)(unsafe.Add(b, uint32(a)+656))
	if base.F64_eq(bJ, float64(0)) != 0 {
		goto r
	}
	av = *(*int32)(unsafe.Add(b, uint32(j)+12))
	if av == 0 {
		goto s
	}
	P = 195
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = P
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = a6
	Q = 4682411004372451328
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = P
	Fn9303(m, a+736, a+112, a+96, -378767545)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = bc
	Fn9870(m, a+656, a+80, a+64, a+48)
	b = m.M
	ax = m.ExcPending
	if ax == 0 {
		d = e
		goto b
	}
a:
	return
t:
	aF = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if aF == 0 {
		goto u
	}
	bz = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = bB
	bC = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = bC
	Fn10004(m, l0, a+320, a+304)
	b = m.M
v:
	m.G0 = a + 2896
	return
m:
	aO = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = aP
	Fn8734(m, a+656, a+416)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = aR
	goto n
d:
	bw = *(*int64)(unsafe.Add(b, uint32(a)+776))
	if bw != 0 {
		goto w
	}
	bK = *(*float64)(unsafe.Add(b, uint32(a)+768))
	if base.I32_trunc_sat_f64_u(bK) == 0 {
		goto x
	}
w:
	Fn10117(m)
	b = m.M
	bx = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = by
	Fn9116(m, a+656, a+336)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
x:
	aE = *(*int32)(unsafe.Add(b, uint32(j)))
	if aE != 0 {
		goto l
	}
	goto t
p:
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = a1
	Fn9207(m, a+656, a+368)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(b, uint32(a)+664))
	v = *(*float64)(unsafe.Add(b, uint32(a)+656))
	bI = *(*float64)(unsafe.Add(b, uint32(a)+768))
	q = h + base.I32_trunc_sat_f64_u(bI)
	aq = *(*int32)(unsafe.Add(b, uint32(q)))
	if uint32(aq) < 3 {
		goto f
	}
	ar = *(*int32)(unsafe.Add(b, uint32(q)+8))
	if uint32(ar) <= 2 {
		goto f
	}
	as = *(*int32)(unsafe.Add(b, uint32(q)+4))
	g = *(*int64)(unsafe.Add(b, uint32(h+as)+16))
	if g == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(g) {
		goto y
	}
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = g
g:
	O = *(*int64)(unsafe.Add(b, uint32(a)+632))
	if 1 < uint64(O+-1) {
		goto z
	}
	Y = *(*float64)(unsafe.Add(b, uint32(a)+624))
	Z = float64(0)
	if base.F64_gt(Y, Z)|base.F64_lt(Y, Z) != 1 {
		e = d
		i = t
		n = v
		goto e
	}
	goto d
c:
	*(*float64)(unsafe.Add(b, uint32(a)+640)) = base.F64_convert_i32_u(x)
	L = 72
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = L
	aY = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = aY
	Fn9424(m, a+656, a+288, d)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+664))
	bH = *(*float64)(unsafe.Add(b, uint32(a)+656))
	s = aZ
	u = bH
	goto i
q:
	if f&4398046511104 == 0 {
		goto A
	}
	z = a + 656
	*(*int64)(unsafe.Add(b, uint32(z)+8)) = 4
	*(*float64)(unsafe.Add(b, uint32(z))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
	aX = *(*int64)(unsafe.Add(b, uint32(a)+664))
	bG = *(*float64)(unsafe.Add(b, uint32(a)+656))
	r = aX
	X = bG
B:
	if base.I32_wrap_i64(r) != 0 {
		s = r
		u = X
		goto i
	}
	goto c
A:
	r = int64(uint64(f)>>43) & 255
	X = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto B
f:
	N = 0
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = N
	goto g
y:
	if g&4398046511104 != 0 {
		A = a + 624
		*(*int64)(unsafe.Add(b, uint32(A)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(A))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+624)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto g
z:
	if O == 0 {
		e = d
		i = t
		n = v
		goto e
	}
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = a3
	at = Fn10003(m, a+352)
	b = m.M
	if at != 0 {
		goto d
	}
	e = d
	i = t
	n = v
	goto e
r:
	bi = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = bi
	bj = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = bj
	Fn8778(m, a+576, a+256)
	b = m.M
	S = *(*int64)(unsafe.Add(b, uint32(a)+584))
	if 1 < uint64(S+-1) {
		goto C
	}
	aa = *(*float64)(unsafe.Add(b, uint32(a)+576))
	ab = float64(0)
	if base.F64_gt(aa, ab)|base.F64_lt(aa, ab) == 1 {
		goto j
	}
k:
	bs = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = bs
	bt = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = bu
	bv = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = bv
	Fn8871(m, a+656, a+144, a+128)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	d = e
	goto b
s:
	k = Fn10049(m, ag, 72)
	b = m.M
	l = h + k
	*(*int64)(unsafe.Add(b, uint32(l)+8)) = 2
	B = 16
	*(*int32)(unsafe.Add(b, uint32(l)+4)) = k + B
	C = 0
	*(*int32)(unsafe.Add(b, uint32(l))) = C
	bd = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = bd
	be = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = be
	Fn10109(m, k, C, a+32)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(l))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+592)) = base.F64_convert_i32_u(k)
	R = 72
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = R
	bf = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = bg
	bh = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a))) = bh
	Fn9301(m, a+656, a+B, a)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	d = e
	goto b
j:
	T = 4676515423024316416
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = T
	U = 195
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = U
	bm = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = bn
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = U
	Fn9303(m, a+656, a+224, a+208, -130334799)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = V
	bo = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = br
	Fn9870(m, a+656, a+192, a+176, a+160)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	d = e
	goto b
C:
	if S == 0 {
		goto k
	}
	bk = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = bl
	az = Fn10003(m, a+240)
	b = m.M
	if az == 0 {
		goto k
	}
	goto j
u:
	bD = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = bD
	bE = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(l0))) = bE
	goto v
}
func Fn5005(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var E, b, F, G, H, I, e, J, d, K, L, N, k, l, O, P int32
	var Q, n, R, S, T, U, V, W, X, Y, Z, o, aa, ab, ac, ad int32
	var ae, af, ag, p, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as int32
	var at, au, av, aw int32
	var c, ax, ay, az, aA, q, aB, aC, r, s, aD, aE, t, aF, aG, aH int64
	var aI, i, j, aJ, aK, f, aL, aM, aN, aO, aP, aQ, aR, aS, u, aT int64
	var aU, v, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, w, a5, a6, x int64
	var y, a7, a8, z, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, g, bj int64
	var bk, bl, bm, bn, bo, bp, bq, br, bs, A, bt, bu, bv, bw, bx, by int64
	var bz, B, C, h, bA, bB, bC, bD, bE, bF, bG, bH, D int64
	var bI, bJ float64
	E = m.G0
	b = E - 2976
	m.G0 = b
	if 33030144 <= uint32(b+928) {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(F-(b+928)) < 131073 {
		goto c
	}
	Fn8678(m, b+928)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = c
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ay
	Fn10157(m, b+912, b+624, 3152, 4769232)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aA
	Fn10157(m, b+896, b+608, 139696, 4769304)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+904))
	if e|128 != 195 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	bI = *(*float64)(unsafe.Add(a, uint32(b)+896))
	d = J + base.I32_trunc_sat_f64_u(bI)
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	switch K + -10 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	case 3:
		goto i
	default:
	}
b:
	br = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bs
	Fn10157(m, b+672, b+96, 594632, 4771104)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = A
	bt = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bt
	if base.I32_wrap_i64(A) != 7 {
		goto j
	}
	bJ = *(*float64)(unsafe.Add(a, uint32(b)+912))
	if base.I32_trunc_sat_f64_u(bJ) == 0 {
		goto k
	}
j:
	bu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bz
	Fn10157(m, b+672, b+80, 594632, 4771176)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = C
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = h
	bA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
	Fn9870(m, b+672, b+64, b+48, b+32)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bD
	as = *(*int32)(unsafe.Add(a, uint32(b)+904))
	if as == 0 {
		goto l
	}
	bE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b))) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bH
	Fn9166(m, b+672, b+16, 594632, b, 4771248, 1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
k:
	D = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
	m.G0 = b + 2976
	return
a:
	return
l:
	Fn10017(m, 42, 96824)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn10017(m, 42, 96824)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn10017(m, 42, 96824)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ba
	Fn10157(m, b+864, b+384, 3152, 4770816)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bg
	Fn10157(m, b+816, b+368, 3152, 4770888)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bi
	Fn10157(m, b+800, b+352, 594632, 4770960)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = g
	bj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = g
	bl = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bm
	Fn9870(m, b+784, b+336, b+320, b+304)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+856))
	if an == 0 {
		goto m
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bq
	Fn9166(m, b+672, b+288, 594632, b+272, 4771032, 1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
o:
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = y
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a8
	z = 4693483086464155648
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = y
	ai = Fn10130(m, b+416, b+400)
	a = m.M
	if ai == 0 {
		goto b
	}
	goto d
i:
	if e != 195 {
		goto p
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	p = af
q:
	if p != 80 {
		goto b
	}
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = w
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = a6
	x = 4693483842378399744
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = w
	ah = Fn10130(m, b+592, b+576)
	a = m.M
	if ah != 0 {
		goto d
	}
	goto b
g:
	if e != 195 {
		goto r
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	o = Y
s:
	if o != 68 {
		goto b
	}
	u = 195
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = u
	aT = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aU
	v = 4693421032776663040
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = u
	aa = Fn10130(m, b+560, b+544)
	a = m.M
	if aa == 0 {
		goto b
	}
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aW
	Fn10157(m, b+864, b+528, 3152, 4770600)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aY
	Fn10157(m, b+848, b+512, 594632, 4770672)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a0
	Fn10157(m, b+832, b+496, 137896, 4770744)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a4
	Fn5006(m, b+672, l1, b+480, b+464)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
e:
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aG
	Fn10157(m, b+864, b+224, 3152, 4769376)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aI
	Fn10157(m, b+848, b+208, 594632, 4769448)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = i
	j = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = j
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = j
	aK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	Fn10157(m, b+832, b+192, 594416, 4769520)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = f
	aL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f
	aN = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aO
	Fn9870(m, b+816, b+176, b+160, b+144)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+872))
	if W == 0 {
		goto n
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aS
	Fn9166(m, b+800, b+128, 594416, b+112, 4769592, 1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
f:
	if e != 195 {
		goto t
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	n = P
u:
	if n != 83 {
		goto b
	}
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = s
	aD = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aE
	t = 4693360284759228416
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = s
	R = Fn10130(m, b+448, b+432)
	a = m.M
	if R == 0 {
		goto b
	}
	goto e
h:
	if e != 195 {
		goto v
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	k = L
w:
	l = k & 65535
	if l == 80 {
		goto o
	}
	if l != 68 {
		goto b
	}
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = q
	aB = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aC
	r = 4693547751491764224
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = q
	O = Fn10130(m, b+256, b+240)
	a = m.M
	if O != 0 {
		goto e
	}
	goto b
v:
	N = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	k = N
	goto w
t:
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	n = Q
	goto u
r:
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	o = Z
	goto s
p:
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	p = ag
	goto q
}
func Fn5161(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var G, b, H, I, J, K, L, N, O, P, Q, R, S, T, U, V int32
	var d, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah int32
	var c, h, ai, aj, i, ak, al, am, an, j, ao, ap, f, aq, ar, as int64
	var k, at, au, l, av, aw, ax, ay, n, o, az, aA, aB, aC, aD, aE int64
	var aF, aG, p, aH, aI, aJ, aK, e, q, aL, aM, r, s, aN, aO, aP int64
	var aQ, aR, g, aS, aT, t, aU, aV, aW, aX, u, aY, aZ, a0, a1, a2 int64
	var a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, v, bd, be, bf, bg, bh int64
	var bi, bj, bk, bl, bm, bn, bo, bp, w, bq, br, bs, bt, bu, bv, bw int64
	var bx, by, bz, bA, bB, bC, x int64
	var bD, y, z, A, B, bE, C, D, bF, bG, bH, E, F, bI, bJ, bK float64
	G = m.G0
	b = G - 2896
	m.G0 = b
	if 33030144 <= uint32(b+848) {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(H-(b+848)) < 131073 {
		goto f
	}
	Fn8678(m, b+848)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
f:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = c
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
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if h == c {
		goto d
	}
	if h != 7 {
		goto l
	}
	bD = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(bD) == 0 {
		goto d
	}
l:
	ai = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aj
	Fn10157(m, b+832, b+608, 129600, 2761944)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+840))
	if 1 < uint64(i+-1) {
		goto m
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+832))
	z = float64(0)
	if base.F64_gt(y, z)|base.F64_lt(y, z) != 1 {
		goto d
	}
n:
	ao = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ap
	Fn10157(m, b+640, b+576, 128088, 2762016)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = f
	aq = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aq
	if 1 < uint64(f+-1) {
		goto o
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+832))
	B = float64(0)
	if base.F64_gt(A, B)|base.F64_lt(A, B) == 1 {
		goto g
	}
e:
	av = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ay
	Fn10157(m, b+816, b+544, 129600, 2762088)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = o
	az = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aG
	Fn9933(m, b+640, b+528, b+512, b+496, b+480, b+464)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	if 1 < uint64(p+-1) {
		goto p
	}
	C = *(*float64)(unsafe.Add(a, uint32(l8)))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) == 1 {
		goto h
	}
b:
	ah = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ah == 0 {
		goto q
	}
	bB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bC
c:
	m.G0 = b + 2896
	return
a:
	return
d:
	L = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if L == 0 {
		goto r
	}
	am = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = an
	goto c
m:
	if i == 0 {
		goto d
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = al
	K = Fn10003(m, b+592)
	a = m.M
	if K != 0 {
		goto n
	}
	goto d
r:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = j
	goto c
g:
	k = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if k == 0 {
		goto s
	}
	if k != 7 {
		goto e
	}
	bE = *(*float64)(unsafe.Add(a, uint32(l7)))
	if base.I32_trunc_sat_f64_u(bE) != 0 {
		goto e
	}
s:
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if P == 0 {
		goto t
	}
	at = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = au
	goto c
o:
	if f == 0 {
		goto e
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = as
	O = Fn10003(m, b+560)
	a = m.M
	if O == 0 {
		goto e
	}
	goto g
t:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(l0))) = l
	goto c
h:
	aJ = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aK
	Fn10157(m, b+640, b+432, 97528, 2762160)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = e
	q = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = q
	if e == 0 {
		goto u
	}
	if e != 7 {
		goto i
	}
	bF = *(*float64)(unsafe.Add(a, uint32(b)+768))
	if base.I32_trunc_sat_f64_u(bF) != 0 {
		goto i
	}
u:
	U = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if U == 0 {
		goto v
	}
	aL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aM
	goto c
p:
	if p == 0 {
		goto b
	}
	aH = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aI
	S = Fn10003(m, b+448)
	a = m.M
	if S == 0 {
		goto b
	}
	goto h
i:
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(l1)
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	d = V + l1
	s = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	bG = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = s
	aN = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aN
	Fn10157(m, b+800, b+416, 128456, 2762232)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aR
	Fn9878(m, b+784, b+400, b+384)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+792))
	if g == 0 {
		goto b
	}
	if g != 7 {
		goto w
	}
	bH = *(*float64)(unsafe.Add(a, uint32(b)+784))
	if base.I32_trunc_sat_f64_u(bH) == 0 {
		goto b
	}
w:
	if base.I32_wrap_i64(g) != 6 {
		goto x
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aT
	Fn8778(m, b+624, b+240)
	a = m.M
	t = *(*int64)(unsafe.Add(a, uint32(b)+632))
	if 1 < uint64(t+-1) {
		goto y
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+624))
	F = float64(0)
	if base.F64_gt(E, F)|base.F64_lt(E, F) == 1 {
		goto j
	}
k:
	w = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	bK = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = w
	bq = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bq
	Fn10157(m, b+736, b+80, 128456, 2762448)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bA
	Fn9933(m, b+640, b+64, b+48, b+32, b+16, b)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
v:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
	goto c
x:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bc
	Fn10157(m, b+688, b+368, 96720, 6192096)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	bJ = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = bJ
	v = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = v
	bd = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bd
	Fn10157(m, b+656, b+352, 128456, 6192168)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bp
	Fn9924(m, b+640, b+336, b+320, b+304, b+288, b+272, b+256)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
j:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aX
	Fn10157(m, b+752, b+208, 96720, 2762304)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	bI = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = bI
	u = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = u
	aY = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aY
	Fn10157(m, b+704, b+192, 128456, 2762376)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ba
	Fn9924(m, b+640, b+176, b+160, b+144, b+128, b+112, b+96)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
y:
	if t == 0 {
		goto k
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aV
	Y = Fn10003(m, b+224)
	a = m.M
	if Y == 0 {
		goto k
	}
	goto j
q:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	goto c
}
func Fn5651(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var z, b, A, B, k, C, D, l, E, F, G, H, I, J, K, L int32
	var N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac int32
	var ad, ae, af, ag int32
	var c, e, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, f, as, at int64
	var au, av, aw, ax, ay, az, n, aA, aB, aC, aD, aE, aF, aG, aH, aI int64
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, g, aU, aV, aW, aX int64
	var aY, aZ, o, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc int64
	var bd, be, bf, bg, bh, p, bi, bj, bk, bl, bm, bn, bo, bp, q, r int64
	var bq, br, d, s, h, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC int64
	var bD, bE, t, u, bF, bG, bH, bI, bJ, bK, bL, bM int64
	var bN, v, w, bO, x, y, bP, i, j float64
	z = m.G0
	b = z - 2944
	m.G0 = b
	if 33030144 <= uint32(b+896) {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(A-(b+896)) < 131073 {
		goto d
	}
	Fn8678(m, b+896)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c
	e = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = e
	ah = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ah
	if e == c {
		goto e
	}
	bN = *(*float64)(unsafe.Add(a, uint32(b)+864))
	k = base.I32_trunc_sat_f64_u(bN)
	if e != 7 {
		goto o
	}
	if k == 0 {
		goto e
	}
o:
	C = *(*int32)(unsafe.Add(a, _consts[18]))
	D = Fn10113(m, C+8504, l1)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(D)
	l = base.I32_wrap_i64(e)
	if l == 81 {
		goto p
	}
	if l != 72 {
		goto q
	}
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	G = *(*int32)(unsafe.Add(a, uint32(F+k)+12))
	if G == E {
		goto r
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = al
	Fn10157(m, b+784, b+512, 296120, 5390664)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	ap = *(*int64)(unsafe.Add(a, uint32(l4)))
	aq = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ao
	Fn9870(m, b+816, b+496, b+480, b+464)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
s:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ax
f:
	o = *(*int64)(unsafe.Add(a, uint32(b)+840))
	if o == 0 {
		goto g
	}
	if o != 7 {
		goto t
	}
	bO = *(*float64)(unsafe.Add(a, uint32(b)+832))
	if base.I32_trunc_sat_f64_u(bO) == 0 {
		goto g
	}
t:
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a1
	Fn5611(m, b+864, l1, b+336)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if T == 0 {
		goto u
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a5
	Fn10004(m, l0, b+320, b+304)
	a = m.M
b:
	m.G0 = b + 2944
	return
a:
	return
h:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aZ
	goto f
c:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = g
	aU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = g
	Fn9626(m, b+816, b+560, b+544, b+528)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto h
e:
	Fn10017(m, 42, 97192)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aN
	Fn10157(m, b+752, b+400, 296120, 6287784)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	aR = *(*int64)(unsafe.Add(a, uint32(l4)))
	aS = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aQ
	Fn9870(m, b+832, b+384, b+368, b+352)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto f
p:
	ay = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = az
	Fn8778(m, b+720, b+656)
	a = m.M
	n = *(*int64)(unsafe.Add(a, uint32(b)+728))
	if 1 < uint64(n+-1) {
		goto v
	}
	v = *(*float64)(unsafe.Add(a, uint32(b)+720))
	w = float64(0)
	if base.F64_gt(v, w)|base.F64_lt(v, w) == 1 {
		goto i
	}
	goto c
r:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = f
	as = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = f
	Fn8725(m, b+816, b+448, b+432, b+416)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto s
i:
	aC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aF
	Fn10157(m, b+784, b+624, 296120, 5390736)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	aJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	aK = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aI
	Fn9870(m, b+816, b+608, b+592, b+576)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto h
v:
	if n == 0 {
		goto c
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aB
	K = Fn10003(m, b+640)
	a = m.M
	if K == 0 {
		goto c
	}
	goto i
g:
	a8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bb
	Fn5652(m, b+768, l1, b+288, b+272)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bd
	Fn10157(m, b+864, b+256, 667648, 5392536)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bh
	Fn9881(m, b+688, b+240, b+224)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if 1 < uint64(p+-1) {
		goto w
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+688))
	y = float64(0)
	if base.F64_gt(x, y)|base.F64_lt(x, y) == 1 {
		goto j
	}
k:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bA
	Fn10157(m, b+848, b+80, 596912, 5392752)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bE
	Fn9881(m, b+672, b+64, b+48)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	Fn5612(m, b+672, l1, b+32)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bG
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ag == 0 {
		goto x
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bK
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto b
u:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a7
	goto b
j:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bl
	Fn10157(m, b+848, b+192, 220952, 5392608)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bp
	Fn9881(m, b+880, b+176, b+160)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+888))
	if q == 0 {
		goto y
	}
	if q != 7 {
		goto l
	}
	bP = *(*float64)(unsafe.Add(a, uint32(b)+880))
	if base.I32_trunc_sat_f64_u(bP) != 0 {
		goto l
	}
y:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = r
m:
	h = 7
	j = float64(0)
n:
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	bs = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bs
	Fn5611(m, b+800, l1, b+128)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ac == 0 {
		goto z
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bw
	Fn10004(m, l0, b+112, b+96)
	a = m.M
	goto b
w:
	if p == 0 {
		goto k
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bj
	X = Fn10003(m, b+208)
	a = m.M
	if X == 0 {
		goto k
	}
	goto j
l:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = br
	Fn10157(m, b+672, b+144, 181432, 5392680)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = d
	s = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = s
	if d == 0 {
		goto m
	}
	i = *(*float64)(unsafe.Add(a, uint32(b)+832))
	if d != 7 {
		h = d
		j = i
		goto n
	}
	if base.I32_trunc_sat_f64_u(i) != 0 {
		h = d
		j = i
		goto n
	}
	goto m
z:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(l0))) = by
	goto b
x:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bM
	goto b
}
func Fn7325(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aa, b, ab, ac, ad, g, q, e, ae, h, c, af, t, j, ag, u int32
	var ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, v, w int32
	var av, x, y, aw, z, A, ax, ay, az, i, k, aA, f, B, aB, aC int32
	var aD, aE, aF, aG, aH, aI, aJ int32
	var d, aK, aL, C, aM, aN, aO, D, E, aP, aQ, aR, aS, aT, aU, aV int64
	var aW, F, aX, aY, aZ, G, a0, a1, a2, a3, a4, H, a5, a6, a7, I int64
	var a8, a9, ba, bb, bc, J, bd, be, bf, K, l, bg, L, N, n, bh int64
	var O, o, bi, P, Q, p, R, S, bj, bk, r, s, bl, bm, bn, bo int64
	var T, bp, bq, br, bs, bt, bu, bv, bw, U, V, bx, by, W, X int64
	var bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, Y, Z, bJ float64
	_ = ad
	aa = m.G0
	b = aa - 2896
	m.G0 = b
	if 33030144 <= uint32(b+848) {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ab-(b+848)) < 131073 {
		goto c
	}
	Fn8678(m, b+848)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = d
	ad = 0
	g = *(*int32)(unsafe.Add(a, _consts[18]))
	q = 6
	e = Fn10114(m, l1, q)
	a = m.M
	ae = Fn10113(m, g+4279, e)
	a = m.M
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	c = e + h
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(q)
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = base.F64_convert_i32_u(ae)
	Fn10056(m, e)
	a = m.M
	af = Fn10113(m, g+4282, e)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(q)
	*(*float64)(unsafe.Add(a, uint32(c)+88)) = base.F64_convert_i32_u(af)
	Fn10056(m, e)
	a = m.M
	aK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aL
	t = 2
	Fn9120(m, b+816, t)
	a = m.M
	bz = *(*float64)(unsafe.Add(a, uint32(b)+816))
	j = h + base.I32_trunc_sat_f64_u(bz)
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(t)
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4607182418800017408
	ag = 1
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(ag)
	u = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[66])))
	if u != 0 {
		goto f
	}
	ah = Fn10115(m, 489440)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(ah)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = C
	aM = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aO
	Fn9394(m, b+672, b+536, 2299200, b+520)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
g:
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = D
	E = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = E
	aP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = D
	aR = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aS
	Fn9304(m, b+672, b+504, b+488, b+472)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = Fn10113(m, g+4283, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(ak)
	al = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if al == 0 {
		goto h
	}
	aT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aW
	Fn9166(m, b+832, b+456, 489464, b+440, 4372224, 1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = Fn10113(m, g+4284, 0)
	a = m.M
	F = 6
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(an)
	aX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = F
	Fn9166(m, b+672, b+424, 489488, b+408, 4372368, 1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	G = int64(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = G
	bA = *(*float64)(unsafe.Add(a, uint32(c)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = bA
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = G
	Fn9166(m, b+672, b+392, 489520, b+376, 4372440, 1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = a4
	aq = Fn10113(m, g+4281, e)
	a = m.M
	H = 6
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = H
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(aq)
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = H
	Fn9166(m, b+672, b+360, 489544, b+344, 4372584, 1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	I = int64(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = I
	bB = *(*float64)(unsafe.Add(a, uint32(c)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = bB
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = I
	Fn9166(m, b+672, b+328, 489568, b+312, 4372656, 1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bc
	at = Fn10113(m, g+4280, e)
	a = m.M
	J = 6
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = J
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(at)
	bd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = J
	Fn9166(m, b+672, b+296, 489584, b+280, 4372944, 1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 37
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(v)
	w = h + v
	K = int64(*(*uint8)(unsafe.Add(a, uint32(w)+2928)))
	bC = *(*float64)(unsafe.Add(a, uint32(w)+2920))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = K
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = l
	bg = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bg
	Fn9881(m, b+672, b+264, b+248)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	bD = *(*float64)(unsafe.Add(a, uint32(b)+672))
	L = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(L)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = bD
	if uint32(base.I32_wrap_i64(L)) < 3 {
		goto i
	}
	Fn10056(m, e)
	a = m.M
i:
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 37
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(x)
	y = h + x
	N = int64(*(*uint8)(unsafe.Add(a, uint32(y)+3088)))
	bE = *(*float64)(unsafe.Add(a, uint32(y)+3080))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = bE
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = n
	bh = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bh
	Fn9881(m, b+736, b+232, b+216)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 37
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(z)
	A = h + z
	O = int64(*(*uint8)(unsafe.Add(a, uint32(A)+3104)))
	bF = *(*float64)(unsafe.Add(a, uint32(A)+3096))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = O
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = o
	bi = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bi
	Fn9881(m, b+672, b+200, b+184)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bG = *(*float64)(unsafe.Add(a, uint32(b)+672))
	P = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(P)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = bG
	if uint32(base.I32_wrap_i64(P)) < 3 {
		goto j
	}
	Fn10056(m, e)
	a = m.M
j:
	Q = 4692155426173616128
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = Q
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = p
	R = 0
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = p
	Fn9329(m, b+672, b+168, b+152)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bH = *(*float64)(unsafe.Add(a, uint32(b)+672))
	S = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = bH
	if uint32(base.I32_wrap_i64(S)) < 3 {
		goto k
	}
	Fn10056(m, e)
	a = m.M
k:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bk
	Fn10157(m, b+672, b+136, 487272, 4373016)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = r
	i = b + 560
	k = b + 120
	aA = m.G0
	f = aA - 48
	m.G0 = f
	B = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if B == 6 {
		goto l
	}
	if B != 33 {
		goto m
	}
	bl = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bm
	Fn8721(m, f+32, f+16)
	a = m.M
	bn = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f))) = bo
	Fn8779(m, i, f)
	a = m.M
d:
	m.G0 = f + 48
	T = *(*int64)(unsafe.Add(a, uint32(b)+568))
	if 1 < uint64(T+-1) {
		goto n
	}
	Y = *(*float64)(unsafe.Add(a, uint32(b)+560))
	Z = float64(0)
	if base.F64_gt(Y, Z)|base.F64_lt(Y, Z) == 1 {
		goto b
	}
e:
	Fn10017(m, 42, 243456)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
f:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(u)
	goto g
h:
	Fn10017(m, 42, 96824)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	aB = *(*int32)(unsafe.Add(a, _consts[1]))
	bI = *(*float64)(unsafe.Add(a, uint32(k)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB+base.I32_trunc_sat_f64_u(bI))))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+uint32(_consts[30]))))
	*(*float64)(unsafe.Add(a, uint32(i))) = base.F64_convert_i32_u(int32(uint32(aD)>>4) & 1)
	goto d
m:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
	goto d
b:
	Fn9120(m, b+720, 4)
	a = m.M
	br = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bs
	Fn10157(m, b+704, b+88, 376, 4373088)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bw
	Fn9306(m, b+672, b+72, b+56)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = -536561673864968
	U = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = V
	bx = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = V
	Fn9895(m, b+672, b+40, b+24, b+8, 1, b+552)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bJ = *(*float64)(unsafe.Add(a, uint32(b)+672))
	W = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(W)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = bJ
	if uint32(base.I32_wrap_i64(W)) < 3 {
		goto o
	}
	Fn10056(m, e)
	a = m.M
o:
	X = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(l0))) = X
	m.G0 = b + 2896
	return
n:
	if T == 0 {
		goto e
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bq
	aE = Fn10003(m, b+104)
	a = m.M
	if aE == 0 {
		goto e
	}
	goto b
	goto b
}
func Fn7404(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aj, b, ak, al, d, z, n, e, g, A, o, am, B, p, C, an int32
	var ao, ap, aq, f, h, ar, as, at, D, E, au, av, F, i, q, aw int32
	var ax, G, H, ay, I, r, az, aA, aB, aC, aD, aE, J, s, K, L int32
	var aF, aG, aH, aI, aJ int32
	var c, aK, aL, N, aM, aN, aO, O, aP, aQ, aR, aS, P, aT, j, Q int64
	var aU, aV, aW, aX, aY, aZ, a0, a1, a2, R, k, S, a3, T, a4, a5 int64
	var a6, a7, a8, a9, ba, bb, U, V, W, bc, X, bd, be, l, bf, bg int64
	var bh, bi, bj, bk, bl, bm, bn, bo, bp, Y, bq, br, Z, bs, bt, bu int64
	var aa, bv, bw, bx, by, bz, ab int64
	var t, ac, bA, ad, ae, bB, bC, bD, bE, bF, bG, u, v, bH, af, ag float64
	var w, x, y, bI, ah, ai float64
	aj = m.G0
	b = aj - 2784
	m.G0 = b
	if 33030144 <= uint32(b+720) {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ak-(b+720)) < 131073 {
		goto e
	}
	Fn8678(m, b+720)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
e:
	c = 0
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
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	z = 1
	n = Fn10114(m, l1, z)
	a = m.M
	e = d + n
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	A = d + g
	o = int32(*(*uint8)(unsafe.Add(a, uint32(A)+32)))
	t = *(*float64)(unsafe.Add(a, uint32(A)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = base.I64_extend_i32_u(o) & 255
	if uint32(z) < uint32((o+-1)&255) {
		goto o
	}
	ac = float64(0)
	if base.F64_gt(t, ac)|base.F64_lt(t, ac) == 1 {
		p = g
		goto f
	}
	f = g
c:
	h = d + f
	bB = *(*float64)(unsafe.Add(a, uint32(h)+40))
	aT = int64(*(*uint8)(unsafe.Add(a, uint32(h)+48)))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(f)
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 37
	bC = *(*float64)(unsafe.Add(a, uint32(h)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = bC
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aT
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = bB
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(h)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = Q
	aU = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aW
	Fn9870(m, b+640, b+336, b+320, b+304)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	a0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aZ
	Fn9873(m, b+2768, b+288, b+272, b+256)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	bD = *(*float64)(unsafe.Add(a, uint32(b)+2768))
	R = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(R)
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = bD
	if uint32(base.I32_wrap_i64(R)) < 3 {
		goto p
	}
	Fn10056(m, n)
	a = m.M
p:
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	D = *(*int32)(unsafe.Add(a, uint32(d+at)))
	E = d + D
	bE = *(*float64)(unsafe.Add(a, uint32(E)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 37
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(D)
	S = int64(*(*uint8)(unsafe.Add(a, uint32(E)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = S
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a3
	Fn9881(m, b+672, b+240, b+224)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if T == 0 {
		goto q
	}
	if T != 7 {
		goto g
	}
	bF = *(*float64)(unsafe.Add(a, uint32(b)+672))
	if base.I32_trunc_sat_f64_u(bF) != 0 {
		goto g
	}
q:
	Fn10017(m, 42, 97192)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
h:
	Fn10017(m, 42, 97192)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn10017(m, 42, 96968)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 2784
	return
f:
	C = d + p
	bA = *(*float64)(unsafe.Add(a, uint32(C)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(p)
	N = int64(*(*uint8)(unsafe.Add(a, uint32(C)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = N
	aM = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aO
	Fn9889(m, b+528, b+384, b+368)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if 1 < uint64(O+-1) {
		goto r
	}
	ad = *(*float64)(unsafe.Add(a, uint32(b)+528))
	ae = float64(0)
	if base.F64_gt(ad, ae)|base.F64_lt(ad, ae) == 1 {
		goto j
	}
k:
	aq = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aq == 0 {
		goto s
	}
	aR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aS
	goto b
o:
	if o&255 == 0 {
		f = g
		goto c
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aL
	am = Fn10003(m, b+400)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if am == 0 {
		f = B
		goto c
	}
	p = B
	goto f
j:
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	f = ap
	goto c
r:
	if O == 0 {
		goto k
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aQ
	ao = Fn10003(m, b+352)
	a = m.M
	if ao == 0 {
		goto k
	}
	goto j
s:
	P = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
	goto b
g:
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 37
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(F)
	i = d + F
	a4 = int64(*(*uint8)(unsafe.Add(a, uint32(i)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = a4
	bG = *(*float64)(unsafe.Add(a, uint32(i)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = bG
	u = *(*float64)(unsafe.Add(a, uint32(i)+8))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = base.I64_extend_i32_u(q) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = u
	if 1 < uint32((q+-1)&255) {
		goto t
	}
	v = float64(0)
	if base.F64_gt(u, v)|base.F64_lt(u, v) != 1 {
		goto d
	}
	af = v
u:
	X = 7
	ag = af
v:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = X
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = ag
	G = 0
	H = Fn10106(m, G, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+H))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(H)
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	I = d + ay
	r = int32(*(*uint8)(unsafe.Add(a, uint32(I)+16)))
	w = *(*float64)(unsafe.Add(a, uint32(I)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = base.I64_extend_i32_u(r) & 255
	if 1 < uint32((r+-1)&255) {
		goto w
	}
	x = float64(0)
	if base.F64_gt(w, x)|base.F64_lt(w, x) == 1 {
		goto l
	}
	y = x
	l = 7
m:
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = y
	bf = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	bi = *(*int64)(unsafe.Add(a, uint32(l4)))
	bj = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bh
	bn = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	bp = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bp
	Fn9925(m, b+624, b+160, b+144, b+128, b+112, b+96, b+80)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+632))
	if Y == 0 {
		goto i
	}
	if Y != 7 {
		goto x
	}
	bI = *(*float64)(unsafe.Add(a, uint32(b)+624))
	if base.I32_trunc_sat_f64_u(bI) == 0 {
		goto i
	}
x:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = br
	Fn10157(m, b+544, b+64, 427392, 4330896)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	J = d + aE
	ah = *(*float64)(unsafe.Add(a, uint32(J)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = ah
	s = int32(*(*uint8)(unsafe.Add(a, uint32(J)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = base.I64_extend_i32_u(s)
	if s == 0 {
		goto h
	}
	if s != 7 {
		goto y
	}
	if base.I32_trunc_sat_f64_u(ah) == 0 {
		goto h
	}
y:
	K = 0
	L = Fn10106(m, K, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+L))) = K
	ai = base.F64_convert_i32_u(L)
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = ai
	Z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Z
	bs = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bu
	Fn9212(m, b+2768, b+48, b+32)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = ai
	aa = 72
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aa
	bv = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b))) = bx
	Fn9899(m, b+2768, b+16, b)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aH == 0 {
		goto z
	}
	by = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bz
	goto b
d:
	a7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if a7&4294967167 != 67 {
		goto A
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = a9
B:
	U = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = V
	W = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 4686476173738246144
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = 0
	Fn10143(m, b+2768, 3, b+448)
	a = m.M
	bc = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	bH = *(*float64)(unsafe.Add(a, uint32(b)+2768))
	X = bc
	ag = bH
	goto v
t:
	if q&255 == 0 {
		goto d
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a6
	aw = Fn10003(m, b+208)
	a = m.M
	if aw == 0 {
		goto d
	}
	af = float64(0)
	goto u
A:
	ba = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bb
	Fn9072(m, b+2768, b+192)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto B
n:
	y = float64(0)
	l = 7
	goto m
l:
	aA = *(*int32)(unsafe.Add(a, _consts[18]))
	aB = Fn10113(m, aA+4050, n)
	a = m.M
	y = base.F64_convert_i32_u(aB)
	l = 6
	goto m
w:
	if r&255 == 0 {
		goto n
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = be
	az = Fn10003(m, b+176)
	a = m.M
	if az == 0 {
		goto n
	}
	goto l
z:
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(l0))) = ab
	goto b
}
func Fn7406(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var V, b, W, X, e, d, Y, l, Z, aa, ab, ac, ad, n, ae, af int32
	var ag, ah, o, ai, aj, ak, p, al, am, an, ao, ap, q, aq, ar, r int32
	var s, as, at, au, av, aw, t, ax, ay, az int32
	var c, u, aA, v, f, w, aB, aC, aD, aE, x, aF, aG, aH, y, aI int64
	var aJ, z, aK, g, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, A, aV int64
	var h, aW, aX, B, aY, aZ, a0, C, a1, i, a2, a3, D, a4, a5, a6 int64
	var E, a7, a8, F, a9, ba, G, bb, bc, bd, be, H, bf, j, bg, bh int64
	var bi, bj, bk, bl, bm, bn, bo, bp, bq, br, I, bs, bt, J, bu, K int64
	var L, k, bv, bw, bx, by, bz, bA, bB, bC, bD, bE int64
	var bF, bG, bH, bI, N, O, bJ, bK, bL, bM, bN, P, Q, R, S, bO float64
	var bP, bQ, T, U, bR float64
	V = m.G0
	b = V - 3104
	m.G0 = b
	if 33030144 <= uint32(b+1056) {
		goto g
	}
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(W-(b+1056)) < 131073 {
		goto g
	}
	Fn8678(m, b+1056)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
g:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = c
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	d = e + l1
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	l = e + Y
	u = int64(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	bF = *(*float64)(unsafe.Add(a, uint32(l)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = u
	aA = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aA
	Fn10157(m, b+1040, b+704, 489488, 4373880)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = 37
	bG = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = bG
	v = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	bH = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = bH
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = v
	w = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = w
	aB = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = w
	aC = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aE
	Fn9876(m, b+1040, b+688, b+672, b+656, b+640)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	bI = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = bI
	x = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = x
	aF = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aH
	Fn9878(m, b+944, b+624, b+608)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	if 1 < uint64(y+-1) {
		goto h
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	O = float64(0)
	if base.F64_gt(N, O)|base.F64_lt(N, O) != 1 {
		goto d
	}
i:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	o = e + ah
	bK = *(*float64)(unsafe.Add(a, uint32(o)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = bK
	A = int64(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = A
	aV = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aV
	Fn10157(m, b+800, b+576, 489544, 4374024)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	bL = *(*float64)(unsafe.Add(a, uint32(b)+800))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = bL
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = h
	aW = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aX
	B = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = B
	aY = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a0
	Fn9876(m, b+912, b+560, b+544, b+528, b+512)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	p = e + ak
	bM = *(*float64)(unsafe.Add(a, uint32(p)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = bM
	C = int64(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = C
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a1
	Fn10157(m, b+800, b+496, 489544, 4374096)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	bN = *(*float64)(unsafe.Add(a, uint32(b)+800))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = bN
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = i
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a3
	D = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = D
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a6
	Fn9876(m, b+896, b+480, b+464, b+448, b+432)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+904))
	if 1 < uint64(E+-1) {
		goto j
	}
	P = *(*float64)(unsafe.Add(a, uint32(b)+896))
	Q = float64(0)
	if base.F64_gt(P, Q)|base.F64_lt(P, Q) != 1 {
		goto e
	}
b:
	bD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bE
	m.G0 = b + 3104
	return
a:
	return
d:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	n = e + ad
	bJ = *(*float64)(unsafe.Add(a, uint32(n)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = bJ
	z = int64(*(*uint8)(unsafe.Add(a, uint32(n)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	aK = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aK
	Fn10157(m, b+976, b+96, 490192, 4373952)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	aL = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
	Fn9870(m, b+928, b+80, b+64, b+48)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b))) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aU
	Fn9873(m, b+800, b+32, b+16, b)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
h:
	if y == 0 {
		goto d
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aJ
	ac = Fn10003(m, b+592)
	a = m.M
	if ac != 0 {
		goto i
	}
	goto d
e:
	F = *(*int64)(unsafe.Add(a, uint32(b)+920))
	if 1 < uint64(F+-1) {
		goto k
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+912))
	S = float64(0)
	if base.F64_gt(R, S)|base.F64_lt(R, S) != 1 {
		goto f
	}
c:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	t = e + aw
	bR = *(*float64)(unsafe.Add(a, uint32(t)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = bR
	J = int64(*(*uint8)(unsafe.Add(a, uint32(t)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = J
	bu = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bu
	Fn10157(m, b+800, b+208, 490192, 4374312)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = L
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = K
	bv = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bw
	Fn9870(m, b+928, b+192, b+176, b+160)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bC
	Fn9873(m, b+800, b+144, b+128, b+112)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
j:
	if E == 0 {
		goto e
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a8
	an = Fn10003(m, b+416)
	a = m.M
	if an != 0 {
		goto b
	}
	goto e
f:
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	q = e + ap
	bO = *(*float64)(unsafe.Add(a, uint32(q)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = bO
	G = int64(*(*uint8)(unsafe.Add(a, uint32(q)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = G
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bb
	Fn10157(m, b+800, b+384, 250344, 4374168)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bc
	bP = *(*float64)(unsafe.Add(a, uint32(b)+800))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = bP
	bd = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = be
	Fn9896(m, b+976, b+368)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_u(r)
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 37
	s = e + r
	bQ = *(*float64)(unsafe.Add(a, uint32(s)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = bQ
	H = int64(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = H
	bf = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bf
	Fn10157(m, b+864, b+352, 489584, 4374240)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = j
	bg = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bj
	Fn9870(m, b+848, b+336, b+320, b+304)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = br
	Fn9876(m, b+736, b+288, b+272, b+256, b+240)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+744))
	if 1 < uint64(I+-1) {
		goto l
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+736))
	U = float64(0)
	if base.F64_gt(T, U)|base.F64_lt(T, U) == 1 {
		goto c
	}
	goto b
k:
	if F == 0 {
		goto f
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ba
	ao = Fn10003(m, b+400)
	a = m.M
	if ao != 0 {
		goto c
	}
	goto f
l:
	if I == 0 {
		goto b
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bt
	av = Fn10003(m, b+224)
	a = m.M
	if av == 0 {
		goto b
	}
	goto c
	goto c
}
func Fn7788(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ad, b, ae, af, ag, p, c, ah, A, f, B, ai, aj, ak, C, g int32
	var j, al, e, D, am, an, ao, ap, E, aq, ar, as, q, at, r, au int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE int32
	var d, aF, aG, s, aH, aI, aJ, aK, aL, aM, aN, aO, F, aP, aQ, aR int64
	var aS, aT, G, aU, aV, aW, aX, aY, aZ, a0, a1, H, I, a2, a3, t int64
	var a4, a5, a6, k, u, a7, a8, a9, l, ba, bb, bc, bd, J, be, K int64
	var L, n, N, bf, bg, bh, bi, bj, O, bk, bl, P, bm, bn, bo, Q int64
	var bp, o, R, bq, br, bs, bt, bu, bv, bw, S, bx, by, T, bz, bA int64
	var U int64
	var v, w, x, bB, bC, V, W, h, X, bD, y, i, Y, bE, z, bF float64
	var bG, bH, bI, Z, aa, bJ, bK, bL, bM, ab, ac, bN float64
	ad = m.G0
	b = ad - 2848
	m.G0 = b
	if 33030144 <= uint32(b+768) {
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ae-(b+768)) < 131073 {
		goto h
	}
	Fn8678(m, b+768)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
h:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d
	aF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aG
	Fn10157(m, b+2832, b+488, 468544, 4238088)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	v = *(*float64)(unsafe.Add(a, uint32(b)+2832))
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	c = p + l1
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	A = p + ah
	w = *(*float64)(unsafe.Add(a, uint32(A)+328))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(A)+336)))
	s = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = base.I64_extend_i32_u(f)
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = w
	x = base.F64_convert_i32_u(l1)
	if s != 1 {
		goto q
	}
	if f != 1 {
		goto b
	}
	if base.F64_eq(v, w) != 0 {
		goto d
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = x
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	h = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = h
	t = base.I64_extend_i32_u(q) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = t
	if 1 < uint32((q+-1)&255) {
		goto r
	}
	X = float64(0)
	if base.F64_gt(h, X)|base.F64_lt(h, X) != 1 {
		goto e
	}
	y = h
	k = t
i:
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(k)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = y
	if uint32(base.I32_wrap_i64(k)) < 3 {
		goto s
	}
	Fn10056(m, l1)
	a = m.M
s:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	i = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = i
	u = base.I64_extend_i32_u(r) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = u
	if 1 < uint32((r+-1)&255) {
		goto t
	}
	Y = float64(0)
	if base.F64_gt(i, Y)|base.F64_lt(i, Y) != 1 {
		goto f
	}
	z = i
	l = u
j:
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(l)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = z
	if uint32(base.I32_wrap_i64(l)) < 3 {
		goto u
	}
	Fn10056(m, l1)
	a = m.M
u:
	ba = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ba
	bF = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = bF
	bb = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bc
	Fn10157(m, b+2832, b+248, 468544, 4238232)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	bG = *(*float64)(unsafe.Add(a, uint32(b)+2832))
	bd = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	bH = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bd
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = bG
	J = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = J
	be = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = be
	Fn10157(m, b+2832, b+232, 468544, 4238304)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = x
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = n
	N = int64(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = N
	bI = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = bI
	bf = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = n
	bh = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = N
	bj = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bj
	Fn9933(m, b+552, b+216, b+200, b+184, b+168, b+152)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+560))
	if 1 < uint64(O+-1) {
		goto v
	}
	Z = *(*float64)(unsafe.Add(a, uint32(b)+552))
	aa = float64(0)
	if base.F64_gt(Z, aa)|base.F64_lt(Z, aa) == 1 {
		goto k
	}
l:
	bm = int64(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bm
	bK = *(*float64)(unsafe.Add(a, uint32(c)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = bK
	bn = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bo
	Fn10157(m, b+640, b+120, 468544, 4238376)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	bL = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = bL
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Q
	bp = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bp
	Fn10157(m, b+608, b+104, 468544, 4238448)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = o
	R = int64(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = R
	bM = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = bM
	bq = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = o
	bs = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = R
	bw = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bw
	Fn9933(m, b+520, b+88, b+72, b+56, b+40, b+24)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+528))
	if 1 < uint64(S+-1) {
		goto w
	}
	ab = *(*float64)(unsafe.Add(a, uint32(b)+520))
	ac = float64(0)
	if base.F64_gt(ab, ac)|base.F64_lt(ab, ac) == 1 {
		goto m
	}
c:
	aD = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aD == 0 {
		goto x
	}
	bz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bA
y:
	m.G0 = b + 2848
	return
a:
	return
g:
	Fn10017(m, 42, 243456)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	C = p + ak
	bB = *(*float64)(unsafe.Add(a, uint32(C)+312))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = x
	F = int64(*(*uint8)(unsafe.Add(a, uint32(C)+320)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = F
	aP = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aP
	g = b + 576
	j = b + 408
	al = m.G0
	e = al - 48
	m.G0 = e
	D = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if D == 6 {
		goto z
	}
	if D != 33 {
		goto A
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aR
	Fn8721(m, e+32, e+16)
	a = m.M
	aS = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e))) = aT
	Fn8779(m, g, e)
	a = m.M
n:
	m.G0 = e + 48
	G = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if 1 < uint64(G+-1) {
		goto B
	}
	V = *(*float64)(unsafe.Add(a, uint32(b)+576))
	W = float64(0)
	if base.F64_gt(V, W)|base.F64_lt(V, W) == 1 {
		goto o
	}
	goto g
q:
	B = base.I32_wrap_i64(s)
	if B&-129 != 67 {
		goto C
	}
	if f&127 == 67 {
		goto D
	}
C:
	if B != f {
		goto b
	}
	if f != 4 {
		goto E
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aK
	ai = Fn10146(m, b+472, b+456)
	a = m.M
	if ai == 0 {
		goto d
	}
	goto b
D:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aO
	aj = Fn10130(m, b+440, b+424)
	a = m.M
	if aj == 0 {
		goto b
	}
	goto d
E:
	if base.I32_trunc_sat_f64_u(v) == base.I32_trunc_sat_f64_u(w) {
		goto d
	}
	goto b
z:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	am = *(*int32)(unsafe.Add(a, _consts[1]))
	bC = *(*float64)(unsafe.Add(a, uint32(j)))
	an = *(*int32)(unsafe.Add(a, uint32(am+base.I32_trunc_sat_f64_u(bC))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(an)+uint32(_consts[30]))))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(int32(uint32(ao)>>4) & 1)
	goto n
A:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	goto n
o:
	Fn9120(m, b+704, 3)
	a = m.M
	aW = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aX
	E = 376
	Fn10157(m, b+688, b+E, E, 4238160)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a1
	Fn9306(m, b+2832, b+360, b+344)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = -536561673885176
	H = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = I
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = I
	Fn9895(m, l4, b+328, b+312, b+296, 1, b+568)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto b
B:
	if G == 0 {
		goto g
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aV
	ap = Fn10003(m, b+392)
	a = m.M
	if ap == 0 {
		goto g
	}
	goto o
e:
	a6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	bD = *(*float64)(unsafe.Add(a, uint32(l4)))
	y = bD
	k = a6
	goto i
r:
	if q&255 == 0 {
		goto e
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a5
	at = Fn10003(m, b+280)
	a = m.M
	if at != 0 {
		y = h
		k = t
		goto i
	}
	goto e
f:
	a9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	bE = *(*float64)(unsafe.Add(a, uint32(l4)))
	z = bE
	l = a9
	goto j
t:
	if r&255 == 0 {
		goto f
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a8
	au = Fn10003(m, b+264)
	a = m.M
	if au != 0 {
		z = i
		l = u
		goto j
	}
	goto f
p:
	Fn10056(m, l1)
	a = m.M
	goto c
k:
	bJ = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = bJ
	P = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(P)
	if 3 <= uint32(base.I32_wrap_i64(P)) {
		goto p
	}
	goto c
v:
	if O == 0 {
		goto l
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bl
	ay = Fn10003(m, b+136)
	a = m.M
	if ay == 0 {
		goto l
	}
	goto k
m:
	bN = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = bN
	T = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(T)
	if uint32(base.I32_wrap_i64(T)) < 3 {
		goto c
	}
	goto p
w:
	if S == 0 {
		goto c
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = by
	aC = Fn10003(m, b+8)
	a = m.M
	if aC == 0 {
		goto c
	}
	goto m
x:
	U = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(l0))) = U
	goto y
}
func Fn8036(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var Q, b, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, n, ad int32
	var h, o, p, ae, q, i, r, af, ag, s, c, ah, ai, aj, t, ak int32
	var al, am, an, ao, ap, aq, ar, as int32
	var g, at, au, av, aw, ax, ay, u, az, aA, aB, aC, aD, aE, aF, aG int64
	var aH, aI, aJ, aK, aL, aM, v, w, x, aN, aO, aP, aQ, aR, aS, aT int64
	var aU, aV, aW, aX, y, z, aY, aZ, a0, a1, a2, a3, a4, a5, j, a6 int64
	var a7, a8, a9, ba, k, d, bb, bc, bd, be, bf, bg, bh, bi, bj, bk int64
	var bl, bm, bn, bo, bp, bq, br, bs, A, B, bt, C, bu, bv, bw, e int64
	var bx, by, D, bz, bA, bB, bC, E, bD, F, G, H, bE, bF, bG, bH int64
	var bI, bJ, bK, bL, bM, bN int64
	var I, J, K, L, bO, N, bP, bQ, l, bR, bS, f, O, P, bT float64
	Q = m.G0
	b = Q - 2736
	m.G0 = b
	if 33030144 <= uint32(b+672) {
		goto h
	}
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(R-(b+672)) < 131073 {
		goto h
	}
	Fn8678(m, b+672)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
h:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = g
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aw
	Fn9878(m, b+656, b+528, b+512)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ay
	Fn8030(m, b+2720, b+496)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	if 1 < uint64(u+-1) {
		goto r
	}
	I = *(*float64)(unsafe.Add(a, uint32(b)+2720))
	J = float64(0)
	if base.F64_gt(I, J)|base.F64_lt(I, J) == 1 {
		goto i
	}
j:
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aM
	Fn9878(m, b+2720, b+400, b+384)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = v
	Fn8031(m, b+2720, b+368)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	if 1 < uint64(x+-1) {
		goto s
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+2720))
	L = float64(0)
	if base.F64_gt(K, L)|base.F64_lt(K, L) != 1 {
		goto c
	}
k:
	aX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aX != 1 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 1
	bO = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_add(bO, float64(1))
	n = 1
u:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(l1)
	ad = 0
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	o = h + l1
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o)+400)))
	N = *(*float64)(unsafe.Add(a, uint32(o)+392))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = base.I64_extend_i32_u(p) & 255
	if n == ad {
		goto l
	}
	if p&255 != 1 {
		goto l
	}
	bP = *(*float64)(unsafe.Add(a, uint32(b)+640))
	l = base.F64_add(N, bP)
	j = 1
v:
	bR = *(*float64)(unsafe.Add(a, uint32(l2)))
	q = base.I32_trunc_sat_f64_u(bR)
	i = h + q
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
w:
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = l
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	if a6 != 1 {
		goto m
	}
	if j != 1 {
		goto m
	}
	bS = *(*float64)(unsafe.Add(a, uint32(b)+640))
	if base.F64_lt(bS, l) != 0 {
		goto n
	}
b:
	bM = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bN
o:
	m.G0 = b + 2736
	return
a:
	return
i:
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aI
	Fn8035(m, l0, l1, b+464, b+448, b+432, b+416)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto o
r:
	if u == 0 {
		goto j
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aA
	V = Fn10003(m, b+480)
	a = m.M
	if V == 0 {
		goto j
	}
	goto i
c:
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aS
	Fn9878(m, b+608, b+336, b+320)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aU
	ab = Fn10129(m, b+304, 6344, 1)
	a = m.M
	if ab != 0 {
		goto k
	}
	aV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aW
	goto o
s:
	if x == 0 {
		goto c
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aO
	Z = Fn10003(m, b+352)
	a = m.M
	if Z != 0 {
		goto k
	}
	goto c
t:
	y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = y
	z = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = z
	aY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = y
	Fn9558(m, b+640, b+288, b+272)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	n = base.B2i32(a0 == 1)
	goto u
l:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a4
	Fn9558(m, b+2720, b+256, b+240)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	bQ = *(*float64)(unsafe.Add(a, uint32(b)+2720))
	l = bQ
	j = a5
	goto v
n:
	k = *(*int64)(unsafe.Add(a, uint32(b)+648))
	if r != 72 {
		goto x
	}
	if k != 1 {
		goto d
	}
	f = *(*float64)(unsafe.Add(a, uint32(b)+640))
	if base.F64_gt(f, float64(-1)) == 0 {
		goto p
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto p
	}
	c = base.I32_trunc_sat_f64_u(f)
y:
	if 2147483646 < uint32(c) {
		goto q
	}
	if base.F64_ne(f, base.F64_convert_i32_u(c)) != 0 {
		goto q
	}
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(ah) <= uint32(c) {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(ai) <= uint32(c) {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = *(*int64)(unsafe.Add(a, uint32(h+aj+c<<3)))
	if d == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(d) {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = d
f:
	B = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = B
	bt = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bt
	if base.I32_wrap_i64(B) != 0 {
		goto A
	}
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(q)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = C
	bu = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bu
	Fn9424(m, b+624, b+96, c)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
A:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bw
	e = 1
g:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = by
	Fn8032(m, b+2720, b, b+80)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	if 1 < uint64(D+-1) {
		goto B
	}
	O = *(*float64)(unsafe.Add(a, uint32(b)+2720))
	P = float64(0)
	if base.F64_gt(O, P)|base.F64_lt(O, P) != 1 {
		goto b
	}
C:
	if base.I32_wrap_i64(e) == 1 {
		F = e
		goto D
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bC
	Fn9067(m, b+2720, b+48)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = E
	bD = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bD
	F = E & 4294967295
D:
	if base.I32_wrap_i64(F) != 4 {
		goto E
	}
	G = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = G
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	Fn9085(m, b+560, b+32)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b))) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bH
	Fn9070(m, b+2720, 0, b+16, b)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bJ
F:
	bK = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bL
	goto w
m:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ba
	af = Fn10149(m, b+224, b+208)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != -1 {
		goto b
	}
	goto n
e:
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = A
	goto f
d:
	bn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bq
	Fn9878(m, b+2720, b+160, b+144)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bs
	e = k
	goto g
x:
	if r&-129 != 67 {
		goto d
	}
	if k != 1 {
		goto d
	}
	bh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bk
	Fn9060(m, b+2720, b+192, b+176)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bm
	e = 1
	goto g
p:
	if base.F64_gt(f, float64(0)) != 0 {
		goto G
	}
	s = 0
H:
	c = s
	goto y
G:
	s = -1
	goto H
q:
	bb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = be
	Fn9878(m, b+2720, b+128, b+112)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bg
	e = 1
	goto g
z:
	if d&4398046511104 != 0 {
		t = b + 2720
		*(*int64)(unsafe.Add(a, uint32(t)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(t))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto f
B:
	if D == 0 {
		goto b
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bA
	ap = Fn10003(m, b+64)
	a = m.M
	if ap == 0 {
		goto b
	}
	goto C
E:
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 1
	bT = *(*float64)(unsafe.Add(a, uint32(b)+640))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_add(bT, float64(1))
	goto F
}
func Fn8395(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var S, b, T, U, g, o, e, d, V, p, W, X, q, r, Y, Z int32
	var aa, ab, ac, ad, ae, af, s, t, ag, ah, ai, aj, ak, h, i, u int32
	var al, am, an, ao, ap, aq, ar, as, at, au int32
	var c, v, l, w, av, x, y, aw, ax, ay, az, aA, aB, aC, aD, aE int64
	var z, A, j, aF, aG, aH, aI, aJ, aK, aL, B, C, D, E, f, F int64
	var G, aM, aN, H, aO, aP, n, aQ, aR, aS, aT, I, J, aU, aV, K int64
	var L, k, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, N int64
	var a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo int64
	var bp, O, P, bq, br, bs, bt, Q int64
	var bu, bv, bw, bx, by, R, bz float64
	S = m.G0
	b = S - 2864
	m.G0 = b
	if 33030144 <= uint32(b+816) {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(T-(b+816)) < 131073 {
		goto b
	}
	Fn8678(m, b+816)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = c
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
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	o = 3
	e = Fn10114(m, l1, o)
	a = m.M
	d = g + e
	bu = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = bu
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(v)
	if uint32(base.I32_wrap_i64(v)) < uint32(o) {
		goto e
	}
	Fn10056(m, e)
	a = m.M
e:
	bv = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = bv
	l = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(l)
	if uint32(base.I32_wrap_i64(l)) < 3 {
		goto f
	}
	Fn10056(m, e)
	a = m.M
f:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	p = g + V
	w = int64(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[20]))))
	bw = *(*float64)(unsafe.Add(a, uint32(p)+uint32(_consts[21])))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = w
	av = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = av
	Fn10157(m, b+768, b+512, 127168, 5551584)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = x
	aw = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aB
	Fn9876(m, b+656, b+496, b+480, b+464, b+448)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 37
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(q)
	r = g + q
	aC = int64(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[22]))))
	bx = *(*float64)(unsafe.Add(a, uint32(r)+uint32(_consts[23])))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aE
	Fn10157(m, b+656, b+432, 142880, 5551656)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = A
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = j
	aF = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = z
	Fn9870(m, b+752, b+416, b+400, b+384)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+760))
	if aH&4294967167 != 67 {
		goto g
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aJ
h:
	B = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = C
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = 4683509416488599552
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = 4694694267241627648
	Fn10143(m, b+704, 3, b+592)
	a = m.M
	E = 6
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = E
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = f
	F = 7
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = f
	G = 4680774381314506752
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f
	aM = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aN
	Fn9511(m, b+736, b+352, b+336, b+320, b+304)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	by = *(*float64)(unsafe.Add(a, uint32(b)+736))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = by
	H = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(H)
	if uint32(base.I32_wrap_i64(H)) < 3 {
		goto i
	}
	Fn10056(m, e)
	a = m.M
i:
	aO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aP
	Fn10157(m, b+800, b+288, 137896, 5551728)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+808))
	if n == 0 {
		goto c
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+800))
	if n != 7 {
		goto j
	}
	if base.I32_trunc_sat_f64_u(R) == 0 {
		goto c
	}
j:
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = R
k:
	aU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aV
	Fn10157(m, b+656, b+240, 721928, 5551872)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = K
	Fn10157(m, b+784, b+224, 747752, 5551944)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = k
	aW = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aW
	if k == 0 {
		goto d
	}
	bz = *(*float64)(unsafe.Add(a, uint32(b)+768))
	s = base.I32_trunc_sat_f64_u(bz)
	if k != 7 {
		goto l
	}
	if s == 0 {
		goto d
	}
l:
	t = *(*int32)(unsafe.Add(a, _consts[18]))
	ag = Fn10113(m, t+6133, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(ag)
	if base.I32_wrap_i64(k) != 72 {
		goto m
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g+s)+12))
	if ah == 0 {
		goto n
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aY
	Fn10157(m, b+688, b+144, 111680, 5552376)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a4
	Fn9870(m, b+656, b+128, b+112, b+96)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = a6
o:
	be = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bf
p:
	bo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bp
	Fn10157(m, b+656, b+32, 721928, 5552448)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = O
	ap = Fn10113(m, t+6134, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(ap)
	aq = *(*int32)(unsafe.Add(a, uint32(b)+792))
	if aq == 0 {
		goto q
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b))) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bt
	Fn9166(m, b+656, b+16, 721656, b, 5553312, 1)
	a = m.M
	ar = m.ExcPending
	if ar == 0 {
		Q = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
		*(*int64)(unsafe.Add(a, uint32(l0))) = Q
		m.G0 = b + 2864
		return
	}
a:
	return
g:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aL
	Fn9072(m, b+656, b+368)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto h
q:
	Fn10017(m, 42, 96824)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn10017(m, 42, 97192)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn10017(m, 42, 96824)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if l&4294967295 == 0 {
		goto r
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aT
	Fn9166(m, b+656, b+272, 137896, b+256, 5551800, 1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = I
	goto k
m:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bh
	Fn10157(m, b+672, b+208, 111680, 6298368)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bn
	Fn9870(m, b+720, b+192, b+176, b+160)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto p
n:
	ak = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	h = Fn10049(m, ak, 72)
	a = m.M
	i = g + h
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = h + 16
	u = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a8
	Fn10109(m, h, u, b+80)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(h)
	N = 72
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = N
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bb
	Fn9301(m, b+656, b+64, b+48)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bd
	goto o
}
func Fn8498(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ak, b, al, am, an, ao, t, d, u, ap, h, k, aq, c, v, ar int32
	var as, at, au, av, l, w, x, p, aw, ax, ay, y, az, z, q, aA int32
	var aB, aC, aD, aE, aF, aG, A, i, aH, n, r, aI, B, C, D, E int32
	var aJ, aK, aL, F, j, aM, o, s, aN, G, H, I, J, aO, aP, aQ int32
	var aR, aS, aT int32
	var e, K, aU, aV, aW, aX, L, aY, aZ, a0, a1, a2, a3, a4, a5, a6 int64
	var N, a7, a8, a9, ba, O, bb, bc, bd, be, bf, bg, bh, P, Q, bi int64
	var bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, R, S, bu, bv, bw int64
	var bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, T, U, f int64
	var V, bK, bL, bM, W, bN, bO, bP, bQ, bR, bS, bT, bU, X, Y, g int64
	var Z, bV, bW, bX, aa, bY, bZ, b0, b1 int64
	var ab, ac, ad, b2, ae, af, b3, ag, ah, ai, aj, b4, b5, b6, b7 float64
	ak = m.G0
	b = ak - 2816
	m.G0 = b
	if 33030144 <= uint32(b+752) {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(al-(b+752)) < 131073 {
		goto f
	}
	Fn8678(m, b+752)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
f:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = e
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(K+-1) {
		goto o
	}
	ab = *(*float64)(unsafe.Add(a, uint32(l2)))
	ac = float64(0)
	if base.F64_gt(ab, ac)|base.F64_lt(ab, ac) == 1 {
		goto g
	}
h:
	Fn10017(m, 42, 893248)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
g:
	aW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aX
	Fn8752(m, b+736, b+496)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	t = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	u = Fn10106(m, t, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+u))) = t
	ad = base.F64_convert_i32_u(u)
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = ad
	L = 72
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = L
	aY = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a0
	Fn9212(m, b+2800, b+480, b+464)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a2
	h = b + 672
	k = b + 448
	aq = m.G0
	c = aq - 48
	m.G0 = c
	v = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if v == 6 {
		goto p
	}
	if v != 33 {
		goto q
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = a4
	Fn8721(m, c+32, c+16)
	a = m.M
	a5 = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = a6
	Fn8779(m, h, c)
	a = m.M
i:
	m.G0 = c + 48
	N = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if 1 < uint64(N+-1) {
		goto r
	}
	ae = *(*float64)(unsafe.Add(a, uint32(b)+672))
	af = float64(0)
	if base.F64_gt(ae, af)|base.F64_lt(ae, af) == 1 {
		goto j
	}
k:
	Fn10017(m, 42, 243880)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	if K == 0 {
		goto h
	}
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aV
	an = Fn10003(m, b+512)
	a = m.M
	if an == 0 {
		goto h
	}
	goto g
p:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	ar = *(*int32)(unsafe.Add(a, _consts[1]))
	b2 = *(*float64)(unsafe.Add(a, uint32(k)))
	as = *(*int32)(unsafe.Add(a, uint32(ar+base.I32_trunc_sat_f64_u(b2))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as)+uint32(_consts[30]))))
	*(*float64)(unsafe.Add(a, uint32(h))) = base.F64_convert_i32_u(int32(uint32(at)>>4) & 1)
	goto i
q:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	goto i
j:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ba
	O = 72
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = O
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = ad
	bb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l2)))
	bf = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = O
	Fn9894(m, b+720, b+416, b+400, b+384, b+368)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bh
	l = *(*int32)(unsafe.Add(a, uint32(b)+728))
	if l < 6 {
		goto b
	}
	if l&2147483519 == 67 {
		goto b
	}
	b3 = *(*float64)(unsafe.Add(a, uint32(b)+720))
	w = 0
	if base.B2i32(l != 7)|base.B2i32(base.I32_trunc_sat_f64_u(b3) != w) == w {
		goto b
	}
	P = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ag = *(*float64)(unsafe.Add(a, uint32(l3)))
	ah = *(*float64)(unsafe.Add(a, uint32(b)+720))
	Q = *(*int64)(unsafe.Add(a, uint32(b)+728))
	if Q != 1 {
		goto s
	}
	if P != 1 {
		goto c
	}
	if base.F64_ne(ah, ag) != 0 {
		goto c
	}
b:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aE == 0 {
		goto t
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bJ
	T = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = T
	U = 6
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = U
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = f
	V = 7
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f
	Fn8869(m, b+2800, b+144, b+128, b+112)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bL
	aG = *(*int32)(unsafe.Add(a, uint32(b)+744))
	if aG == 0 {
		goto u
	}
	A = 0
	b4 = *(*float64)(unsafe.Add(a, uint32(b)+736))
	bM = *(*int64)(unsafe.Add(a, uint32(b)+744))
	if bM == 7 {
		goto v
	}
	i = A
w:
	if i == 0 {
		n = A
		goto x
	}
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(d+i)+6)))
	n = aH
x:
	if n == 0 {
		goto l
	}
	r = *(*int32)(unsafe.Add(a, uint32(d+n<<2&28)+uint32(_consts[67])))
	if int32(uint32(r)>>16) != n {
		goto l
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+728))
	aI = *(*int32)(unsafe.Add(a, uint32(d+i)+12))
	B = d + aI
	C = r & 65535
	D = 3
	E = C << (uint(D) % 32)
	b5 = *(*float64)(unsafe.Add(a, uint32(b)+720))
	*(*float64)(unsafe.Add(a, uint32(B+E+r&65528)+8)) = b5
	*(*uint8)(unsafe.Add(a, uint32(B+C+E&524224))) = uint8(W)
	if uint32(base.I32_wrap_i64(W)) < uint32(D) {
		goto m
	}
	Fn10056(m, i)
	a = m.M
m:
	bR = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bU
	X = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = X
	Y = 6
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = Y
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = g
	Z = 7
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	Fn9121(m, b+2800, b+64, b+48, b+32)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bW
	aL = *(*int32)(unsafe.Add(a, uint32(b)+744))
	if aL == 0 {
		goto y
	}
	F = 0
	b6 = *(*float64)(unsafe.Add(a, uint32(l0)))
	bX = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if bX == 7 {
		goto z
	}
	j = F
A:
	if j == 0 {
		o = F
		goto B
	}
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(d+j)+6)))
	o = aM
B:
	if o == 0 {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(d+o<<2&28)+uint32(_consts[68])))
	if int32(uint32(s)>>16) != o {
		goto n
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+728))
	aN = *(*int32)(unsafe.Add(a, uint32(d+j)+12))
	G = d + aN
	H = s & 65535
	I = 3
	J = H << (uint(I) % 32)
	b7 = *(*float64)(unsafe.Add(a, uint32(b)+720))
	*(*float64)(unsafe.Add(a, uint32(G+J+s&65528)+8)) = b7
	*(*uint8)(unsafe.Add(a, uint32(G+H+J&524224))) = uint8(aa)
	if uint32(base.I32_wrap_i64(aa)) < uint32(I) {
		goto e
	}
	Fn10056(m, j)
	a = m.M
e:
	m.G0 = b + 2816
	return
r:
	if N == 0 {
		goto k
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a8
	au = Fn10003(m, b+432)
	a = m.M
	if au == 0 {
		goto k
	}
	goto j
c:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = br
	Fn10157(m, b+704, b+288, 376, 6084312)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	y = l + -6
	if 27 < uint32(y) {
		goto d
	}
	if int32(1)<<(uint(y)%32)&134217731 == 0 {
		goto d
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bt
	Fn8763(m, b+640, b+272)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	ai = *(*float64)(unsafe.Add(a, uint32(b)+640))
	R = *(*int64)(unsafe.Add(a, uint32(b)+712))
	aj = *(*float64)(unsafe.Add(a, uint32(b)+704))
	S = *(*int64)(unsafe.Add(a, uint32(b)+648))
	if S != 1 {
		goto C
	}
	if R != 1 {
		goto b
	}
	if base.F64_eq(ai, aj) != 0 {
		goto d
	}
	goto b
s:
	x = base.I32_wrap_i64(P)
	p = base.I32_wrap_i64(Q)
	if p&-129 != 67 {
		goto D
	}
	if x&-129 == 67 {
		goto E
	}
D:
	if p != x {
		goto c
	}
	if p != 4 {
		goto F
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bl
	aw = Fn10146(m, b+352, b+336)
	a = m.M
	if aw != 0 {
		goto c
	}
	goto b
E:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bp
	ax = Fn10130(m, b+320, b+304)
	a = m.M
	if ax != 0 {
		goto b
	}
	goto c
F:
	if base.I32_trunc_sat_f64_u(ah) != base.I32_trunc_sat_f64_u(ag) {
		goto c
	}
	goto b
d:
	bC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bD
	Fn8763(m, b+624, b+192)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bH
	Fn9299(m, b+2800, b+176, b+160)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto b
C:
	z = base.I32_wrap_i64(R)
	q = base.I32_wrap_i64(S)
	if q&-129 != 67 {
		goto G
	}
	if z&-129 == 67 {
		goto H
	}
G:
	if q != z {
		goto b
	}
	if q != 4 {
		goto I
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bx
	aA = Fn10146(m, b+256, b+240)
	a = m.M
	if aA == 0 {
		goto d
	}
	goto b
H:
	by = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bB
	aB = Fn10130(m, b+224, b+208)
	a = m.M
	if aB == 0 {
		goto b
	}
	goto d
I:
	if base.I32_trunc_sat_f64_u(ai) == base.I32_trunc_sat_f64_u(aj) {
		goto d
	}
	goto b
y:
	Fn10017(m, 42, 96824)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn10017(m, 42, 96824)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn10017(m, 43, 262008)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	i = base.I32_trunc_sat_f64_u(b4)
	goto w
l:
	bN = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bQ
	Fn9166(m, b+2800, b+96, 893128, b+80, 6084384, 1)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto m
z:
	j = base.I32_trunc_sat_f64_u(b6)
	goto A
n:
	bY = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b))) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b1
	Fn9166(m, b+2800, b+16, 625464, b, 6084456, 1)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn9511(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var t, an, g, B, C, e, h, ao, ap, D, E, aq, ar, F, as, at float64
	var au, av, aw, G, H, I, ax float64
	var i, ay, az, aA, aB, j, aC, aD, u, J, K, aE, aF, L, aG, aH int64
	var N, O, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, P int64
	var Q, R, aV, aW, S, T, aX, aY, U, aZ, a0, a1, a2, a3, a4, a5 int64
	var V, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, W, bh, bi, X int64
	var Y, bj, bk, bl, bm, bn, bo int64
	var bp, b, k, bq, br, v, Z, l, bs, bt, bu, bv, bw, w, aa, bx int32
	var f, by, ab, x, ac, bz, y, bA, ad, c, d, ae, bB, n, af, bC int32
	var o, ag, bD, p, ah, bE, q, ai, bF, r, aj, bG, s, ak, bH, z int32
	var bI, bJ, bK, bL, bM, bN, bO, al, bP, bQ, bR, bS, A, am, bT int32
	t = float64(0)
	i = 0
	bp = m.G0
	b = bp - 528
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = i
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k&-129 == 67 {
		e = t
		goto f
	}
	if k < 6 {
		e = t
		goto f
	}
	an = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.B2i32(k == 7)&base.B2i32(base.I32_trunc_sat_f64_u(an) == 0) != 0 {
		e = t
		goto f
	}
	ay = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = az
	aA = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aA
	aB = *(*int64)(unsafe.Add(a, _consts[70]))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aB
	Fn8791(m, b+512, b+352, b+336)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	g = *(*float64)(unsafe.Add(a, uint32(b)+512))
	j = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if base.I32_wrap_i64(j) != 0 {
		goto p
	}
	if base.I32_trunc_sat_f64_u(g) == 0 {
		goto q
	}
p:
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = j
	if 1 < uint64(j+-1) {
		goto r
	}
	B = float64(0)
	v = base.F64_gt(g, B) | base.F64_lt(g, B)
i:
	e = base.F64_convert_i32_s(v)
f:
	h = *(*float64)(unsafe.Add(a, uint32(l1)))
	u = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	if u == 0 {
		goto s
	}
	f = base.F64_ne(e, float64(0))
c:
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aT
	by = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if by != 9 {
		goto t
	}
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
	ar = *(*float64)(unsafe.Add(a, uint32(l3)))
	x = ab + base.I32_trunc_sat_f64_u(ar)
	ac = *(*int32)(unsafe.Add(a, uint32(x)))
	if ac != 0 {
		goto u
	}
	F = float64(0)
	P = 195
v:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = P
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = F
	bz = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if bz != 0 {
		goto d
	}
	as = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(as) != 0 {
		goto d
	}
	y = 0
	bA = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	ad = Fn10049(m, bA, 195)
	a = m.M
	c = ab + ad
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	d = int32(*(*uint16)(unsafe.Add(a, uint32(x)+4)))
	if d&64 == y {
		n = y
		goto w
	}
	ae = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	bB = 100
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(bB)
	n = ae
w:
	if d&1 != 0 {
		goto x
	}
	o = n
y:
	if d&2 != 0 {
		goto z
	}
	p = o
A:
	if d&4 != 0 {
		goto B
	}
	q = p
C:
	if d&8 != 0 {
		goto D
	}
	r = q
E:
	if d&16 != 0 {
		goto F
	}
	s = r
G:
	if d&128 != 0 {
		goto H
	}
	z = s
I:
	if d&32 == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = z + 1
	bI = 121
	*(*uint8)(unsafe.Add(a, uint32(c+z)+4)) = uint8(bI)
J:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 195
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(ad)
d:
	U = int64(*(*uint32)(unsafe.Add(a, uint32(b)+456)))
	if U != 0 {
		goto j
	}
	au = *(*float64)(unsafe.Add(a, uint32(b)+448))
	if base.I32_trunc_sat_f64_u(au) != 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 0
k:
	V = int64(*(*uint32)(unsafe.Add(a, uint32(b)+440)))
	if V != 0 {
		goto l
	}
	av = *(*float64)(unsafe.Add(a, uint32(b)+432))
	if base.I32_trunc_sat_f64_u(av) != 0 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = 0
m:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bg
	Fn9329(m, b+512, b+176, b+160)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	aw = *(*float64)(unsafe.Add(a, uint32(b)+512))
	al = base.I32_trunc_sat_f64_u(aw)
	if u != 0 {
		goto K
	}
	if base.I32_trunc_sat_f64_u(h) != 0 {
		goto g
	}
n:
	G = base.F64_convert_i32_u(al)
	W = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(W+-1) {
		goto L
	}
	H = *(*float64)(unsafe.Add(a, uint32(l1)))
	I = float64(0)
	if base.F64_gt(H, I)|base.F64_lt(H, I) == 1 {
		goto h
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 9
	*(*float64)(unsafe.Add(a, uint32(l0))) = G
M:
	m.G0 = b + 528
	return
a:
	return
q:
	if k == 9 {
		goto N
	}
	C = float64(0)
O:
	e = C
	goto f
r:
	if base.B2i32(j == 0) != 0 {
		v = 0
		goto i
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aD
	br = Fn10003(m, b+320)
	a = m.M
	v = br
	goto i
N:
	C = float64(1)
	goto O
s:
	Z = base.F64_ne(e, float64(0))
	if base.I32_trunc_sat_f64_u(h) != 0 {
		f = Z
		goto c
	}
	if base.F64_eq(e, float64(0)) != 0 {
		f = Z
		goto c
	}
	l = 1
	bs = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if bs != 0 {
		f = l
		goto c
	}
	ao = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(ao) != 0 {
		f = l
		goto c
	}
	J = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = J
	K = 4635329916471083008
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = K
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = J
	Fn8791(m, b+416, b+304, b+288)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b)+424))
	if bu != 6 {
		f = l
		goto c
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+416))
	if base.I32_trunc_sat_f64_u(ap) != 87864 {
		f = l
		goto c
	}
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(L+-1) {
		goto P
	}
	D = *(*float64)(unsafe.Add(a, uint32(l1)))
	E = float64(0)
	if base.F64_gt(D, E)|base.F64_lt(D, E) == 1 {
		goto o
	}
e:
	aO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aP
	goto M
o:
	N = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = N
	O = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = O
	aI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = O
	Fn9303(m, b+512, b+48, b+32, 132808088)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+520))
	if w&-129 == 67 {
		goto e
	}
	if w < 6 {
		goto e
	}
	aq = *(*float64)(unsafe.Add(a, uint32(b)+512))
	aa = 0
	if base.B2i32(w != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aq) != aa) == aa {
		goto e
	}
	aK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b))) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aN
	Fn9306(m, b+480, b+16, b)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto e
P:
	if L == 0 {
		goto e
	}
	aG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aH
	bv = Fn10003(m, b+64)
	a = m.M
	if bv == 0 {
		goto e
	}
	goto o
t:
	if f == 0 {
		goto d
	}
	Q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = Q
	R = 4676594587861516288
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = R
	aV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = Q
	Fn8791(m, b+448, b+272, b+256)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if bK != 0 {
		goto d
	}
	at = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(at) != 0 {
		goto d
	}
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = S
	T = 4676596786884771840
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = T
	aX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = S
	Fn8791(m, b+432, b+240, b+224)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto d
u:
	aU = int64(*(*uint8)(unsafe.Add(a, uint32(x)+22)))
	F = base.F64_convert_i32_s(ac)
	P = aU
	goto v
x:
	af = n + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	bC = 103
	*(*uint8)(unsafe.Add(a, uint32(c+n)+4)) = uint8(bC)
	o = af
	goto y
z:
	ag = o + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	bD = 105
	*(*uint8)(unsafe.Add(a, uint32(c+o)+4)) = uint8(bD)
	p = ag
	goto A
B:
	ah = p + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	bE = 109
	*(*uint8)(unsafe.Add(a, uint32(c+p)+4)) = uint8(bE)
	q = ah
	goto C
D:
	ai = q + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	bF = 115
	*(*uint8)(unsafe.Add(a, uint32(c+q)+4)) = uint8(bF)
	r = ai
	goto E
F:
	aj = r + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	bG = 117
	*(*uint8)(unsafe.Add(a, uint32(c+r)+4)) = uint8(bG)
	s = aj
	goto G
H:
	ak = s + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	bH = 118
	*(*uint8)(unsafe.Add(a, uint32(c+s)+4)) = uint8(bH)
	z = ak
	goto I
j:
	if U&4294967167 == 67 {
		goto k
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if aZ&4294967167 != 67 {
		goto Q
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a1
R:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a5
	goto k
Q:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a3
	Fn9072(m, b+512, b+208)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto R
l:
	if V&4294967167 == 67 {
		goto m
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if a6&4294967167 != 67 {
		goto S
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a8
T:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bc
	goto m
S:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ba
	Fn9072(m, b+512, b+192)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto T
g:
	bP = *(*int32)(unsafe.Add(a, _consts[1]))
	bQ = 1
	*(*uint8)(unsafe.Add(a, uint32(bP+al)+23)) = uint8(bQ)
	goto n
K:
	if u != 6 {
		goto g
	}
	if base.I32_trunc_sat_f64_u(h) == 87864 {
		goto n
	}
	goto g
h:
	if base.I32_trunc_sat_f64_u(h) == 87864 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 9
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = G
	X = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = X
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = Y
	bj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Y
	Fn9303(m, b+512, b+128, b+112, 132808088)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+520))
	if A&-129 == 67 {
		goto b
	}
	if A < 6 {
		goto b
	}
	ax = *(*float64)(unsafe.Add(a, uint32(b)+512))
	am = 0
	if base.B2i32(A != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ax) != am) == am {
		goto b
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bo
	Fn9306(m, b+480, b+96, b+80)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto b
L:
	if W == 0 {
		goto b
	}
	bh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bi
	bR = Fn10003(m, b+144)
	a = m.M
	if bR == 0 {
		goto b
	}
	goto h
	goto h
}
