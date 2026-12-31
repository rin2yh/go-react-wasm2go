package p77

import (
	base "github.com/rin2yh/goreact/internal/enginedev/base"
	_ "github.com/rin2yh/goreact/internal/enginedev/p76"
	"math"
	"unsafe"
)

func Fn121(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var o, V, b, w, g, h, i, x, W, X, Y, Z, c, aa, ab, j int32
	var k, l, ac, ad, ae, af, y, z, ag, ah, A, p, q, n, B, ai int32
	var aj, C, ak, D, al, E, F, d, e, f, G, am, an, ao, ap, H int32
	var aq, ar, as, at, au, r, s, t, av, I, J, u, K, L, aw, v int32
	var ax, ay, az, aA int32
	var N, O, aB, aC, P, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN int64
	var aO, aP, Q, R, S, aQ, aR, aS, aT, aU, aV, T, aW, aX, aY, aZ int64
	var a0, a1, a2, a3, a4, U, a5, a6 int64
	var a7, a8, a9, ba, bb, bc float64
	_, _, _ = ah, ai, ao
	o = 0
	V = m.G0
	b = V - 2416
	m.G0 = b
	w = -1
	g = o
	h = o
	i = o
	x = o
i:
	if w == 1 {
		d = g
		e = h
		f = i
		G = x
		goto c
	}
	if 33030144 <= uint32(b+352) {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(W-(b+352)) < 131073 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2408)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2404)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2412)) = i
	Fn1428(m, b+352)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
d:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = Y
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = N
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	c = Z + l1
	aa = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[2]))) = uint8(aa)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[3]))) = 4681264213744680960
	*(*int32)(unsafe.Add(a, uint32(b)+2404)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2408)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2412)) = i
	Fn3725(m, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+2404)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2408)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2412)) = i
	Fn93(m, b+264, l1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	O = int64(*(*uint8)(unsafe.Add(a, uint32(c)+912)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = O
	a7 = *(*float64)(unsafe.Add(a, uint32(c)+904))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = a7
	j = b + 328
	*(*int32)(unsafe.Add(a, uint32(b)+2404)) = j
	k = c + 912
	*(*int32)(unsafe.Add(a, uint32(b)+2408)) = k
	l = c + 904
	*(*int32)(unsafe.Add(a, uint32(b)+2412)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = O
	aB = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aB
	Fn3808(m, b+248, b+160, 86896, 1390544)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	a8 = *(*float64)(unsafe.Add(a, uint32(b)+248))
	aC = *(*int64)(unsafe.Add(a, uint32(b)+256))
	P = int64(*(*uint8)(unsafe.Add(a, uint32(c)+912)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = P
	a9 = *(*float64)(unsafe.Add(a, uint32(c)+904))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aC
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = a8
	aD = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[4]))))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aD
	ba = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[5])))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ba
	if P != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2408)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2404)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2412)) = l
	Fn3696(m, 42, 84208)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
e:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 2416
	return
k:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a6
	goto b
l:
	if T == 0 {
		goto m
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a4
	goto b
a:
	av = int32(m.ExcTag)
	a2 = int64(m.ExcVals[0])
	m.ExcPending = 0
	if av == 0 {
		goto n
	}
	m.ExcPending = 1
o:
	return
c:
	if G != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2404)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2408)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2412)) = f
	aI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aN
	Fn1338(m, b+216, l1, b+112, b+96, b+80)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 2
	an = *(*int32)(unsafe.Add(a, _consts[6]))
	H = an
q:
	*(*int32)(unsafe.Add(a, _consts[6])) = H + -1
	S = int64(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*int64)(unsafe.Add(a, uint32(e))) = S
	bb = *(*float64)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = bb
	if S != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2408)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2404)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2412)) = f
	Fn3696(m, 42, 84208)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto e
j:
	*(*int32)(unsafe.Add(a, uint32(b)+2404)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2408)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2412)) = l
	aE = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aH
	Fn1560(m, b+232, b+144, 86896, b+128, 1390616, 1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = 0
	y = *(*int32)(unsafe.Add(a, _consts[6]))
	z = y + 1
	*(*int32)(unsafe.Add(a, _consts[6])) = z
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = af
	ag = *(*int32)(unsafe.Add(a, _consts[7]))
	if y < ag {
		D = z
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2408)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2404)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2412)) = l
	ah = 0
	A = *(*int32)(unsafe.Add(a, _consts[6]))
	p = *(*int32)(unsafe.Add(a, _consts[7]))
	if A <= p {
		B = p
		goto s
	}
	q = p
t:
	if q != 0 {
		goto u
	}
	n = 8
v:
	if n < A {
		q = n
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = n
	B = n
s:
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[8]))
	C = Fn1424(m, aj, B*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[8])) = C
	if C != 0 {
		goto w
	}
	Fn2090(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	al = *(*int32)(unsafe.Add(a, _consts[8]))
	E = al + D*164 + -164
	F = b + 180
	if F == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	d = k
	e = j
	f = l
	G = 0
	goto c
w:
	ak = *(*int32)(unsafe.Add(a, _consts[6]))
	D = ak
	goto f
u:
	n = q << 1
	goto v
x:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ao = 0
	ap = *(*int32)(unsafe.Add(a, _consts[6]))
	Q = *(*int64)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Q
	R = *(*int64)(unsafe.Add(a, _consts[10]))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 1
	H = ap
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(b)+2404)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2408)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2412)) = f
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aT
	Fn1560(m, b+184, b+64, 86896, b+48, 1392056, 1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if as != 1 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2408)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2404)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2412)) = f
	aU = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b))) = aV
	Fn3694(m, b)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto e
y:
	au = *(*int32)(unsafe.Add(a, uint32(b)+300))
	T = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if au != 2 {
		goto l
	}
	if T == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2408)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2404)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2412)) = f
	aW = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aZ
	r = b + 32
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if s < 6 {
		goto g
	}
	if s&2147483519 == 67 {
		goto g
	}
	bc = *(*float64)(unsafe.Add(a, uint32(r)))
	if base.B2i32(s != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bc) != 0) != 0 {
		t = r
		goto z
	}
g:
	t = b + 16
z:
	a0 = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a1
	goto b
n:
	I = int32(a2)
	m.G0 = b
	J = *(*int32)(unsafe.Add(a, uint32(I+4)))
	u = *(*int32)(unsafe.Add(a, uint32(I)))
	K = b + 180
	L = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if L == 0 {
		goto h
	}
	if K == 0 {
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	if aw == K {
		goto A
	}
	v = 0
B:
	if v != 0 {
		ax = *(*int32)(unsafe.Add(a, uint32(b)+2412))
		ay = *(*int32)(unsafe.Add(a, uint32(b)+2408))
		az = *(*int32)(unsafe.Add(a, uint32(b)+2404))
		w = v
		g = ay
		h = az
		i = ax
		x = J
		goto i
	}
	Fn21(m, u, J)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	v = L
	goto B
m:
	U = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(l0))) = U
	goto b
}
func Fn136(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var o, W, b, w, g, h, i, x, X, Y, Z, aa, c, ab, ac, j int32
	var k, l, ad, ae, af, ag, y, z, ah, ai, A, p, q, n, B, aj int32
	var ak, C, al, D, am, E, F, G, d, e, f, H, an, ao, ap, aq int32
	var I, ar, as, at, au, av, r, s, t, aw, J, K, u, L, N, ax int32
	var v, ay, az, aA, aB int32
	var O, P, aC, aD, Q, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO int64
	var R, S, T, aP, aQ, aR, aS, aT, aU, U, aV, aW, aX, aY, aZ, a0 int64
	var a1, a2, a3, V, a4, a5 int64
	var a6, a7, a8, a9, ba, bb float64
	_, _, _ = ai, aj, ap
	o = 0
	W = m.G0
	b = W - 2400
	m.G0 = b
	w = -1
	g = o
	h = o
	i = o
	x = o
i:
	if w == 1 {
		d = g
		e = h
		f = i
		H = x
		goto c
	}
	if 33030144 <= uint32(b+336) {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(X-(b+336)) < 131073 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2392)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2388)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2396)) = i
	Fn1428(m, b+336)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
d:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = Z
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = O
	aa = *(*int32)(unsafe.Add(a, _consts[1]))
	c = aa + l1
	ab = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[2]))) = uint8(ab)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[3]))) = 4681261464965611520
	*(*int32)(unsafe.Add(a, uint32(b)+2388)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2392)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2396)) = i
	Fn3725(m, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+2388)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2392)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2396)) = i
	Fn908(m, b+248, l1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	P = int64(*(*uint8)(unsafe.Add(a, uint32(c)+912)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = P
	a6 = *(*float64)(unsafe.Add(a, uint32(c)+904))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = a6
	j = b + 312
	*(*int32)(unsafe.Add(a, uint32(b)+2388)) = j
	k = c + 912
	*(*int32)(unsafe.Add(a, uint32(b)+2392)) = k
	l = c + 904
	*(*int32)(unsafe.Add(a, uint32(b)+2396)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	aC = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aC
	Fn3808(m, b+232, b+144, 86896, 1404368)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+232))
	aD = *(*int64)(unsafe.Add(a, uint32(b)+240))
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(c)+912)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = Q
	a8 = *(*float64)(unsafe.Add(a, uint32(c)+904))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aD
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = a7
	aE = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[4]))))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aE
	a9 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[5])))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = a9
	if Q != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2392)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2388)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2396)) = l
	Fn3696(m, 42, 84208)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
e:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 2400
	return
k:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a5
	goto b
l:
	if U == 0 {
		goto m
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a3
	goto b
a:
	aw = int32(m.ExcTag)
	a1 = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aw == 0 {
		goto n
	}
	m.ExcPending = 1
o:
	return
c:
	if H != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2388)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2392)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2396)) = f
	aJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aM
	Fn108(m, b+200, l1, b+96, b+80)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 2
	ao = *(*int32)(unsafe.Add(a, _consts[6]))
	I = ao
q:
	*(*int32)(unsafe.Add(a, _consts[6])) = I + -1
	T = int64(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*int64)(unsafe.Add(a, uint32(e))) = T
	ba = *(*float64)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ba
	if T != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2392)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2388)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2396)) = f
	Fn3696(m, 42, 84208)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto e
j:
	*(*int32)(unsafe.Add(a, uint32(b)+2388)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2392)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2396)) = l
	aF = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aI
	Fn1560(m, b+216, b+128, 86896, b+112, 1404440, 1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = 0
	y = *(*int32)(unsafe.Add(a, _consts[6]))
	z = y + 1
	*(*int32)(unsafe.Add(a, _consts[6])) = z
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = ag
	ah = *(*int32)(unsafe.Add(a, _consts[7]))
	if y < ah {
		D = z
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2392)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2388)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2396)) = l
	ai = 0
	A = *(*int32)(unsafe.Add(a, _consts[6]))
	p = *(*int32)(unsafe.Add(a, _consts[7]))
	if A <= p {
		B = p
		goto s
	}
	q = p
t:
	if q != 0 {
		goto u
	}
	n = 8
v:
	if n < A {
		q = n
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = n
	B = n
s:
	aj = 0
	ak = *(*int32)(unsafe.Add(a, _consts[8]))
	C = Fn1424(m, ak, B*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[8])) = C
	if C != 0 {
		goto w
	}
	Fn2090(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	am = *(*int32)(unsafe.Add(a, _consts[8]))
	E = 164
	F = am + D*E + -164
	G = b + E
	if G == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	d = k
	e = j
	f = l
	H = 0
	goto c
w:
	al = *(*int32)(unsafe.Add(a, _consts[6]))
	D = al
	goto f
u:
	n = q << 1
	goto v
x:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ap = 0
	aq = *(*int32)(unsafe.Add(a, _consts[6]))
	R = *(*int64)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = R
	S = *(*int64)(unsafe.Add(a, _consts[10]))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 1
	I = aq
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(b)+2388)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2392)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2396)) = f
	aP = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
	Fn1560(m, b+168, b+64, 86896, b+48, 1404512, 1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if at != 1 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2392)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2388)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2396)) = f
	aT = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b))) = aU
	Fn3694(m, b)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto e
y:
	av = *(*int32)(unsafe.Add(a, uint32(b)+284))
	U = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if av != 2 {
		goto l
	}
	if U == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2392)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2388)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2396)) = f
	aV = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aY
	r = b + 32
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if s < 6 {
		goto g
	}
	if s&2147483519 == 67 {
		goto g
	}
	bb = *(*float64)(unsafe.Add(a, uint32(r)))
	if base.B2i32(s != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bb) != 0) != 0 {
		t = r
		goto z
	}
g:
	t = b + 16
z:
	aZ = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a0
	goto b
n:
	J = int32(a1)
	m.G0 = b
	K = *(*int32)(unsafe.Add(a, uint32(J+4)))
	u = *(*int32)(unsafe.Add(a, uint32(J)))
	L = b + 164
	N = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if N == 0 {
		goto h
	}
	if L == 0 {
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if ax == L {
		goto A
	}
	v = 0
B:
	if v != 0 {
		ay = *(*int32)(unsafe.Add(a, uint32(b)+2396))
		az = *(*int32)(unsafe.Add(a, uint32(b)+2392))
		aA = *(*int32)(unsafe.Add(a, uint32(b)+2388))
		w = v
		g = az
		h = aA
		i = ay
		x = K
		goto i
	}
	Fn21(m, u, K)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	v = N
	goto B
m:
	V = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(l0))) = V
	goto b
}
func Fn143(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var o, W, b, w, g, h, i, x, X, Y, Z, aa, c, ab, ac, j int32
	var k, l, ad, ae, af, ag, y, z, ah, ai, A, p, q, n, B, aj int32
	var ak, C, al, D, am, E, F, G, d, e, f, H, an, ao, ap, aq int32
	var I, ar, as, at, au, av, r, s, t, aw, J, K, u, L, N, ax int32
	var v, ay, az, aA, aB int32
	var O, P, aC, aD, Q, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO int64
	var R, S, T, aP, aQ, aR, aS, aT, aU, U, aV, aW, aX, aY, aZ, a0 int64
	var a1, a2, a3, V, a4, a5 int64
	var a6, a7, a8, a9, ba, bb float64
	_, _, _ = ai, aj, ap
	o = 0
	W = m.G0
	b = W - 2400
	m.G0 = b
	w = -1
	g = o
	h = o
	i = o
	x = o
i:
	if w == 1 {
		d = g
		e = h
		f = i
		H = x
		goto c
	}
	if 33030144 <= uint32(b+336) {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(X-(b+336)) < 131073 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2392)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2388)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2396)) = i
	Fn1428(m, b+336)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
d:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = Z
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = O
	aa = *(*int32)(unsafe.Add(a, _consts[1]))
	c = aa + l1
	ab = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[2]))) = uint8(ab)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[3]))) = 4681261464965611520
	*(*int32)(unsafe.Add(a, uint32(b)+2388)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2392)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2396)) = i
	Fn3725(m, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+2388)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2392)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2396)) = i
	Fn908(m, b+248, l1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	P = int64(*(*uint8)(unsafe.Add(a, uint32(c)+912)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = P
	a6 = *(*float64)(unsafe.Add(a, uint32(c)+904))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = a6
	j = b + 312
	*(*int32)(unsafe.Add(a, uint32(b)+2388)) = j
	k = c + 912
	*(*int32)(unsafe.Add(a, uint32(b)+2392)) = k
	l = c + 904
	*(*int32)(unsafe.Add(a, uint32(b)+2396)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	aC = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aC
	Fn3808(m, b+232, b+144, 86896, 1407032)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+232))
	aD = *(*int64)(unsafe.Add(a, uint32(b)+240))
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(c)+912)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = Q
	a8 = *(*float64)(unsafe.Add(a, uint32(c)+904))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aD
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = a7
	aE = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[11]))))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aE
	a9 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[12])))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = a9
	if Q != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2392)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2388)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2396)) = l
	Fn3696(m, 42, 84208)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
e:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 2400
	return
k:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a5
	goto b
l:
	if U == 0 {
		goto m
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a3
	goto b
a:
	aw = int32(m.ExcTag)
	a1 = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aw == 0 {
		goto n
	}
	m.ExcPending = 1
o:
	return
c:
	if H != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2388)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2392)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2396)) = f
	aJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aM
	Fn109(m, b+200, l1, b+96, b+80)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 2
	ao = *(*int32)(unsafe.Add(a, _consts[6]))
	I = ao
q:
	*(*int32)(unsafe.Add(a, _consts[6])) = I + -1
	T = int64(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*int64)(unsafe.Add(a, uint32(e))) = T
	ba = *(*float64)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ba
	if T != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2392)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2388)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2396)) = f
	Fn3696(m, 42, 84208)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto e
j:
	*(*int32)(unsafe.Add(a, uint32(b)+2388)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2392)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2396)) = l
	aF = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aI
	Fn1560(m, b+216, b+128, 86896, b+112, 1407104, 1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = 0
	y = *(*int32)(unsafe.Add(a, _consts[6]))
	z = y + 1
	*(*int32)(unsafe.Add(a, _consts[6])) = z
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = ag
	ah = *(*int32)(unsafe.Add(a, _consts[7]))
	if y < ah {
		D = z
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2392)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2388)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2396)) = l
	ai = 0
	A = *(*int32)(unsafe.Add(a, _consts[6]))
	p = *(*int32)(unsafe.Add(a, _consts[7]))
	if A <= p {
		B = p
		goto s
	}
	q = p
t:
	if q != 0 {
		goto u
	}
	n = 8
v:
	if n < A {
		q = n
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = n
	B = n
s:
	aj = 0
	ak = *(*int32)(unsafe.Add(a, _consts[8]))
	C = Fn1424(m, ak, B*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[8])) = C
	if C != 0 {
		goto w
	}
	Fn2090(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	am = *(*int32)(unsafe.Add(a, _consts[8]))
	E = 164
	F = am + D*E + -164
	G = b + E
	if G == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	d = k
	e = j
	f = l
	H = 0
	goto c
w:
	al = *(*int32)(unsafe.Add(a, _consts[6]))
	D = al
	goto f
u:
	n = q << 1
	goto v
x:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ap = 0
	aq = *(*int32)(unsafe.Add(a, _consts[6]))
	R = *(*int64)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = R
	S = *(*int64)(unsafe.Add(a, _consts[10]))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 1
	I = aq
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(b)+2388)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2392)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2396)) = f
	aP = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
	Fn1560(m, b+168, b+64, 86896, b+48, 1407320, 1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if at != 1 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2392)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2388)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2396)) = f
	aT = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b))) = aU
	Fn3694(m, b)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto e
y:
	av = *(*int32)(unsafe.Add(a, uint32(b)+284))
	U = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if av != 2 {
		goto l
	}
	if U == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2392)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2388)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2396)) = f
	aV = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aY
	r = b + 32
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if s < 6 {
		goto g
	}
	if s&2147483519 == 67 {
		goto g
	}
	bb = *(*float64)(unsafe.Add(a, uint32(r)))
	if base.B2i32(s != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bb) != 0) != 0 {
		t = r
		goto z
	}
g:
	t = b + 16
z:
	aZ = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a0
	goto b
n:
	J = int32(a1)
	m.G0 = b
	K = *(*int32)(unsafe.Add(a, uint32(J+4)))
	u = *(*int32)(unsafe.Add(a, uint32(J)))
	L = b + 164
	N = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if N == 0 {
		goto h
	}
	if L == 0 {
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if ax == L {
		goto A
	}
	v = 0
B:
	if v != 0 {
		ay = *(*int32)(unsafe.Add(a, uint32(b)+2396))
		az = *(*int32)(unsafe.Add(a, uint32(b)+2392))
		aA = *(*int32)(unsafe.Add(a, uint32(b)+2388))
		w = v
		g = az
		h = aA
		i = ay
		x = K
		goto i
	}
	Fn21(m, u, K)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	v = N
	goto B
m:
	V = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(l0))) = V
	goto b
}
func Fn153(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var o, W, b, w, g, h, i, x, X, Y, Z, aa, c, ab, ac, j int32
	var k, l, ad, ae, af, ag, y, z, ah, ai, A, p, q, n, B, aj int32
	var ak, C, al, D, am, E, F, G, d, e, f, H, an, ao, ap, aq int32
	var I, ar, as, at, au, av, r, s, t, aw, J, K, u, L, N, ax int32
	var v, ay, az, aA, aB int32
	var O, P, aC, aD, Q, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO int64
	var R, S, T, aP, aQ, aR, aS, aT, aU, U, aV, aW, aX, aY, aZ, a0 int64
	var a1, a2, a3, V, a4, a5 int64
	var a6, a7, a8, a9, ba, bb float64
	_, _, _ = ai, aj, ap
	o = 0
	W = m.G0
	b = W - 2400
	m.G0 = b
	w = -1
	g = o
	h = o
	i = o
	x = o
i:
	if w == 1 {
		d = g
		e = h
		f = i
		H = x
		goto c
	}
	if 33030144 <= uint32(b+336) {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(X-(b+336)) < 131073 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2392)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2388)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2396)) = i
	Fn1428(m, b+336)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
d:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = Z
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = O
	aa = *(*int32)(unsafe.Add(a, _consts[1]))
	c = aa + l1
	ab = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[2]))) = uint8(ab)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[3]))) = 4681261464965611520
	*(*int32)(unsafe.Add(a, uint32(b)+2388)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2392)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2396)) = i
	Fn3725(m, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+2388)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2392)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2396)) = i
	Fn908(m, b+248, l1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	P = int64(*(*uint8)(unsafe.Add(a, uint32(c)+912)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = P
	a6 = *(*float64)(unsafe.Add(a, uint32(c)+904))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = a6
	j = b + 312
	*(*int32)(unsafe.Add(a, uint32(b)+2388)) = j
	k = c + 912
	*(*int32)(unsafe.Add(a, uint32(b)+2392)) = k
	l = c + 904
	*(*int32)(unsafe.Add(a, uint32(b)+2396)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	aC = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aC
	Fn3808(m, b+232, b+144, 86896, 1414088)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+232))
	aD = *(*int64)(unsafe.Add(a, uint32(b)+240))
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(c)+912)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = Q
	a8 = *(*float64)(unsafe.Add(a, uint32(c)+904))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aD
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = a7
	aE = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[13]))))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aE
	a9 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[14])))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = a9
	if Q != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2392)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2388)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2396)) = l
	Fn3696(m, 42, 84208)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
e:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 2400
	return
k:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a5
	goto b
l:
	if U == 0 {
		goto m
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a3
	goto b
a:
	aw = int32(m.ExcTag)
	a1 = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aw == 0 {
		goto n
	}
	m.ExcPending = 1
o:
	return
c:
	if H != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2388)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2392)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2396)) = f
	aJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aM
	Fn109(m, b+200, l1, b+96, b+80)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 2
	ao = *(*int32)(unsafe.Add(a, _consts[6]))
	I = ao
q:
	*(*int32)(unsafe.Add(a, _consts[6])) = I + -1
	T = int64(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*int64)(unsafe.Add(a, uint32(e))) = T
	ba = *(*float64)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ba
	if T != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2392)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2388)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2396)) = f
	Fn3696(m, 42, 84208)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto e
j:
	*(*int32)(unsafe.Add(a, uint32(b)+2388)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2392)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2396)) = l
	aF = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aI
	Fn1560(m, b+216, b+128, 86896, b+112, 1414160, 1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = 0
	y = *(*int32)(unsafe.Add(a, _consts[6]))
	z = y + 1
	*(*int32)(unsafe.Add(a, _consts[6])) = z
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = ag
	ah = *(*int32)(unsafe.Add(a, _consts[7]))
	if y < ah {
		D = z
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2392)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2388)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2396)) = l
	ai = 0
	A = *(*int32)(unsafe.Add(a, _consts[6]))
	p = *(*int32)(unsafe.Add(a, _consts[7]))
	if A <= p {
		B = p
		goto s
	}
	q = p
t:
	if q != 0 {
		goto u
	}
	n = 8
v:
	if n < A {
		q = n
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = n
	B = n
s:
	aj = 0
	ak = *(*int32)(unsafe.Add(a, _consts[8]))
	C = Fn1424(m, ak, B*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[8])) = C
	if C != 0 {
		goto w
	}
	Fn2090(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	am = *(*int32)(unsafe.Add(a, _consts[8]))
	E = 164
	F = am + D*E + -164
	G = b + E
	if G == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	d = k
	e = j
	f = l
	H = 0
	goto c
w:
	al = *(*int32)(unsafe.Add(a, _consts[6]))
	D = al
	goto f
u:
	n = q << 1
	goto v
x:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ap = 0
	aq = *(*int32)(unsafe.Add(a, _consts[6]))
	R = *(*int64)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = R
	S = *(*int64)(unsafe.Add(a, _consts[10]))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 1
	I = aq
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(b)+2388)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2392)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2396)) = f
	aP = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
	Fn1560(m, b+168, b+64, 86896, b+48, 1414232, 1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if at != 1 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2392)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2388)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2396)) = f
	aT = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b))) = aU
	Fn3694(m, b)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto e
y:
	av = *(*int32)(unsafe.Add(a, uint32(b)+284))
	U = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if av != 2 {
		goto l
	}
	if U == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2392)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2388)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2396)) = f
	aV = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aY
	r = b + 32
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if s < 6 {
		goto g
	}
	if s&2147483519 == 67 {
		goto g
	}
	bb = *(*float64)(unsafe.Add(a, uint32(r)))
	if base.B2i32(s != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bb) != 0) != 0 {
		t = r
		goto z
	}
g:
	t = b + 16
z:
	aZ = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a0
	goto b
n:
	J = int32(a1)
	m.G0 = b
	K = *(*int32)(unsafe.Add(a, uint32(J+4)))
	u = *(*int32)(unsafe.Add(a, uint32(J)))
	L = b + 164
	N = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if N == 0 {
		goto h
	}
	if L == 0 {
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if ax == L {
		goto A
	}
	v = 0
B:
	if v != 0 {
		ay = *(*int32)(unsafe.Add(a, uint32(b)+2396))
		az = *(*int32)(unsafe.Add(a, uint32(b)+2392))
		aA = *(*int32)(unsafe.Add(a, uint32(b)+2388))
		w = v
		g = az
		h = aA
		i = ay
		x = K
		goto i
	}
	Fn21(m, u, K)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	v = N
	goto B
m:
	V = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(l0))) = V
	goto b
}
func Fn239(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var P, b, Q, R, f, r, s, k, h, S, T, U, V, d, W, t int32
	var X, u, Y, g, l, i, Z, aa, ab, ac, ad, ae, af, ag, ah, ai int32
	var v, w, n, aj, ak, al, x, am, an, ao, ap, aq, ar, y, as, z int32
	var at, au int32
	var j, A, av, aw, B, ax, ay, az, aA, C, aB, aC, aD, aE, aF, aG int64
	var aH, e, aI, o, D, aJ, E, F, aK, aL, G, H, aM, aN, aO, p int64
	var aP, aQ, I, J, K, c, aR, aS, aT, L int64
	var N, aU, aV, aW, aX, aY, O, aZ, q float64
	P = m.G0
	b = P - 2560
	m.G0 = b
	if 33030144 <= uint32(b+496) {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(Q-(b+496)) < 131073 {
		goto d
	}
	Fn1428(m, b+496)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
d:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = j
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	r = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	s = int32(*(*uint16)(unsafe.Add(a, uint32(r<<1)+uint32(_consts[16]))))
	k = r * 12
	h = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[17])))
	S = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[18])))
	if uint32(S) <= uint32(h) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[17]))) = h + s
	T = *(*int32)(unsafe.Add(a, _consts[19]))
	U = 37
	*(*uint8)(unsafe.Add(a, uint32(T+int32(uint32(h)>>4)))) = uint8(U)
	d = h
i:
	W = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(W+d))) = l1
	t = 0
	X = *(*int32)(unsafe.Add(a, _consts[1]))
	u = X + d + t
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(u)+16)) = uint8(t)
	Y = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(Y+d)+4)) = 1
	g = f + d
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	i = f + l
	A = int64(*(*uint8)(unsafe.Add(a, uint32(i)+3616)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = A
	N = *(*float64)(unsafe.Add(a, uint32(i)+3608))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = N
	if A != 7 {
		goto j
	}
	if base.I32_trunc_sat_f64_u(N) == 0 {
		goto k
	}
j:
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(l)
	Z = 7
	*(*uint8)(unsafe.Add(a, uint32(i)+3616)) = uint8(Z)
	*(*int64)(unsafe.Add(a, uint32(i)+3608)) = 0
	Fn3725(m, l)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	av = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aw
	Fn230(m, b+2544, aa, b+288)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	aU = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	B = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(B)
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = aU
	if uint32(base.I32_wrap_i64(B)) < 3 {
		goto e
	}
	Fn3725(m, d)
	a = m.M
e:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ay
	Fn3808(m, b+464, b+272, 91744, 1542392)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+472))
	if ad != 72 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 1
	aV = *(*float64)(unsafe.Add(a, uint32(b)+464))
	ae = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(aV))))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(ae)
m:
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = 0
	C = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = C
	aB = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if aB != C {
		goto n
	}
	aW = *(*float64)(unsafe.Add(a, uint32(b)+448))
	if base.F64_gt(aW, float64(0)) != 0 {
		goto f
	}
o:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aQ
	Fn3808(m, b+2544, b+208, 149024, 1542536)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = I
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[20]))
	y = Fn3676(m, aq, 6)
	a = m.M
	as = *(*int32)(unsafe.Add(a, _consts[1]))
	z = y + as
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(z))) = ar + 451
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(y)
	K = 6
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = K
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	aR = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = K
	aT = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	Fn467(m, b+2544, at, b+192, b+176, b+160, b+144, b+128, b+112, b+96)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
k:
	L = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(l0))) = L
	m.G0 = b + 2560
	return
a:
	return
h:
	V = Fn3698(m, s, 37)
	a = m.M
	d = V
	goto i
l:
	az = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aA
	Fn2466(m, b+448, b+256)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto m
f:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aH
	Fn3808(m, b+432, b+80, 91744, 1542464)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+440))
	if v != 72 {
		goto p
	}
	aX = *(*float64)(unsafe.Add(a, uint32(b)+432))
	w = base.I32_trunc_sat_f64_u(aX)
	n = f + w
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	if aj == 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if ak == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(n)+4))
	e = *(*int64)(unsafe.Add(a, uint32(f+al)))
	if e == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(e) {
		goto q
	}
	p = 1
	q = base.F64_reinterpret_i64(e)
g:
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = q
	goto e
n:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aF
	ag = Fn3802(m, b+240, b+224)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != -1 {
		goto o
	}
	goto f
c:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	p = aO
	q = aZ
	goto g
p:
	if v&-129 != 67 {
		goto r
	}
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = E
	F = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = F
	aK = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	Fn1680(m, b+2544, b+32, b+16)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto c
b:
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(w)
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b))) = aJ
	Fn2158(m, b+2544, b, 0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto c
q:
	if e&4398046511104 == 0 {
		goto s
	}
	x = b + 2544
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(x))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
	aI = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	aY = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	o = aI
	O = aY
t:
	if base.I32_wrap_i64(o) != 0 {
		p = o
		q = O
		goto g
	}
	goto b
s:
	o = int64(uint64(e)>>43) & 255
	O = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto t
r:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = G
	H = 1
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = H
	aM = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = H
	Fn2472(m, b+2544, b+64, b+48)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn317(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Z, b, aa, ab, f, n, o, i, g, ac, ad, ae, af, e, ag, p int32
	var ah, q, ai, c, aj, r, ak, al, am, s, an, ao, t, j, ap, aq int32
	var u, ar, v, as, at, au, k, w, av, x, aw, ax, y, z, ay, az int32
	var aA, aB int32
	var d, A, B, aC, aD, aE, C, aF, aG, D, E, F, aH, aI, aJ, G int64
	var aK, aL, aM, aN, aO, aP, aQ, aR, l, H, I, aS, aT, aU, aV, h int64
	var aW, aX, J, K, L, aY, aZ, a0, N, O, P, Q, a1, a2, R int64
	var a3, a4, S, T, a5, U, a6, a7, V, a8, a9, W, X, Y, ba float64
	Z = m.G0
	b = Z - 2528
	m.G0 = b
	if 33030144 <= uint32(b+480) {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aa-(b+480)) < 131073 {
		goto e
	}
	Fn1428(m, b+480)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
e:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	n = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	o = int32(*(*uint16)(unsafe.Add(a, uint32(n<<1)+uint32(_consts[16]))))
	i = n * 12
	g = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[17])))
	ac = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[18])))
	if uint32(ac) <= uint32(g) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[17]))) = g + o
	ad = *(*int32)(unsafe.Add(a, _consts[19]))
	ae = 37
	*(*uint8)(unsafe.Add(a, uint32(ad+int32(uint32(g)>>4)))) = uint8(ae)
	e = g
i:
	ag = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ag+e))) = l1
	p = 0
	ah = *(*int32)(unsafe.Add(a, _consts[1]))
	q = ah + e + p
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(q)+16)) = uint8(p)
	ai = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ai+e)+4)) = 1
	c = f + e
	a3 = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = a3
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(A)
	if uint32(base.I32_wrap_i64(A)) < 3 {
		goto j
	}
	Fn3725(m, e)
	a = m.M
j:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	r = f + aj
	a4 = *(*float64)(unsafe.Add(a, uint32(r)+uint32(_consts[21])))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = a4
	B = int64(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[22]))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = B
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aD = *(*int64)(unsafe.Add(a, uint32(l2)))
	aE = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aC
	Fn2472(m, b+384, b+288, b+272)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if 1 < uint64(C+-1) {
		goto k
	}
	S = *(*float64)(unsafe.Add(a, uint32(b)+384))
	T = float64(0)
	if base.F64_gt(S, T)|base.F64_lt(S, T) != 1 {
		goto d
	}
b:
	R = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
	m.G0 = b + 2528
	return
a:
	return
h:
	af = Fn3698(m, o, 37)
	a = m.M
	e = af
	goto i
f:
	Fn3696(m, 42, 88960)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	D = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = D
	E = 2
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = E
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	s = f + am
	a5 = *(*float64)(unsafe.Add(a, uint32(s)+uint32(_consts[21])))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = a5
	F = int64(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[22]))))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = F
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = E
	Fn2467(m, b+352, b+240, b+224, b+208)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	t = f + ao
	U = *(*float64)(unsafe.Add(a, uint32(t)+1368))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = U
	j = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1376)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = base.I64_extend_i32_u(j)
	if j == 0 {
		goto f
	}
	if j != 7 {
		goto l
	}
	if base.I32_trunc_sat_f64_u(U) == 0 {
		goto f
	}
l:
	ap = 0
	aq = *(*int32)(unsafe.Add(a, _consts[20]))
	u = Fn3676(m, ap, 6)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, _consts[1]))
	v = u + ar
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(v))) = aq + 902
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(u)
	G = 6
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = G
	aK = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aM
	Fn2492(m, b+352, b+192, b+176)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aO
	Fn3808(m, b+352, b+160, 95904, 1462112)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+360))
	if aP != 1 {
		goto m
	}
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+352))
	if base.F64_eq(a6, float64(9)) != 0 {
		k = l2
		goto n
	}
m:
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aR
	Fn3808(m, b+432, b+144, 155784, 1462184)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	k = b + 432
n:
	l = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = l
	H = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = l
	if base.I32_wrap_i64(l) != 7 {
		goto g
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+416))
	w = base.I32_trunc_sat_f64_u(a7)
	if w != 0 {
		goto g
	}
	if w != 0 {
		goto o
	}
	V = float64(1)
p:
	h = 2
	W = V
q:
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = h
	if 1 < uint64(h+-1) {
		goto r
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+448))
	Y = float64(0)
	if base.F64_gt(X, Y)|base.F64_lt(X, Y) != 1 {
		goto c
	}
	goto b
k:
	if C == 0 {
		goto d
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aG
	al = Fn3682(m, b+256)
	a = m.M
	if al != 0 {
		goto b
	}
	goto d
g:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	x = f + av
	I = int64(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[22]))))
	a8 = *(*float64)(unsafe.Add(a, uint32(x)+uint32(_consts[21])))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = I
	aS = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = I
	aU = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aU
	Fn2472(m, b+352, b+128, b+112)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+360))
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+352))
	h = aV
	W = a9
	goto q
o:
	V = float64(0)
	goto p
c:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(y)
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 37
	z = f + y
	ba = *(*float64)(unsafe.Add(a, uint32(z)+uint32(_consts[21])))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = ba
	J = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = J
	K = 2
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = K
	L = int64(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[22]))))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = L
	aY = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = K
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a0
	Fn2467(m, b+352, b+80, b+64, b+48)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	N = 4684541308151267328
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = N
	O = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = O
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = P
	Q = 2
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = Q
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Q
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b))) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a2
	Fn316(m, b+352, az, b+32, b+16, b)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto b
r:
	if h == 0 {
		goto c
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aX
	ax = Fn3682(m, b+96)
	a = m.M
	if ax != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn398(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var P, b, Q, R, g, r, l, S, T, s, t, u, n, h, U, V int32
	var W, X, d, Y, v, i, w, x, Z, aa, ab, ac, ad, y, z, A int32
	var ae, af, ag, ah, B, C, D, o, j, ai, aj, ak, f, k, E, al int32
	var am, an, ao, ap int32
	var c, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, F, G, aC int64
	var aD, aE, aF, aG, H, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR int64
	var aS, aT, I, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6 int64
	var J int64
	var p, K, L, e, N, q, O float64
	P = m.G0
	b = P - 2560
	m.G0 = b
	if 33030144 <= uint32(b+496) {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(Q-(b+496)) < 131073 {
		goto c
	}
	Fn1428(m, b+496)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
c:
	c = 0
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
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	r = g + l1
	l = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	p = *(*float64)(unsafe.Add(a, uint32(r)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = base.I64_extend_i32_u(l) & 255
	if 1 < uint32((l+-1)&255) {
		goto f
	}
	K = float64(0)
	if base.F64_gt(p, K)|base.F64_lt(p, K) == 1 {
		goto d
	}
b:
	J = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
	m.G0 = b + 2560
	return
a:
	return
g:
	Fn3696(m, 42, 84208)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn3696(m, 42, 84208)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = at
	Fn3808(m, b+480, b+304, 147904, 1365776)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	L = *(*float64)(unsafe.Add(a, uint32(b)+480))
	s = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if s == 72 {
		goto i
	}
	if s != 7 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(L) != 0 {
		goto e
	}
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = av
	t = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[16]))))
	n = t * 12
	h = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[17])))
	U = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[18])))
	if uint32(U) <= uint32(h) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[17]))) = h + u
	V = *(*int32)(unsafe.Add(a, _consts[19]))
	W = 72
	*(*uint8)(unsafe.Add(a, uint32(V+int32(uint32(h)>>4)))) = uint8(W)
	d = h
k:
	Y = 0
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	i = v + d
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 4
	w = d + 16
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	base.MemoryFill(m, v+w, int32(0), int32(32))
	aw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ax
	x = 0
	Fn3770(m, d, x, b+176)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+d))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(d)
	Z = *(*int32)(unsafe.Add(a, uint32(b)+472))
	if Z == x {
		goto h
	}
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aB
	Fn1560(m, b+432, b+160, 147904, b+144, 1365848, 1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ab == 0 {
		goto g
	}
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = F
	G = 4676909048187060224
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = G
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = F
	Fn1778(m, b+400, b+128, b+112, -1554927784)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if aE == 1 {
		y = b + 400
		goto l
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aG
	Fn1524(m, b+2544, b+96)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	y = b + 2544
l:
	e = *(*float64)(unsafe.Add(a, uint32(y)))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto m
	}
	A = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
n:
	H = 1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = H
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_s(A | 16)
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = H
	Fn1560(m, b+416, b+80, 48576, b+64, 1365920, 1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
f:
	if l&255 == 0 {
		goto b
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ar
	S = Fn3682(m, b+320)
	a = m.M
	if S == 0 {
		goto b
	}
	goto d
e:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a0
	Fn3808(m, b+384, b+48, 84400, 1688192)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a6
	Fn2465(m, b+464, b+32, b+16, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
i:
	af = *(*int32)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(L))+12))
	if af == 0 {
		goto o
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aL
	Fn3808(m, b+416, b+288, 84400, 1365992)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aR
	Fn2465(m, b+448, b+272, b+256, b+240)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
p:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aY
	goto b
j:
	X = Fn3698(m, u, 72)
	a = m.M
	d = X
	goto k
m:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		z = 0
		goto q
	}
	N = float64(4.294967296e+09)
	q = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), N)), e)
	if base.F64_lt(q, float64(0)) != 0 {
		goto r
	}
	O = q
s:
	z = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(O))
q:
	A = z
	goto n
r:
	O = base.F64_add(q, N)
	goto s
o:
	B = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	C = 72
	D = int32(*(*uint16)(unsafe.Add(a, uint32(B<<1)+uint32(_consts[16]))))
	o = B * 12
	j = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[17])))
	ai = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[18])))
	if uint32(ai) <= uint32(j) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[17]))) = j + D
	aj = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*uint8)(unsafe.Add(a, uint32(aj+int32(uint32(j)>>4)))) = uint8(C)
	f = j
u:
	k = g + f
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = f + 16
	E = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = E
	aS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aT
	Fn3770(m, f, E, b+224)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(f)
	I = 72
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = I
	aU = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aW
	Fn1775(m, b+448, b+208, b+192)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto p
t:
	ak = Fn3698(m, D, C)
	a = m.M
	f = ak
	goto u
}
func Fn456(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var D, b, E, F, G, H, I, J, K, L, N, O, P, Q, R, S int32
	var d int32
	var c, T, U, g, h, V, W, X, Y, i, Z, aa, ab, ac, ad, ae int64
	var j, k, l, n, af, ag, ah, ai, e, aj, ak, al, am, an, ao, ap int64
	var o, p, q, r, aq, ar, f, as, at, au, av, aw, ax, ay, s, t int64
	var az, aA, aB, aC, aD, aE, u, aF, aG int64
	var v, w, x, y, z, A, B, C float64
	D = m.G0
	b = D - 2544
	m.G0 = b
	if 33030144 <= uint32(b+496) {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(E-(b+496)) < 131073 {
		goto e
	}
	Fn1428(m, b+496)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	T = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = U
	Fn3808(m, b+480, b+304, 156944, 1540376)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	g = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = g
	h = 4686522902982426624
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = h
	V = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = X
	Fn2465(m, b+464, b+288, b+272, b+256)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if 1 < uint64(i+-1) {
		goto j
	}
	v = *(*float64)(unsafe.Add(a, uint32(b)+464))
	w = float64(0)
	if base.F64_gt(v, w)|base.F64_lt(v, w) != 1 {
		goto b
	}
f:
	e = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = e
	aj = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aj
	if 1 < uint64(e+-1) {
		goto k
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+464))
	y = float64(0)
	if base.F64_gt(x, y)|base.F64_lt(x, y) != 1 {
		goto c
	}
g:
	f = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = f
	as = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = as
	if 1 < uint64(f+-1) {
		goto l
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+448))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) != 1 {
		goto d
	}
h:
	u = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if 1 < uint64(u+-1) {
		goto m
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+432))
	C = float64(0)
	d = base.F64_gt(B, C) | base.F64_lt(B, C)
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(d)
	m.G0 = b + 2544
	return
a:
	return
b:
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ae
	Fn3808(m, b+432, b+224, 156944, 1540448)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = j
	k = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = k
	l = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = l
	n = 4686523452738240512
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = j
	af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ag = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = af
	Fn2465(m, b+368, b+208, b+192, b+176)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ai
	goto f
j:
	if i == 0 {
		goto b
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aa
	I = Fn3682(m, b+240)
	a = m.M
	if I != 0 {
		goto f
	}
	goto b
c:
	am = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ap
	Fn3808(m, b+416, b+144, 156944, 1540520)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	o = 4686524002494054400
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = o
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = r
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ar = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aq
	Fn2465(m, b+448, b+128, b+112, b+96)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto g
k:
	if e == 0 {
		goto c
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = al
	L = Fn3682(m, b+160)
	a = m.M
	if L != 0 {
		goto g
	}
	goto c
d:
	av = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ay
	Fn3808(m, b+400, b+64, 156944, 1540592)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = s
	t = 4686524552249868288
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = t
	az = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aB
	Fn2465(m, b+368, b+48, b+32, b+16)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aE
	goto h
l:
	if f == 0 {
		goto d
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = au
	P = Fn3682(m, b+80)
	a = m.M
	if P != 0 {
		goto h
	}
	goto d
m:
	if base.B2i32(u == 0) != 0 {
		d = 0
		goto i
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b))) = aG
	S = Fn3682(m, b)
	a = m.M
	d = S
	goto i
}
func Fn519(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var y, b, z, A, B, C, D, E, F, i, n, g, h, G, H, I int32
	var J, K, L, o, d, N, O, P, p, Q, R, S, T, U int32
	var f, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, q, ag, ah, r int64
	var s, ai, aj, ak, al, am, an, e, ao, j, t, ap, aq, k, ar, as int64
	var at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI int64
	var aJ, aK, u int64
	var aL, aM, aN, aO, aP, c, v, w, aQ, x, aR, l float64
	_ = G
	y = m.G0
	b = y - 2416
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(z-(b+336)) < 131073 {
		goto e
	}
	Fn1428(m, b+336)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
e:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = f
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = W
	Fn3808(m, b+2400, b+256, 87488, 1244600)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	if X != 1 {
		goto k
	}
	aL = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	if base.F64_eq(aL, float64(5)) != 0 {
		goto f
	}
k:
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Z
	Fn3808(m, b+2400, b+240, 87488, 1244672)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	if aa != 1 {
		goto l
	}
	aM = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	if base.F64_eq(aM, float64(27)) != 0 {
		goto f
	}
l:
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ac
	Fn3808(m, b+2400, b+224, 87488, 1244744)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	if ad != 1 {
		goto b
	}
	aN = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	if base.F64_ne(aN, float64(6)) != 0 {
		goto b
	}
f:
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = af
	Fn3808(m, b+2400, b+208, 146928, 1244816)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+2408))
	if F != 7 {
		goto b
	}
	aO = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	if base.I32_trunc_sat_f64_u(aO) != 0 {
		goto b
	}
	aP = *(*float64)(unsafe.Add(a, uint32(l3)))
	i = base.I32_trunc_sat_f64_u(aP)
	q = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	if q != 7 {
		goto m
	}
	if i == 0 {
		goto b
	}
m:
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	g = n + i
	h = base.I32_wrap_i64(q)
	G = base.B2i32(h != 72)
	c = float64(0)
n:
	if h != 72 {
		goto o
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	w = base.F64_convert_i32_u(H)
p:
	if base.F64_lt(c, w) != 0 {
		goto g
	}
b:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(l0))) = u
	m.G0 = b + 2416
	return
a:
	return
g:
	am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = an
	Fn3808(m, b+320, b+144, 146200, 1245968)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = c
	if h != 72 {
		goto q
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto h
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto h
	}
	d = base.I32_trunc_sat_f64_u(c)
r:
	if 2147483646 < uint32(d) {
		goto i
	}
	if base.F64_ne(c, base.F64_convert_i32_u(d)) != 0 {
		goto i
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(N) <= uint32(d) {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(O) <= uint32(d) {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = *(*int64)(unsafe.Add(a, uint32(n+P+d<<3)))
	if e == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(e) {
		goto s
	}
	k = 1
	l = base.F64_reinterpret_i64(e)
j:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = l
d:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b))) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aK
	Fn520(m, b+2400, l1, b+16, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	c = base.F64_add(c, float64(1))
	goto n
t:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = al
	J = Fn3802(m, b+176, b+160)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != -1 {
		goto b
	}
	goto g
o:
	ag = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ah
	Fn2466(m, b+2400, b+192)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	v = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	r = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = v
	s = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = s
	if r != s {
		goto t
	}
	w = v
	goto p
q:
	if h&-129 != 67 {
		goto u
	}
	av = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ay
	Fn1680(m, b+2400, b+96, b+80)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aA
	goto d
h:
	if base.F64_gt(c, float64(0)) != 0 {
		goto v
	}
	o = 0
w:
	d = o
	goto r
v:
	o = -1
	goto w
i:
	ar = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = au
	Fn2472(m, b+288, b+64, b+48)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto d
c:
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(i)
	t = 72
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	ap = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ap
	Fn2158(m, b+2400, b+32, d)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	aR = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	k = aq
	l = aR
	goto j
s:
	if e&4398046511104 == 0 {
		goto x
	}
	p = b + 2400
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(p))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
	ao = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	j = ao
	x = aQ
y:
	if base.I32_wrap_i64(j) != 0 {
		k = j
		l = x
		goto j
	}
	goto c
x:
	j = int64(uint64(e)>>43) & 255
	x = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto y
u:
	aB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aE
	Fn2472(m, b+2400, b+128, b+112)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aG
	goto d
}
func Fn644(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var s, b, t, u, v, w, x, y, z, A, B, C, D, E, F, d int32
	var G, H, I, J, K, L, N, O, P, Q int32
	var c, f, g, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad int64
	var ae, h, i, e, j, k, l, af, ag, ah, ai, aj, n, ak, al, o int64
	var am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB int64
	var aC, aD, aE, aF, aG, aH, p int64
	var aI, aJ, aK, aL, aM, q, r float64
	s = m.G0
	b = s - 2640
	m.G0 = b
	if 33030144 <= uint32(b+592) {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(t-(b+592)) < 131073 {
		goto d
	}
	Fn1428(m, b+592)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
d:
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
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto f
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = f
	g = 7
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = g
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = g
	Fn1560(m, b+480, b+384, 209576, b+368, 1508840, 1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = U
	Fn3808(m, b+480, b+352, 209680, 1508912)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if y != 7 {
		goto g
	}
	aI = *(*float64)(unsafe.Add(a, uint32(b)+480))
	if base.I32_trunc_sat_f64_u(aI) == 0 {
		goto b
	}
g:
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = W
	Fn3808(m, b+576, b+336, 90096, 1508984)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+584))
	if A != 1 {
		goto h
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = Y
i:
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 1
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+480))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_add(aJ, float64(1))
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto j
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ae
	Fn1560(m, b+480, b+304, 90096, b+288, 1509056, 1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	h = 4679804062302994432
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = h
	i = 6
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = i
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = e
	j = 7
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e
	Fn1513(m, b+560, b+272, b+256, b+240)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	d = F + l1
	aK = *(*float64)(unsafe.Add(a, uint32(b)+560))
	*(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[25]))) = aK
	k = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[26]))) = uint8(k)
	if uint32(base.I32_wrap_i64(k)) < 3 {
		goto k
	}
	Fn3725(m, l1)
	a = m.M
k:
	aL = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[27])))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = aL
	l = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[28]))))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = l
	af = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = l
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aj
	Fn2503(m, b+480, b+224, b+208, b+192)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[26]))) = uint8(H)
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[25]))) = 0
	Fn3725(m, l1)
	a = m.M
	n = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[29]))))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = n
	aM = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[30])))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = aM
	if n != 6 {
		goto l
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = al
	Fn1928(m, b+400, b+112)
	a = m.M
	o = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if 1 < uint64(o+-1) {
		goto m
	}
	q = *(*float64)(unsafe.Add(a, uint32(b)+400))
	r = float64(0)
	if base.F64_gt(q, r)|base.F64_lt(q, r) == 1 {
		goto c
	}
e:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aH
	Fn2476(m, b+480, b+16, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
b:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	m.G0 = b + 2640
	return
a:
	return
j:
	Fn3696(m, 42, 84208)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn3696(m, 42, 84208)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aa
	Fn1515(m, b+480, b+320)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto i
l:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ax
	Fn3808(m, b+496, b+176, 84024, 1695392)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aD
	Fn2465(m, b+480, b+160, b+144, b+128)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
c:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ap
	Fn3808(m, b+512, b+80, 84024, 1510784)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = av
	Fn2465(m, b+480, b+64, b+48, b+32)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
m:
	if o == 0 {
		goto e
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = an
	I = Fn3682(m, b+96)
	a = m.M
	if I == 0 {
		goto e
	}
	goto c
	goto c
}
func Fn712(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var H, b, I, J, K, k, e, L, t, N, O, u, v, P, c, w int32
	var f, Q, g, l, R, x, y, z, S, T, U, A, h, V, i, n int32
	var W, B, C, D, X, Y, Z, aa, o, p, q, ab int32
	var d, ac, ad, ae, E, af, ag, ah, ai, aj, ak, j, al, am, an, ao int64
	var ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE int64
	var aF, aG, aH, aI, F, G, r, s, aJ, aK, aL, aM, aN, aO, aP, aQ int64
	var aR, aS, aT, aU, aV, aW int64
	var aX, aY, aZ, a0, a1, a2, a3, a4 float64
	H = m.G0
	b = H - 2448
	m.G0 = b
	if 33030144 <= uint32(b+400) {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(I-(b+400)) < 131073 {
		goto b
	}
	Fn1428(m, b+400)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	K = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if K != 1 {
		goto f
	}
	ac = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ad
	Fn1512(m, b+352, 2)
	a = m.M
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	aX = *(*float64)(unsafe.Add(a, uint32(b)+352))
	e = k + base.I32_trunc_sat_f64_u(aX)
	ae = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(ae)
	aY = *(*float64)(unsafe.Add(a, uint32(b)+368))
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = aY
	L = 1
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(L)
	t = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[31])))
	if t != 0 {
		goto g
	}
	N = Fn3776(m, 195728)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(N)
	E = 72
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = E
	af = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ah
	Fn2021(m, b+288, b+192, 1075184, b+176)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
h:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aj
	c = k
i:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l5))) = as
	w = 0
	a0 = *(*float64)(unsafe.Add(a, uint32(l3)))
	at = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if at == 7 {
		goto j
	}
	f = w
k:
	if f == 0 {
		g = w
		goto l
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = Q
l:
	if g == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[32])))
	if int32(uint32(l)>>16) != g {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	x = c + R
	y = l & 65535
	z = y << 3
	au = int64(*(*uint8)(unsafe.Add(a, uint32(x+y+z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = au
	a1 = *(*float64)(unsafe.Add(a, uint32(x+z+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = a1
m:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ay
	T = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if T == 0 {
		goto n
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aC
	Fn1560(m, b+288, b+144, 135408, b+128, 1421360, 1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aE
	A = 0
	a2 = *(*float64)(unsafe.Add(a, uint32(l3)))
	aF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aF == 7 {
		goto o
	}
	h = A
p:
	if h == 0 {
		i = A
		goto q
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = V
q:
	if i == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[33])))
	if int32(uint32(n)>>16) != i {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	B = c + W
	C = n & 65535
	D = C << 3
	aG = int64(*(*uint8)(unsafe.Add(a, uint32(B+C+D&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aG
	a3 = *(*float64)(unsafe.Add(a, uint32(B+D+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = a3
r:
	F = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = F
	Fn3808(m, b+288, b+96, 195696, 1421504)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = s
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = r
	aL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aO
	Fn2470(m, b+320, b+80, b+64, b+48, b+32)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aa == 0 {
		goto s
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aS
	o = b + 16
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if p < 6 {
		goto e
	}
	if p&2147483519 == 67 {
		goto e
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(o)))
	if base.B2i32(p != 7)|base.B2i32(base.I32_trunc_sat_f64_u(a4) != 0) != 0 {
		q = o
		goto t
	}
e:
	q = b
t:
	aT = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aU
u:
	m.G0 = b + 2448
	return
a:
	return
f:
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(l1)
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	v = u + l1
	ak = int64(*(*uint8)(unsafe.Add(a, uint32(v)+32)))
	aZ = *(*float64)(unsafe.Add(a, uint32(v)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ak
	Fn1512(m, b+336, 2)
	a = m.M
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	al = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aq
	Fn2470(m, b+384, b+256, b+240, b+224, b+208)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	c = u
	goto i
g:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(t)
	goto h
j:
	f = base.I32_trunc_sat_f64_u(a0)
	goto k
c:
	av = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aw
	Fn1555(m, b+288, b+160, 173520, 1421288)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto m
n:
	Fn3696(m, 42, 84208)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	h = base.I32_trunc_sat_f64_u(a2)
	goto p
d:
	aH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aI
	Fn1555(m, b+288, b+112, 173504, 1421432)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto r
s:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aW
	goto u
}
func Fn780(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var N, b, o, p, O, P, Q, R, S, T, q, U, V, W, r, s int32
	var X, Y, t, h, i, d, u, Z, aa, v, ab, w, ac, x, y, z int32
	var ad, ae, af, ag, ah, ai, aj, ak, al, A, B, j, C, D, am, k int32
	var an int32
	var c, e, ao, ap, E, aq, ar, as, at, au, F, G, av, g, aw, ax int64
	var l, ay, az, aA, aB, H, I, aC, aD, aE, aF, aG, aH int64
	var f, J, aI, n, aJ, K, L, aK float64
	_, _, _, _, _ = W, Y, Z, ag, ai
	N = m.G0
	b = N - 2352
	m.G0 = b
	o = -1
	p = 0
m:
	if o == 1 {
		z = p
		goto e
	}
	if 33030144 <= uint32(b+288) {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(O-(b+288)) < 131073 {
		goto f
	}
	Fn1428(m, b+288)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
f:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	f = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = f
	if 1 < uint64(e+-1) {
		goto n
	}
	J = float64(0)
	if base.F64_gt(f, J)|base.F64_lt(f, J) != 1 {
		goto c
	}
	n = f
	g = e
g:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = g
	*(*float64)(unsafe.Add(a, uint32(l1))) = n
	if base.I32_wrap_i64(g) != 0 {
		goto o
	}
p:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
h:
	m.G0 = b + 2352
	return
q:
	aK = *(*float64)(unsafe.Add(a, uint32(b)+160))
	aH = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aH
	*(*float64)(unsafe.Add(a, uint32(l0))) = aK
	goto h
a:
	al = int32(m.ExcTag)
	aG = int64(m.ExcVals[0])
	m.ExcPending = 0
	if al == 0 {
		goto r
	}
	m.ExcPending = 1
s:
	return
e:
	if z != 0 {
		goto t
	}
	aw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ax
	Fn3808(m, b+192, b+40, 156400, 1199312)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = l
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+192))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aJ
	if 1 < uint64(l+-1) {
		goto u
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+272))
	L = float64(0)
	if base.F64_gt(K, L)|base.F64_lt(K, L) != 1 {
		goto d
	}
i:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aD
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, _consts[6])) = ah + -1
	goto h
o:
	W = 0
	r = *(*int32)(unsafe.Add(a, _consts[6]))
	s = r + 1
	*(*int32)(unsafe.Add(a, _consts[6])) = s
	X = *(*int32)(unsafe.Add(a, _consts[7]))
	if r < X {
		w = s
		goto j
	}
	Y = 0
	t = *(*int32)(unsafe.Add(a, _consts[6]))
	h = *(*int32)(unsafe.Add(a, _consts[7]))
	if t <= h {
		u = h
		goto v
	}
	i = h
w:
	if i != 0 {
		goto x
	}
	d = 8
y:
	if d < t {
		i = d
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = d
	u = d
v:
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[8]))
	v = Fn1424(m, aa, u*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[8])) = v
	if v != 0 {
		goto z
	}
	Fn2090(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	R = Fn1862(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	E = 7
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(R)
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = E
	aq = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aq
	Fn3808(m, b+256, b+120, 134240, 1064672)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+264))
	switch q {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
		goto C
	case 3, 4, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66:
		goto D
	case 5:
		goto E
	case 6:
		goto F
	case 33:
		goto G
	case 67:
		goto k
	default:
	}
	if q == 195 {
		goto k
	}
D:
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4673071752606121984
b:
	at = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = au
	U = Fn3788(m, b+88, 536, 9)
	a = m.M
	if U != 0 {
		goto p
	}
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = F
	G = 4683852464116465664
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = G
	Fn1979(m, b+224, b+72, -1925467671)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+232))
	aI = *(*float64)(unsafe.Add(a, uint32(b)+224))
	n = aI
	g = av
	goto g
n:
	if e == 0 {
		goto c
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ap
	Q = Fn3682(m, b+136)
	a = m.M
	if Q != 0 {
		n = f
		g = e
		goto g
	}
	goto c
k:
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4658498825491578880
	goto b
G:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = as
	Fn1897(m, b+240, b+104)
	a = m.M
	goto b
E:
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4680518744861048832
	goto b
F:
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4673067354559610880
	goto b
A:
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4647925921678884864
	goto b
C:
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4680517645349421056
	goto b
B:
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4641803840935428096
	goto b
j:
	ac = *(*int32)(unsafe.Add(a, _consts[8]))
	x = ac + w*164 + -164
	y = b + 156
	if y == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	z = 0
	goto e
z:
	ab = *(*int32)(unsafe.Add(a, _consts[6]))
	w = ab
	goto j
x:
	d = i << 1
	goto y
H:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, _consts[6])) = aj + -1
	aE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aF
	Fn3808(m, b+160, b+56, 148888, 1199456)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto q
d:
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aB
	Fn3808(m, b+176, b+8, 148888, 1199384)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = H
	goto i
u:
	if l == 0 {
		goto d
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = az
	ae = Fn3682(m, b+24)
	a = m.M
	if ae != 0 {
		goto i
	}
	goto d
r:
	A = int32(aG)
	m.G0 = b
	B = *(*int32)(unsafe.Add(a, uint32(A+4)))
	j = *(*int32)(unsafe.Add(a, uint32(A)))
	C = b + 156
	D = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if D == 0 {
		goto l
	}
	if C == 0 {
		goto l
	}
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	if am == C {
		goto I
	}
	k = 0
J:
	if k != 0 {
		goto K
	}
	Fn21(m, j, B)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	o = k
	p = B
	goto m
l:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	k = D
	goto J
}
func Fn811(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var F, b, G, H, I, J, j, k, K, L, N, O, P, Q, l, R int32
	var n, o, p, h, e, S, T, U, d, f, q, V, W int32
	var c, i, X, r, Y, Z, s, aa, ab, ac, ad, t, u, ae, af, ag int64
	var ah, ai, aj, ak, al, am, an, v, w, ao, ap, aq, ar, as, at, au int64
	var av, x, g, aw, ax, ay, az, aA, aB, aC, aD, aE, y, z, A, aF int64
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, B int64
	var C, aQ, D, E, aR float64
	F = m.G0
	b = F - 2704
	m.G0 = b
	if 33030144 <= uint32(b+656) {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(G-(b+656)) < 131073 {
		goto b
	}
	Fn1428(m, b+656)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	Fn810(m, b+608, l1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+608))
	i = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if base.I32_wrap_i64(i) != 7 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(C) == 0 {
		goto f
	}
e:
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = i
	X = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = X
	Fn3808(m, b+624, b+416, 144600, 1378160)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	k = j + l1
	r = int64(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[34]))))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = r
	aQ = *(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = aQ
	if r != 6 {
		goto g
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = Z
	Fn1928(m, b+528, b+304)
	a = m.M
	s = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if 1 < uint64(s+-1) {
		goto h
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+528))
	E = float64(0)
	if base.F64_gt(D, E)|base.F64_lt(D, E) == 1 {
		goto c
	}
d:
	n = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	o = 72
	p = int32(*(*uint16)(unsafe.Add(a, uint32(n<<1)+uint32(_consts[16]))))
	h = n * 12
	e = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[17])))
	S = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[18])))
	if uint32(S) <= uint32(e) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[17]))) = e + p
	T = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*uint8)(unsafe.Add(a, uint32(T+int32(uint32(e)>>4)))) = uint8(o)
	d = e
j:
	f = j + d
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = d + 16
	q = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aC
	Fn3770(m, d, q, b+176)
	a = m.M
	aD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aE
	Fn3770(m, d, 1, b+160)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f))) = 2
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(d)
	z = 7
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = z
	A = 72
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = A
	aF = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = y
	aH = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aH
	Fn1777(m, b+576, b+144, b+128, b+112)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
k:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aJ
l:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aP
	Fn2465(m, b+448, b+96, b+80, b+64)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
m:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	m.G0 = b + 2704
	return
a:
	return
f:
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	l = Q + l1
	x = int64(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[34]))))
	aR = *(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = x
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	aw = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aA
	Fn2470(m, b+608, b+48, b+32, b+16, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto m
g:
	am = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = an
	Fn3808(m, b+544, b+400, 87288, 1688624)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	v = 7
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = v
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = w
	ao = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = av
	Fn3635(m, b+592, b+384, b+368, b+352, b+336, b+320)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto l
c:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ad
	Fn3808(m, b+560, b+272, 87288, 1378376)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	t = 7
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = t
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = u
	ae = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = al
	Fn3635(m, b+576, b+256, b+240, b+224, b+208, b+192)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto k
h:
	if s == 0 {
		goto d
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ab
	K = Fn3682(m, b+288)
	a = m.M
	if K == 0 {
		goto d
	}
	goto c
i:
	U = Fn3698(m, p, o)
	a = m.M
	d = U
	goto j
}
func Fn812(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var F, b, G, H, I, J, j, k, K, L, N, O, P, Q, l, R int32
	var n, o, p, h, e, S, T, U, d, f, q, V, W int32
	var c, i, X, r, Y, Z, s, aa, ab, ac, ad, t, u, ae, af, ag int64
	var ah, ai, aj, ak, al, am, an, v, w, ao, ap, aq, ar, as, at, au int64
	var av, x, g, aw, ax, ay, az, aA, aB, aC, aD, aE, y, z, A, aF int64
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, B int64
	var C, aQ, D, E, aR float64
	F = m.G0
	b = F - 2704
	m.G0 = b
	if 33030144 <= uint32(b+656) {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(G-(b+656)) < 131073 {
		goto b
	}
	Fn1428(m, b+656)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	Fn810(m, b+608, l1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+608))
	i = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if base.I32_wrap_i64(i) != 7 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(C) == 0 {
		goto f
	}
e:
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = i
	X = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = X
	Fn3808(m, b+624, b+416, 144600, 1378448)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	k = j + l1
	r = int64(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[36]))))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = r
	aQ = *(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[37])))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = aQ
	if r != 6 {
		goto g
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = Z
	Fn1928(m, b+528, b+304)
	a = m.M
	s = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if 1 < uint64(s+-1) {
		goto h
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+528))
	E = float64(0)
	if base.F64_gt(D, E)|base.F64_lt(D, E) == 1 {
		goto c
	}
d:
	n = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	o = 72
	p = int32(*(*uint16)(unsafe.Add(a, uint32(n<<1)+uint32(_consts[16]))))
	h = n * 12
	e = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[17])))
	S = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[18])))
	if uint32(S) <= uint32(e) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[17]))) = e + p
	T = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*uint8)(unsafe.Add(a, uint32(T+int32(uint32(e)>>4)))) = uint8(o)
	d = e
j:
	f = j + d
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = d + 16
	q = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aC
	Fn3770(m, d, q, b+176)
	a = m.M
	aD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aE
	Fn3770(m, d, 1, b+160)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f))) = 2
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(d)
	z = 7
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = z
	A = 72
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = A
	aF = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = y
	aH = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aH
	Fn1777(m, b+576, b+144, b+128, b+112)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
k:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aJ
l:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aP
	Fn2465(m, b+448, b+96, b+80, b+64)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
m:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	m.G0 = b + 2704
	return
a:
	return
f:
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	l = Q + l1
	x = int64(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[36]))))
	aR = *(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[37])))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = x
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	aw = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aA
	Fn2470(m, b+608, b+48, b+32, b+16, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto m
g:
	am = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = an
	Fn3808(m, b+544, b+400, 87288, 1688696)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	v = 7
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = v
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = w
	ao = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = av
	Fn3635(m, b+592, b+384, b+368, b+352, b+336, b+320)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto l
c:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ad
	Fn3808(m, b+560, b+272, 87288, 1379024)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	t = 7
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = t
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = u
	ae = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = al
	Fn3635(m, b+576, b+256, b+240, b+224, b+208, b+192)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto k
h:
	if s == 0 {
		goto d
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ab
	K = Fn3682(m, b+288)
	a = m.M
	if K == 0 {
		goto d
	}
	goto c
i:
	U = Fn3698(m, p, o)
	a = m.M
	d = U
	goto j
}
func Fn813(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var F, b, G, H, I, J, j, k, K, L, N, O, P, Q, l, R int32
	var n, o, p, h, e, S, T, U, d, f, q, V, W int32
	var c, i, X, r, Y, Z, s, aa, ab, ac, ad, t, u, ae, af, ag int64
	var ah, ai, aj, ak, al, am, an, v, w, ao, ap, aq, ar, as, at, au int64
	var av, x, g, aw, ax, ay, az, aA, aB, aC, aD, aE, y, z, A, aF int64
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, B int64
	var C, aQ, D, E, aR float64
	F = m.G0
	b = F - 2704
	m.G0 = b
	if 33030144 <= uint32(b+656) {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(G-(b+656)) < 131073 {
		goto b
	}
	Fn1428(m, b+656)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	Fn810(m, b+608, l1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+608))
	i = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if base.I32_wrap_i64(i) != 7 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(C) == 0 {
		goto f
	}
e:
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = i
	X = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = X
	Fn3808(m, b+624, b+416, 144600, 1379096)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	k = j + l1
	r = int64(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[38]))))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = r
	aQ = *(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[39])))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = aQ
	if r != 6 {
		goto g
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = Z
	Fn1928(m, b+528, b+304)
	a = m.M
	s = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if 1 < uint64(s+-1) {
		goto h
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+528))
	E = float64(0)
	if base.F64_gt(D, E)|base.F64_lt(D, E) == 1 {
		goto c
	}
d:
	n = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	o = 72
	p = int32(*(*uint16)(unsafe.Add(a, uint32(n<<1)+uint32(_consts[16]))))
	h = n * 12
	e = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[17])))
	S = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[18])))
	if uint32(S) <= uint32(e) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[17]))) = e + p
	T = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*uint8)(unsafe.Add(a, uint32(T+int32(uint32(e)>>4)))) = uint8(o)
	d = e
j:
	f = j + d
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = d + 16
	q = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aC
	Fn3770(m, d, q, b+176)
	a = m.M
	aD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aE
	Fn3770(m, d, 1, b+160)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f))) = 2
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(d)
	z = 7
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = z
	A = 72
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = A
	aF = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = y
	aH = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aH
	Fn1777(m, b+576, b+144, b+128, b+112)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
k:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aJ
l:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aP
	Fn2465(m, b+448, b+96, b+80, b+64)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
m:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	m.G0 = b + 2704
	return
a:
	return
f:
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	l = Q + l1
	x = int64(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[38]))))
	aR = *(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[39])))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = x
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	aw = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aA
	Fn2470(m, b+608, b+48, b+32, b+16, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto m
g:
	am = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = an
	Fn3808(m, b+544, b+400, 87288, 1688768)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	v = 7
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = v
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = w
	ao = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = av
	Fn3635(m, b+592, b+384, b+368, b+352, b+336, b+320)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto l
c:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ad
	Fn3808(m, b+560, b+272, 87288, 1379528)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	t = 7
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = t
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = u
	ae = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = al
	Fn3635(m, b+576, b+256, b+240, b+224, b+208, b+192)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto k
h:
	if s == 0 {
		goto d
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ab
	K = Fn3682(m, b+288)
	a = m.M
	if K == 0 {
		goto d
	}
	goto c
i:
	U = Fn3698(m, p, o)
	a = m.M
	d = U
	goto j
}
func Fn926(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var o, V, b, w, g, h, i, x, W, X, Y, Z, c, aa, ab, j int32
	var k, l, ac, ad, ae, af, y, z, ag, ah, A, p, q, n, B, ai int32
	var aj, C, ak, D, al, E, F, d, e, f, G, am, an, ao, ap, H int32
	var aq, ar, as, at, au, r, s, t, av, I, J, u, K, L, aw, v int32
	var ax, ay, az, aA int32
	var N, O, aB, aC, P, aD, aE, aF, aG, aH, aI, aJ, aK, aL, Q, R int64
	var S, aM, aN, aO, aP, aQ, aR, T, aS, aT, aU, aV, aW, aX, aY, aZ int64
	var a0, U, a1, a2 int64
	var a3, a4, a5, a6, a7, a8 float64
	_, _, _ = ah, ai, ao
	o = 0
	V = m.G0
	b = V - 2384
	m.G0 = b
	w = -1
	g = o
	h = o
	i = o
	x = o
i:
	if w == 1 {
		d = g
		e = h
		f = i
		G = x
		goto c
	}
	if 33030144 <= uint32(b+320) {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(W-(b+320)) < 131073 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2376)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2372)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2380)) = i
	Fn1428(m, b+320)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
d:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = Y
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = N
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	c = Z + l1
	aa = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[2]))) = uint8(aa)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[3]))) = 4681266412767936512
	*(*int32)(unsafe.Add(a, uint32(b)+2372)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2376)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2380)) = i
	Fn3725(m, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+2372)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2376)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2380)) = i
	Fn93(m, b+232, l1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	O = int64(*(*uint8)(unsafe.Add(a, uint32(c)+912)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = O
	a3 = *(*float64)(unsafe.Add(a, uint32(c)+904))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = a3
	j = b + 296
	*(*int32)(unsafe.Add(a, uint32(b)+2372)) = j
	k = c + 912
	*(*int32)(unsafe.Add(a, uint32(b)+2376)) = k
	l = c + 904
	*(*int32)(unsafe.Add(a, uint32(b)+2380)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = O
	aB = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aB
	Fn3808(m, b+216, b+128, 86896, 1392200)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+216))
	aC = *(*int64)(unsafe.Add(a, uint32(b)+224))
	P = int64(*(*uint8)(unsafe.Add(a, uint32(c)+912)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = P
	a5 = *(*float64)(unsafe.Add(a, uint32(c)+904))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aC
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = a4
	aD = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[4]))))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aD
	a6 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[5])))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = a6
	if P != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2376)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2372)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2380)) = l
	Fn3696(m, 42, 84208)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
e:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 2384
	return
k:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a2
	goto b
l:
	if T == 0 {
		goto m
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a0
	goto b
a:
	av = int32(m.ExcTag)
	aY = int64(m.ExcVals[0])
	m.ExcPending = 0
	if av == 0 {
		goto n
	}
	m.ExcPending = 1
o:
	return
c:
	if G != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2372)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2376)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2380)) = f
	aI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aJ
	Fn911(m, b+184, l1, b+80)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 2
	an = *(*int32)(unsafe.Add(a, _consts[6]))
	H = an
q:
	*(*int32)(unsafe.Add(a, _consts[6])) = H + -1
	S = int64(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*int64)(unsafe.Add(a, uint32(e))) = S
	a7 = *(*float64)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = a7
	if S != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2376)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2372)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2380)) = f
	Fn3696(m, 42, 84208)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto e
j:
	*(*int32)(unsafe.Add(a, uint32(b)+2372)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2376)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2380)) = l
	aE = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aH
	Fn1560(m, b+200, b+112, 86896, b+96, 1392272, 1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = 0
	y = *(*int32)(unsafe.Add(a, _consts[6]))
	z = y + 1
	*(*int32)(unsafe.Add(a, _consts[6])) = z
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = af
	ag = *(*int32)(unsafe.Add(a, _consts[7]))
	if y < ag {
		D = z
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2376)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2372)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2380)) = l
	ah = 0
	A = *(*int32)(unsafe.Add(a, _consts[6]))
	p = *(*int32)(unsafe.Add(a, _consts[7]))
	if A <= p {
		B = p
		goto s
	}
	q = p
t:
	if q != 0 {
		goto u
	}
	n = 8
v:
	if n < A {
		q = n
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = n
	B = n
s:
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[8]))
	C = Fn1424(m, aj, B*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[8])) = C
	if C != 0 {
		goto w
	}
	Fn2090(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	al = *(*int32)(unsafe.Add(a, _consts[8]))
	E = al + D*164 + -164
	F = b + 148
	if F == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	d = k
	e = j
	f = l
	G = 0
	goto c
w:
	ak = *(*int32)(unsafe.Add(a, _consts[6]))
	D = ak
	goto f
u:
	n = q << 1
	goto v
x:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ao = 0
	ap = *(*int32)(unsafe.Add(a, _consts[6]))
	Q = *(*int64)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Q
	R = *(*int64)(unsafe.Add(a, _consts[10]))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 1
	H = ap
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(b)+2372)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2376)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2380)) = f
	aM = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aP
	Fn1560(m, b+152, b+64, 86896, b+48, 1393568, 1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if as != 1 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2376)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2372)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2380)) = f
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b))) = aR
	Fn3694(m, b)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto e
y:
	au = *(*int32)(unsafe.Add(a, uint32(b)+268))
	T = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if au != 2 {
		goto l
	}
	if T == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2376)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2372)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2380)) = f
	aS = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aV
	r = b + 32
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if s < 6 {
		goto g
	}
	if s&2147483519 == 67 {
		goto g
	}
	a8 = *(*float64)(unsafe.Add(a, uint32(r)))
	if base.B2i32(s != 7)|base.B2i32(base.I32_trunc_sat_f64_u(a8) != 0) != 0 {
		t = r
		goto z
	}
g:
	t = b + 16
z:
	aW = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aX
	goto b
n:
	I = int32(aY)
	m.G0 = b
	J = *(*int32)(unsafe.Add(a, uint32(I+4)))
	u = *(*int32)(unsafe.Add(a, uint32(I)))
	K = b + 148
	L = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if L == 0 {
		goto h
	}
	if K == 0 {
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	if aw == K {
		goto A
	}
	v = 0
B:
	if v != 0 {
		ax = *(*int32)(unsafe.Add(a, uint32(b)+2380))
		ay = *(*int32)(unsafe.Add(a, uint32(b)+2376))
		az = *(*int32)(unsafe.Add(a, uint32(b)+2372))
		w = v
		g = ay
		h = az
		i = ax
		x = J
		goto i
	}
	Fn21(m, u, J)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	v = L
	goto B
m:
	U = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(l0))) = U
	goto b
}
func Fn928(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var o, V, b, w, g, h, i, x, W, X, Y, Z, c, aa, ab, j int32
	var k, l, ac, ad, ae, af, y, z, ag, ah, A, p, q, n, B, ai int32
	var aj, C, ak, D, al, E, F, d, e, f, G, am, an, ao, ap, H int32
	var aq, ar, as, at, au, r, s, t, av, I, J, u, K, L, aw, v int32
	var ax, ay, az, aA int32
	var N, O, aB, aC, P, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN int64
	var aO, aP, Q, R, S, aQ, aR, aS, aT, aU, aV, T, aW, aX, aY, aZ int64
	var a0, a1, a2, a3, a4, U, a5, a6 int64
	var a7, a8, a9, ba, bb, bc float64
	_, _, _ = ah, ai, ao
	o = 0
	V = m.G0
	b = V - 2416
	m.G0 = b
	w = -1
	g = o
	h = o
	i = o
	x = o
i:
	if w == 1 {
		d = g
		e = h
		f = i
		G = x
		goto c
	}
	if 33030144 <= uint32(b+352) {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(W-(b+352)) < 131073 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2408)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2404)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2412)) = i
	Fn1428(m, b+352)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
d:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = Y
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = N
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	c = Z + l1
	aa = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[2]))) = uint8(aa)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[3]))) = 4681264213744680960
	*(*int32)(unsafe.Add(a, uint32(b)+2404)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2408)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2412)) = i
	Fn3725(m, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+2404)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2408)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2412)) = i
	Fn908(m, b+264, l1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	O = int64(*(*uint8)(unsafe.Add(a, uint32(c)+912)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = O
	a7 = *(*float64)(unsafe.Add(a, uint32(c)+904))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = a7
	j = b + 328
	*(*int32)(unsafe.Add(a, uint32(b)+2404)) = j
	k = c + 912
	*(*int32)(unsafe.Add(a, uint32(b)+2408)) = k
	l = c + 904
	*(*int32)(unsafe.Add(a, uint32(b)+2412)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = O
	aB = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aB
	Fn3808(m, b+248, b+160, 86896, 1404584)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	a8 = *(*float64)(unsafe.Add(a, uint32(b)+248))
	aC = *(*int64)(unsafe.Add(a, uint32(b)+256))
	P = int64(*(*uint8)(unsafe.Add(a, uint32(c)+912)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = P
	a9 = *(*float64)(unsafe.Add(a, uint32(c)+904))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aC
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = a8
	aD = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[4]))))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aD
	ba = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[5])))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ba
	if P != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2408)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2404)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2412)) = l
	Fn3696(m, 42, 84208)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
e:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 2416
	return
k:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a6
	goto b
l:
	if T == 0 {
		goto m
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a4
	goto b
a:
	av = int32(m.ExcTag)
	a2 = int64(m.ExcVals[0])
	m.ExcPending = 0
	if av == 0 {
		goto n
	}
	m.ExcPending = 1
o:
	return
c:
	if G != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2404)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2408)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2412)) = f
	aI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aN
	Fn1338(m, b+216, l1, b+112, b+96, b+80)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 2
	an = *(*int32)(unsafe.Add(a, _consts[6]))
	H = an
q:
	*(*int32)(unsafe.Add(a, _consts[6])) = H + -1
	S = int64(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*int64)(unsafe.Add(a, uint32(e))) = S
	bb = *(*float64)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = bb
	if S != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2408)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2404)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2412)) = f
	Fn3696(m, 42, 84208)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto e
j:
	*(*int32)(unsafe.Add(a, uint32(b)+2404)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2408)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2412)) = l
	aE = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aH
	Fn1560(m, b+232, b+144, 86896, b+128, 1404656, 1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = 0
	y = *(*int32)(unsafe.Add(a, _consts[6]))
	z = y + 1
	*(*int32)(unsafe.Add(a, _consts[6])) = z
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = af
	ag = *(*int32)(unsafe.Add(a, _consts[7]))
	if y < ag {
		D = z
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2408)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2404)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2412)) = l
	ah = 0
	A = *(*int32)(unsafe.Add(a, _consts[6]))
	p = *(*int32)(unsafe.Add(a, _consts[7]))
	if A <= p {
		B = p
		goto s
	}
	q = p
t:
	if q != 0 {
		goto u
	}
	n = 8
v:
	if n < A {
		q = n
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = n
	B = n
s:
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[8]))
	C = Fn1424(m, aj, B*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[8])) = C
	if C != 0 {
		goto w
	}
	Fn2090(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	al = *(*int32)(unsafe.Add(a, _consts[8]))
	E = al + D*164 + -164
	F = b + 180
	if F == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	d = k
	e = j
	f = l
	G = 0
	goto c
w:
	ak = *(*int32)(unsafe.Add(a, _consts[6]))
	D = ak
	goto f
u:
	n = q << 1
	goto v
x:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ao = 0
	ap = *(*int32)(unsafe.Add(a, _consts[6]))
	Q = *(*int64)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Q
	R = *(*int64)(unsafe.Add(a, _consts[10]))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 1
	H = ap
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(b)+2404)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2408)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2412)) = f
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aT
	Fn1560(m, b+184, b+64, 86896, b+48, 1404728, 1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if as != 1 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2408)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2404)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2412)) = f
	aU = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b))) = aV
	Fn3694(m, b)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto e
y:
	au = *(*int32)(unsafe.Add(a, uint32(b)+300))
	T = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if au != 2 {
		goto l
	}
	if T == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2408)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2404)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2412)) = f
	aW = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aZ
	r = b + 32
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if s < 6 {
		goto g
	}
	if s&2147483519 == 67 {
		goto g
	}
	bc = *(*float64)(unsafe.Add(a, uint32(r)))
	if base.B2i32(s != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bc) != 0) != 0 {
		t = r
		goto z
	}
g:
	t = b + 16
z:
	a0 = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a1
	goto b
n:
	I = int32(a2)
	m.G0 = b
	J = *(*int32)(unsafe.Add(a, uint32(I+4)))
	u = *(*int32)(unsafe.Add(a, uint32(I)))
	K = b + 180
	L = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if L == 0 {
		goto h
	}
	if K == 0 {
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	if aw == K {
		goto A
	}
	v = 0
B:
	if v != 0 {
		ax = *(*int32)(unsafe.Add(a, uint32(b)+2412))
		ay = *(*int32)(unsafe.Add(a, uint32(b)+2408))
		az = *(*int32)(unsafe.Add(a, uint32(b)+2404))
		w = v
		g = ay
		h = az
		i = ax
		x = J
		goto i
	}
	Fn21(m, u, J)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	v = L
	goto B
m:
	U = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(l0))) = U
	goto b
}
func Fn929(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var o, V, b, w, g, h, i, x, W, X, Y, Z, c, aa, ab, j int32
	var k, l, ac, ad, ae, af, y, z, ag, ah, A, p, q, n, B, ai int32
	var aj, C, ak, D, al, E, F, d, e, f, G, am, an, ao, ap, H int32
	var aq, ar, as, at, au, r, s, t, av, I, J, u, K, L, aw, v int32
	var ax, ay, az, aA int32
	var N, O, aB, aC, P, aD, aE, aF, aG, aH, aI, aJ, aK, aL, Q, R int64
	var S, aM, aN, aO, aP, aQ, aR, T, aS, aT, aU, aV, aW, aX, aY, aZ int64
	var a0, U, a1, a2 int64
	var a3, a4, a5, a6, a7, a8 float64
	_, _, _ = ah, ai, ao
	o = 0
	V = m.G0
	b = V - 2384
	m.G0 = b
	w = -1
	g = o
	h = o
	i = o
	x = o
i:
	if w == 1 {
		d = g
		e = h
		f = i
		G = x
		goto c
	}
	if 33030144 <= uint32(b+320) {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(W-(b+320)) < 131073 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2376)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2372)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2380)) = i
	Fn1428(m, b+320)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
d:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = Y
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = N
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	c = Z + l1
	aa = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[2]))) = uint8(aa)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[3]))) = 4681266412767936512
	*(*int32)(unsafe.Add(a, uint32(b)+2372)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2376)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2380)) = i
	Fn3725(m, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+2372)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2376)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2380)) = i
	Fn908(m, b+232, l1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	O = int64(*(*uint8)(unsafe.Add(a, uint32(c)+912)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = O
	a3 = *(*float64)(unsafe.Add(a, uint32(c)+904))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = a3
	j = b + 296
	*(*int32)(unsafe.Add(a, uint32(b)+2372)) = j
	k = c + 912
	*(*int32)(unsafe.Add(a, uint32(b)+2376)) = k
	l = c + 904
	*(*int32)(unsafe.Add(a, uint32(b)+2380)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = O
	aB = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aB
	Fn3808(m, b+216, b+128, 86896, 1404800)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+216))
	aC = *(*int64)(unsafe.Add(a, uint32(b)+224))
	P = int64(*(*uint8)(unsafe.Add(a, uint32(c)+912)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = P
	a5 = *(*float64)(unsafe.Add(a, uint32(c)+904))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aC
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = a4
	aD = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[4]))))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aD
	a6 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[5])))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = a6
	if P != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2376)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2372)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2380)) = l
	Fn3696(m, 42, 84208)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
e:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 2384
	return
k:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a2
	goto b
l:
	if T == 0 {
		goto m
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a0
	goto b
a:
	av = int32(m.ExcTag)
	aY = int64(m.ExcVals[0])
	m.ExcPending = 0
	if av == 0 {
		goto n
	}
	m.ExcPending = 1
o:
	return
c:
	if G != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2372)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2376)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2380)) = f
	aI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aJ
	Fn911(m, b+184, l1, b+80)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 2
	an = *(*int32)(unsafe.Add(a, _consts[6]))
	H = an
q:
	*(*int32)(unsafe.Add(a, _consts[6])) = H + -1
	S = int64(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*int64)(unsafe.Add(a, uint32(e))) = S
	a7 = *(*float64)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = a7
	if S != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2376)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2372)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2380)) = f
	Fn3696(m, 42, 84208)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto e
j:
	*(*int32)(unsafe.Add(a, uint32(b)+2372)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2376)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2380)) = l
	aE = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aH
	Fn1560(m, b+200, b+112, 86896, b+96, 1404872, 1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = 0
	y = *(*int32)(unsafe.Add(a, _consts[6]))
	z = y + 1
	*(*int32)(unsafe.Add(a, _consts[6])) = z
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = af
	ag = *(*int32)(unsafe.Add(a, _consts[7]))
	if y < ag {
		D = z
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2376)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2372)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2380)) = l
	ah = 0
	A = *(*int32)(unsafe.Add(a, _consts[6]))
	p = *(*int32)(unsafe.Add(a, _consts[7]))
	if A <= p {
		B = p
		goto s
	}
	q = p
t:
	if q != 0 {
		goto u
	}
	n = 8
v:
	if n < A {
		q = n
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = n
	B = n
s:
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[8]))
	C = Fn1424(m, aj, B*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[8])) = C
	if C != 0 {
		goto w
	}
	Fn2090(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	al = *(*int32)(unsafe.Add(a, _consts[8]))
	E = al + D*164 + -164
	F = b + 148
	if F == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	d = k
	e = j
	f = l
	G = 0
	goto c
w:
	ak = *(*int32)(unsafe.Add(a, _consts[6]))
	D = ak
	goto f
u:
	n = q << 1
	goto v
x:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ao = 0
	ap = *(*int32)(unsafe.Add(a, _consts[6]))
	Q = *(*int64)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Q
	R = *(*int64)(unsafe.Add(a, _consts[10]))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 1
	H = ap
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(b)+2372)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2376)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2380)) = f
	aM = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aP
	Fn1560(m, b+152, b+64, 86896, b+48, 1404944, 1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if as != 1 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2376)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2372)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2380)) = f
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b))) = aR
	Fn3694(m, b)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto e
y:
	au = *(*int32)(unsafe.Add(a, uint32(b)+268))
	T = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if au != 2 {
		goto l
	}
	if T == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2376)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2372)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2380)) = f
	aS = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aV
	r = b + 32
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if s < 6 {
		goto g
	}
	if s&2147483519 == 67 {
		goto g
	}
	a8 = *(*float64)(unsafe.Add(a, uint32(r)))
	if base.B2i32(s != 7)|base.B2i32(base.I32_trunc_sat_f64_u(a8) != 0) != 0 {
		t = r
		goto z
	}
g:
	t = b + 16
z:
	aW = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aX
	goto b
n:
	I = int32(aY)
	m.G0 = b
	J = *(*int32)(unsafe.Add(a, uint32(I+4)))
	u = *(*int32)(unsafe.Add(a, uint32(I)))
	K = b + 148
	L = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if L == 0 {
		goto h
	}
	if K == 0 {
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	if aw == K {
		goto A
	}
	v = 0
B:
	if v != 0 {
		ax = *(*int32)(unsafe.Add(a, uint32(b)+2380))
		ay = *(*int32)(unsafe.Add(a, uint32(b)+2376))
		az = *(*int32)(unsafe.Add(a, uint32(b)+2372))
		w = v
		g = ay
		h = az
		i = ax
		x = J
		goto i
	}
	Fn21(m, u, J)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	v = L
	goto B
m:
	U = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(l0))) = U
	goto b
}
func Fn940(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var o, V, b, w, g, h, i, x, W, X, Y, Z, c, aa, ab, j int32
	var k, l, ac, ad, ae, af, y, z, ag, ah, A, p, q, n, B, ai int32
	var aj, C, ak, D, al, E, F, d, e, f, G, am, an, ao, ap, H int32
	var aq, ar, as, at, au, r, s, t, av, I, J, u, K, L, aw, v int32
	var ax, ay, az, aA int32
	var N, O, aB, aC, P, aD, aE, aF, aG, aH, aI, aJ, aK, aL, Q, R int64
	var S, aM, aN, aO, aP, aQ, aR, T, aS, aT, aU, aV, aW, aX, aY, aZ int64
	var a0, U, a1, a2 int64
	var a3, a4, a5, a6, a7, a8 float64
	_, _, _ = ah, ai, ao
	o = 0
	V = m.G0
	b = V - 2384
	m.G0 = b
	w = -1
	g = o
	h = o
	i = o
	x = o
i:
	if w == 1 {
		d = g
		e = h
		f = i
		G = x
		goto c
	}
	if 33030144 <= uint32(b+320) {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(W-(b+320)) < 131073 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2376)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2372)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2380)) = i
	Fn1428(m, b+320)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
d:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = Y
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = N
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	c = Z + l1
	aa = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[2]))) = uint8(aa)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[3]))) = 4681264213744680960
	*(*int32)(unsafe.Add(a, uint32(b)+2372)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2376)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2380)) = i
	Fn3725(m, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+2372)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2376)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2380)) = i
	Fn908(m, b+232, l1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	O = int64(*(*uint8)(unsafe.Add(a, uint32(c)+912)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = O
	a3 = *(*float64)(unsafe.Add(a, uint32(c)+904))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = a3
	j = b + 296
	*(*int32)(unsafe.Add(a, uint32(b)+2372)) = j
	k = c + 912
	*(*int32)(unsafe.Add(a, uint32(b)+2376)) = k
	l = c + 904
	*(*int32)(unsafe.Add(a, uint32(b)+2380)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = O
	aB = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aB
	Fn3808(m, b+216, b+128, 86896, 1414304)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+216))
	aC = *(*int64)(unsafe.Add(a, uint32(b)+224))
	P = int64(*(*uint8)(unsafe.Add(a, uint32(c)+912)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = P
	a5 = *(*float64)(unsafe.Add(a, uint32(c)+904))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aC
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = a4
	aD = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[13]))))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aD
	a6 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[14])))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = a6
	if P != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2376)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2372)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2380)) = l
	Fn3696(m, 42, 84208)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
e:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 2384
	return
k:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a2
	goto b
l:
	if T == 0 {
		goto m
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a0
	goto b
a:
	av = int32(m.ExcTag)
	aY = int64(m.ExcVals[0])
	m.ExcPending = 0
	if av == 0 {
		goto n
	}
	m.ExcPending = 1
o:
	return
c:
	if G != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2372)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2376)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2380)) = f
	aI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aJ
	Fn910(m, b+184, l1, b+80)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 2
	an = *(*int32)(unsafe.Add(a, _consts[6]))
	H = an
q:
	*(*int32)(unsafe.Add(a, _consts[6])) = H + -1
	S = int64(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*int64)(unsafe.Add(a, uint32(e))) = S
	a7 = *(*float64)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = a7
	if S != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2376)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2372)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2380)) = f
	Fn3696(m, 42, 84208)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto e
j:
	*(*int32)(unsafe.Add(a, uint32(b)+2372)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2376)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2380)) = l
	aE = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aH
	Fn1560(m, b+200, b+112, 86896, b+96, 1414376, 1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = 0
	y = *(*int32)(unsafe.Add(a, _consts[6]))
	z = y + 1
	*(*int32)(unsafe.Add(a, _consts[6])) = z
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = af
	ag = *(*int32)(unsafe.Add(a, _consts[7]))
	if y < ag {
		D = z
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2376)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2372)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2380)) = l
	ah = 0
	A = *(*int32)(unsafe.Add(a, _consts[6]))
	p = *(*int32)(unsafe.Add(a, _consts[7]))
	if A <= p {
		B = p
		goto s
	}
	q = p
t:
	if q != 0 {
		goto u
	}
	n = 8
v:
	if n < A {
		q = n
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = n
	B = n
s:
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[8]))
	C = Fn1424(m, aj, B*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[8])) = C
	if C != 0 {
		goto w
	}
	Fn2090(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	al = *(*int32)(unsafe.Add(a, _consts[8]))
	E = al + D*164 + -164
	F = b + 148
	if F == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	d = k
	e = j
	f = l
	G = 0
	goto c
w:
	ak = *(*int32)(unsafe.Add(a, _consts[6]))
	D = ak
	goto f
u:
	n = q << 1
	goto v
x:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ao = 0
	ap = *(*int32)(unsafe.Add(a, _consts[6]))
	Q = *(*int64)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Q
	R = *(*int64)(unsafe.Add(a, _consts[10]))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 1
	H = ap
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(b)+2372)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2376)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2380)) = f
	aM = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aP
	Fn1560(m, b+152, b+64, 86896, b+48, 1415456, 1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if as != 1 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2376)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2372)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2380)) = f
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b))) = aR
	Fn3694(m, b)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto e
y:
	au = *(*int32)(unsafe.Add(a, uint32(b)+268))
	T = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if au != 2 {
		goto l
	}
	if T == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2376)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2372)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2380)) = f
	aS = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aV
	r = b + 32
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if s < 6 {
		goto g
	}
	if s&2147483519 == 67 {
		goto g
	}
	a8 = *(*float64)(unsafe.Add(a, uint32(r)))
	if base.B2i32(s != 7)|base.B2i32(base.I32_trunc_sat_f64_u(a8) != 0) != 0 {
		t = r
		goto z
	}
g:
	t = b + 16
z:
	aW = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aX
	goto b
n:
	I = int32(aY)
	m.G0 = b
	J = *(*int32)(unsafe.Add(a, uint32(I+4)))
	u = *(*int32)(unsafe.Add(a, uint32(I)))
	K = b + 148
	L = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if L == 0 {
		goto h
	}
	if K == 0 {
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	if aw == K {
		goto A
	}
	v = 0
B:
	if v != 0 {
		ax = *(*int32)(unsafe.Add(a, uint32(b)+2380))
		ay = *(*int32)(unsafe.Add(a, uint32(b)+2376))
		az = *(*int32)(unsafe.Add(a, uint32(b)+2372))
		w = v
		g = ay
		h = az
		i = ax
		x = J
		goto i
	}
	Fn21(m, u, J)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	v = L
	goto B
m:
	U = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(l0))) = U
	goto b
}
func Fn1077(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var K, b, L, N, O, i, g, P, n, s, t, o, j, Q, R, S int32
	var T, h, U, u, k, v, V, w, l, W, X, Y, Z, aa, ab, ac int32
	var x, e, ad, ae, af, y, ag, ah, ai, aj, ak, al int32
	var d, am, an, z, A, ao, ap, aq, ar, as, at, au, av, aw, ax, ay int64
	var az, aA, aB, aC, aD, aE, aF, B, f, aG, p, C, aH, aI, q, aJ int64
	var aK, aL, aM, D, E, F, G, aN, aO, aP, aQ, aR, aS, aT, aU, aV int64
	var H, c, I, aW, J, aX, r, aY float64
	K = m.G0
	b = K - 2448
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(L-(b+368)) < 131073 {
		goto d
	}
	Fn1428(m, b+368)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	O = 0
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	g = i + l1
	P = 2
	*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[40]))) = uint8(P)
	*(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[41]))) = d
	n = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[42]))))
	H = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[43])))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = base.I64_extend_i32_u(n)
	s = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	t = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[16]))))
	o = s * 12
	j = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[17])))
	Q = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[18])))
	if uint32(Q) <= uint32(j) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[17]))) = j + t
	R = *(*int32)(unsafe.Add(a, _consts[19]))
	S = 72
	*(*uint8)(unsafe.Add(a, uint32(R+int32(uint32(j)>>4)))) = uint8(S)
	h = j
k:
	U = 0
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	k = u + h
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 4
	v = h + 16
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(k))) = O
	base.MemoryFill(m, u+v, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(i+h))) = 0
	*(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[43]))) = base.F64_convert_i32_u(h)
	V = 72
	*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[42]))) = uint8(V)
	Fn3725(m, l1)
	a = m.M
	w = base.I32_trunc_sat_f64_u(H)
	l = i + w
	c = float64(0)
l:
	if n == 72 {
		goto m
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = an
	Fn2466(m, b+2432, b+240)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	I = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	z = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = I
	A = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = A
	if z != A {
		goto n
	}
	if base.F64_lt(c, I) != 0 {
		goto e
	}
f:
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ac == 0 {
		goto o
	}
	aE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aF
p:
	m.G0 = b + 2448
	return
a:
	return
j:
	T = Fn3698(m, t, 72)
	a = m.M
	h = T
	goto k
b:
	D = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = D
	Fn3808(m, b+320, b+80, 148384, 1169648)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = F
	Fn3808(m, b+2432, b+64, 148496, 1169720)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aN
	aY = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = aY
	aO = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aP
	Fn3808(m, b+272, b+48, 148400, 1169792)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b))) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aV
	Fn2465(m, b+2432, b+32, b+16, b)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	c = base.F64_add(c, float64(1))
	goto l
q:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = c
	if base.F64_gt(c, float64(-1)) == 0 {
		goto g
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto g
	}
	e = base.I32_trunc_sat_f64_u(c)
r:
	if 2147483646 < uint32(e) {
		goto h
	}
	if base.F64_ne(c, base.F64_convert_i32_u(e)) != 0 {
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(ad) <= uint32(e) {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(ae) <= uint32(e) {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(l)+4))
	f = *(*int64)(unsafe.Add(a, uint32(i+af+e<<3)))
	if f == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(f) {
		goto s
	}
	r = base.F64_reinterpret_i64(f)
	q = 1
i:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = r
	goto b
m:
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	if base.F64_lt(c, base.F64_convert_i32_u(ab)) != 0 {
		goto q
	}
	goto f
e:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = c
	if n&127 != 67 {
		goto t
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = av
	Fn1680(m, b+2432, b+160, b+144)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ax
	goto b
n:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ar
	X = Fn3802(m, b+224, b+208)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != -1 {
		goto f
	}
	goto e
t:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aB
	Fn2472(m, b+2432, b+192, b+176)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aD
	goto b
o:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	goto p
g:
	if base.F64_gt(c, float64(0)) != 0 {
		goto u
	}
	x = 0
v:
	e = x
	goto r
u:
	x = -1
	goto v
h:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aM
	Fn2472(m, b+304, b+128, b+112)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
c:
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(w)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = C
	aH = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aH
	Fn2158(m, b+2432, b+96, e)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	aX = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	r = aX
	q = aI
	goto i
s:
	if f&4398046511104 == 0 {
		goto w
	}
	y = b + 2432
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(y))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	aW = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	J = aW
	p = aG
x:
	if base.I32_wrap_i64(p) != 0 {
		r = J
		q = p
		goto i
	}
	goto c
w:
	J = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	p = int64(uint64(f)>>43) & 255
	goto x
}
func Fn1183(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var B, b, C, D, E, F, G, H, I, J, K, L, N, O, P, Q int32
	var R, S, T, U, g, h, V, W, i, X int32
	var c, Y, Z, aa, ab, ac, ad, ae, af, j, k, ag, ah, ai, aj, ak int64
	var al, am, an, l, n, ao, o, ap, aq, p, q, r, s, t, u, v int64
	var ar, as, at, au, av, w, aw, ax, x, ay, az, y int64
	var aA, aB, aC, d, f, aD, aE, e, z, A, aF, aG, aH, aI float64
	B = m.G0
	b = B - 2400
	m.G0 = b
	if 33030144 <= uint32(b+352) {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(C-(b+352)) < 131073 {
		goto d
	}
	Fn1428(m, b+352)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	E = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if E != 7 {
		goto e
	}
	aA = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(aA) != 0 {
		goto e
	}
	d = float64(0)
f:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = d
	f = float64(0)
	if base.F64_gt(d, f)|base.F64_lt(d, f) != 1 {
		goto h
	}
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = af
	Fn3808(m, b+256, b+192, 148144, 1328264)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = j
	k = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = j
	Fn3808(m, b+288, b+176, 175368, 1328336)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ah
	Fn3808(m, b+272, b+160, 175384, 1328408)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aj
h:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l2))) = 0
	ak = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = al
	Fn3808(m, b+256, b+144, 148144, 1328480)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if P != 7 {
		goto i
	}
	aD = *(*float64)(unsafe.Add(a, uint32(b)+256))
	if base.I32_trunc_sat_f64_u(aD) == 0 {
		e = f
		goto j
	}
i:
	am = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = an
	Fn3808(m, b+256, b+128, 148144, 1328552)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = l
	Fn3808(m, b+256, b+112, 175368, 1328624)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ao
	o = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = o
	aE = *(*float64)(unsafe.Add(a, uint32(b)+304))
	e = base.F64_convert_i32_u(base.B2i32(base.I32_wrap_i64(o) != 7) | base.B2i32(base.I32_trunc_sat_f64_u(aE) != 0))
j:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	z = float64(0)
	if base.F64_gt(e, z)|base.F64_lt(e, z) != 1 {
		goto k
	}
	ap = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aq
	Fn3808(m, b+256, b+96, 148144, 1328696)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = p
	Fn3808(m, b+256, b+80, 175368, 1328768)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = r
	Fn3808(m, b+256, b+64, 175384, 1328840)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = u
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(l2))) = u
k:
	A = *(*float64)(unsafe.Add(a, uint32(l2)))
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if v != 1 {
		goto l
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+344))
	if ar != 1 {
		goto b
	}
	aF = *(*float64)(unsafe.Add(a, uint32(b)+336))
	if base.F64_ne(A, aF) != 0 {
		goto b
	}
c:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	m.G0 = b + 2400
	return
a:
	return
e:
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Z
	Fn3808(m, b+256, b+240, 148144, 1328048)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if G != 7 {
		goto m
	}
	aB = *(*float64)(unsafe.Add(a, uint32(b)+256))
	if base.I32_trunc_sat_f64_u(aB) == 0 {
		d = float64(0)
		goto f
	}
m:
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ab
	Fn3808(m, b+320, b+224, 148144, 1328120)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ad
	Fn3808(m, b+304, b+208, 175368, 1328192)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+312))
	aC = *(*float64)(unsafe.Add(a, uint32(b)+304))
	d = base.F64_convert_i32_u(base.B2i32(J != 7) | base.B2i32(base.I32_trunc_sat_f64_u(aC) != 0))
	goto f
b:
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if w == 0 {
		goto g
	}
	if w != 7 {
		goto n
	}
	aH = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(aH) == 0 {
		goto g
	}
n:
	aw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ax
	Fn1165(m, b+256, b+16)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
g:
	x = *(*int64)(unsafe.Add(a, uint32(b)+344))
	if x == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	aI = *(*float64)(unsafe.Add(a, uint32(b)+336))
	i = base.B2i32(x != 7) | base.B2i32(base.I32_trunc_sat_f64_u(aI) != 0)
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(i)
	if i != 1 {
		goto c
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b))) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = az
	Fn808(m, b+256, l1, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto c
l:
	g = *(*int32)(unsafe.Add(a, uint32(b)+344))
	h = base.I32_wrap_i64(v)
	if h&-129 != 67 {
		goto o
	}
	if g&-129 == 67 {
		goto p
	}
o:
	if h != g {
		goto b
	}
	aG = *(*float64)(unsafe.Add(a, uint32(b)+336))
	if base.I32_trunc_sat_f64_u(A) != base.I32_trunc_sat_f64_u(aG) {
		goto b
	}
	goto c
p:
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = av
	V = Fn3789(m, b+48, b+32)
	a = m.M
	if V != 0 {
		goto c
	}
	goto b
	goto b
}
func Fn1199(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var v, b, w, x, y, z, A, h, B, i, C, D, E, F, G, H int32
	var I, J, K, L, N, O, P, Q, j, R, S, T, U int32
	var d, V, W, X, Y, k, c, l, Z, aa, ab, ac, ad, ae, af, ag int64
	var ah, ai, aj, ak, al, g, am, an, ao, ap, aq, n, o, ar, as, at int64
	var au, av, aw, e, f, ax, ay, az, aA, aB, aC, p, q, aD, aE, aF int64
	var aG, aH, aI, r int64
	var s, t, aJ, u float64
	v = m.G0
	b = v - 4704
	m.G0 = b
	if 33030144 <= uint32(b+544) {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(w-(b+544)) < 131073 {
		goto c
	}
	Fn1428(m, b+544)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	V = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = Y
	Fn3808(m, b+512, b+368, 158616, 1445696)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[20]))
	h = Fn3676(m, z, 6)
	a = m.M
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	i = h + B
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(i))) = A + 174
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(h)
	k = 6
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = k
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	l = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	Z = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = l
	ae = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = af
	Fn1213(m, b+480, b+352, l1, b+336, b+320, b+304, b+288, b+272, b+256)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+536))
	if D == 0 {
		goto f
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aj
	Fn1560(m, b+464, b+240, 149184, b+224, 1445768, 1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = al
	Fn3808(m, b+528, b+208, 146928, 1445840)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = g
	am = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = am
	if 1 < uint64(g+-1) {
		goto g
	}
	s = *(*float64)(unsafe.Add(a, uint32(b)+528))
	t = float64(0)
	if base.F64_gt(s, t)|base.F64_lt(s, t) == 1 {
		goto d
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = 4611686018427387904
	if 33030144 <= uint32(b+2656) {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(L-(b+2656)) < 131073 {
		goto e
	}
	Fn1428(m, b+2656)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
e:
	e = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = e
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = e
	ax = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	az = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aA
	Fn906(m, b+2608, l1, b+112, b+96, b+80, b+64)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aC
	Fn471(m, l5, l1, b+48)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if Q == 7 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = 4607182418800017408
i:
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = p
	q = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = q
	aD = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aG
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	Fn300(m, b+2656, l1, b+32, b+16, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
j:
	S = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if S == 0 {
		goto k
	}
	aH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aI
l:
	m.G0 = b + 4704
	return
a:
	return
m:
	Fn3696(m, 42, 84208)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn3696(m, 42, 84208)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ap = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aq
	Fn3808(m, b+2656, b+176, 146928, 1445912)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = n
	ar = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = as
	Fn3808(m, b+448, b+160, 149184, 1445984)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+472))
	if J == 0 {
		goto m
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aw
	Fn1560(m, b+2656, b+144, 149184, b+128, 1446056, 1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
g:
	if g == 0 {
		goto b
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ao
	G = Fn3682(m, b+192)
	a = m.M
	if G == 0 {
		goto b
	}
	goto d
h:
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 2
	aJ = *(*float64)(unsafe.Add(a, uint32(l5)))
	j = base.I32_trunc_sat_f64_u(aJ)
	if j != 0 {
		goto n
	}
	u = float64(0)
o:
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = u
	if j == 0 {
		goto j
	}
	goto i
n:
	u = float64(1)
	goto o
k:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
	goto l
}
func Fn1200(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var v, b, w, x, y, z, A, h, B, i, C, D, E, F, G, H int32
	var I, J, K, L, N, O, P, Q, j, R, S, T, U int32
	var d, V, W, X, Y, k, c, l, Z, aa, ab, ac, ad, ae, af, ag int64
	var ah, ai, aj, g, ak, al, am, an, ao, n, o, ap, aq, ar, as, at int64
	var au, e, f, av, aw, ax, ay, az, aA, p, q, aB, aC, aD, aE, aF int64
	var aG, r int64
	var s, t, aH, u float64
	v = m.G0
	b = v - 4688
	m.G0 = b
	if 33030144 <= uint32(b+528) {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(w-(b+528)) < 131073 {
		goto c
	}
	Fn1428(m, b+528)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d
	V = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = Y
	Fn3808(m, b+496, b+352, 158616, 1446128)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[20]))
	h = Fn3676(m, z, 6)
	a = m.M
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	i = h + B
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(i))) = A + 177
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(h)
	k = 6
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = k
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	l = 1
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	Z = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = l
	Fn695(m, b+464, b+336, l1, b+320, b+304, b+288, b+272, b+256)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+520))
	if D == 0 {
		goto f
	}
	ae = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ah
	Fn1560(m, b+448, b+240, 149184, b+224, 1446200, 1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aj
	Fn3808(m, b+512, b+208, 146928, 1446272)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = g
	ak = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ak
	if 1 < uint64(g+-1) {
		goto g
	}
	s = *(*float64)(unsafe.Add(a, uint32(b)+512))
	t = float64(0)
	if base.F64_gt(s, t)|base.F64_lt(s, t) == 1 {
		goto d
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = 4611686018427387904
	if 33030144 <= uint32(b+2640) {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(L-(b+2640)) < 131073 {
		goto e
	}
	Fn1428(m, b+2640)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
e:
	e = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = e
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = e
	av = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ay
	Fn906(m, b+2592, l1, b+112, b+96, b+80, b+64)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aA
	Fn471(m, l5, l1, b+48)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if Q == 7 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = 4607182418800017408
i:
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = p
	q = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = q
	aB = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aE
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	Fn300(m, b+2640, l1, b+32, b+16, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
j:
	S = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if S == 0 {
		goto k
	}
	aF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aG
l:
	m.G0 = b + 4688
	return
a:
	return
m:
	Fn3696(m, 42, 84208)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn3696(m, 42, 84208)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	an = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ao
	Fn3808(m, b+2640, b+176, 146928, 1446344)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = n
	ap = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aq
	Fn3808(m, b+432, b+160, 149184, 1446416)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+456))
	if J == 0 {
		goto m
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = au
	Fn1560(m, b+2640, b+144, 149184, b+128, 1446488, 1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
g:
	if g == 0 {
		goto b
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = am
	G = Fn3682(m, b+192)
	a = m.M
	if G == 0 {
		goto b
	}
	goto d
h:
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 2
	aH = *(*float64)(unsafe.Add(a, uint32(l5)))
	j = base.I32_trunc_sat_f64_u(aH)
	if j != 0 {
		goto n
	}
	u = float64(0)
o:
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = u
	if j == 0 {
		goto j
	}
	goto i
n:
	u = float64(1)
	goto o
k:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
	goto l
}
func Fn1243(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var G, b, H, I, o, e, J, K, L, f, g, N, O, P, Q, l int32
	var d, p, R, S, T, U int32
	var c, n, V, h, q, W, X, Y, i, Z, aa, ab, ac, ad, ae, r int64
	var af, s, ag, ah, t, ai, aj, ak, al, u, am, an, ao, v, ap, aq int64
	var ar, j, w, x, as, at, au, av, aw, ax, ay, az, aA, aB, aC, k int64
	var aD, aE, aF, aG, aH int64
	var y, aI, aJ, aK, aL, z, aM, A, B, C, D, E, F, aN, aO float64
	G = m.G0
	b = G - 2576
	m.G0 = b
	if 33030144 <= uint32(b+528) {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(H-(b+528)) < 131073 {
		goto d
	}
	Fn1428(m, b+528)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	y = *(*float64)(unsafe.Add(a, uint32(l2)))
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if n == c {
		goto e
	}
	if n != 7 {
		goto h
	}
	if base.I32_trunc_sat_f64_u(y) == 0 {
		goto e
	}
h:
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	e = o + l1
	aI = *(*float64)(unsafe.Add(a, uint32(e)+72))
	V = int64(*(*uint8)(unsafe.Add(a, uint32(e)+80)))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 37
	aJ = *(*float64)(unsafe.Add(a, uint32(e)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = aJ
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = V
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = aI
	q = int64(*(*uint8)(unsafe.Add(a, uint32(e)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = q
	W = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = Y
	Fn2465(m, b+464, b+320, b+304, b+288)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = i
	Z = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ac
	Fn2465(m, b+416, b+272, b+256, b+240)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+424))
	aK = *(*float64)(unsafe.Add(a, uint32(b)+416))
	f = o
	z = aK
	r = ad
i:
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = r
	*(*float64)(unsafe.Add(a, uint32(l4))) = z
	g = f + l1
	af = int64(*(*uint8)(unsafe.Add(a, uint32(g)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = af
	aM = *(*float64)(unsafe.Add(a, uint32(g)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = aM
	s = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(s+-1) {
		goto j
	}
	A = *(*float64)(unsafe.Add(a, uint32(l3)))
	B = float64(0)
	if base.F64_gt(A, B)|base.F64_lt(A, B) != 1 {
		goto c
	}
a:
	ao = int64(*(*uint8)(unsafe.Add(a, uint32(g)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ao
	aN = *(*float64)(unsafe.Add(a, uint32(g)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = aN
	l = 2
	Fn1512(m, b+448, l)
	a = m.M
	aO = *(*float64)(unsafe.Add(a, uint32(b)+448))
	d = f + base.I32_trunc_sat_f64_u(aO)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(l)
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = 4607182418800017408
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = y
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(l)
	p = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[44])))
	if p != 0 {
		goto k
	}
	R = Fn3776(m, 205376)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(R)
	v = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = v
	ap = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ar
	Fn2021(m, b+416, b+160, 1079864, b+144)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
l:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = j
	w = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = w
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = x
	as = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	au = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	av = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = au
	aw = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ax
	Fn3635(m, b+416, b+128, b+112, b+96, b+80, b+64)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = az
m:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aC
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = k
	aD = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	aE = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aH
	Fn2470(m, l0, b+48, b+32, b+16, b)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		m.G0 = b + 2576
		return
	}
b:
	return
e:
	Fn1512(m, b+480, 2)
	a = m.M
	ae = *(*int64)(unsafe.Add(a, uint32(b)+488))
	aL = *(*float64)(unsafe.Add(a, uint32(b)+480))
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	f = L
	z = aL
	r = ae
	goto i
f:
	aA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aB
	goto m
c:
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(t+-1) {
		goto n
	}
	C = *(*float64)(unsafe.Add(a, uint32(l2)))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) == 1 {
		goto g
	}
	goto a
j:
	if s == 0 {
		goto c
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ah
	N = Fn3682(m, b+224)
	a = m.M
	if N != 0 {
		goto a
	}
	goto c
g:
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = al
	Fn3808(m, b+496, b+192, 205360, 1469816)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if 1 < uint64(u+-1) {
		goto o
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+496))
	F = float64(0)
	if base.F64_gt(E, F)|base.F64_lt(E, F) != 1 {
		goto a
	}
	goto f
n:
	if t == 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aj
	O = Fn3682(m, b+208)
	a = m.M
	if O == 0 {
		goto a
	}
	goto g
o:
	if u == 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = an
	Q = Fn3682(m, b+176)
	a = m.M
	if Q != 0 {
		goto f
	}
	goto a
k:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(p)
	goto l
}
func Fn1258(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ab, b, ac, ad, d, c, y, z, A, s, j, ae, af, ag, ah, f int32
	var ai, B, k, C, aj, ak, t, al, am, an, D, E, F, u, l, ao int32
	var ap, aq, g, n, G, ar, as, at, H, I, J, v, o, au, av, aw int32
	var ax, h, ay, K, p, L, az, aA, w, aB, aC, aD, N, O, P, x int32
	var q, aE, aF, aG, i, r, Q, R, aH, aI, aJ int32
	var e, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, S, aU, aV, aW, aX int64
	var aY, aZ, a0, a1, a2, a3, a4, a5, a6, T, U, a7, a8, a9, ba, bb int64
	var bc, V, bd, be, bf, bg, bh, W, X, bi, bj, bk, bl, Y int64
	var bm, bn, Z, bo, bp, aa float64
	ab = m.G0
	b = ab - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ac-(b+448)) < 131073 {
		goto b
	}
	Fn1428(m, b+448)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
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
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	c = d + l1
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[45]))))
	if y != 7 {
		t = y
		goto c
	}
	bm = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[46])))
	if base.I32_trunc_sat_f64_u(bm) == 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 7
	bn = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[46])))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = bn
h:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aY
	Fn3808(m, b+400, b+336, 84400, 1672856)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a4
	Fn2465(m, b+384, b+320, b+304, b+288)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
d:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[47]))))
	if H != 7 {
		w = H
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 2
	bo = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[48])))
	if base.I32_trunc_sat_f64_u(bo) == 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 7
	bp = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[48])))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = bp
j:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bh
	Fn3808(m, b+384, b+160, 84400, 1672928)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = W
	bi = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bl
	Fn2465(m, b+384, b+144, b+128, b+112)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
f:
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Y
	*(*int64)(unsafe.Add(a, uint32(l0))) = Y
	m.G0 = b + 2496
	return
a:
	return
c:
	Z = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[46])))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = base.I64_extend_i32_u(t) & 255
	if t&255 != 72 {
		goto h
	}
	al = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(Z))+12))
	if al == 0 {
		goto k
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aL
	Fn3808(m, b+416, b+272, 84400, 1157912)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aR
	Fn2465(m, b+384, b+256, b+240, b+224)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto d
g:
	z = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	A = int32(*(*uint16)(unsafe.Add(a, uint32(z<<1)+uint32(_consts[16]))))
	s = z * 12
	j = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[17])))
	ae = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[18])))
	if uint32(ae) <= uint32(j) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[17]))) = j + A
	af = *(*int32)(unsafe.Add(a, _consts[19]))
	ag = 72
	*(*uint8)(unsafe.Add(a, uint32(af+int32(uint32(j)>>4)))) = uint8(ag)
	f = j
m:
	ai = 0
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	k = B + f
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 4
	C = f + 16
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	base.MemoryFill(m, B+C, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(d+f))) = 0
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[46]))) = base.F64_convert_i32_u(f)
	aj = 72
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[45]))) = uint8(aj)
	Fn3725(m, l1)
	a = m.M
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[45]))))
	t = ak
	goto c
l:
	ah = Fn3698(m, A, 72)
	a = m.M
	f = ah
	goto m
k:
	D = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	E = 72
	F = int32(*(*uint16)(unsafe.Add(a, uint32(D<<1)+uint32(_consts[16]))))
	u = D * 12
	l = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[17])))
	ao = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[18])))
	if uint32(ao) <= uint32(l) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[17]))) = l + F
	ap = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*uint8)(unsafe.Add(a, uint32(ap+int32(uint32(l)>>4)))) = uint8(E)
	g = l
o:
	n = d + g
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = g + 16
	G = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = G
	aS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aT
	Fn3770(m, g, G, b+208)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(g)
	S = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = S
	aU = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aW
	Fn1775(m, b+384, b+192, b+176)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto d
n:
	aq = Fn3698(m, F, E)
	a = m.M
	g = aq
	goto o
e:
	aa = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[48])))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = base.I64_extend_i32_u(w) & 255
	if w&255 != 72 {
		goto j
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(aa))+12))
	if aB == 0 {
		goto p
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a6
	Fn3808(m, b+384, b+96, 84400, 1157984)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = T
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ba
	Fn2465(m, b+384, b+80, b+64, b+48)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto f
i:
	I = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	J = int32(*(*uint16)(unsafe.Add(a, uint32(I<<1)+uint32(_consts[16]))))
	v = I * 12
	o = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[17])))
	au = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[18])))
	if uint32(au) <= uint32(o) {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[17]))) = o + J
	av = *(*int32)(unsafe.Add(a, _consts[19]))
	aw = 72
	*(*uint8)(unsafe.Add(a, uint32(av+int32(uint32(o)>>4)))) = uint8(aw)
	h = o
r:
	ay = 0
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	p = K + h
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 4
	L = h + 16
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	base.MemoryFill(m, K+L, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(d+h))) = 0
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[48]))) = base.F64_convert_i32_u(h)
	az = 72
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[47]))) = uint8(az)
	Fn3725(m, l1)
	a = m.M
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[47]))))
	w = aA
	goto e
q:
	ax = Fn3698(m, J, 72)
	a = m.M
	h = ax
	goto r
p:
	N = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	O = 72
	P = int32(*(*uint16)(unsafe.Add(a, uint32(N<<1)+uint32(_consts[16]))))
	x = N * 12
	q = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[17])))
	aE = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[18])))
	if uint32(aE) <= uint32(q) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[17]))) = q + P
	aF = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*uint8)(unsafe.Add(a, uint32(aF+int32(uint32(q)>>4)))) = uint8(O)
	i = q
t:
	r = d + i
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 2
	Q = 16
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = i + Q
	R = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = R
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bc
	Fn3770(m, i, R, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(i)
	V = 72
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = V
	bd = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = bf
	Fn1775(m, b+384, b+Q, b)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto f
s:
	aG = Fn3698(m, P, O)
	a = m.M
	i = aG
	goto t
}
func Fn1270(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var t, b, u, v, w, c, x, y, d, z, e, A, B, C, D, E int32
	var F, G, H, I int32
	var f, g, J, h, i, j, k, K, L, N, O, P, Q, R, S, T int64
	var U, V, W, l, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai int64
	var aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, n, av, aw, ax int64
	var ay, az, aA, aB, aC, aD, aE, aF, aG, aH, o int64
	var aI, aJ, aK, aL, aM, aN, p, q, aO, r, s, aP float64
	t = m.G0
	b = t - 2624
	m.G0 = b
	if 33030144 <= uint32(b+576) {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(u-(b+576)) < 131073 {
		goto c
	}
	Fn1428(m, b+576)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
c:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = f
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	c = w + l1
	aI = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = aI
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = g
	J = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = J
	Fn3808(m, b+528, b+416, 134328, 1423376)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = h
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+528))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = aJ
	i = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = j
	aK = *(*float64)(unsafe.Add(a, uint32(c)+24))
	aL = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = aK
	k = int64(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	aM = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = k
	K = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = h
	L = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = i
	P = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	Q = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = Q
	Fn3635(m, b+464, b+400, b+384, b+368, b+352, b+336)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	aN = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = aN
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = base.I64_extend_i32_u(d)
	if d != 33 {
		goto f
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = S
	Fn1897(m, b+448, b+320)
	a = m.M
	T = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = U
	z = Fn3788(m, b+304, 26696, 8)
	a = m.M
	q = base.F64_convert_i32_s(z)
g:
	aO = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = aO
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = base.I64_extend_i32_u(e) & 255
	if base.F64_eq(q, float64(0)) != 0 {
		goto h
	}
	if e&255 != 6 {
		goto i
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = W
	Fn1928(m, b+432, b+144)
	a = m.M
	l = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if 1 < uint64(l+-1) {
		goto j
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+432))
	s = float64(0)
	if base.F64_gt(r, s)|base.F64_lt(r, s) == 1 {
		goto d
	}
e:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aF
	Fn2465(m, b+512, b+32, b+16, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	I = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if I == 0 {
		goto k
	}
	aG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aH
l:
	m.G0 = b + 2624
	return
a:
	return
f:
	if d == 6 {
		goto m
	}
	p = float64(0)
n:
	q = p
	goto g
m:
	p = float64(1)
	goto n
h:
	at = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = au
	Fn3808(m, b+464, b+288, 195880, 1423520)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	aP = *(*float64)(unsafe.Add(a, uint32(b)+464))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = aP
	n = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = n
	av = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = az
	Fn2465(m, b+544, b+272, b+256, b+240)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
i:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ak
	Fn3808(m, b+480, b+224, 84024, 1691288)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = as
	Fn2470(m, b+464, b+208, b+192, b+176, b+160)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
d:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aa
	Fn3808(m, b+496, b+112, 84024, 1423448)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	Fn2470(m, b+512, b+96, b+80, b+64, b+48)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
j:
	if l == 0 {
		goto e
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Y
	A = Fn3682(m, b+128)
	a = m.M
	if A == 0 {
		goto e
	}
	goto d
k:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
	goto l
}
func Fn1377(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var q, b, r, s, t, u, v, d, e, w, x, y, z, A, B, C int32
	var D, E, F, G, H, f, I, J, K, L, g, N, h, O, P, Q int32
	var R, S int32
	var c, T, U, V, W, X, Y, i, j, k, l, Z, aa, ab, ac, n int64
	var ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as int64
	var at, au, av, aw, ax, o, ay, az, aA, aB, aC, aD, aE, aF, aG, aH int64
	var aI, aJ, aK, p, aL, aM, aN, aO, aP int64
	var aQ, aR, aS, aT, aU float64
	q = m.G0
	b = q - 4576
	m.G0 = b
	if 33030144 <= uint32(b+416) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(r-(b+416)) < 131073 {
		goto b
	}
	Fn1428(m, b+416)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t != 7 {
		goto f
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(aQ) == 0 {
		goto c
	}
f:
	T = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = U
	Fn3808(m, b+2528, b+352, 87488, 1371032)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	if V != 1 {
		goto c
	}
	aR = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	if base.F64_eq(aR, float64(6)) != 0 {
		goto g
	}
c:
	aS = *(*float64)(unsafe.Add(a, uint32(l4)))
	W = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Y
	Fn3808(m, b+400, b+240, 122232, 1371176)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	e = d + l1
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = W
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = aS
	if 33030144 <= uint32(b+2528) {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(x-(b+2528)) < 131073 {
		goto d
	}
	Fn1428(m, b+2528)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
d:
	i = 4618441417868443648
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = i
	j = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = k
	l = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = j
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = l
	ab = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ac
	Fn1158(m, b+2512, w, b+224, b+208, b+192, b+176)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = n
	ad = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = ad
	if base.I32_wrap_i64(n) == 0 {
		goto h
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ah
	Fn1560(m, b+2512, b+160, 147208, b+144, 1371104, 1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(l3))) = aj
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B == 0 {
		goto i
	}
	ak = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = an
	Fn1560(m, b+2528, b+128, 5712, b+112, 1371248, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ar
	Fn1560(m, b+2528, b+96, 144488, b+80, 1371320, 1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = at
	Fn3808(m, b+384, b+64, 89520, 1371392)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto j
	}
	au = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ax
	Fn1560(m, b+2528, b+48, 89520, b+32, 1371464, 1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	f = d + H
	aT = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = aT
	o = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[50]))))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = o
	ay = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b))) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	Fn1560(m, b+2528, b+16, 89392, b, 1371536, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
e:
	aO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aP
	m.G0 = b + 4576
	return
a:
	return
k:
	Fn3696(m, 42, 84208)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn3696(m, 42, 84208)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn3696(m, 42, 84208)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn3696(m, 42, 84208)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aE
	Fn1376(m, b+2528, l1, b+336, b+320)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(l3))) = aG
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K == 0 {
		goto k
	}
	aH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aK
	Fn1560(m, b+2528, b+304, 5712, b+288, 1371608, 1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	N = *(*int32)(unsafe.Add(a, uint32(g+l1)))
	h = g + N
	p = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[50]))))
	aU = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = p
	aL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = p
	Fn1560(m, b+2528, b+272, 89392, b+256, 1371680, 1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn1378(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var o, b, p, q, r, s, t, d, e, u, v, w, x, y, z, A int32
	var B, C, D, E, F, f, G, H, I, J, g, K, h, L, N, O int32
	var P, Q int32
	var c, R, S, T, U, V, W, i, j, X, Y, Z, aa, ab, ac, k int64
	var ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as int64
	var at, au, av, aw, ax, l, ay, az, aA, aB, aC, aD, aE, aF, aG, aH int64
	var aI, aJ, aK, n, aL, aM, aN, aO, aP int64
	var aQ, aR, aS, aT, aU float64
	o = m.G0
	b = o - 4560
	m.G0 = b
	if 33030144 <= uint32(b+416) {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(p-(b+416)) < 131073 {
		goto b
	}
	Fn1428(m, b+416)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r != 7 {
		goto f
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(aQ) == 0 {
		goto c
	}
f:
	R = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = S
	Fn3808(m, b+2512, b+352, 87488, 1372040)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	if T != 1 {
		goto c
	}
	aR = *(*float64)(unsafe.Add(a, uint32(b)+2512))
	if base.F64_eq(aR, float64(7)) != 0 {
		goto g
	}
c:
	aS = *(*float64)(unsafe.Add(a, uint32(l4)))
	U = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = W
	Fn3808(m, b+400, b+240, 122232, 1372112)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	e = d + l1
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = U
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = aS
	if 33030144 <= uint32(b+2512) {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(v-(b+2512)) < 131073 {
		goto d
	}
	Fn1428(m, b+2512)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
d:
	i = 4619567317775286272
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = i
	j = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = j
	X = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	aa = *(*int64)(unsafe.Add(a, uint32(l6)))
	ab = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Z
	Fn1158(m, b+2496, u, b+224, b+208, b+192, b+176)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = k
	ad = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = ad
	if base.I32_wrap_i64(k) == 0 {
		goto h
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ah
	Fn1560(m, b+2496, b+160, 147208, b+144, 1362464, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(l3))) = aj
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z == 0 {
		goto i
	}
	ak = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = an
	Fn1560(m, b+2512, b+128, 5712, b+112, 1372184, 1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ar
	Fn1560(m, b+2512, b+96, 144488, b+80, 1372256, 1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = at
	Fn3808(m, b+384, b+64, 89520, 1372328)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto j
	}
	au = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ax
	Fn1560(m, b+2512, b+48, 89520, b+32, 1372400, 1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	f = d + F
	aT = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = aT
	l = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[50]))))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = l
	ay = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b))) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	Fn1560(m, b+2512, b+16, 89392, b, 1372472, 1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
e:
	aO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aP
	m.G0 = b + 4560
	return
a:
	return
k:
	Fn3696(m, 42, 84208)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn3696(m, 42, 84208)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn3696(m, 42, 84208)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn3696(m, 42, 84208)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aE
	Fn1376(m, b+2512, l1, b+336, b+320)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(l3))) = aG
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I == 0 {
		goto k
	}
	aH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aK
	Fn1560(m, b+2512, b+304, 5712, b+288, 1372544, 1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	K = *(*int32)(unsafe.Add(a, uint32(g+l1)))
	h = g + K
	n = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[50]))))
	aU = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = n
	aL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	Fn1560(m, b+2512, b+272, 89392, b+256, 1372616, 1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn1511(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var N, b, p, O, P, f, g, Q, e, q, h, r, R, S, i, s int32
	var T, t, U, j, u, V, W, X, v, k, Y, Z, l, w, aa, c int32
	var ab, ac int32
	var n, o, d, ad, ae, af, ag, ah, ai, x, y, aj, ak, z, A, al int64
	var am, an, ao, ap, aq, B, C, ar, as, D, at, au, av, aw, E, ax int64
	var ay, F, G, az, aA, aB, aC, aD, aE, aF, aG int64
	var aH, aI, aJ, aK, H, I, aL, aM, J, K, L, aN float64
	N = m.G0
	b = N - 368
	m.G0 = b
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if n == 0 {
		goto n
	}
	aH = *(*float64)(unsafe.Add(a, uint32(l2)))
	p = base.I32_trunc_sat_f64_u(aH)
	if n != 7 {
		goto f
	}
	if p != 0 {
		goto f
	}
n:
	O = Fn1862(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l2))) = base.F64_convert_i32_u(O)
g:
	x = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	aJ = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = base.I32_trunc_sat_f64_u(aJ)
	if base.B2i32(x != 6)|base.B2i32(e != 73736) != 1 {
		goto h
	}
	q = 0
	if base.B2i32(x != 0)|base.B2i32(e != q) == q {
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h&-129 == 67 {
		goto c
	}
	if h < 6 {
		goto c
	}
	aK = *(*float64)(unsafe.Add(a, uint32(l2)))
	r = 0
	if base.B2i32(h != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aK) != r) == r {
		goto c
	}
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(y+-1) {
		goto o
	}
	H = *(*float64)(unsafe.Add(a, uint32(l1)))
	I = float64(0)
	if base.F64_gt(H, I)|base.F64_lt(H, I) != 1 {
		c = l2
		goto a
	}
	if e != 73736 {
		goto i
	}
	c = l2
a:
	aF = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aG
	m.G0 = b + 368
	return
h:
	Fn3696(m, 42, 55200)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn3696(m, 42, 4816)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	f = base.I32_wrap_i64(n)
	if f < 6 {
		goto k
	}
	if base.B2i32(p == 0)&base.B2i32(f == 7) != 0 {
		goto k
	}
	if f|128 != 195 {
		goto g
	}
k:
	o = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if o == 0 {
		goto j
	}
	if o != 7 {
		goto p
	}
	aI = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(aI) == 0 {
		goto j
	}
p:
	g = base.I32_wrap_i64(o)
	if uint32(g+-1) < 2 {
		goto l
	}
	if g == 195 {
		goto l
	}
	if g != 67 {
		goto q
	}
l:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ae
	Fn1910(m, b+320, b+256, b+240, b+224)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
r:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l2))) = ai
	goto g
b:
	return
q:
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ag
	goto r
c:
	t = b + 352
	Fn1512(m, t, 2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 7
	aM = *(*float64)(unsafe.Add(a, uint32(b)+352))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(aM))
	B = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = B
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = C
	ar = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = C
	Fn1778(m, t, b+208, b+192, 132808088)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = D
	J = *(*float64)(unsafe.Add(a, uint32(b)+352))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = J
	j = base.I32_wrap_i64(D)
	if j&-129 == 67 {
		goto m
	}
	if j < 6 {
		goto m
	}
	u = 0
	if base.B2i32(j == 7)&base.B2i32(base.I32_trunc_sat_f64_u(J) == u) == u {
		goto s
	}
m:
	V = Fn1824(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(V)
s:
	at = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aw
	Fn1787(m, b+352, b+176, b+160)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(E+-1) {
		goto t
	}
	v = b + 304
	K = *(*float64)(unsafe.Add(a, uint32(l1)))
	L = float64(0)
	if base.F64_gt(K, L)|base.F64_lt(K, L) != 1 {
		c = v
		goto a
	}
	if e != 73736 {
		goto d
	}
	c = v
	goto a
i:
	z = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = z
	A = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = A
	al = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = A
	Fn1778(m, b+352, b+48, b+32, 132808088)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if i&-129 == 67 {
		c = l2
		goto a
	}
	if i < 6 {
		c = l2
		goto a
	}
	aL = *(*float64)(unsafe.Add(a, uint32(b)+352))
	s = 0
	if base.B2i32(i != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aL) != s) == s {
		c = l2
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aq
	Fn1787(m, b+320, b+16, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	c = l2
	goto a
o:
	if y == 0 {
		c = l2
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ak
	R = Fn3682(m, b+64)
	a = m.M
	if R == 0 {
		c = l2
		goto a
	}
	if e == 73736 {
		c = l2
		goto a
	}
	goto i
d:
	F = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = F
	G = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = G
	az = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = G
	Fn1778(m, b+352, b+128, b+112, 132808088)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if l&-129 == 67 {
		goto e
	}
	if l < 6 {
		goto e
	}
	aN = *(*float64)(unsafe.Add(a, uint32(b)+352))
	w = 0
	if base.B2i32(l != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aN) != w) == w {
		goto e
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aE
	Fn1787(m, b+320, b+96, b+80)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
e:
	c = b + 304
	goto a
t:
	k = b + 304
	if E == 0 {
		c = k
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ay
	Y = Fn3682(m, b+144)
	a = m.M
	if Y == 0 {
		c = k
		goto a
	}
	if e == 73736 {
		c = k
		goto a
	}
	goto d
	goto d
}
func Fn1547(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var e, s, t, k, f, l, W, X, u, v, Y, Z, n, aa, ab, ac int64
	var ad, ae, w, x, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq int64
	var ar, as, at, au, av, aw, ax, y, z, A, ay, az, aA, aB, aC, aD int64
	var aE, aF, aG, g, aH, aI, B, d, C, D, aJ, aK, aL, E, F, aM int64
	var aN, G int64
	var aO, b, o, i, H, p, I, J, K, L, N, aP, aQ, aR, aS, aT int32
	var j, aU, aV, aW, aX, O, aY, h, aZ, a0, c, P, q, a1, a2, a3 int32
	var Q, R, S, T, a4, a5 int32
	var a6, U, a7, a8, a9, r, V, ba, bb, bc float64
	e = 0
	aO = m.G0
	b = aO - 304
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e
	s = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	t = 4294967295
	k = s & t
	a6 = *(*float64)(unsafe.Add(a, uint32(l3)))
	o = base.I32_trunc_sat_f64_u(a6)
	i = base.I32_wrap_i64(s)
	H = i & -129
	U = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = base.I32_trunc_sat_f64_u(U)
	f = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	l = f & t
	if l != e {
		goto e
	}
	if p != 0 {
		goto e
	}
	I = 1
	J = base.B2i32(k == 2)
	K = 0
	L = base.B2i32(o == K)
	if base.B2i32(i == I)|(base.B2i32(H == 67)|(J&L|(J&base.B2i32(o == I)|base.B2i32(k == 7)&L))) == K {
		goto e
	}
	W = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = X
b:
	m.G0 = b + 304
	return
j:
	Fn3696(m, 42, 49952)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn3696(m, 42, 49904)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if i == 4 {
		goto k
	}
	N = 0
	if base.B2i32(H != 67)&(base.B2i32(5 < i)&(base.B2i32(k != 7)|base.B2i32(o != N))) == N {
		goto g
	}
k:
	u = 4677089368094015488
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = u
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = v
	Y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = v
	Fn1778(m, b+288, b+208, b+192, -811401934)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+296))
	if base.I32_wrap_i64(n) != 6 {
		goto g
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+288))
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aa&4294967167 != 67 {
		goto l
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ac
m:
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = a7
	w = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	af = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ah = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ag
	Fn2465(m, b+256, b+160, b+144, b+128)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l3))) = aj
g:
	if l != 0 {
		goto n
	}
	if p == 0 {
		goto o
	}
	if f == 0 {
		goto f
	}
n:
	if f != 7 {
		goto p
	}
	if p == 0 {
		goto f
	}
p:
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ak&4294967167 != 67 {
		goto q
	}
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = am
r:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aq
	if l != 6 {
		goto j
	}
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	ar = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	at = *(*int64)(unsafe.Add(a, uint32(l1)))
	au = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = as
	aw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ax
	Fn2470(m, b+288, b+96, b+80, b+64, b+48)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = z
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(l3))) = z
o:
	A = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	j = base.I32_wrap_i64(A)
	switch j + -4 {
	case 0:
		goto s
	default:
	case 29:
		goto t
	case 30:
		goto u
	case 31:
		goto v
	case 32:
		goto w
	}
x:
	if 6 < j {
		goto c
	}
	if j == 1 {
		goto c
	}
	if j&-129 == 67 {
		goto c
	}
	F = A & 4294967295
	R = base.B2i32(F == 2)
	bc = *(*float64)(unsafe.Add(a, uint32(l3)))
	S = base.I32_trunc_sat_f64_u(bc)
	T = base.B2i32(S == 0)
	if R&T != 0 {
		goto c
	}
	if R&base.B2i32(S == 1) != 0 {
		goto c
	}
	if base.B2i32(F == 7)&T == 0 {
		goto y
	}
c:
	aM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aN
	goto b
a:
	return
l:
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ae
	Fn1507(m, b+288, b+176)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto m
q:
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ao
	Fn1507(m, b+288, b+112)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto r
t:
	aH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aI
	h = b + 288
	aZ = 0
	a0 = m.G0
	c = a0 - 48
	m.G0 = c
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	ba = *(*float64)(unsafe.Add(a, uint32(b+32)))
	q = P + base.I32_trunc_sat_f64_u(ba)
	a1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if a1 == aZ {
		goto z
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if a2 != 0 {
		goto A
	}
z:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = B
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = B
d:
	D = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = D
	aJ = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aJ
	Q = base.I32_wrap_i64(D)
	if Q == 33 {
		goto B
	}
	if Q != 6 {
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(h))) = 4607182418800017408
h:
	m.G0 = c + 48
	bb = *(*float64)(unsafe.Add(a, uint32(b)+288))
	if base.F64_eq(bb, float64(0)) != 0 {
		goto x
	}
	E = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
	goto b
s:
	Fn3696(m, 42, 50088)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	aX = *(*int32)(unsafe.Add(a, _consts[1]))
	a8 = *(*float64)(unsafe.Add(a, uint32(l3)))
	g = *(*int64)(unsafe.Add(a, uint32(aX+base.I32_trunc_sat_f64_u(a8))))
	if 18444492273895866367 < uint64(g) {
		goto D
	}
	r = base.F64_reinterpret_i64(g)
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	if base.I32_trunc_sat_f64_u(r) != 0 {
		goto E
	}
	V = float64(0)
F:
	*(*float64)(unsafe.Add(a, uint32(l0))) = V
	goto b
w:
	aC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aC&4294967167 != 67 {
		goto G
	}
	aD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aE
	goto b
v:
	aU = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aU == 1 {
		ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ay
		az = *(*int64)(unsafe.Add(a, uint32(l3)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = az
		goto b
	}
	aA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aB
	Fn1515(m, l0, b)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto b
G:
	aF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aG
	Fn1507(m, l0, b+16)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto b
D:
	if g&4398046511104 != 0 {
		O = b + 288
		*(*int64)(unsafe.Add(a, uint32(O)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(O))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		a9 = *(*float64)(unsafe.Add(a, uint32(b)+288))
		r = a9
		goto i
	}
	r = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto i
E:
	V = float64(1)
	goto F
A:
	a3 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	d = *(*int64)(unsafe.Add(a, uint32(P+a3)))
	if d == 0 {
		C = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = C
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = C
		goto d
	}
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
		goto d
	}
	if d&4398046511104 != 0 {
		Fn3677(m, c+32, d)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto d
C:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	goto h
B:
	aK = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = aL
	Fn1896(m, h, c)
	a = m.M
	goto h
y:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
	goto b
}
func Fn1553(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ck, cl, l, f, c, b, A, cm, ae, aT, n, B, aU, P, cn, o int32
	var C, co, cp, cq, af, cr, Q, ag, p, cs, ct, cu, cv, cw, ah, cx int32
	var cy, cz, cA, aV, R, ai, q, cB, cC, cD, cE, cF, r, D, cG, cH int32
	var cI, aj, cJ, S, ak, s, cK, cL, cM, cN, cO, al, cP, cQ, cR, cS int32
	var E, aW, d, aX, aY, aZ, a0, a1, F, G, a2, a3, cT, a4, cU, a5 int32
	var a6, cV, a7, a8, cW, cX, cY, a9, g, am, an, cZ, ao, ba, ap, h int32
	var t, c0, c1, aq, c2, bb, bc, ar, bd, H, be, bf, bg, bh, bi, c3 int32
	var bj, bk, I, bl, bm, as, at, c4, u, J, c5, c6, c7, au, c8, T int32
	var av, v, c9, da, db, dc, dd, aw, de, df, dg, dh, bn, U, ax, w int32
	var di, dj, dk, dl, dm, x, K, dn, do, dp, ay, dq, V, az, y, dr int32
	var ds, dt, du, dv, aA, dw, dx, dy, dz, L, bo, e, bp, dA, bq, dB int32
	var dC, dD, dE, br, bs, dF, bt, W, dG, aB, aC, X, bu, bv, dH, Y int32
	var aD, Z, dI, bw, N, bx, by, dJ, bz, bA, dK, bB, aE, dL, dM, dN int32
	var bC, bD, dO, bE, bF, dP, dQ, dR, bG, bH, dS, dT, aF, dU, dV, dW int32
	var aG, dX, dY, bI, dZ, d0, d1, i, z int32
	var d2, d3, j, k, d4, O float64
	var d5, d6, bJ, aH, d7, d8, bK, bL, aI, bM, aJ, bN, bO, aa, bP, bQ int64
	var bR, d9, ea, eb, bS, aK, ec, ed, bT, bU, aL, bV, aM, bW, bX, ab int64
	var bY, bZ, b0, ee, ef, eg, eh, ei, ej, ek, b1, aN, el, em, b2, b3 int64
	var aO, b4, aP, b5, b6, ac, b7, b8, b9, en, eo, ep, ca, aQ, eq, er int64
	var cb, cc, aR, cd, aS, ce, cf, ad, cg, ch, ci, es, et, eu, cj, ev int64
	var ew int64
	_, _, _, _, _, _, _, _, _, _, _, _ = cp, cx, cA, cH, cP, cS, c6, de, dh, do, dw, dz
	ck = 0
	cl = m.G0
	l = cl - 32
	m.G0 = l
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	d2 = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = base.I32_trunc_sat_f64_u(d2)
	b = f + c
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	if cm == ck {
		goto v
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	if l1 <= ae {
		z = A
		goto b
	}
	if ae != 0 {
		goto w
	}
	aT = 1
x:
	n = aT
y:
	if n < l1 {
		n = n << 1
		goto y
	}
	if 8 < uint32(n) {
		goto z
	}
	B = n
A:
	aU = 9
	if uint32(B) < uint32(aU) {
		goto B
	}
	P = B * aU
C:
	if uint32(P) < 8193 {
		goto D
	}
	cn = m.G0
	o = cn - 32
	m.G0 = o
	C = P
j:
	co = *(*int32)(unsafe.Add(a, _consts[51]))
	if co != 0 {
		goto E
	}
	Fn3700(m)
	a = m.M
	goto j
b:
	m.G0 = l + 32
	return z
a:
	z = i
	goto b
k:
	dS = 7
	dT = *(*int32)(unsafe.Add(a, _consts[52]))
	aF = int32(uint32(c) >> 13)
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(dT+aF))))
	switch dU + -1 {
	case 0:
		goto F
	case 1:
		goto G
	default:
	}
c:
	i = bH
	goto a
v:
	g = f + A
	am = int32(*(*uint8)(unsafe.Add(a, uint32(g)+19)))
	if l1 <= int32(1)<<(uint(am)%32) {
		z = A
		goto b
	}
	an = am & 31
	cZ = int32(*(*int8)(unsafe.Add(a, uint32(b)+4)))
	if -1 < cZ {
		goto H
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)))
	if ao < 1 {
		H = 0
		goto I
	}
	ba = 0
	ap = ba
	h = g
	t = ba
J:
	c0 = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if c0 != 0 {
		goto K
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(h+18))))
	if c1&255 == 5 {
		ar = t
		goto L
	}
K:
	if ap == t {
		goto M
	}
	eh = *(*int64)(unsafe.Add(a, uint32(h)))
	ei = *(*int64)(unsafe.Add(a, uint32(h)+8))
	aq = g + t*20
	c2 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(aq)+16)) = c2
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = ei
	*(*int64)(unsafe.Add(a, uint32(aq))) = eh
M:
	bb = t + 1
	if bb < t {
		goto N
	}
	bc = bb
O:
	ar = bc
L:
	bd = ap + 1
	if ao != bd {
		ap = bd
		h = h + 20
		t = ar
		goto J
	}
	H = ar
I:
	be = (ao - H) * 20
	if be == 0 {
		goto P
	}
	base.MemoryFill(m, g+H*20, int32(0), be)
P:
	*(*uint8)(unsafe.Add(a, uint32(g)+19)) = uint8(am)
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	bg = bf & 127
	if bf&8 != 0 {
		goto Q
	}
	j = base.F64_convert_i32_u(bg)
R:
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto l
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto l
	}
	bj = base.I32_trunc_sat_f64_s(j)
	bk = H
S:
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(bj)
	if bk<<2 <= int32(3)<<(uint(an)%32) {
		z = A
		goto b
	}
H:
	I = int32(2) << (uint(an) % 32)
	if I < 16 {
		as = 0
		goto m
	}
	if 32768 < uint32(I) {
		goto T
	}
	k = base.F64_convert_i32_u(I * 5)
U:
	if base.F64_gt(k, float64(-2.147483649e+09)) == 0 {
		goto n
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto n
	}
	as = base.I32_trunc_sat_f64_s(k)
m:
	at = int32(int64(as) + int64(int32(40)<<(uint(an)%32)))
	if uint32(at) < 8193 {
		goto V
	}
	c4 = m.G0
	u = c4 - 32
	m.G0 = u
	J = at
o:
	c5 = *(*int32)(unsafe.Add(a, _consts[51]))
	if c5 != 0 {
		goto W
	}
	Fn3700(m)
	a = m.M
	goto o
w:
	aT = ae
	goto x
d:
	aW = 2147483647
	if uint32(E) < uint32(aW) {
		goto X
	}
	d = aW
Y:
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if aX == 0 {
		goto Z
	}
	aY = f + A
	aZ = 8
	a0 = f + d
	a1 = 0
	F = a1
	G = a1
aa:
	a2 = G & -8
	d3 = *(*float64)(unsafe.Add(a, uint32(aY+aZ+a2+F)))
	*(*float64)(unsafe.Add(a, uint32(a0+aZ+a2+F))) = d3
	a3 = F & -64
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(aY+a3+G))))
	*(*uint8)(unsafe.Add(a, uint32(a0+a3+G))) = uint8(cT)
	a4 = F + 8
	if aX<<3 != a4 {
		F = a4
		G = G + 1
		goto aa
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(B)
	if c == 0 {
		i = d
		goto a
	}
	cU = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[51]))
	if a5 == cU {
		i = d
		goto a
	}
	a6 = int32(uint32(c) >> 4)
	if uint32(c) < uint32(a5) {
		goto ab
	}
	cV = *(*int32)(unsafe.Add(a, _consts[53]))
	a7 = int32(uint32(c) >> 5)
	a8 = cV + a7&134217472 + a7&224
	ef = *(*int64)(unsafe.Add(a, uint32(a8)))
	eg = *(*int64)(unsafe.Add(a, uint32(a8)+16))
	if ef&(int64(1)<<(uint(base.I64_extend_i32_u(a6))%64))&(eg^-1) == 0 {
		goto ac
	}
ab:
	cW = *(*int32)(unsafe.Add(a, _consts[54]))
	cX = 1
	*(*uint8)(unsafe.Add(a, uint32(cW+int32(uint32(c)>>9)))) = uint8(cX)
ac:
	cY = *(*int32)(unsafe.Add(a, _consts[19]))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(cY+a6))))
	if a9 == 7 {
		i = d
		goto a
	}
	if a9 != 246 {
		bH = d
		goto k
	}
	z = d
	goto b
D:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(P+7)>>3))+uint32(_consts[55]))))
	R = int32(*(*uint16)(unsafe.Add(a, uint32(aV<<1)+uint32(_consts[16]))))
	ai = aV * 12
	q = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[17])))
	cB = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[18])))
	if uint32(cB) <= uint32(q) {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[17]))) = q + R
	cC = 0
	cD = *(*int32)(unsafe.Add(a, _consts[19]))
	cE = 254
	*(*uint8)(unsafe.Add(a, uint32(cD+int32(uint32(q)>>4)))) = uint8(cE)
	if R == cC {
		E = q
		goto d
	}
	base.MemoryFill(m, f+q, int32(0), R)
	E = q
	goto d
z:
	B = (n + 7) & 2147483640
	goto A
B:
	P = B<<3 + 8
	goto C
ae:
	E = ah
	goto d
af:
	cx = 0
	cy = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(o+16))) = cy
	*(*int32)(unsafe.Add(a, uint32(o))) = C
	d9 = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = int64(uint64(d9) >> 20)
	cz = *(*int32)(unsafe.Add(a, _consts[58]))
	cA = Fn3670(m, cz, 33562026, o)
	a = m.M
	Fn2090(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.G0 = o + 32
	goto ae
ag:
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[17]))) = p + Q
	ct = *(*int32)(unsafe.Add(a, _consts[19]))
	cu = -2
	*(*uint8)(unsafe.Add(a, uint32(ct+int32(uint32(p)>>4)))) = uint8(cu)
	if Q == 0 {
		ah = p
		goto f
	}
	cv = 0
	cw = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, cw+p, cv, Q)
	ah = p
	goto f
E:
	cp = 0
	d5 = *(*int64)(unsafe.Add(a, _consts[59]))
	d6 = *(*int64)(unsafe.Add(a, _consts[60]))
	bJ = d5 + d6
	aH = int64(*(*uint32)(unsafe.Add(a, _consts[61])))
	d7 = *(*int64)(unsafe.Add(a, _consts[62]))
	if d7 < 51 {
		aJ = aH
		goto ah
	}
	d8 = *(*int64)(unsafe.Add(a, _consts[63]))
	bK = d8 << 1
	bL = 134217728
	if bK < bL {
		goto ai
	}
	aI = bL
aj:
	if aH < aI {
		goto ak
	}
	bM = aH
al:
	aJ = bM
ah:
	bN = 134217728
	bO = int64(*(*uint32)(unsafe.Add(a, _consts[56])))
	if uint64(bO) < uint64(bN) {
		goto am
	}
	aa = 0
an:
	bP = 1048576
	if uint64(bP) < uint64(aa) {
		goto ao
	}
	bQ = bP
ap:
	if uint64(aa) < uint64(aJ) {
		goto aq
	}
	bR = aJ
ar:
	if bJ < bR {
		goto as
	}
	*(*int64)(unsafe.Add(a, _consts[59])) = 0
	Fn3719(m, bJ)
	a = m.M
as:
	if uint32(C) < 8193 {
		goto at
	}
	cq = Fn3720(m, C, 0)
	a = m.M
	ah = cq
	goto f
ai:
	aI = bK
	goto aj
ak:
	bM = aI
	goto al
am:
	aa = int64(uint64(bN-bO) >> 2)
	goto an
ao:
	bQ = aa
	goto ap
aq:
	bR = bQ
	goto ar
at:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(C+7)>>3))+uint32(_consts[55]))))
	cr = Fn3718(m, af)
	a = m.M
	if cr == 0 {
		goto af
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(af<<1)+uint32(_consts[16]))))
	ag = af * 12
	p = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[17])))
	cs = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[18])))
	if uint32(cs) <= uint32(p) {
		C = Q
		goto j
	}
	goto ag
ad:
	cF = m.G0
	r = cF - 32
	m.G0 = r
	D = R
p:
	cG = *(*int32)(unsafe.Add(a, _consts[51]))
	if cG != 0 {
		goto au
	}
	Fn3700(m)
	a = m.M
	goto p
av:
	E = al
	goto d
aw:
	cP = 0
	cQ = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(r+16))) = cQ
	*(*int32)(unsafe.Add(a, uint32(r))) = D
	ee = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = int64(uint64(ee) >> 20)
	cR = *(*int32)(unsafe.Add(a, _consts[58]))
	cS = Fn3670(m, cR, 33562026, r)
	a = m.M
	Fn2090(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	m.G0 = r + 32
	goto av
ax:
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[17]))) = s + S
	cL = *(*int32)(unsafe.Add(a, _consts[19]))
	cM = -2
	*(*uint8)(unsafe.Add(a, uint32(cL+int32(uint32(s)>>4)))) = uint8(cM)
	if S == 0 {
		al = s
		goto g
	}
	cN = 0
	cO = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, cO+s, cN, S)
	al = s
	goto g
au:
	cH = 0
	ea = *(*int64)(unsafe.Add(a, _consts[59]))
	eb = *(*int64)(unsafe.Add(a, _consts[60]))
	bS = ea + eb
	aK = int64(*(*uint32)(unsafe.Add(a, _consts[61])))
	ec = *(*int64)(unsafe.Add(a, _consts[62]))
	if ec < 51 {
		aM = aK
		goto ay
	}
	ed = *(*int64)(unsafe.Add(a, _consts[63]))
	bT = ed << 1
	bU = 134217728
	if bT < bU {
		goto az
	}
	aL = bU
aA:
	if aK < aL {
		goto aB
	}
	bV = aK
aC:
	aM = bV
ay:
	bW = 134217728
	bX = int64(*(*uint32)(unsafe.Add(a, _consts[56])))
	if uint64(bX) < uint64(bW) {
		goto aD
	}
	ab = 0
aE:
	bY = 1048576
	if uint64(bY) < uint64(ab) {
		goto aF
	}
	bZ = bY
aG:
	if uint64(ab) < uint64(aM) {
		goto aH
	}
	b0 = aM
aI:
	if bS < b0 {
		goto aJ
	}
	*(*int64)(unsafe.Add(a, _consts[59])) = 0
	Fn3719(m, bS)
	a = m.M
aJ:
	if uint32(D) < 8193 {
		goto aK
	}
	cI = Fn3720(m, D, 0)
	a = m.M
	al = cI
	goto g
az:
	aL = bT
	goto aA
aB:
	bV = aL
	goto aC
aD:
	ab = int64(uint64(bW-bX) >> 2)
	goto aE
aF:
	bZ = ab
	goto aG
aH:
	b0 = bZ
	goto aI
aK:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(D+7)>>3))+uint32(_consts[55]))))
	cJ = Fn3718(m, aj)
	a = m.M
	if cJ == 0 {
		goto aw
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(aj<<1)+uint32(_consts[16]))))
	ak = aj * 12
	s = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[17])))
	cK = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[18])))
	if uint32(cK) <= uint32(s) {
		D = S
		goto p
	}
	goto ax
X:
	d = E
	goto Y
N:
	bc = 2147483647
	goto O
l:
	if base.F64_lt(j, float64(0)) != 0 {
		goto aL
	}
	bh = 2147483647
aM:
	if base.F64_ne(j, j) != 0 {
		goto aN
	}
	bi = bh
aO:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)))
	bj = bi
	bk = c3
	goto S
Q:
	j = base.F64_convert_i32_u(bg | 32)
	goto R
aL:
	bh = -2147483648
	goto aM
aN:
	bi = 0
	goto aO
n:
	if base.F64_lt(k, float64(0)) != 0 {
		goto aP
	}
	bl = 2147483647
aQ:
	if base.F64_ne(k, k) != 0 {
		goto aR
	}
	bm = bl
aS:
	as = bm
	goto m
T:
	k = base.F64_convert_i32_s(I * 10)
	goto U
aP:
	bl = -2147483648
	goto aQ
aR:
	bm = 0
	goto aS
e:
	bo = 2147483647
	if uint32(L) < uint32(bo) {
		goto aT
	}
	e = bo
aU:
	bp = f + e
	dA = *(*int32)(unsafe.Add(a, uint32(b)))
	bq = dA * 20
	if bq == 0 {
		goto aV
	}
	base.MemoryCopy(m, bp, g, bq)
aV:
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(g)+19)))
	dC = dB + 1
	*(*uint8)(unsafe.Add(a, uint32(bp)+19)) = uint8(dC)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	if I < 16 {
		goto aW
	}
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	dE = dD | 8
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(dE)
	et = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l))) = et
	eu = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = eu
	br = 16
	bs = l + br
	dF = 0
	bt = *(*int32)(unsafe.Add(a, _consts[1]))
	d4 = *(*float64)(unsafe.Add(a, uint32(l)))
	W = bt + base.I32_trunc_sat_f64_u(d4)
	dG = *(*int32)(unsafe.Add(a, uint32(W)+12))
	aB = bt + dG
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+19)))
	X = aC & 31
	bu = *(*int32)(unsafe.Add(a, uint32(W)))
	bv = int32(1) << (uint(aC) % 32)
	if bv < br {
		Y = dF
		goto q
	}
	if 15 < uint32(X) {
		goto aX
	}
	O = base.F64_convert_i32_u(int32(5) << (uint(X) % 32))
aY:
	if base.F64_gt(O, float64(-2.147483649e+09)) == 0 {
		goto r
	}
	if base.F64_lt(O, float64(2.147483648e+09)) == 0 {
		goto r
	}
	Y = base.I32_trunc_sat_f64_s(O)
q:
	aD = int32(int64(aB) + int64(int32(20)<<(uint(aC)%32)))
	if Y == 0 {
		goto aZ
	}
	base.MemoryFill(m, aD, int32(0), Y)
aZ:
	if bu < 1 {
		goto a0
	}
	Z = 0
a1:
	dI = *(*int32)(unsafe.Add(a, uint32(aB+Z*20)))
	bw = dI
a2:
	N = bw & int32(int64(int32(2)<<(uint(X)%32))+int64(int32(-1)))
	if bv < 32769 {
		goto a3
	}
	bx = 2
	by = aD + int32(uint32(N)>>(uint(bx)%32))*20 + N<<(uint(bx)%32)&12
	dJ = *(*int32)(unsafe.Add(a, uint32(by)))
	if dJ != 0 {
		goto s
	}
	bz = Z + 1
	*(*int32)(unsafe.Add(a, uint32(by))) = bz
	aE = bz
a4:
	if aE != bu {
		Z = aE
		goto a1
	}
a0:
	cj = 0
	*(*int64)(unsafe.Add(a, uint32(bs))) = cj
	*(*int64)(unsafe.Add(a, uint32(bs)+8)) = cj
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(W)+4)))
	dM = dL & 223
	*(*uint8)(unsafe.Add(a, uint32(W)+4)) = uint8(dM)
aW:
	if c == 0 {
		i = e
		goto a
	}
	dN = 0
	bC = *(*int32)(unsafe.Add(a, _consts[51]))
	if bC == dN {
		i = e
		goto a
	}
	bD = int32(uint32(c) >> 4)
	if uint32(c) < uint32(bC) {
		goto a5
	}
	dO = *(*int32)(unsafe.Add(a, _consts[53]))
	bE = int32(uint32(c) >> 5)
	bF = dO + bE&134217472 + bE&224
	ev = *(*int64)(unsafe.Add(a, uint32(bF)))
	ew = *(*int64)(unsafe.Add(a, uint32(bF)+16))
	if ev&(int64(1)<<(uint(base.I64_extend_i32_u(bD))%64))&(ew^-1) == 0 {
		goto a6
	}
a5:
	dP = *(*int32)(unsafe.Add(a, _consts[54]))
	dQ = 1
	*(*uint8)(unsafe.Add(a, uint32(dP+int32(uint32(c)>>9)))) = uint8(dQ)
a6:
	dR = *(*int32)(unsafe.Add(a, _consts[19]))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(dR+bD))))
	if bG == 7 {
		i = e
		goto a
	}
	if bG == 246 {
		z = e
		goto b
	}
	bH = e
	goto k
V:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(at+7)>>3))+uint32(_consts[55]))))
	U = int32(*(*uint16)(unsafe.Add(a, uint32(bn<<1)+uint32(_consts[16]))))
	ax = bn * 12
	w = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[17])))
	di = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[18])))
	if uint32(di) <= uint32(w) {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[17]))) = w + U
	dj = 0
	dk = *(*int32)(unsafe.Add(a, _consts[19]))
	dl = 254
	*(*uint8)(unsafe.Add(a, uint32(dk+int32(uint32(w)>>4)))) = uint8(dl)
	if U == dj {
		L = w
		goto e
	}
	base.MemoryFill(m, f+w, int32(0), U)
	L = w
	goto e
a8:
	L = aw
	goto e
a9:
	de = 0
	df = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(u+16))) = df
	*(*int32)(unsafe.Add(a, uint32(u))) = J
	en = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = int64(uint64(en) >> 20)
	dg = *(*int32)(unsafe.Add(a, _consts[58]))
	dh = Fn3670(m, dg, 33562026, u)
	a = m.M
	Fn2090(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.G0 = u + 32
	goto a8
ba:
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[17]))) = v + T
	da = *(*int32)(unsafe.Add(a, _consts[19]))
	db = -2
	*(*uint8)(unsafe.Add(a, uint32(da+int32(uint32(v)>>4)))) = uint8(db)
	if T == 0 {
		aw = v
		goto h
	}
	dc = 0
	dd = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, dd+v, dc, T)
	aw = v
	goto h
W:
	c6 = 0
	ej = *(*int64)(unsafe.Add(a, _consts[59]))
	ek = *(*int64)(unsafe.Add(a, _consts[60]))
	b1 = ej + ek
	aN = int64(*(*uint32)(unsafe.Add(a, _consts[61])))
	el = *(*int64)(unsafe.Add(a, _consts[62]))
	if el < 51 {
		aP = aN
		goto bb
	}
	em = *(*int64)(unsafe.Add(a, _consts[63]))
	b2 = em << 1
	b3 = 134217728
	if b2 < b3 {
		goto bc
	}
	aO = b3
bd:
	if aN < aO {
		goto be
	}
	b4 = aN
bf:
	aP = b4
bb:
	b5 = 134217728
	b6 = int64(*(*uint32)(unsafe.Add(a, _consts[56])))
	if uint64(b6) < uint64(b5) {
		goto bg
	}
	ac = 0
bh:
	b7 = 1048576
	if uint64(b7) < uint64(ac) {
		goto bi
	}
	b8 = b7
bj:
	if uint64(ac) < uint64(aP) {
		goto bk
	}
	b9 = aP
bl:
	if b1 < b9 {
		goto bm
	}
	*(*int64)(unsafe.Add(a, _consts[59])) = 0
	Fn3719(m, b1)
	a = m.M
bm:
	if uint32(J) < 8193 {
		goto bn
	}
	c7 = Fn3720(m, J, 0)
	a = m.M
	aw = c7
	goto h
bc:
	aO = b2
	goto bd
be:
	b4 = aO
	goto bf
bg:
	ac = int64(uint64(b5-b6) >> 2)
	goto bh
bi:
	b8 = ac
	goto bj
bk:
	b9 = b8
	goto bl
bn:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(J+7)>>3))+uint32(_consts[55]))))
	c8 = Fn3718(m, au)
	a = m.M
	if c8 == 0 {
		goto a9
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(au<<1)+uint32(_consts[16]))))
	av = au * 12
	v = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[17])))
	c9 = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[18])))
	if uint32(c9) <= uint32(v) {
		J = T
		goto o
	}
	goto ba
a7:
	dm = m.G0
	x = dm - 32
	m.G0 = x
	K = U
t:
	dn = *(*int32)(unsafe.Add(a, _consts[51]))
	if dn != 0 {
		goto bo
	}
	Fn3700(m)
	a = m.M
	goto t
bp:
	L = aA
	goto e
bq:
	dw = 0
	dx = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(x+16))) = dx
	*(*int32)(unsafe.Add(a, uint32(x))) = K
	es = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = int64(uint64(es) >> 20)
	dy = *(*int32)(unsafe.Add(a, _consts[58]))
	dz = Fn3670(m, dy, 33562026, x)
	a = m.M
	Fn2090(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.G0 = x + 32
	goto bp
br:
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[17]))) = y + V
	ds = *(*int32)(unsafe.Add(a, _consts[19]))
	dt = -2
	*(*uint8)(unsafe.Add(a, uint32(ds+int32(uint32(y)>>4)))) = uint8(dt)
	if V == 0 {
		aA = y
		goto i
	}
	du = 0
	dv = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, dv+y, du, V)
	aA = y
	goto i
bo:
	do = 0
	eo = *(*int64)(unsafe.Add(a, _consts[59]))
	ep = *(*int64)(unsafe.Add(a, _consts[60]))
	ca = eo + ep
	aQ = int64(*(*uint32)(unsafe.Add(a, _consts[61])))
	eq = *(*int64)(unsafe.Add(a, _consts[62]))
	if eq < 51 {
		aS = aQ
		goto bs
	}
	er = *(*int64)(unsafe.Add(a, _consts[63]))
	cb = er << 1
	cc = 134217728
	if cb < cc {
		goto bt
	}
	aR = cc
bu:
	if aQ < aR {
		goto bv
	}
	cd = aQ
bw:
	aS = cd
bs:
	ce = 134217728
	cf = int64(*(*uint32)(unsafe.Add(a, _consts[56])))
	if uint64(cf) < uint64(ce) {
		goto bx
	}
	ad = 0
by:
	cg = 1048576
	if uint64(cg) < uint64(ad) {
		goto bz
	}
	ch = cg
bA:
	if uint64(ad) < uint64(aS) {
		goto bB
	}
	ci = aS
bC:
	if ca < ci {
		goto bD
	}
	*(*int64)(unsafe.Add(a, _consts[59])) = 0
	Fn3719(m, ca)
	a = m.M
bD:
	if uint32(K) < 8193 {
		goto bE
	}
	dp = Fn3720(m, K, 0)
	a = m.M
	aA = dp
	goto i
bt:
	aR = cb
	goto bu
bv:
	cd = aR
	goto bw
bx:
	ad = int64(uint64(ce-cf) >> 2)
	goto by
bz:
	ch = ad
	goto bA
bB:
	ci = ch
	goto bC
bE:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(K+7)>>3))+uint32(_consts[55]))))
	dq = Fn3718(m, ay)
	a = m.M
	if dq == 0 {
		goto bq
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(ay<<1)+uint32(_consts[16]))))
	az = ay * 12
	y = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[17])))
	dr = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[18])))
	if uint32(dr) <= uint32(y) {
		K = V
		goto t
	}
	goto br
aT:
	e = L
	goto aU
r:
	dH = Fn3685(m, O)
	a = m.M
	Y = dH
	goto q
aX:
	O = base.F64_convert_i32_s(int32(10) << (uint(X) % 32))
	goto aY
bF:
	bB = Z + 1
	*(*uint16)(unsafe.Add(a, uint32(bA))) = uint16(bB)
	aE = bB
	goto a4
s:
	bw = N + 1
	goto a2
a3:
	bA = aD + N>>3*20 + N<<1&14
	dK = int32(*(*uint16)(unsafe.Add(a, uint32(bA))))
	if dK == 0 {
		goto bF
	}
	goto s
u:
	d1 = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*uint8)(unsafe.Add(a, uint32(d1+int32(uint32(c)>>4)))) = uint8(dS)
	goto c
G:
	if c&8191 != 0 {
		goto c
	}
	goto u
F:
	dV = 0
	dW = *(*int32)(unsafe.Add(a, _consts[64]))
	aG = dW + aF*12
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+2)))
	if dX&8 == dV {
		bI = aF
		goto bG
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	bI = dY
bG:
	dZ = int32(*(*uint16)(unsafe.Add(a, uint32(aG))))
	d0 = base.I32_rem_u_s(c-bI<<13, dZ)
	if d0 == 0 {
		goto u
	}
	goto c
	goto c
}
func Fn1629(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aC, b, c, aD, j, L, N, x, k, aE, aF, aG, l, h, aH, aI int32
	var aJ, O, P, y, n, aK, aL, aM, o, i, aN, aO, aP, Q, R, S int32
	var z, p, aQ, aR, aS, f, e, q, T, A, U, V, r, B, aT, W int32
	var X, Y, Z, C, aa, D, aU, E, ab, F, ac, ad, ae, s, G, aV int32
	var af, ag, ah, ai, aj, H, ak, aW, I, al, J, am, aX, aY int32
	var g, aZ, a0, a1, a2, t, an, a3, a4, a5, u, ao, a6, a7, a8 int64
	var v, ap, aq, ar, as, at, a9, au, av, aw, d, ax, ay, az, aA, K float64
	var w, ba, aB float64
	_, _ = aW, aY
	aC = m.G0
	b = aC - 224
	m.G0 = b
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = g
	v = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	aD = 1
	j = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	L = 195
	N = int32(*(*uint16)(unsafe.Add(a, uint32(j<<(uint(aD)%32))+uint32(_consts[16]))))
	x = j * 12
	k = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[17])))
	aE = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[18])))
	if uint32(aE) <= uint32(k) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[17]))) = k + N
	aF = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*uint8)(unsafe.Add(a, uint32(aF+int32(uint32(k)>>4)))) = uint8(L)
	l = k
d:
	h = c + l
	*(*int32)(unsafe.Add(a, uint32(h))) = 3
	ap = base.F64_add(base.F64_floor(base.F64_div(v, float64(8.64e+07))), float64(4))
	aq = float64(7)
	ar = base.F64_add(base.F64_mul(base.F64_sub(ap, base.F64_mul(base.F64_floor(base.F64_div(ap, aq)), aq)), float64(3)), float64(46328))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(ar))+4)))
	*(*uint8)(unsafe.Add(a, uint32(h)+4)) = uint8(aH)
	as = float64(1)
	at = base.F64_add(ar, as)
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(at))+4)))
	*(*uint8)(unsafe.Add(a, uint32(h+5))) = uint8(aI)
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(base.F64_add(at, as)))+4)))
	*(*uint8)(unsafe.Add(a, uint32(h+6))) = uint8(aJ)
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a0
	Fn2234(m, b+208, b+112)
	a = m.M
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+208))
	O = 195
	P = int32(*(*uint16)(unsafe.Add(a, uint32(j<<1)+uint32(_consts[16]))))
	y = j * 12
	n = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[17])))
	aK = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[18])))
	if uint32(aK) <= uint32(n) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[17]))) = n + P
	aL = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*uint8)(unsafe.Add(a, uint32(aL+int32(uint32(n)>>4)))) = uint8(O)
	o = n
f:
	i = c + o
	*(*int32)(unsafe.Add(a, uint32(i))) = 3
	au = base.F64_add(base.F64_mul(a9, float64(3)), float64(46360))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(au))+4)))
	*(*uint8)(unsafe.Add(a, uint32(i)+4)) = uint8(aN)
	av = float64(1)
	aw = base.F64_add(au, av)
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(aw))+4)))
	*(*uint8)(unsafe.Add(a, uint32(i+5))) = uint8(aO)
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(base.F64_add(aw, av)))+4)))
	*(*uint8)(unsafe.Add(a, uint32(i+6))) = uint8(aP)
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a2
	Fn2231(m, b+208, b+96)
	a = m.M
	d = base.F64_add(base.F64_floor(base.F64_div(v, float64(3.1556952e+10))), float64(1970))
	ax = base.F64_mul(base.F64_add(base.F64_floor(base.F64_div(base.F64_add(d, float64(-1601)), float64(400))), base.F64_sub(base.F64_add(base.F64_mul(base.F64_add(d, float64(-1970)), float64(365)), base.F64_floor(base.F64_mul(base.F64_add(d, float64(-1969)), float64(0.25)))), base.F64_floor(base.F64_div(base.F64_add(d, float64(-1901)), float64(100))))), float64(8.64e+07))
	if base.F64_gt(ax, v) == 0 {
		goto g
	}
	w = base.F64_add(d, float64(-1))
a:
	ba = *(*float64)(unsafe.Add(a, uint32(b)+208))
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	R = 195
	S = int32(*(*uint16)(unsafe.Add(a, uint32(Q<<1)+uint32(_consts[16]))))
	z = Q * 12
	p = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[17])))
	aQ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[18])))
	if uint32(aQ) <= uint32(p) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[17]))) = p + S
	aR = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*uint8)(unsafe.Add(a, uint32(aR+int32(uint32(p)>>4)))) = uint8(R)
	f = p
i:
	e = c + f
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 195
	aB = base.F64_convert_i32_u(f)
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = aB
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	if q < 1 {
		goto j
	}
	T = 2147483647
	if uint32(l) < uint32(T) {
		goto k
	}
	A = T
l:
	U = 2147483647
	if uint32(f) < uint32(U) {
		goto m
	}
	V = U
n:
	r = V
	B = A
o:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(c+4+B))))
	*(*uint8)(unsafe.Add(a, uint32(c+r)+4)) = uint8(aT)
	W = r + 1
	if W < r {
		goto p
	}
	X = W
q:
	Y = B + 1
	if Y < q+A {
		r = X
		B = Y
		goto o
	}
j:
	Z = 0
	if Z < q {
		goto r
	}
	C = Z
s:
	aa = 1
	D = C + aa
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	aU = 32
	*(*uint8)(unsafe.Add(a, uint32(e+C)+4)) = uint8(aU)
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	if E < aa {
		goto t
	}
	ab = 2147483647
	if uint32(o) < uint32(ab) {
		goto u
	}
	F = ab
v:
	ac = D + f
	ad = 2147483647
	if uint32(ac) < uint32(ad) {
		goto w
	}
	ae = ad
x:
	s = ae
	G = F
y:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(c+4+G))))
	*(*uint8)(unsafe.Add(a, uint32(c+s)+4)) = uint8(aV)
	af = s + 1
	if af < s {
		goto z
	}
	ag = af
A:
	ah = G + 1
	if ah < E+F {
		s = ag
		G = ah
		goto y
	}
t:
	ai = E + D
	aj = 0
	if aj < ai {
		goto B
	}
	H = aj
C:
	*(*int32)(unsafe.Add(a, uint32(e))) = H + 1
	ak = 32
	*(*uint8)(unsafe.Add(a, uint32(e+H)+4)) = uint8(ak)
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = ba
	t = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = t
	an = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a5
	aW = Fn1681(m, b+80, b+64, b+48)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*uint8)(unsafe.Add(a, uint32(e+I)+4)) = uint8(ak)
	al = -1
	if al < I {
		goto D
	}
	J = al
E:
	am = J + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = am
	if base.F64_lt(w, float64(0)) == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = J + 2
	aX = 45
	*(*uint8)(unsafe.Add(a, uint32(e+am)+4)) = uint8(aX)
F:
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_abs(w)
	u = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = u
	ao = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = u
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(b))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a8
	aY = Fn1681(m, b+32, b+16, b)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = aB
	m.G0 = b + 224
	return
c:
	aG = Fn3698(m, N, L)
	a = m.M
	l = aG
	goto d
e:
	aM = Fn3698(m, P, O)
	a = m.M
	o = aM
	goto f
g:
	ay = float64(366)
	az = float64(400)
	if base.F64_eq(base.F64_sub(d, base.F64_mul(base.F64_floor(base.F64_div(d, az)), az)), float64(0)) != 0 {
		K = ay
		goto b
	}
	aA = float64(100)
	if base.F64_eq(base.F64_sub(d, base.F64_mul(base.F64_floor(base.F64_div(d, aA)), aA)), float64(0)) != 0 {
		goto G
	}
	if base.F64_eq(base.F64_add(d, base.F64_mul(base.F64_floor(base.F64_mul(d, float64(0.25))), float64(-4))), float64(0)) != 0 {
		K = ay
		goto b
	}
G:
	K = float64(365)
b:
	if base.F64_le(base.F64_add(base.F64_mul(K, float64(8.64e+07)), ax), v) == 0 {
		w = d
		goto a
	}
	w = base.F64_add(d, float64(1))
	goto a
h:
	aS = Fn3698(m, S, R)
	a = m.M
	f = aS
	goto i
k:
	A = l
	goto l
m:
	V = f
	goto n
p:
	X = 2147483647
	goto q
r:
	C = q
	goto s
u:
	F = o
	goto v
w:
	ae = ac
	goto x
z:
	ag = 2147483647
	goto A
B:
	H = ai
	goto C
D:
	J = I
	goto E
}
func Fn1652(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, n, ae, af, ag, ah, o, ai, aj, ak, al, p, am, an, ao, ap int64
	var aq, ar, as, at, au, av, A, f, aw, ax int64
	var ay, b, q, az, aA, B, aB, aC, C, D, aD, aE, E, aF, aG, aH int32
	var aI, aJ, aK int32
	var r, aL, aM, F, G, H, s, aN, aO, I, J, K, t, aP, aQ, L float64
	var N, O, P, aR, aS, c, u, Q, R, g, aT, aU, d, v, S, T float64
	var h, aV, aW, e, w, U, V, k, W, X, l, Y, x, Z, i, aa float64
	var ab, ac, y, ad, aX, z float64
	j = 0
	ay = m.G0
	b = ay - 256
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = j
	q = 1
	n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if base.I32_wrap_i64(n) != q {
		B = q
		goto f
	}
	r = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = n
	if n != 1 {
		goto g
	}
	F = r
	G = r
h:
	H = base.F64_sub(G, F)
	B = base.F64_ne(H, H)
f:
	o = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(o) != 1 {
		C = q
		goto i
	}
	s = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = o
	if o != 1 {
		goto j
	}
	I = s
	J = s
k:
	K = base.F64_sub(J, I)
	C = base.F64_ne(K, K)
i:
	D = 1
	p = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if base.I32_wrap_i64(p) != D {
		E = D
		goto l
	}
	t = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = p
	if p != 1 {
		goto m
	}
	L = t
	N = t
n:
	O = base.F64_sub(N, L)
	E = base.F64_ne(O, O)
l:
	P = math.Float64frombits(uint64(0x7ff8000000000000))
	if C|B|E != 0 {
		z = P
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aF != 1 {
		goto o
	}
	aR = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = aR
p:
	u = float64(0)
	if base.F64_gt(c, u)|base.F64_lt(c, u) != 1 {
		g = u
		goto b
	}
	if base.F64_ne(base.F64_abs(c), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto q
	}
	g = c
b:
	aH = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aH != 1 {
		goto r
	}
	aT = *(*float64)(unsafe.Add(a, uint32(l2)))
	d = aT
s:
	v = float64(0)
	if base.F64_gt(d, v)|base.F64_lt(d, v) != 1 {
		h = v
		goto c
	}
	if base.F64_ne(base.F64_abs(d), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto t
	}
	h = d
c:
	aJ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aJ != 1 {
		goto u
	}
	aV = *(*float64)(unsafe.Add(a, uint32(l3)))
	e = aV
v:
	w = float64(0)
	if base.F64_gt(e, w)|base.F64_lt(e, w) != 1 {
		k = w
		goto d
	}
	if base.F64_ne(base.F64_abs(e), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto w
	}
	k = e
d:
	A = 1
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = A
	W = base.F64_div(h, float64(12))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = W
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = g
	X = base.F64_floor(W)
	l = base.F64_add(g, X)
	Y = base.F64_sub(l, l)
	if base.F64_ne(Y, Y) != 0 {
		z = P
		goto e
	}
	x = base.F64_add(h, base.F64_mul(X, float64(-12)))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = x
	if base.F64_gt(x, float64(1)) != 0 {
		goto x
	}
	Z = float64(10)
y:
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = Z
	f = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	aw = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = ax
	Fn3800(m, b+240, b+16, b)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	if base.F64_le(x, float64(1)) != 0 {
		goto z
	}
	i = l
A:
	if base.F64_ge(i, float64(0)) != 0 {
		goto B
	}
	aa = base.F64_add(i, float64(-399))
C:
	ab = float64(400)
	ac = base.F64_trunc(base.F64_div(aa, ab))
	y = base.F64_sub(i, base.F64_mul(ac, ab))
	ad = base.F64_mul(y, float64(0.25))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = ad
	aX = *(*float64)(unsafe.Add(a, uint32(b)+240))
	z = base.F64_add(base.F64_add(k, base.F64_add(base.F64_add(base.F64_mul(ac, float64(146097)), base.F64_add(base.F64_trunc(base.F64_div(base.F64_add(base.F64_mul(aX, float64(153)), float64(2)), float64(5))), base.F64_sub(base.F64_add(base.F64_mul(y, float64(365)), base.F64_trunc(ad)), base.F64_trunc(base.F64_div(y, float64(100)))))), float64(-719468))), float64(-1))
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = z
	m.G0 = b + 256
	return
g:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = af
	Fn1524(m, b+240, b+160)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ah
	aL = *(*float64)(unsafe.Add(a, uint32(b)+240))
	Fn1524(m, b+224, b+144)
	a = m.M
	aA = m.ExcPending
	if aA == 0 {
		aM = *(*float64)(unsafe.Add(a, uint32(b)+224))
		F = aM
		G = aL
		goto h
	}
a:
	return
j:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aj
	Fn1524(m, b+240, b+128)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = al
	aN = *(*float64)(unsafe.Add(a, uint32(b)+240))
	Fn1524(m, b+224, b+112)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aO = *(*float64)(unsafe.Add(a, uint32(b)+224))
	I = aO
	J = aN
	goto k
m:
	am = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = an
	Fn1524(m, b+240, b+96)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ap
	aP = *(*float64)(unsafe.Add(a, uint32(b)+240))
	Fn1524(m, b+224, b+80)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+224))
	L = aQ
	N = aP
	goto n
o:
	aq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ar
	Fn1515(m, b+240, b+64)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aS = *(*float64)(unsafe.Add(a, uint32(b)+240))
	c = aS
	goto p
q:
	Q = float64(0)
	R = base.F64_trunc(c)
	if base.F64_eq(R, Q) != 0 {
		g = Q
		goto b
	}
	g = R
	goto b
r:
	as = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = at
	Fn1515(m, b+240, b+48)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aU = *(*float64)(unsafe.Add(a, uint32(b)+240))
	d = aU
	goto s
t:
	S = float64(0)
	T = base.F64_trunc(d)
	if base.F64_eq(T, S) != 0 {
		h = S
		goto c
	}
	h = T
	goto c
u:
	au = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = av
	Fn1515(m, b+240, b+32)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aW = *(*float64)(unsafe.Add(a, uint32(b)+240))
	e = aW
	goto v
w:
	U = float64(0)
	V = base.F64_trunc(e)
	if base.F64_eq(V, U) != 0 {
		k = U
		goto d
	}
	k = V
	goto d
x:
	Z = float64(-2)
	goto y
z:
	i = base.F64_add(l, float64(-1))
	goto A
B:
	aa = i
	goto C
}
func Fn1684(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var cY, b, c, R, bq, br, cZ, bs, S, c0, T, U, bt, C, bu, bv int32
	var D, aw, c1, ax, ay, c2, bw, h, V, W, X, az, c3, bx, by, bz int32
	var c4, i, E, c5, c6, c7, aA, c8, Y, aB, j, c9, da, db, dc, dd int32
	var aC, de, df, dg, dh, bA, Z, aD, k, di, dj, dk, dl, dm, l, F int32
	var dn, do, dp, aE, dq, aa, aF, n, dr, ds, dt, du, dv, aG, dw, dx int32
	var dy, dz, G, bB, ab, ac, bC, bD, o, aH, bE, p, H, dA, dB, dC int32
	var bF, bG, ad, aI, aJ, d, aK, bH, bI, dD, q, I, dE, dF, dG, aL int32
	var dH, ae, aM, r, dI, dJ, dK, dL, dM, aN, dN, dO, dP, dQ, bJ, af int32
	var aO, s, dR, dS, dT, dU, dV, t, J, dW, dX, dY, aP, dZ, ag, aQ int32
	var u, d0, d1, d2, d3, d4, aR, d5, d6, d7, d8, K, bK, bL, g, aS int32
	var bM, bN, aT, bO, aU, ah, bP, ai, d9, bQ, ea, eb, ec, bR, aV, aW int32
	var aX, aY, bS, ed, bT, bU, e, v, bV, bW, bX, ee, w, L, ef, eg int32
	var eh, aZ, ei, aj, a0, x, ej, ek, el, em, en, a1, eo, ep, eq, er int32
	var bY, ak, a2, y, es, et, eu, ev, ew, z, N, ex, ey, ez, a3, eA int32
	var al, a4, A, eB, eC, eD, eE, eF, a5, eG, eH, eI, eJ, O, bZ, am int32
	var an, b0, b1, P, a6, b2, b3, eK, b4, a7 int32
	var eL, ao, eM, ap, f, eN, B, Q float64
	var eO, eP, eQ, eR, eS, b5, a8, eT, eU, b6, b7, a9, b8, ba, b9, ca int64
	var aq, cb, cc, cd, eV, eW, eX, ce, bb, eY, eZ, cf, cg, bc, ch, bd int64
	var ci, cj, ar, ck, cl, cm, e0, cn, e1, e2, e3, e4, e5, co, be, e6 int64
	var e7, cp, cq, bf, cr, bg, cs, ct, as, cu, cv, cw, e8, e9, fa, cx int64
	var bh, fb, fc, cy, cz, bi, cA, bj, cB, cC, at, cD, cE, cF, fd, fe int64
	var ff, cG, bk, fg, fh, cH, cI, bl, cJ, bm, cK, cL, au, cM, cN, cO int64
	var fi, fj, fk, cP, bn, fl, fm, cQ, cR, bo, cS, bp, cT, cU, av, cV int64
	var cW, cX, fn int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = c6, de, dh, do, dw, dz, dF, dN, dQ, dX, d5, d8, eg, eo, er, ey
	_, _ = eG, eJ
	cY = m.G0
	b = cY - 80
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	eL = *(*float64)(unsafe.Add(a, uint32(l1)))
	R = c + base.I32_trunc_sat_f64_u(eL)
	bq = *(*int32)(unsafe.Add(a, uint32(R)))
	if bq != -1 {
		h = bq
		goto z
	}
	eO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eP
	br = b + 32
	ao = float64(0)
	cZ = 0
	bs = *(*int32)(unsafe.Add(a, _consts[1]))
	eM = *(*float64)(unsafe.Add(a, uint32(br)))
	S = bs + base.I32_trunc_sat_f64_u(eM)
	c0 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+8))
	U = *(*int32)(unsafe.Add(a, uint32(bs+(c0-T)+-4)))
	if U < cZ {
		f = ao
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(S)))
	if -1 < bt {
		ay = bt
		goto o
	}
	eQ = *(*int64)(unsafe.Add(a, uint32(br)+8))
	C = base.I32_wrap_i64(eQ)
	if 83 <= C {
		goto A
	}
	D = 1
f:
	aw = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if -1 < aw {
		goto B
	}
	if U < T {
		f = ao
		goto a
	}
	ap = base.F64_floor(base.F64_div(base.F64_convert_i32_s(U-T), base.F64_convert_i32_u(D)))
	if base.F64_gt(ap, float64(-2.147483649e+09)) == 0 {
		goto p
	}
	if base.F64_lt(ap, float64(2.147483648e+09)) == 0 {
		goto p
	}
	ax = base.I32_trunc_sat_f64_s(ap)
C:
	if ax < 0 {
		f = ao
		goto a
	}
	ay = ax
o:
	f = base.F64_convert_i32_u(ay)
a:
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto q
	}
	bw = base.I32_trunc_sat_f64_s(f)
D:
	h = bw
z:
	V = c + l0
	W = *(*int32)(unsafe.Add(a, uint32(V)+8))
	X = *(*int32)(unsafe.Add(a, uint32(V)))
	az = X + h
	c3 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if az <= c3 {
		o = l0
		goto g
	}
	bx = az << 1
	by = bx << (uint(W) % 32)
	bz = int32(int64(by) + int64(int32(12)))
	if uint32(bz) < 8193 {
		goto E
	}
	c4 = m.G0
	i = c4 - 32
	m.G0 = i
	E = bz
r:
	c5 = *(*int32)(unsafe.Add(a, _consts[51]))
	if c5 != 0 {
		goto F
	}
	Fn3700(m)
	a = m.M
	goto r
A:
	if !(85 <= uint32(C)) {
		D = 2
		goto f
	}
	if !(87 <= uint32(C)) {
		D = 4
		goto f
	}
	if C == 90 {
		goto G
	}
	bu = 8
H:
	if C == 89 {
		goto I
	}
	bv = bu
J:
	D = bv
	goto f
G:
	bu = 4
	goto H
I:
	bv = 2
	goto J
p:
	c1 = Fn3685(m, ap)
	a = m.M
	ax = c1
	goto C
B:
	if aw*D+T <= U {
		ay = aw
		goto o
	}
	f = ao
	goto a
q:
	c2 = Fn3685(m, f)
	a = m.M
	bw = c2
	goto D
g:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aH != 195 {
		goto K
	}
	if W == 0 {
		goto L
	}
K:
	if h < 1 {
		a7 = o
		goto s
	}
	bE = c + 12
	p = o
	H = 0
M:
	if aH != 195 {
		goto N
	}
	dA = *(*int32)(unsafe.Add(a, uint32(R)))
	if dA <= H {
		Q = math.Float64frombits(uint64(0x7ff8000000000000))
		goto h
	}
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(R+H)+4)))
	B = base.F64_convert_i32_u(dB)
O:
	if base.F64_gt(B, float64(-2.147483649e+09)) == 0 {
		Q = B
		goto h
	}
	if base.F64_lt(B, float64(2.147483648e+09)) == 0 {
		Q = B
		goto h
	}
	ad = base.I32_trunc_sat_f64_s(B)
P:
	aI = c + p
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	d = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	if 256 <= ad {
		goto Q
	}
	e = aK
	v = p
b:
	if aJ <= d {
		goto R
	}
	P = v
t:
	a6 = c + P
	if e == 0 {
		goto S
	}
	*(*uint16)(unsafe.Add(a, uint32(a6+d<<1)+12)) = uint16(ad)
T:
	b2 = 1
	*(*int32)(unsafe.Add(a, uint32(a6))) = d + b2
	b3 = H + b2
	if b3 != h {
		p = P
		H = b3
		goto M
	}
	a7 = P
s:
	m.G0 = b + 80
	return a7
c:
	bB = 2147483647
	if uint32(G) < uint32(bB) {
		goto U
	}
	ab = bB
V:
	ac = c + ab
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(ac))) = X
	bC = X << (uint(W&31) % 32)
	if bC == 0 {
		o = ab
		goto g
	}
	bD = 12
	base.MemoryCopy(m, ac+bD, V+bD, bC)
	o = ab
	goto g
E:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(int32(int64(by)+int64(int32(19))))>>3))+uint32(_consts[55]))))
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(bA<<1)+uint32(_consts[16]))))
	aD = bA * 12
	k = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[17])))
	di = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[18])))
	if uint32(di) <= uint32(k) {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[17]))) = k + Z
	dj = 0
	dk = *(*int32)(unsafe.Add(a, _consts[19]))
	dl = 254
	*(*uint8)(unsafe.Add(a, uint32(dk+int32(uint32(k)>>4)))) = uint8(dl)
	if Z == dj {
		G = k
		goto c
	}
	base.MemoryFill(m, c+k, int32(0), Z)
	G = k
	goto c
X:
	G = aC
	goto c
Y:
	de = 0
	df = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(i+16))) = df
	*(*int32)(unsafe.Add(a, uint32(i))) = E
	eV = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = int64(uint64(eV) >> 20)
	dg = *(*int32)(unsafe.Add(a, _consts[58]))
	dh = Fn3670(m, dg, 33562026, i)
	a = m.M
	Fn2090(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.G0 = i + 32
	goto X
Z:
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[17]))) = j + Y
	da = *(*int32)(unsafe.Add(a, _consts[19]))
	db = -2
	*(*uint8)(unsafe.Add(a, uint32(da+int32(uint32(j)>>4)))) = uint8(db)
	if Y == 0 {
		aC = j
		goto i
	}
	dc = 0
	dd = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, dd+j, dc, Y)
	aC = j
	goto i
F:
	c6 = 0
	eR = *(*int64)(unsafe.Add(a, _consts[59]))
	eS = *(*int64)(unsafe.Add(a, _consts[60]))
	b5 = eR + eS
	a8 = int64(*(*uint32)(unsafe.Add(a, _consts[61])))
	eT = *(*int64)(unsafe.Add(a, _consts[62]))
	if eT < 51 {
		ba = a8
		goto aa
	}
	eU = *(*int64)(unsafe.Add(a, _consts[63]))
	b6 = eU << 1
	b7 = 134217728
	if b6 < b7 {
		goto ab
	}
	a9 = b7
ac:
	if a8 < a9 {
		goto ad
	}
	b8 = a8
ae:
	ba = b8
aa:
	b9 = 134217728
	ca = int64(*(*uint32)(unsafe.Add(a, _consts[56])))
	if uint64(ca) < uint64(b9) {
		goto af
	}
	aq = 0
ag:
	cb = 1048576
	if uint64(cb) < uint64(aq) {
		goto ah
	}
	cc = cb
ai:
	if uint64(aq) < uint64(ba) {
		goto aj
	}
	cd = ba
ak:
	if b5 < cd {
		goto al
	}
	*(*int64)(unsafe.Add(a, _consts[59])) = 0
	Fn3719(m, b5)
	a = m.M
al:
	if uint32(E) < 8193 {
		goto am
	}
	c7 = Fn3720(m, E, 0)
	a = m.M
	aC = c7
	goto i
ab:
	a9 = b6
	goto ac
ad:
	b8 = a9
	goto ae
af:
	aq = int64(uint64(b9-ca) >> 2)
	goto ag
ah:
	cc = aq
	goto ai
aj:
	cd = cc
	goto ak
am:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(E+7)>>3))+uint32(_consts[55]))))
	c8 = Fn3718(m, aA)
	a = m.M
	if c8 == 0 {
		goto Y
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(aA<<1)+uint32(_consts[16]))))
	aB = aA * 12
	j = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[17])))
	c9 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[18])))
	if uint32(c9) <= uint32(j) {
		E = Y
		goto r
	}
	goto Z
W:
	dm = m.G0
	l = dm - 32
	m.G0 = l
	F = Z
u:
	dn = *(*int32)(unsafe.Add(a, _consts[51]))
	if dn != 0 {
		goto an
	}
	Fn3700(m)
	a = m.M
	goto u
ao:
	G = aG
	goto c
ap:
	dw = 0
	dx = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(l+16))) = dx
	*(*int32)(unsafe.Add(a, uint32(l))) = F
	e0 = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = int64(uint64(e0) >> 20)
	dy = *(*int32)(unsafe.Add(a, _consts[58]))
	dz = Fn3670(m, dy, 33562026, l)
	a = m.M
	Fn2090(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.G0 = l + 32
	goto ao
aq:
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[17]))) = n + aa
	ds = *(*int32)(unsafe.Add(a, _consts[19]))
	dt = -2
	*(*uint8)(unsafe.Add(a, uint32(ds+int32(uint32(n)>>4)))) = uint8(dt)
	if aa == 0 {
		aG = n
		goto j
	}
	du = 0
	dv = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, dv+n, du, aa)
	aG = n
	goto j
an:
	do = 0
	eW = *(*int64)(unsafe.Add(a, _consts[59]))
	eX = *(*int64)(unsafe.Add(a, _consts[60]))
	ce = eW + eX
	bb = int64(*(*uint32)(unsafe.Add(a, _consts[61])))
	eY = *(*int64)(unsafe.Add(a, _consts[62]))
	if eY < 51 {
		bd = bb
		goto ar
	}
	eZ = *(*int64)(unsafe.Add(a, _consts[63]))
	cf = eZ << 1
	cg = 134217728
	if cf < cg {
		goto as
	}
	bc = cg
at:
	if bb < bc {
		goto au
	}
	ch = bb
av:
	bd = ch
ar:
	ci = 134217728
	cj = int64(*(*uint32)(unsafe.Add(a, _consts[56])))
	if uint64(cj) < uint64(ci) {
		goto aw
	}
	ar = 0
ax:
	ck = 1048576
	if uint64(ck) < uint64(ar) {
		goto ay
	}
	cl = ck
az:
	if uint64(ar) < uint64(bd) {
		goto aA
	}
	cm = bd
aB:
	if ce < cm {
		goto aC
	}
	*(*int64)(unsafe.Add(a, _consts[59])) = 0
	Fn3719(m, ce)
	a = m.M
aC:
	if uint32(F) < 8193 {
		goto aD
	}
	dp = Fn3720(m, F, 0)
	a = m.M
	aG = dp
	goto j
as:
	bc = cf
	goto at
au:
	ch = bc
	goto av
aw:
	ar = int64(uint64(ci-cj) >> 2)
	goto ax
ay:
	cl = ar
	goto az
aA:
	cm = cl
	goto aB
aD:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(F+7)>>3))+uint32(_consts[55]))))
	dq = Fn3718(m, aE)
	a = m.M
	if dq == 0 {
		goto ap
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(aE<<1)+uint32(_consts[16]))))
	aF = aE * 12
	n = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[17])))
	dr = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[18])))
	if uint32(dr) <= uint32(n) {
		F = aa
		goto u
	}
	goto aq
U:
	ab = G
	goto V
L:
	b4 = c + o
	if h == 0 {
		goto aE
	}
	base.MemoryCopy(m, b4+X+12, R+4, h)
aE:
	*(*int32)(unsafe.Add(a, uint32(b4))) = az
	a7 = o
	goto s
aF:
	Fn3696(m, 42, 50120)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if base.F64_lt(Q, float64(0)) != 0 {
		goto aH
	}
	bF = 2147483647
aI:
	if base.F64_ne(Q, Q) != 0 {
		goto aJ
	}
	bG = bF
aK:
	ad = bG
	goto P
N:
	if aH != 67 {
		goto aF
	}
	cn = 1
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cn
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = base.F64_convert_i32_u(H)
	e1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	e2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = e3
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e2
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e1
	Fn1655(m, b+64, b+16, b)
	a = m.M
	dC = m.ExcPending
	if dC == 0 {
		eN = *(*float64)(unsafe.Add(a, uint32(b)+64))
		B = eN
		goto O
	}
aG:
	return 0
aH:
	bF = -2147483648
	goto aI
aJ:
	bG = 0
	goto aK
Q:
	if aK != 0 {
		e = aK
		v = p
		goto b
	}
	bH = aJ << 1
	bI = bH + 12
	if uint32(bI) < 8193 {
		goto aL
	}
	dD = m.G0
	q = dD - 32
	m.G0 = q
	I = bI
v:
	dE = *(*int32)(unsafe.Add(a, _consts[51]))
	if dE != 0 {
		goto aM
	}
	Fn3700(m)
	a = m.M
	goto v
d:
	bK = 1
	bL = 2147483647
	if uint32(K) < uint32(bL) {
		goto aN
	}
	g = bL
aO:
	aS = c + g
	bM = 1
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = bM
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(aS))) = d
	if d < bM {
		e = bK
		v = g
		goto b
	}
	bN = d & 3
	if uint32(d) < 4 {
		aW = 0
		goto aP
	}
	aT = g
	bO = 0
	aU = p
aQ:
	ah = c + aT
	bP = 12
	ai = c + aU
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(ai+bP))))
	*(*uint16)(unsafe.Add(a, uint32(ah+bP))) = uint16(d9)
	bQ = 14
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(ai+13))))
	*(*uint16)(unsafe.Add(a, uint32(ah+bQ))) = uint16(ea)
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(ai+bQ))))
	*(*uint16)(unsafe.Add(a, uint32(ah+16))) = uint16(eb)
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(ai+15))))
	*(*uint16)(unsafe.Add(a, uint32(ah+18))) = uint16(ec)
	bR = 4
	aV = bO + bR
	if d&2147483644 != aV {
		aT = aT + 8
		bO = aV
		aU = aU + bR
		goto aQ
	}
	if bN == 0 {
		e = bK
		v = g
		goto b
	}
	aW = aV
aP:
	aX = bE + (p + aW)
	aY = bE + (g + aW<<1)
	bS = bN
aR:
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	*(*uint16)(unsafe.Add(a, uint32(aY))) = uint16(ed)
	bT = 1
	bU = bS + -1
	if bU != 0 {
		aX = aX + bT
		aY = aY + 2
		bS = bU
		goto aR
	}
	e = bT
	v = g
	goto b
aL:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bH+19)>>3))+uint32(_consts[55]))))
	af = int32(*(*uint16)(unsafe.Add(a, uint32(bJ<<1)+uint32(_consts[16]))))
	aO = bJ * 12
	s = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[17])))
	dR = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[18])))
	if uint32(dR) <= uint32(s) {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[17]))) = s + af
	dS = 0
	dT = *(*int32)(unsafe.Add(a, _consts[19]))
	dU = 254
	*(*uint8)(unsafe.Add(a, uint32(dT+int32(uint32(s)>>4)))) = uint8(dU)
	if af == dS {
		K = s
		goto d
	}
	base.MemoryFill(m, c+s, int32(0), af)
	K = s
	goto d
aT:
	K = aN
	goto d
aU:
	dN = 0
	dO = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(q+16))) = dO
	*(*int32)(unsafe.Add(a, uint32(q))) = I
	e8 = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = int64(uint64(e8) >> 20)
	dP = *(*int32)(unsafe.Add(a, _consts[58]))
	dQ = Fn3670(m, dP, 33562026, q)
	a = m.M
	Fn2090(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.G0 = q + 32
	goto aT
aV:
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[17]))) = r + ae
	dJ = *(*int32)(unsafe.Add(a, _consts[19]))
	dK = -2
	*(*uint8)(unsafe.Add(a, uint32(dJ+int32(uint32(r)>>4)))) = uint8(dK)
	if ae == 0 {
		aN = r
		goto k
	}
	dL = 0
	dM = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, dM+r, dL, ae)
	aN = r
	goto k
aM:
	dF = 0
	e4 = *(*int64)(unsafe.Add(a, _consts[59]))
	e5 = *(*int64)(unsafe.Add(a, _consts[60]))
	co = e4 + e5
	be = int64(*(*uint32)(unsafe.Add(a, _consts[61])))
	e6 = *(*int64)(unsafe.Add(a, _consts[62]))
	if e6 < 51 {
		bg = be
		goto aW
	}
	e7 = *(*int64)(unsafe.Add(a, _consts[63]))
	cp = e7 << 1
	cq = 134217728
	if cp < cq {
		goto aX
	}
	bf = cq
aY:
	if be < bf {
		goto aZ
	}
	cr = be
a0:
	bg = cr
aW:
	cs = 134217728
	ct = int64(*(*uint32)(unsafe.Add(a, _consts[56])))
	if uint64(ct) < uint64(cs) {
		goto a1
	}
	as = 0
a2:
	cu = 1048576
	if uint64(cu) < uint64(as) {
		goto a3
	}
	cv = cu
a4:
	if uint64(as) < uint64(bg) {
		goto a5
	}
	cw = bg
a6:
	if co < cw {
		goto a7
	}
	*(*int64)(unsafe.Add(a, _consts[59])) = 0
	Fn3719(m, co)
	a = m.M
a7:
	if uint32(I) < 8193 {
		goto a8
	}
	dG = Fn3720(m, I, 0)
	a = m.M
	aN = dG
	goto k
aX:
	bf = cp
	goto aY
aZ:
	cr = bf
	goto a0
a1:
	as = int64(uint64(cs-ct) >> 2)
	goto a2
a3:
	cv = as
	goto a4
a5:
	cw = cv
	goto a6
a8:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(I+7)>>3))+uint32(_consts[55]))))
	dH = Fn3718(m, aL)
	a = m.M
	if dH == 0 {
		goto aU
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(aL<<1)+uint32(_consts[16]))))
	aM = aL * 12
	r = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[17])))
	dI = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[18])))
	if uint32(dI) <= uint32(r) {
		I = ae
		goto v
	}
	goto aV
aS:
	dV = m.G0
	t = dV - 32
	m.G0 = t
	J = af
w:
	dW = *(*int32)(unsafe.Add(a, _consts[51]))
	if dW != 0 {
		goto a9
	}
	Fn3700(m)
	a = m.M
	goto w
ba:
	K = aR
	goto d
bb:
	d5 = 0
	d6 = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(t+16))) = d6
	*(*int32)(unsafe.Add(a, uint32(t))) = J
	fd = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = int64(uint64(fd) >> 20)
	d7 = *(*int32)(unsafe.Add(a, _consts[58]))
	d8 = Fn3670(m, d7, 33562026, t)
	a = m.M
	Fn2090(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	m.G0 = t + 32
	goto ba
bc:
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[17]))) = u + ag
	d1 = *(*int32)(unsafe.Add(a, _consts[19]))
	d2 = -2
	*(*uint8)(unsafe.Add(a, uint32(d1+int32(uint32(u)>>4)))) = uint8(d2)
	if ag == 0 {
		aR = u
		goto l
	}
	d3 = 0
	d4 = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, d4+u, d3, ag)
	aR = u
	goto l
a9:
	dX = 0
	e9 = *(*int64)(unsafe.Add(a, _consts[59]))
	fa = *(*int64)(unsafe.Add(a, _consts[60]))
	cx = e9 + fa
	bh = int64(*(*uint32)(unsafe.Add(a, _consts[61])))
	fb = *(*int64)(unsafe.Add(a, _consts[62]))
	if fb < 51 {
		bj = bh
		goto bd
	}
	fc = *(*int64)(unsafe.Add(a, _consts[63]))
	cy = fc << 1
	cz = 134217728
	if cy < cz {
		goto be
	}
	bi = cz
bf:
	if bh < bi {
		goto bg
	}
	cA = bh
bh:
	bj = cA
bd:
	cB = 134217728
	cC = int64(*(*uint32)(unsafe.Add(a, _consts[56])))
	if uint64(cC) < uint64(cB) {
		goto bi
	}
	at = 0
bj:
	cD = 1048576
	if uint64(cD) < uint64(at) {
		goto bk
	}
	cE = cD
bl:
	if uint64(at) < uint64(bj) {
		goto bm
	}
	cF = bj
bn:
	if cx < cF {
		goto bo
	}
	*(*int64)(unsafe.Add(a, _consts[59])) = 0
	Fn3719(m, cx)
	a = m.M
bo:
	if uint32(J) < 8193 {
		goto bp
	}
	dY = Fn3720(m, J, 0)
	a = m.M
	aR = dY
	goto l
be:
	bi = cy
	goto bf
bg:
	cA = bi
	goto bh
bi:
	at = int64(uint64(cB-cC) >> 2)
	goto bj
bk:
	cE = at
	goto bl
bm:
	cF = cE
	goto bn
bp:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(J+7)>>3))+uint32(_consts[55]))))
	dZ = Fn3718(m, aP)
	a = m.M
	if dZ == 0 {
		goto bb
	}
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(aP<<1)+uint32(_consts[16]))))
	aQ = aP * 12
	u = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[17])))
	d0 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[18])))
	if uint32(d0) <= uint32(u) {
		J = ag
		goto w
	}
	goto bc
aN:
	g = K
	goto aO
R:
	bV = d<<1 + 2
	bW = bV << (uint(e) % 32)
	bX = int32(int64(bW) + int64(int32(12)))
	if uint32(bX) < 8193 {
		goto bq
	}
	ee = m.G0
	w = ee - 32
	m.G0 = w
	L = bX
x:
	ef = *(*int32)(unsafe.Add(a, _consts[51]))
	if ef != 0 {
		goto br
	}
	Fn3700(m)
	a = m.M
	goto x
e:
	bZ = 2147483647
	if uint32(O) < uint32(bZ) {
		goto bs
	}
	am = bZ
bt:
	an = c + am
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = bV
	*(*int32)(unsafe.Add(a, uint32(an))) = d
	b0 = d << (uint(e&31) % 32)
	if b0 == 0 {
		P = am
		goto t
	}
	b1 = 12
	base.MemoryCopy(m, an+b1, c+v+b1, b0)
	P = am
	goto t
bq:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(int32(int64(bW)+int64(int32(19))))>>3))+uint32(_consts[55]))))
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(bY<<1)+uint32(_consts[16]))))
	a2 = bY * 12
	y = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[17])))
	es = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[18])))
	if uint32(es) <= uint32(y) {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[17]))) = y + ak
	et = 0
	eu = *(*int32)(unsafe.Add(a, _consts[19]))
	ev = 254
	*(*uint8)(unsafe.Add(a, uint32(eu+int32(uint32(y)>>4)))) = uint8(ev)
	if ak == et {
		O = y
		goto e
	}
	base.MemoryFill(m, c+y, int32(0), ak)
	O = y
	goto e
bv:
	O = a1
	goto e
bw:
	eo = 0
	ep = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(w+16))) = ep
	*(*int32)(unsafe.Add(a, uint32(w))) = L
	fi = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = int64(uint64(fi) >> 20)
	eq = *(*int32)(unsafe.Add(a, _consts[58]))
	er = Fn3670(m, eq, 33562026, w)
	a = m.M
	Fn2090(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	m.G0 = w + 32
	goto bv
bx:
	*(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[17]))) = x + aj
	ek = *(*int32)(unsafe.Add(a, _consts[19]))
	el = -2
	*(*uint8)(unsafe.Add(a, uint32(ek+int32(uint32(x)>>4)))) = uint8(el)
	if aj == 0 {
		a1 = x
		goto m
	}
	em = 0
	en = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, en+x, em, aj)
	a1 = x
	goto m
br:
	eg = 0
	fe = *(*int64)(unsafe.Add(a, _consts[59]))
	ff = *(*int64)(unsafe.Add(a, _consts[60]))
	cG = fe + ff
	bk = int64(*(*uint32)(unsafe.Add(a, _consts[61])))
	fg = *(*int64)(unsafe.Add(a, _consts[62]))
	if fg < 51 {
		bm = bk
		goto by
	}
	fh = *(*int64)(unsafe.Add(a, _consts[63]))
	cH = fh << 1
	cI = 134217728
	if cH < cI {
		goto bz
	}
	bl = cI
bA:
	if bk < bl {
		goto bB
	}
	cJ = bk
bC:
	bm = cJ
by:
	cK = 134217728
	cL = int64(*(*uint32)(unsafe.Add(a, _consts[56])))
	if uint64(cL) < uint64(cK) {
		goto bD
	}
	au = 0
bE:
	cM = 1048576
	if uint64(cM) < uint64(au) {
		goto bF
	}
	cN = cM
bG:
	if uint64(au) < uint64(bm) {
		goto bH
	}
	cO = bm
bI:
	if cG < cO {
		goto bJ
	}
	*(*int64)(unsafe.Add(a, _consts[59])) = 0
	Fn3719(m, cG)
	a = m.M
bJ:
	if uint32(L) < 8193 {
		goto bK
	}
	eh = Fn3720(m, L, 0)
	a = m.M
	a1 = eh
	goto m
bz:
	bl = cH
	goto bA
bB:
	cJ = bl
	goto bC
bD:
	au = int64(uint64(cK-cL) >> 2)
	goto bE
bF:
	cN = au
	goto bG
bH:
	cO = cN
	goto bI
bK:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(L+7)>>3))+uint32(_consts[55]))))
	ei = Fn3718(m, aZ)
	a = m.M
	if ei == 0 {
		goto bw
	}
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(aZ<<1)+uint32(_consts[16]))))
	a0 = aZ * 12
	x = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[17])))
	ej = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[18])))
	if uint32(ej) <= uint32(x) {
		L = aj
		goto x
	}
	goto bx
bu:
	ew = m.G0
	z = ew - 32
	m.G0 = z
	N = ak
y:
	ex = *(*int32)(unsafe.Add(a, _consts[51]))
	if ex != 0 {
		goto bL
	}
	Fn3700(m)
	a = m.M
	goto y
bM:
	O = a5
	goto e
bN:
	eG = 0
	eH = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(z+16))) = eH
	*(*int32)(unsafe.Add(a, uint32(z))) = N
	fn = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = int64(uint64(fn) >> 20)
	eI = *(*int32)(unsafe.Add(a, _consts[58]))
	eJ = Fn3670(m, eI, 33562026, z)
	a = m.M
	Fn2090(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.G0 = z + 32
	goto bM
bO:
	*(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[17]))) = A + al
	eC = *(*int32)(unsafe.Add(a, _consts[19]))
	eD = -2
	*(*uint8)(unsafe.Add(a, uint32(eC+int32(uint32(A)>>4)))) = uint8(eD)
	if al == 0 {
		a5 = A
		goto n
	}
	eE = 0
	eF = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, eF+A, eE, al)
	a5 = A
	goto n
bL:
	ey = 0
	fj = *(*int64)(unsafe.Add(a, _consts[59]))
	fk = *(*int64)(unsafe.Add(a, _consts[60]))
	cP = fj + fk
	bn = int64(*(*uint32)(unsafe.Add(a, _consts[61])))
	fl = *(*int64)(unsafe.Add(a, _consts[62]))
	if fl < 51 {
		bp = bn
		goto bP
	}
	fm = *(*int64)(unsafe.Add(a, _consts[63]))
	cQ = fm << 1
	cR = 134217728
	if cQ < cR {
		goto bQ
	}
	bo = cR
bR:
	if bn < bo {
		goto bS
	}
	cS = bn
bT:
	bp = cS
bP:
	cT = 134217728
	cU = int64(*(*uint32)(unsafe.Add(a, _consts[56])))
	if uint64(cU) < uint64(cT) {
		goto bU
	}
	av = 0
bV:
	cV = 1048576
	if uint64(cV) < uint64(av) {
		goto bW
	}
	cW = cV
bX:
	if uint64(av) < uint64(bp) {
		goto bY
	}
	cX = bp
bZ:
	if cP < cX {
		goto b0
	}
	*(*int64)(unsafe.Add(a, _consts[59])) = 0
	Fn3719(m, cP)
	a = m.M
b0:
	if uint32(N) < 8193 {
		goto b1
	}
	ez = Fn3720(m, N, 0)
	a = m.M
	a5 = ez
	goto n
bQ:
	bo = cQ
	goto bR
bS:
	cS = bo
	goto bT
bU:
	av = int64(uint64(cT-cU) >> 2)
	goto bV
bW:
	cW = av
	goto bX
bY:
	cX = cW
	goto bZ
b1:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(N+7)>>3))+uint32(_consts[55]))))
	eA = Fn3718(m, a3)
	a = m.M
	if eA == 0 {
		goto bN
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(a3<<1)+uint32(_consts[16]))))
	a4 = a3 * 12
	A = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[17])))
	eB = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[18])))
	if uint32(eB) <= uint32(A) {
		N = al
		goto y
	}
	goto bO
bs:
	am = O
	goto bt
S:
	*(*uint8)(unsafe.Add(a, uint32(a6+d)+12)) = uint8(ad)
	goto T
}
func Fn1689(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var eE, D, E, bW, eF, bX, Y, aG, bY, bZ, b0, Z, b1, b2, b3, b4 int32
	var aH, aa, ab, b5, b6, aI, b7, b8, ac, b9, ca, aJ, cb, cc, cd, c int32
	var aK, f, eG, ce, cf, eH, g, F, eI, eJ, eK, aL, eL, ad, aM, h int32
	var eM, eN, eO, eP, eQ, aN, eR, eS, eT, eU, cg, ae, aO, i, eV, eW int32
	var eX, eY, eZ, j, G, e0, e1, e2, aP, e3, af, aQ, k, e4, e5, e6 int32
	var e7, e8, aR, e9, fa, fb, fc, H, ch, aS, ci, cj, ck, aT, cl, I int32
	var fd, cm, ag, aU, cn, co, cp, ah, cq, cr, cs, ct, aV, ai, aj, cu int32
	var cv, aW, cw, cx, ak, cy, cz, cA, l, fe, cB, cC, ff, n, J, fg int32
	var fh, fi, aX, fj, al, aY, o, fk, fl, fm, fn, fo, aZ, fp, fq, fr int32
	var fs, cD, am, a0, p, ft, fu, fv, fw, fx, q, K, fy, fz, fA, a1 int32
	var fB, an, a2, r, fC, fD, fE, fF, fG, a3, fH, fI, fJ, fK, L, cE int32
	var a4, cF, cG, cH, ao, cI, N, s, fL, cJ, cK, fM, t, O, fN, fO int32
	var fP, a5, fQ, ap, a6, u, fR, fS, fT, fU, fV, a7, fW, fX, fY, fZ int32
	var cL, aq, a8, v, f0, f1, f2, f3, f4, w, P, f5, f6, f7, a9, f8 int32
	var ar, ba, x, f9, ga, gb, gc, gd, bb, ge, gf, gg, gh, Q, cM, bc int32
	var cN, cO, cP, bd, cQ, cR, gi, gj, gk, gl, cS, cT, cU, cV, cW, gm int32
	var gn, gp, cX, cY, cZ, be, bf, c0, bg, c1, gq, c2, c3, bh, R, bi int32
	var d, gr, c4, c5, gs, c6, as, bj, y, gt, gu, gv, gw, gx, S, c7 int32
	var bk, c8, c9, at, da, bl, au, db, dc, av, T int32
	var b, aw, dd, de, U, e, z, ax, df, dg, V, dh, A, gy, gz float64
	var W, bm, B, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, bn, bo int64
	var bp, bq, dt, du, br, bs, ay, bt, dv, bu, dw, gA, gB, dx, bv, gC int64
	var gD, dy, dz, bw, dA, bx, dB, dC, az, dD, dE, dF, gE, gF, gG, dG int64
	var by, gH, gI, dH, dI, bz, dJ, bA, dK, dL, aA, dM, dN, dO, gJ, X int64
	var bB, C, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, bC, bD, bE int64
	var bF, d0, d1, bG, bH, aB, bI, d2, bJ, d3, gK, gL, d4, bK, gM, gN int64
	var d5, d6, bL, d7, bM, d8, d9, aC, ea, eb, ec, gO, gP, gQ, ed, bN int64
	var gR, gS, ee, ef, bO, eg, bP, eh, ei, aD, ej, ek, el, gT, gU, gV int64
	var em, bQ, gW, gX, en, eo, bR, ep, bS, eq, er, aE, es, et, eu, gY int64
	var gZ, g0, ev, bT, g1, g2, ew, ex, bU, ey, bV, ez, eA, aF, eB, eC int64
	var eD, g3, g4, g5 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = eJ, eR, eU, e1, e9, fc, fh, fp, fs, fz, fH, fK, fO, fW, fZ, f6
	_, _, _, _ = ge, gh, gi, gl
	eE = m.G0
	D = eE - 16
	m.G0 = D
	E = l1 + -44032
	if 11171 < uint32(E) {
		goto I
	}
	b = base.F64_convert_i32_u(E)
	bW = base.B2i32(E != 0) & base.F64_eq(b, b)
	if bW != 1 {
		goto J
	}
	eF = base.I32_rem_u_s(E&65535, int32(28))
	e = base.F64_convert_i32_u(eF)
K:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto o
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto o
	}
	aJ = base.I32_trunc_sat_f64_s(e)
L:
	z = base.F64_add(base.F64_floor(base.F64_div(b, float64(588))), float64(4352))
	if base.F64_gt(z, float64(-2.147483649e+09)) == 0 {
		goto p
	}
	if base.F64_lt(z, float64(2.147483648e+09)) == 0 {
		goto p
	}
	cd = base.I32_trunc_sat_f64_s(z)
M:
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	aK = c + l0
	f = *(*int32)(unsafe.Add(a, uint32(aK)))
	eG = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	if f == eG {
		goto N
	}
	aT = l0
	cl = f << 2
O:
	I = c + aT
	*(*int32)(unsafe.Add(a, uint32(I))) = f + 1
	*(*int32)(unsafe.Add(a, uint32(I+cl)+8)) = cd << 8
	if bW == 0 {
		goto P
	}
	fd = base.I32_rem_u_s(E&65535, int32(588))
	dh = base.F64_convert_i32_u(fd)
Q:
	A = base.F64_add(base.F64_floor(base.F64_div(dh, float64(28))), float64(4449))
	if base.F64_gt(A, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(A, float64(2.147483648e+09)) == 0 {
		goto q
	}
	cA = base.I32_trunc_sat_f64_s(A)
R:
	l = *(*int32)(unsafe.Add(a, uint32(I)))
	fe = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if l == fe {
		goto S
	}
	ao = aT
	cI = l << 2
T:
	N = c + ao
	*(*int32)(unsafe.Add(a, uint32(N))) = l + 1
	*(*int32)(unsafe.Add(a, uint32(N+cI)+8)) = cA << 8
	if aJ == 0 {
		T = ao
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(N)))
	fL = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if s == fL {
		goto U
	}
	bd = ao
	cQ = s << 2
V:
	cR = c + bd
	*(*int32)(unsafe.Add(a, uint32(cR))) = s + 1
	*(*int32)(unsafe.Add(a, uint32(cR+cQ)+8)) = aJ<<8 + 1156864
	T = bd
a:
	m.G0 = D + 16
	return T
I:
	if l1 < 196608 {
		goto W
	}
	gi = 0
	gj = *(*int32)(unsafe.Add(a, _consts[1]))
	gk = *(*int32)(unsafe.Add(a, _consts[67]))
	cX = gj
	cY = gk
X:
	cZ = cX + cY
	be = *(*int32)(unsafe.Add(a, uint32(cZ)))
	bf = be >> 10
	if bf == 0 {
		goto r
	}
	if be&256 == 0 {
		goto Y
	}
	gz = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_eq(gz, float64(0)) != 0 {
		goto r
	}
Y:
	if bf < 1 {
		T = l0
		goto a
	}
	c0 = l0
	bg = cZ + 4
	c1 = bf
Z:
	gq = *(*int32)(unsafe.Add(a, uint32(bg)))
	g4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(D))) = g5
	c2 = Fn1689(m, c0, gq, D)
	a = m.M
	c3 = c1 + -1
	if c3 != 0 {
		c0 = c2
		bg = bg + 4
		c1 = c3
		goto Z
	}
	T = c2
	goto a
J:
	aw = float64(28)
	W = base.I64_reinterpret_f64(aw)
	bm = W << 1
	if bm == 0 {
		goto s
	}
	if base.F64_ne(aw, aw) != 0 {
		goto s
	}
	B = base.I64_reinterpret_f64(b)
	bX = 2047
	Y = base.I32_wrap_i64(int64(uint64(B)>>52)) & bX
	if Y != bX {
		goto aa
	}
s:
	dd = base.F64_mul(b, aw)
	U = base.F64_div(dd, dd)
b:
	e = U
	goto K
aa:
	di = B << 1
	if uint64(bm) < uint64(di) {
		goto ab
	}
	if di == bm {
		goto ac
	}
	de = b
ad:
	U = de
	goto b
ab:
	aG = base.I32_wrap_i64(int64(uint64(W)>>52)) & 2047
	if Y != 0 {
		goto ae
	}
	bY = 0
	dj = B << 12
	if dj < 0 {
		Z = bY
		goto af
	}
	dk = dj
	bZ = bY
ag:
	b0 = bZ + -1
	dl = dk << 1
	if -1 < dl {
		dk = dl
		bZ = b0
		goto ag
	}
	Z = b0
af:
	dm = B << (uint(base.I64_extend_i32_u(1-Z)) % 64)
	if aG != 0 {
		do = dm
		b1 = Z
		goto t
	}
	dp = dm
	b2 = Z
ah:
	dq = W << 12
	if 0 <= dq {
		goto ai
	}
	aH = 0
aj:
	bn = W << (uint(base.I64_extend_i32_u(1-aH)) % 64)
	bo = dp
	aa = b2
	ab = aH
ak:
	if aa <= ab {
		br = bo
		aI = aa
		goto u
	}
	bp = bo
	b5 = aa
al:
	bq = bp - bn
	if bq <= -1 {
		dt = bp
		goto v
	}
	if bq != 0 {
		dt = bq
		goto v
	}
	U = base.F64_mul(b, float64(0))
	goto b
ac:
	de = base.F64_mul(b, float64(0))
	goto ad
t:
	bn = W&4503599627370495 | 4503599627370496
	bo = do
	aa = b1
	ab = aG
	goto ak
ae:
	dn = B&4503599627370495 | 4503599627370496
	if aG == 0 {
		dp = dn
		b2 = Y
		goto ah
	}
	do = dn
	b1 = Y
	goto t
ai:
	dr = dq
	b3 = 0
am:
	b4 = b3 + -1
	ds = dr << 1
	if -1 < ds {
		dr = ds
		b3 = b4
		goto am
	}
	aH = b4
	goto aj
u:
	bs = br - bn
	if bs <= -1 {
		ay = br
		goto w
	}
	if bs != 0 {
		ay = bs
		goto w
	}
	U = base.F64_mul(b, float64(0))
	goto b
an:
	br = du
	aI = ab
	goto u
v:
	du = dt << 1
	b6 = b5 + -1
	if ab < b6 {
		bp = du
		b5 = b6
		goto al
	}
	goto an
w:
	if 4503599627370495 < uint64(ay) {
		bu = ay
		ac = aI
		goto ao
	}
	bt = ay
	b7 = aI
ap:
	b8 = b7 + -1
	dv = bt << 1
	if uint64(bt) < 2251799813685248 {
		bt = dv
		b7 = b8
		goto ap
	}
	bu = dv
	ac = b8
ao:
	if ac <= 0 {
		goto aq
	}
	dw = bu + -4503599627370496 | base.I64_extend_i32_u(ac)<<52
ar:
	U = base.F64_reinterpret_i64(dw | B&int64(-9223372036854775807-1))
	goto b
aq:
	dw = int64(uint64(bu) >> (uint(base.I64_extend_i32_u(1-ac)) % 64))
	goto ar
o:
	if base.F64_lt(e, float64(0)) != 0 {
		goto as
	}
	b9 = 2147483647
at:
	if base.F64_ne(e, e) != 0 {
		goto au
	}
	ca = b9
av:
	aJ = ca
	goto L
as:
	b9 = -2147483648
	goto at
au:
	ca = 0
	goto av
p:
	if base.F64_lt(z, float64(0)) != 0 {
		goto aw
	}
	cb = 2147483647
ax:
	if base.F64_ne(z, z) != 0 {
		goto ay
	}
	cc = cb
az:
	cd = cc
	goto M
aw:
	cb = -2147483648
	goto ax
ay:
	cc = 0
	goto az
N:
	ce = f << 3
	cf = ce + 8
	if uint32(cf) < 8193 {
		goto aA
	}
	eH = m.G0
	g = eH - 32
	m.G0 = g
	F = cf
x:
	eI = *(*int32)(unsafe.Add(a, _consts[51]))
	if eI != 0 {
		goto aB
	}
	Fn3700(m)
	a = m.M
	goto x
c:
	ch = 2147483647
	if uint32(H) < uint32(ch) {
		goto aC
	}
	aS = ch
aD:
	ci = c + aS
	cj = f << 2
	ck = cj + 8
	if ck == 0 {
		goto aE
	}
	base.MemoryCopy(m, ci, aK, ck)
aE:
	*(*int32)(unsafe.Add(a, uint32(ci)+4)) = f << 1
	aT = aS
	cl = cj
	goto O
aA:
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ce+15)>>3))+uint32(_consts[55]))))
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(cg<<1)+uint32(_consts[16]))))
	aO = cg * 12
	i = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[17])))
	eV = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[18])))
	if uint32(eV) <= uint32(i) {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[17]))) = i + ae
	eW = 0
	eX = *(*int32)(unsafe.Add(a, _consts[19]))
	eY = 254
	*(*uint8)(unsafe.Add(a, uint32(eX+int32(uint32(i)>>4)))) = uint8(eY)
	if ae == eW {
		H = i
		goto c
	}
	base.MemoryFill(m, c+i, int32(0), ae)
	H = i
	goto c
aG:
	H = aN
	goto c
aH:
	eR = 0
	eS = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(g+16))) = eS
	*(*int32)(unsafe.Add(a, uint32(g))) = F
	gE = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = int64(uint64(gE) >> 20)
	eT = *(*int32)(unsafe.Add(a, _consts[58]))
	eU = Fn3670(m, eT, 33562026, g)
	a = m.M
	Fn2090(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	m.G0 = g + 32
	goto aG
aI:
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[17]))) = h + ad
	eN = *(*int32)(unsafe.Add(a, _consts[19]))
	eO = -2
	*(*uint8)(unsafe.Add(a, uint32(eN+int32(uint32(h)>>4)))) = uint8(eO)
	if ad == 0 {
		aN = h
		goto g
	}
	eP = 0
	eQ = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, eQ+h, eP, ad)
	aN = h
	goto g
aB:
	eJ = 0
	gA = *(*int64)(unsafe.Add(a, _consts[59]))
	gB = *(*int64)(unsafe.Add(a, _consts[60]))
	dx = gA + gB
	bv = int64(*(*uint32)(unsafe.Add(a, _consts[61])))
	gC = *(*int64)(unsafe.Add(a, _consts[62]))
	if gC < 51 {
		bx = bv
		goto aJ
	}
	gD = *(*int64)(unsafe.Add(a, _consts[63]))
	dy = gD << 1
	dz = 134217728
	if dy < dz {
		goto aK
	}
	bw = dz
aL:
	if bv < bw {
		goto aM
	}
	dA = bv
aN:
	bx = dA
aJ:
	dB = 134217728
	dC = int64(*(*uint32)(unsafe.Add(a, _consts[56])))
	if uint64(dC) < uint64(dB) {
		goto aO
	}
	az = 0
aP:
	dD = 1048576
	if uint64(dD) < uint64(az) {
		goto aQ
	}
	dE = dD
aR:
	if uint64(az) < uint64(bx) {
		goto aS
	}
	dF = bx
aT:
	if dx < dF {
		goto aU
	}
	*(*int64)(unsafe.Add(a, _consts[59])) = 0
	Fn3719(m, dx)
	a = m.M
aU:
	if uint32(F) < 8193 {
		goto aV
	}
	eK = Fn3720(m, F, 0)
	a = m.M
	aN = eK
	goto g
aK:
	bw = dy
	goto aL
aM:
	dA = bw
	goto aN
aO:
	az = int64(uint64(dB-dC) >> 2)
	goto aP
aQ:
	dE = az
	goto aR
aS:
	dF = dE
	goto aT
aV:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(F+7)>>3))+uint32(_consts[55]))))
	eL = Fn3718(m, aL)
	a = m.M
	if eL == 0 {
		goto aH
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(aL<<1)+uint32(_consts[16]))))
	aM = aL * 12
	h = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[17])))
	eM = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[18])))
	if uint32(eM) <= uint32(h) {
		F = ad
		goto x
	}
	goto aI
aF:
	eZ = m.G0
	j = eZ - 32
	m.G0 = j
	G = ae
y:
	e0 = *(*int32)(unsafe.Add(a, _consts[51]))
	if e0 != 0 {
		goto aW
	}
	Fn3700(m)
	a = m.M
	goto y
aX:
	H = aR
	goto c
aY:
	e9 = 0
	fa = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(j+16))) = fa
	*(*int32)(unsafe.Add(a, uint32(j))) = G
	gJ = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = int64(uint64(gJ) >> 20)
	fb = *(*int32)(unsafe.Add(a, _consts[58]))
	fc = Fn3670(m, fb, 33562026, j)
	a = m.M
	Fn2090(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.G0 = j + 32
	goto aX
aZ:
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[17]))) = k + af
	e5 = *(*int32)(unsafe.Add(a, _consts[19]))
	e6 = -2
	*(*uint8)(unsafe.Add(a, uint32(e5+int32(uint32(k)>>4)))) = uint8(e6)
	if af == 0 {
		aR = k
		goto h
	}
	e7 = 0
	e8 = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, e8+k, e7, af)
	aR = k
	goto h
aW:
	e1 = 0
	gF = *(*int64)(unsafe.Add(a, _consts[59]))
	gG = *(*int64)(unsafe.Add(a, _consts[60]))
	dG = gF + gG
	by = int64(*(*uint32)(unsafe.Add(a, _consts[61])))
	gH = *(*int64)(unsafe.Add(a, _consts[62]))
	if gH < 51 {
		bA = by
		goto a0
	}
	gI = *(*int64)(unsafe.Add(a, _consts[63]))
	dH = gI << 1
	dI = 134217728
	if dH < dI {
		goto a1
	}
	bz = dI
a2:
	if by < bz {
		goto a3
	}
	dJ = by
a4:
	bA = dJ
a0:
	dK = 134217728
	dL = int64(*(*uint32)(unsafe.Add(a, _consts[56])))
	if uint64(dL) < uint64(dK) {
		goto a5
	}
	aA = 0
a6:
	dM = 1048576
	if uint64(dM) < uint64(aA) {
		goto a7
	}
	dN = dM
a8:
	if uint64(aA) < uint64(bA) {
		goto a9
	}
	dO = bA
ba:
	if dG < dO {
		goto bb
	}
	*(*int64)(unsafe.Add(a, _consts[59])) = 0
	Fn3719(m, dG)
	a = m.M
bb:
	if uint32(G) < 8193 {
		goto bc
	}
	e2 = Fn3720(m, G, 0)
	a = m.M
	aR = e2
	goto h
a1:
	bz = dH
	goto a2
a3:
	dJ = bz
	goto a4
a5:
	aA = int64(uint64(dK-dL) >> 2)
	goto a6
a7:
	dN = aA
	goto a8
a9:
	dO = dN
	goto ba
bc:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(G+7)>>3))+uint32(_consts[55]))))
	e3 = Fn3718(m, aP)
	a = m.M
	if e3 == 0 {
		goto aY
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(aP<<1)+uint32(_consts[16]))))
	aQ = aP * 12
	k = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[17])))
	e4 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[18])))
	if uint32(e4) <= uint32(k) {
		G = af
		goto y
	}
	goto aZ
aC:
	aS = H
	goto aD
P:
	ax = float64(588)
	X = base.I64_reinterpret_f64(ax)
	bB = X << 1
	if bB == 0 {
		goto z
	}
	if base.F64_ne(ax, ax) != 0 {
		goto z
	}
	C = base.I64_reinterpret_f64(b)
	cm = 2047
	ag = base.I32_wrap_i64(int64(uint64(C)>>52)) & cm
	if ag != cm {
		goto bd
	}
z:
	df = base.F64_mul(b, ax)
	V = base.F64_div(df, df)
d:
	dh = V
	goto Q
bd:
	dP = C << 1
	if uint64(bB) < uint64(dP) {
		goto be
	}
	if dP == bB {
		goto bf
	}
	dg = b
bg:
	V = dg
	goto d
be:
	aU = base.I32_wrap_i64(int64(uint64(X)>>52)) & 2047
	if ag != 0 {
		goto bh
	}
	cn = 0
	dQ = C << 12
	if dQ < 0 {
		ah = cn
		goto bi
	}
	dR = dQ
	co = cn
bj:
	cp = co + -1
	dS = dR << 1
	if -1 < dS {
		dR = dS
		co = cp
		goto bj
	}
	ah = cp
bi:
	dT = C << (uint(base.I64_extend_i32_u(1-ah)) % 64)
	if aU != 0 {
		dV = dT
		cq = ah
		goto A
	}
	dW = dT
	cr = ah
bk:
	dX = X << 12
	if 0 <= dX {
		goto bl
	}
	aV = 0
bm:
	bC = X << (uint(base.I64_extend_i32_u(1-aV)) % 64)
	bD = dW
	ai = cr
	aj = aV
bn:
	if ai <= aj {
		bG = bD
		aW = ai
		goto B
	}
	bE = bD
	cu = ai
bo:
	bF = bE - bC
	if bF <= -1 {
		d0 = bE
		goto C
	}
	if bF != 0 {
		d0 = bF
		goto C
	}
	V = base.F64_mul(b, float64(0))
	goto d
bf:
	dg = base.F64_mul(b, float64(0))
	goto bg
A:
	bC = X&4503599627370495 | 4503599627370496
	bD = dV
	ai = cq
	aj = aU
	goto bn
bh:
	dU = C&4503599627370495 | 4503599627370496
	if aU == 0 {
		dW = dU
		cr = ag
		goto bk
	}
	dV = dU
	cq = ag
	goto A
bl:
	dY = dX
	cs = 0
bp:
	ct = cs + -1
	dZ = dY << 1
	if -1 < dZ {
		dY = dZ
		cs = ct
		goto bp
	}
	aV = ct
	goto bm
B:
	bH = bG - bC
	if bH <= -1 {
		aB = bG
		goto D
	}
	if bH != 0 {
		aB = bH
		goto D
	}
	V = base.F64_mul(b, float64(0))
	goto d
bq:
	bG = d1
	aW = aj
	goto B
C:
	d1 = d0 << 1
	cv = cu + -1
	if aj < cv {
		bE = d1
		cu = cv
		goto bo
	}
	goto bq
D:
	if 4503599627370495 < uint64(aB) {
		bJ = aB
		ak = aW
		goto br
	}
	bI = aB
	cw = aW
bs:
	cx = cw + -1
	d2 = bI << 1
	if uint64(bI) < 2251799813685248 {
		bI = d2
		cw = cx
		goto bs
	}
	bJ = d2
	ak = cx
br:
	if ak <= 0 {
		goto bt
	}
	d3 = bJ + -4503599627370496 | base.I64_extend_i32_u(ak)<<52
bu:
	V = base.F64_reinterpret_i64(d3 | C&int64(-9223372036854775807-1))
	goto d
bt:
	d3 = int64(uint64(bJ) >> (uint(base.I64_extend_i32_u(1-ak)) % 64))
	goto bu
q:
	if base.F64_lt(A, float64(0)) != 0 {
		goto bv
	}
	cy = 2147483647
bw:
	if base.F64_ne(A, A) != 0 {
		goto bx
	}
	cz = cy
by:
	cA = cz
	goto R
bv:
	cy = -2147483648
	goto bw
bx:
	cz = 0
	goto by
S:
	cB = l << 3
	cC = cB + 8
	if uint32(cC) < 8193 {
		goto bz
	}
	ff = m.G0
	n = ff - 32
	m.G0 = n
	J = cC
E:
	fg = *(*int32)(unsafe.Add(a, _consts[51]))
	if fg != 0 {
		goto bA
	}
	Fn3700(m)
	a = m.M
	goto E
e:
	cE = 2147483647
	if uint32(L) < uint32(cE) {
		goto bB
	}
	a4 = cE
bC:
	cF = c + a4
	cG = l << 2
	cH = cG + 8
	if cH == 0 {
		goto bD
	}
	base.MemoryCopy(m, cF, I, cH)
bD:
	*(*int32)(unsafe.Add(a, uint32(cF)+4)) = l << 1
	ao = a4
	cI = cG
	goto T
bz:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(cB+15)>>3))+uint32(_consts[55]))))
	am = int32(*(*uint16)(unsafe.Add(a, uint32(cD<<1)+uint32(_consts[16]))))
	a0 = cD * 12
	p = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[17])))
	ft = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[18])))
	if uint32(ft) <= uint32(p) {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[17]))) = p + am
	fu = 0
	fv = *(*int32)(unsafe.Add(a, _consts[19]))
	fw = 254
	*(*uint8)(unsafe.Add(a, uint32(fv+int32(uint32(p)>>4)))) = uint8(fw)
	if am == fu {
		L = p
		goto e
	}
	base.MemoryFill(m, c+p, int32(0), am)
	L = p
	goto e
bF:
	L = aZ
	goto e
bG:
	fp = 0
	fq = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(n+16))) = fq
	*(*int32)(unsafe.Add(a, uint32(n))) = J
	gO = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = int64(uint64(gO) >> 20)
	fr = *(*int32)(unsafe.Add(a, _consts[58]))
	fs = Fn3670(m, fr, 33562026, n)
	a = m.M
	Fn2090(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.G0 = n + 32
	goto bF
bH:
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[17]))) = o + al
	fl = *(*int32)(unsafe.Add(a, _consts[19]))
	fm = -2
	*(*uint8)(unsafe.Add(a, uint32(fl+int32(uint32(o)>>4)))) = uint8(fm)
	if al == 0 {
		aZ = o
		goto i
	}
	fn = 0
	fo = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, fo+o, fn, al)
	aZ = o
	goto i
bA:
	fh = 0
	gK = *(*int64)(unsafe.Add(a, _consts[59]))
	gL = *(*int64)(unsafe.Add(a, _consts[60]))
	d4 = gK + gL
	bK = int64(*(*uint32)(unsafe.Add(a, _consts[61])))
	gM = *(*int64)(unsafe.Add(a, _consts[62]))
	if gM < 51 {
		bM = bK
		goto bI
	}
	gN = *(*int64)(unsafe.Add(a, _consts[63]))
	d5 = gN << 1
	d6 = 134217728
	if d5 < d6 {
		goto bJ
	}
	bL = d6
bK:
	if bK < bL {
		goto bL
	}
	d7 = bK
bM:
	bM = d7
bI:
	d8 = 134217728
	d9 = int64(*(*uint32)(unsafe.Add(a, _consts[56])))
	if uint64(d9) < uint64(d8) {
		goto bN
	}
	aC = 0
bO:
	ea = 1048576
	if uint64(ea) < uint64(aC) {
		goto bP
	}
	eb = ea
bQ:
	if uint64(aC) < uint64(bM) {
		goto bR
	}
	ec = bM
bS:
	if d4 < ec {
		goto bT
	}
	*(*int64)(unsafe.Add(a, _consts[59])) = 0
	Fn3719(m, d4)
	a = m.M
bT:
	if uint32(J) < 8193 {
		goto bU
	}
	fi = Fn3720(m, J, 0)
	a = m.M
	aZ = fi
	goto i
bJ:
	bL = d5
	goto bK
bL:
	d7 = bL
	goto bM
bN:
	aC = int64(uint64(d8-d9) >> 2)
	goto bO
bP:
	eb = aC
	goto bQ
bR:
	ec = eb
	goto bS
bU:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(J+7)>>3))+uint32(_consts[55]))))
	fj = Fn3718(m, aX)
	a = m.M
	if fj == 0 {
		goto bG
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(aX<<1)+uint32(_consts[16]))))
	aY = aX * 12
	o = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[17])))
	fk = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[18])))
	if uint32(fk) <= uint32(o) {
		J = al
		goto E
	}
	goto bH
bE:
	fx = m.G0
	q = fx - 32
	m.G0 = q
	K = am
F:
	fy = *(*int32)(unsafe.Add(a, _consts[51]))
	if fy != 0 {
		goto bV
	}
	Fn3700(m)
	a = m.M
	goto F
bW:
	L = a3
	goto e
bX:
	fH = 0
	fI = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(q+16))) = fI
	*(*int32)(unsafe.Add(a, uint32(q))) = K
	gT = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = int64(uint64(gT) >> 20)
	fJ = *(*int32)(unsafe.Add(a, _consts[58]))
	fK = Fn3670(m, fJ, 33562026, q)
	a = m.M
	Fn2090(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.G0 = q + 32
	goto bW
bY:
	*(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[17]))) = r + an
	fD = *(*int32)(unsafe.Add(a, _consts[19]))
	fE = -2
	*(*uint8)(unsafe.Add(a, uint32(fD+int32(uint32(r)>>4)))) = uint8(fE)
	if an == 0 {
		a3 = r
		goto j
	}
	fF = 0
	fG = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, fG+r, fF, an)
	a3 = r
	goto j
bV:
	fz = 0
	gP = *(*int64)(unsafe.Add(a, _consts[59]))
	gQ = *(*int64)(unsafe.Add(a, _consts[60]))
	ed = gP + gQ
	bN = int64(*(*uint32)(unsafe.Add(a, _consts[61])))
	gR = *(*int64)(unsafe.Add(a, _consts[62]))
	if gR < 51 {
		bP = bN
		goto bZ
	}
	gS = *(*int64)(unsafe.Add(a, _consts[63]))
	ee = gS << 1
	ef = 134217728
	if ee < ef {
		goto b0
	}
	bO = ef
b1:
	if bN < bO {
		goto b2
	}
	eg = bN
b3:
	bP = eg
bZ:
	eh = 134217728
	ei = int64(*(*uint32)(unsafe.Add(a, _consts[56])))
	if uint64(ei) < uint64(eh) {
		goto b4
	}
	aD = 0
b5:
	ej = 1048576
	if uint64(ej) < uint64(aD) {
		goto b6
	}
	ek = ej
b7:
	if uint64(aD) < uint64(bP) {
		goto b8
	}
	el = bP
b9:
	if ed < el {
		goto ca
	}
	*(*int64)(unsafe.Add(a, _consts[59])) = 0
	Fn3719(m, ed)
	a = m.M
ca:
	if uint32(K) < 8193 {
		goto cb
	}
	fA = Fn3720(m, K, 0)
	a = m.M
	a3 = fA
	goto j
b0:
	bO = ee
	goto b1
b2:
	eg = bO
	goto b3
b4:
	aD = int64(uint64(eh-ei) >> 2)
	goto b5
b6:
	ek = aD
	goto b7
b8:
	el = ek
	goto b9
cb:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(K+7)>>3))+uint32(_consts[55]))))
	fB = Fn3718(m, a1)
	a = m.M
	if fB == 0 {
		goto bX
	}
	an = int32(*(*uint16)(unsafe.Add(a, uint32(a1<<1)+uint32(_consts[16]))))
	a2 = a1 * 12
	r = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[17])))
	fC = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[18])))
	if uint32(fC) <= uint32(r) {
		K = an
		goto F
	}
	goto bY
bB:
	a4 = L
	goto bC
U:
	cJ = s << 3
	cK = cJ + 8
	if uint32(cK) < 8193 {
		goto cc
	}
	fM = m.G0
	t = fM - 32
	m.G0 = t
	O = cK
G:
	fN = *(*int32)(unsafe.Add(a, _consts[51]))
	if fN != 0 {
		goto cd
	}
	Fn3700(m)
	a = m.M
	goto G
f:
	cM = 2147483647
	if uint32(Q) < uint32(cM) {
		goto ce
	}
	bc = cM
cf:
	cN = c + bc
	cO = s << 2
	cP = cO + 8
	if cP == 0 {
		goto cg
	}
	base.MemoryCopy(m, cN, N, cP)
cg:
	*(*int32)(unsafe.Add(a, uint32(cN)+4)) = s << 1
	bd = bc
	cQ = cO
	goto V
cc:
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(cJ+15)>>3))+uint32(_consts[55]))))
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(cL<<1)+uint32(_consts[16]))))
	a8 = cL * 12
	v = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[17])))
	f0 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[18])))
	if uint32(f0) <= uint32(v) {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[17]))) = v + aq
	f1 = 0
	f2 = *(*int32)(unsafe.Add(a, _consts[19]))
	f3 = 254
	*(*uint8)(unsafe.Add(a, uint32(f2+int32(uint32(v)>>4)))) = uint8(f3)
	if aq == f1 {
		Q = v
		goto f
	}
	base.MemoryFill(m, c+v, int32(0), aq)
	Q = v
	goto f
ci:
	Q = a7
	goto f
cj:
	fW = 0
	fX = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(t+16))) = fX
	*(*int32)(unsafe.Add(a, uint32(t))) = O
	gY = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = int64(uint64(gY) >> 20)
	fY = *(*int32)(unsafe.Add(a, _consts[58]))
	fZ = Fn3670(m, fY, 33562026, t)
	a = m.M
	Fn2090(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.G0 = t + 32
	goto ci
ck:
	*(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[17]))) = u + ap
	fS = *(*int32)(unsafe.Add(a, _consts[19]))
	fT = -2
	*(*uint8)(unsafe.Add(a, uint32(fS+int32(uint32(u)>>4)))) = uint8(fT)
	if ap == 0 {
		a7 = u
		goto k
	}
	fU = 0
	fV = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, fV+u, fU, ap)
	a7 = u
	goto k
cd:
	fO = 0
	gU = *(*int64)(unsafe.Add(a, _consts[59]))
	gV = *(*int64)(unsafe.Add(a, _consts[60]))
	em = gU + gV
	bQ = int64(*(*uint32)(unsafe.Add(a, _consts[61])))
	gW = *(*int64)(unsafe.Add(a, _consts[62]))
	if gW < 51 {
		bS = bQ
		goto cl
	}
	gX = *(*int64)(unsafe.Add(a, _consts[63]))
	en = gX << 1
	eo = 134217728
	if en < eo {
		goto cm
	}
	bR = eo
cn:
	if bQ < bR {
		goto co
	}
	ep = bQ
cp:
	bS = ep
cl:
	eq = 134217728
	er = int64(*(*uint32)(unsafe.Add(a, _consts[56])))
	if uint64(er) < uint64(eq) {
		goto cq
	}
	aE = 0
cr:
	es = 1048576
	if uint64(es) < uint64(aE) {
		goto cs
	}
	et = es
ct:
	if uint64(aE) < uint64(bS) {
		goto cu
	}
	eu = bS
cv:
	if em < eu {
		goto cw
	}
	*(*int64)(unsafe.Add(a, _consts[59])) = 0
	Fn3719(m, em)
	a = m.M
cw:
	if uint32(O) < 8193 {
		goto cx
	}
	fP = Fn3720(m, O, 0)
	a = m.M
	a7 = fP
	goto k
cm:
	bR = en
	goto cn
co:
	ep = bR
	goto cp
cq:
	aE = int64(uint64(eq-er) >> 2)
	goto cr
cs:
	et = aE
	goto ct
cu:
	eu = et
	goto cv
cx:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(O+7)>>3))+uint32(_consts[55]))))
	fQ = Fn3718(m, a5)
	a = m.M
	if fQ == 0 {
		goto cj
	}
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(a5<<1)+uint32(_consts[16]))))
	a6 = a5 * 12
	u = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[17])))
	fR = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[18])))
	if uint32(fR) <= uint32(u) {
		O = ap
		goto G
	}
	goto ck
ch:
	f4 = m.G0
	w = f4 - 32
	m.G0 = w
	P = aq
H:
	f5 = *(*int32)(unsafe.Add(a, _consts[51]))
	if f5 != 0 {
		goto cy
	}
	Fn3700(m)
	a = m.M
	goto H
cz:
	Q = bb
	goto f
cA:
	ge = 0
	gf = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(w+16))) = gf
	*(*int32)(unsafe.Add(a, uint32(w))) = P
	g3 = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = int64(uint64(g3) >> 20)
	gg = *(*int32)(unsafe.Add(a, _consts[58]))
	gh = Fn3670(m, gg, 33562026, w)
	a = m.M
	Fn2090(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	m.G0 = w + 32
	goto cz
cB:
	*(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[17]))) = x + ar
	ga = *(*int32)(unsafe.Add(a, _consts[19]))
	gb = -2
	*(*uint8)(unsafe.Add(a, uint32(ga+int32(uint32(x)>>4)))) = uint8(gb)
	if ar == 0 {
		bb = x
		goto l
	}
	gc = 0
	gd = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, gd+x, gc, ar)
	bb = x
	goto l
cy:
	f6 = 0
	gZ = *(*int64)(unsafe.Add(a, _consts[59]))
	g0 = *(*int64)(unsafe.Add(a, _consts[60]))
	ev = gZ + g0
	bT = int64(*(*uint32)(unsafe.Add(a, _consts[61])))
	g1 = *(*int64)(unsafe.Add(a, _consts[62]))
	if g1 < 51 {
		bV = bT
		goto cC
	}
	g2 = *(*int64)(unsafe.Add(a, _consts[63]))
	ew = g2 << 1
	ex = 134217728
	if ew < ex {
		goto cD
	}
	bU = ex
cE:
	if bT < bU {
		goto cF
	}
	ey = bT
cG:
	bV = ey
cC:
	ez = 134217728
	eA = int64(*(*uint32)(unsafe.Add(a, _consts[56])))
	if uint64(eA) < uint64(ez) {
		goto cH
	}
	aF = 0
cI:
	eB = 1048576
	if uint64(eB) < uint64(aF) {
		goto cJ
	}
	eC = eB
cK:
	if uint64(aF) < uint64(bV) {
		goto cL
	}
	eD = bV
cM:
	if ev < eD {
		goto cN
	}
	*(*int64)(unsafe.Add(a, _consts[59])) = 0
	Fn3719(m, ev)
	a = m.M
cN:
	if uint32(P) < 8193 {
		goto cO
	}
	f7 = Fn3720(m, P, 0)
	a = m.M
	bb = f7
	goto l
cD:
	bU = ew
	goto cE
cF:
	ey = bU
	goto cG
cH:
	aF = int64(uint64(ez-eA) >> 2)
	goto cI
cJ:
	eC = aF
	goto cK
cL:
	eD = eC
	goto cM
cO:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(P+7)>>3))+uint32(_consts[55]))))
	f8 = Fn3718(m, a9)
	a = m.M
	if f8 == 0 {
		goto cA
	}
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(a9<<1)+uint32(_consts[16]))))
	ba = a9 * 12
	x = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[17])))
	f9 = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[18])))
	if uint32(f9) <= uint32(x) {
		P = ar
		goto H
	}
	goto cB
ce:
	bc = Q
	goto cf
W:
	gl = 0
	cS = *(*int32)(unsafe.Add(a, _consts[1]))
	gy = *(*float64)(unsafe.Add(a, _consts[68]))
	cT = base.I32_trunc_sat_f64_u(gy)
	cU = 2147483647
	if uint32(cT) < uint32(cU) {
		goto cP
	}
	cV = cU
cQ:
	cW = cS + cV
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(cW+l1>>8))))
	gn = int32(*(*uint16)(unsafe.Add(a, uint32(cW+gm<<9+l1<<1&510+768))))
	gp = *(*int32)(unsafe.Add(a, _consts[67]))
	cX = cS
	cY = gn<<2 + gp
	goto X
cP:
	cV = cT
	goto cQ
r:
	bh = be & 255
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	bi = R + l0
	d = *(*int32)(unsafe.Add(a, uint32(bi)))
	gr = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	if d != gr {
		at = l0
		goto cR
	}
	c4 = d << 3
	c5 = c4 + 8
	if uint32(c5) < 8193 {
		goto cS
	}
	gs = Fn3698(m, c5, 0)
	a = m.M
	S = gs
m:
	c7 = 2147483647
	if uint32(S) < uint32(c7) {
		goto cT
	}
	bk = c7
cU:
	c8 = R + bk
	c9 = d<<2 + 8
	if c9 == 0 {
		goto cV
	}
	base.MemoryCopy(m, c8, bi, c9)
cV:
	*(*int32)(unsafe.Add(a, uint32(c8)+4)) = d << 1
	at = bk
cR:
	da = R + at
	*(*int32)(unsafe.Add(a, uint32(da))) = d + 1
	if bh == 0 {
		av = d
		goto n
	}
	if d < 1 {
		av = d
		goto n
	}
	bl = at + d<<2 + R + 8
	au = d
cW:
	db = bl + -4
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	if dc&255 <= bh {
		av = au
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = dc
	if 1 < au {
		bl = db
		au = au + -1
		goto cW
	}
	av = 0
n:
	*(*int32)(unsafe.Add(a, uint32(da+av<<2)+8)) = l1<<8 | bh
	T = at
	goto a
cS:
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(c4+15)>>3))+uint32(_consts[55]))))
	as = int32(*(*uint16)(unsafe.Add(a, uint32(c6<<1)+uint32(_consts[16]))))
	bj = c6 * 12
	y = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[17])))
	gt = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[18])))
	if uint32(gt) <= uint32(y) {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[17]))) = y + as
	gu = 0
	gv = *(*int32)(unsafe.Add(a, _consts[19]))
	gw = 254
	*(*uint8)(unsafe.Add(a, uint32(gv+int32(uint32(y)>>4)))) = uint8(gw)
	if as == gu {
		S = y
		goto m
	}
	base.MemoryFill(m, R+y, int32(0), as)
	S = y
	goto m
cX:
	gx = Fn3698(m, as, 0)
	a = m.M
	S = gx
	goto m
cT:
	bk = S
	goto cU
}
func Fn1821(m *base.Module) int32 {
	b := m.M
	var X, a, g, Y, h, i, j, e, d, Z, aa, ab, c, f, k, l int32
	var n, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, o int32
	var p, q, r, s, t, ap, u, v, w, x, aq, ar, y, z, A, B int64
	var as, at, C, D, E, F, au, av, G, H, I, J, aw, ax, K, L int64
	var N, O, ay, az, P, Q, R, S, aA, aB, T, U, aC, aD, aE, aF int64
	var V, W, aG, aH, aI, aJ int64
	_ = al
	X = m.G0
	a = X - 736
	m.G0 = a
	g = *(*int32)(unsafe.Add(b, _consts[69]))
	if g != 0 {
		o = g
		goto b
	}
	Y = *(*int32)(unsafe.Add(b, _consts[1]))
	h = int32(*(*uint8)(unsafe.Add(b, _consts[70])))
	i = 7
	j = int32(*(*uint16)(unsafe.Add(b, uint32(h<<1)+uint32(_consts[16]))))
	e = h * 12
	d = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[17])))
	Z = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[18])))
	if uint32(Z) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[17]))) = d + j
	aa = *(*int32)(unsafe.Add(b, _consts[19]))
	*(*uint8)(unsafe.Add(b, uint32(aa+int32(uint32(d)>>4)))) = uint8(i)
	c = d
d:
	f = Y + c
	*(*int32)(unsafe.Add(b, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(f))) = 281474979856384
	k = c + 16
	l = 2147483647
	if uint32(k) < uint32(l) {
		goto e
	}
	n = l
f:
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = n
	*(*int32)(unsafe.Add(b, _consts[69])) = c
	*(*float64)(unsafe.Add(b, uint32(a)+720)) = base.F64_convert_i32_u(c)
	p = 4677840334535786496
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = p
	q = 4679845843744849920
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = q
	r = 7
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = r
	s = 195
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = s
	t = 6
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = t
	ap = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = q
	Fn1812(m, a+672, a+416, a+400, a+384, 10)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	u = 4677089368094015488
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = u
	v = 195
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = v
	w = 4679846393500663808
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = w
	x = 6
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = x
	aq = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = ar
	Fn1812(m, a+672, a+368, a+352, a+336, 10)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	y = 4658604378607845376
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = y
	z = 195
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = z
	A = 4679846943256477696
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = A
	B = 6
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = B
	as = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = at
	Fn1812(m, a+672, a+320, a+304, a+288, 10)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	C = 4678430772279902208
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = C
	D = 195
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = D
	E = 4692282557205577728
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = E
	F = 6
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = F
	au = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = av
	Fn1812(m, a+672, a+272, a+256, a+240, 10)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	G = 4677890912070664192
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = G
	H = 195
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = H
	I = 4692282419766624256
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = I
	J = 6
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = J
	aw = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = ax
	Fn1812(m, a+672, a+224, a+208, a+192, 10)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	K = 4678434070814785536
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = K
	L = 195
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = L
	N = 4692282694644531200
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = N
	O = 6
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = O
	ay = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = az
	Fn1812(m, a+672, a+176, a+160, a+144, 10)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	P = 4658639562979934208
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = P
	Q = 195
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = Q
	R = 4679847493012291584
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = R
	S = 6
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = S
	aA = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = aB
	Fn1812(m, a+672, a+128, a+112, a+96, 10)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	T = 4679845293989036032
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = T
	U = 6
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = U
	aC = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = aD
	aE = *(*int64)(unsafe.Add(b, _consts[71]))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = aE
	aF = *(*int64)(unsafe.Add(b, _consts[72]))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = aF
	Fn1812(m, a+672, a+80, a+64, a+48, 2)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = 4635329916471083008
	ak = *(*int32)(unsafe.Add(b, _consts[73]))
	if ak != 0 {
		goto g
	}
	al = Fn1820(m)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
g:
	V = 6
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = V
	W = 4679801863279738880
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = W
	aG = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a))) = W
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = V
	Fn1812(m, a+672, a+32, a+16, a, 10)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(b, _consts[69]))
	o = ao
b:
	m.G0 = a + 736
	return o
c:
	ab = Fn3698(m, j, i)
	b = m.M
	c = ab
	goto d
e:
	n = k
	goto f
a:
	return 0
}
func Fn2168(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var S, b, T, U, V, W, p, q, r, s, c, t, u, d, X, Y int32
	var Z, aa, v, ab, ac, ad, o, w, x, y, z, ae, af, ag int32
	var ah, ai, e, A, B, C, D, E, F, G float64
	var H, f, aj, ak, al, I, g, am, an, ao, J, K, h, ap, aq, L int64
	var N, i, ar, as, O, j, at, au, av, P, k, aw, ax, ay, Q, l int64
	var az, aA, aB, R, n, aC, aD, aE int64
	_ = W
	S = m.G0
	b = S - 464
	m.G0 = b
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if T != 6 {
		goto c
	}
	ah = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(ah) != 73800 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, _consts[74]))
	switch U {
	case 0:
		goto d
	default:
	case 2:
		goto e
	}
	W = 0
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	ai = *(*float64)(unsafe.Add(a, _consts[75]))
	q = base.I32_trunc_sat_f64_u(ai)
	r = 2147483647
	if uint32(q) < uint32(r) {
		goto f
	}
	s = r
g:
	c = p + s
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	d = *(*int32)(unsafe.Add(a, _consts[76]))
	e = *(*float64)(unsafe.Add(a, _consts[77]))
	switch l2 {
	case 0:
		goto h
	default:
		w = l2
	case 10:
		goto i
	case 11:
		goto j
	case 12:
		goto k
	}
l:
	x = c + w<<3
	y = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if y == -1 {
		goto m
	}
	z = *(*int32)(unsafe.Add(a, uint32(x+8)))
	if z != -1 {
		goto n
	}
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
a:
	m.G0 = b + 464
	return
c:
	Fn3696(m, 42, 60680)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
e:
	Fn3696(m, 42, 60752)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
f:
	s = q
	goto g
i:
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if o != 0 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
k:
	v = base.I32_trunc_sat_f64_u(e)
	ab = *(*int32)(unsafe.Add(a, uint32(p+v)))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(v)
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 0
	D = base.F64_convert_i32_s(ab)
	E = base.F64_convert_i32_s(t)
	if d != 195 {
		goto p
	}
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = D
	O = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = O
	j = 1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = j
	at = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = j
	au = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = av
	Fn2109(m, l0, b+320, b+304, b+288)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	goto a
j:
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(e))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 0
	C = base.F64_convert_i32_s(u)
	if d != 195 {
		goto q
	}
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = C
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = J
	K = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = K
	h = 1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = h
	ap = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	aq = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aq
	Fn2109(m, l0, b+224, b+208, b+192)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	goto a
h:
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(e))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 0
	A = base.F64_convert_i32_s(t)
	B = base.F64_convert_i32_s(u)
	if d != 195 {
		goto r
	}
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = A
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = H
	f = 1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = f
	aj = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	ak = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = al
	Fn2109(m, l0, b+128, b+112, b+96)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	goto a
r:
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = A
	I = 67
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = I
	g = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = g
	am = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g
	an = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ao
	Fn2166(m, l0, b+176, b+160, b+144)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	goto a
q:
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = C
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = L
	N = 67
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = N
	i = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = i
	ar = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = i
	as = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = as
	Fn2166(m, l0, b+272, b+256, b+240)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	goto a
p:
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = D
	P = 67
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = P
	k = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = k
	aw = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	ax = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ay
	Fn2166(m, l0, b+368, b+352, b+336)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	goto a
o:
	if o < 10 {
		w = o
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
n:
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(e))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 0
	F = base.F64_convert_i32_s(z)
	G = base.F64_convert_i32_s(y)
	if d != 195 {
		goto s
	}
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = G
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = F
	Q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Q
	l = 1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = l
	az = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	aA = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b))) = aB
	Fn2109(m, l0, b+32, b+16, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	goto a
s:
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = G
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = F
	R = 67
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = R
	n = 1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = n
	aC = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	aD = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aE
	Fn2166(m, l0, b+80, b+64, b+48)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn2233(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var Z, b, k, aa, ab, z, ac, ad, A, l, ae, af, B, ag, ah, C int32
	var ai, aj, ak, al, am, an, ao, ap int32
	var n, aq, ar, as, at, o, au, av, aw, ax, p, ay, az, aA, aB, q int64
	var aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN int64
	var r, aO, aP, D, E, F, s, aQ, aR, G, H, I, t, aS, aT, J float64
	var K, L, u, aU, aV, N, O, P, aW, aX, c, v, Q, R, g, aY float64
	var aZ, d, w, S, T, h, a0, a1, e, x, U, V, i, a2, a3, f float64
	var y, W, X, j, Y float64
	Z = m.G0
	b = Z - 240
	m.G0 = b
	k = 1
	n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if base.I32_wrap_i64(n) != k {
		z = k
		goto f
	}
	r = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = n
	if n != 1 {
		goto g
	}
	D = r
	E = r
h:
	F = base.F64_sub(E, D)
	z = base.F64_ne(F, F)
f:
	o = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(o) != 1 {
		A = k
		goto i
	}
	s = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	if o != 1 {
		goto j
	}
	G = s
	H = s
k:
	I = base.F64_sub(H, G)
	A = base.F64_ne(I, I)
i:
	l = 1
	p = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if base.I32_wrap_i64(p) != l {
		B = l
		goto l
	}
	t = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = p
	if p != 1 {
		goto m
	}
	J = t
	K = t
n:
	L = base.F64_sub(K, J)
	B = base.F64_ne(L, L)
l:
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if base.I32_wrap_i64(q) != 1 {
		C = l
		goto o
	}
	u = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = q
	if q != 1 {
		goto p
	}
	N = u
	O = u
q:
	P = base.F64_sub(O, N)
	C = base.F64_ne(P, P)
o:
	if A|z|B|C != 0 {
		Y = math.Float64frombits(uint64(0x7ff8000000000000))
		goto r
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ai != 1 {
		goto s
	}
	aW = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = aW
t:
	v = float64(0)
	if base.F64_gt(c, v)|base.F64_lt(c, v) != 1 {
		g = v
		goto b
	}
	if base.F64_ne(base.F64_abs(c), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto u
	}
	g = c
b:
	ak = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ak != 1 {
		goto v
	}
	aY = *(*float64)(unsafe.Add(a, uint32(l2)))
	d = aY
w:
	w = float64(0)
	if base.F64_gt(d, w)|base.F64_lt(d, w) != 1 {
		h = w
		goto c
	}
	if base.F64_ne(base.F64_abs(d), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto x
	}
	h = d
c:
	am = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if am != 1 {
		goto y
	}
	a0 = *(*float64)(unsafe.Add(a, uint32(l3)))
	e = a0
z:
	x = float64(0)
	if base.F64_gt(e, x)|base.F64_lt(e, x) != 1 {
		i = x
		goto d
	}
	if base.F64_ne(base.F64_abs(e), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto A
	}
	i = e
d:
	ao = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if ao != 1 {
		goto B
	}
	a2 = *(*float64)(unsafe.Add(a, uint32(l4)))
	f = a2
C:
	y = float64(0)
	if base.F64_gt(f, y)|base.F64_lt(f, y) != 1 {
		j = y
		goto e
	}
	if base.F64_ne(base.F64_abs(f), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto D
	}
	j = f
e:
	Y = base.F64_add(base.F64_add(base.F64_mul(i, float64(1000)), base.F64_add(base.F64_mul(h, float64(60000)), base.F64_mul(g, float64(3.6e+06)))), j)
r:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = Y
	m.G0 = b + 240
	return
g:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ar
	Fn1524(m, b+224, b+176)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = at
	aO = *(*float64)(unsafe.Add(a, uint32(b)+224))
	Fn1524(m, b+208, b+160)
	a = m.M
	ab = m.ExcPending
	if ab == 0 {
		aP = *(*float64)(unsafe.Add(a, uint32(b)+208))
		D = aP
		E = aO
		goto h
	}
a:
	return
j:
	au = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = av
	Fn1524(m, b+224, b+144)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ax
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+224))
	Fn1524(m, b+208, b+128)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aR = *(*float64)(unsafe.Add(a, uint32(b)+208))
	G = aR
	H = aQ
	goto k
m:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = az
	Fn1524(m, b+224, b+112)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aB
	aS = *(*float64)(unsafe.Add(a, uint32(b)+224))
	Fn1524(m, b+208, b+96)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	aT = *(*float64)(unsafe.Add(a, uint32(b)+208))
	J = aT
	K = aS
	goto n
p:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aD
	Fn1524(m, b+224, b+80)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aF
	aU = *(*float64)(unsafe.Add(a, uint32(b)+224))
	Fn1524(m, b+208, b+64)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aV = *(*float64)(unsafe.Add(a, uint32(b)+208))
	N = aV
	O = aU
	goto q
s:
	aG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aH
	Fn1515(m, b+224, b+48)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aX = *(*float64)(unsafe.Add(a, uint32(b)+224))
	c = aX
	goto t
u:
	Q = float64(0)
	R = base.F64_trunc(c)
	if base.F64_eq(R, Q) != 0 {
		g = Q
		goto b
	}
	g = R
	goto b
v:
	aI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aJ
	Fn1515(m, b+224, b+32)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+224))
	d = aZ
	goto w
x:
	S = float64(0)
	T = base.F64_trunc(d)
	if base.F64_eq(T, S) != 0 {
		h = S
		goto c
	}
	h = T
	goto c
y:
	aK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aL
	Fn1515(m, b+224, b+16)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+224))
	e = a1
	goto z
A:
	U = float64(0)
	V = base.F64_trunc(e)
	if base.F64_eq(V, U) != 0 {
		i = U
		goto d
	}
	i = V
	goto d
B:
	aM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aN
	Fn1515(m, b+224, b)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+224))
	f = a3
	goto C
D:
	W = float64(0)
	X = base.F64_trunc(f)
	if base.F64_eq(X, W) != 0 {
		j = W
		goto e
	}
	j = X
	goto e
}
func Fn2278(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var C, a, D, E, F, g, G, H, e, I, J, K, f, L, N, O int32
	var P, Q int32
	var c, h, i, R, S, T, U, j, V, W, k, X, Y, l, n, Z int64
	var aa, ab, ac, o, p, ad, ae, q, af, ag, r, s, ah, ai, aj, ak int64
	var t, u, al, am, an, ao, ap, aq, ar, as, at, au, v, d, w, x int64
	var av, aw, ax, ay int64
	var az, y, z, aA, A, B, aB, aC float64
	C = m.G0
	a = C - 2672
	m.G0 = a
	if 33030144 <= uint32(a+608) {
		goto f
	}
	D = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(D-(a+608)) < 131073 {
		goto f
	}
	Fn1428(m, a+608)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
f:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = c
	h = 4658498825491578880
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = h
	i = 195
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = c
	R = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = R
	S = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = S
	T = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = T
	U = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = c
	Fn2242(m, l0, a+352, a+336, a+320, a+304, a+288)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	az = *(*float64)(unsafe.Add(b, uint32(l0)))
	g = base.I32_trunc_sat_f64_u(az)
	j = int64(*(*uint32)(unsafe.Add(b, uint32(l0)+8)))
	if j != 0 {
		goto j
	}
	if g == 0 {
		goto g
	}
j:
	V = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = V
	W = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = W
	Fn2277(m, a+2656, a+272)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	if 1 < uint64(k+-1) {
		goto k
	}
	y = *(*float64)(unsafe.Add(b, uint32(a)+2656))
	z = float64(0)
	if base.F64_gt(y, z)|base.F64_lt(y, z) != 1 {
		goto b
	}
g:
	m.G0 = a + 2672
	return
a:
	return
b:
	e = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if e < 6 {
		goto c
	}
	aA = *(*float64)(unsafe.Add(b, uint32(l2)))
	if base.B2i32(e == 7)&base.B2i32(base.I32_trunc_sat_f64_u(aA) == 0) != 0 {
		goto c
	}
	if e|128 == 195 {
		goto c
	}
	l = 195
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = l
	n = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = n
	Z = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = l
	Fn1766(m, a+592, a+240, a+224)
	b = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
l:
	o = 195
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = o
	p = 4690647445976121344
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = o
	ad = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = ae
	Fn1711(m, a+576, a+208, a+192)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	if 1 < uint64(q+-1) {
		goto m
	}
	A = *(*float64)(unsafe.Add(b, uint32(l3)))
	B = float64(0)
	if base.F64_gt(A, B)|base.F64_lt(A, B) == 1 {
		goto h
	}
i:
	f = base.I32_wrap_i64(j)
	if f < 6 {
		goto d
	}
	if base.B2i32(f == 7)&base.B2i32(g == 0) != 0 {
		goto d
	}
	if f|128 == 195 {
		goto d
	}
	r = 195
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = r
	s = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = s
	ah = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = r
	Fn1766(m, a+544, a+160, a+144)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
n:
	t = 195
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = t
	u = 4690651019388911616
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = t
	al = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = al
	am = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = am
	Fn1711(m, a+560, a+128, a+112)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(b, uint32(a)+584))
	if an != 1 {
		goto e
	}
	ao = *(*int64)(unsafe.Add(b, uint32(a)+568))
	if ao != 1 {
		goto e
	}
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = 1
	aB = *(*float64)(unsafe.Add(b, uint32(a)+576))
	aC = *(*float64)(unsafe.Add(b, uint32(a)+560))
	*(*float64)(unsafe.Add(b, uint32(a)+544)) = base.F64_add(aB, aC)
o:
	v = 6
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = v
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = d
	w = 7
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = d
	x = 4679806811082063872
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = w
	av = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = d
	Fn1516(m, a+416, a+64, a+48, a+32, a+16)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a))) = ay
	Fn3694(m, a)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if k == 0 {
		goto b
	}
	X = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = Y
	H = Fn3682(m, a+256)
	b = m.M
	if H != 0 {
		goto g
	}
	goto b
c:
	ab = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = ac
	goto l
e:
	ap = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = as
	Fn1975(m, a+2656, a+96, a+80)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = at
	au = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = au
	goto o
h:
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = 0
	goto e
m:
	if q == 0 {
		goto i
	}
	af = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = af
	ag = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = ag
	K = Fn3682(m, a+176)
	b = m.M
	if K == 0 {
		goto i
	}
	goto h
d:
	aj = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = aj
	ak = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = ak
	goto n
}
func Fn2348(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, b, F, G, H, I, J, K, L, N, O, P, Q, R, e, i int32
	var j, k, h, f, S, T, U, d, g, l, V, W, X, Y, Z, aa int32
	var n, o, ab, ac int32
	var c, p, ad, ae, af, ag, ah, q, ai, aj, ak, al, am, r, an, ao int64
	var ap, aq, ar, s, as, at, au, av, aw, t, u, ax, ay, az, aA, aB int64
	var aC, aD, aE, aF, v, aG, aH, aI, aJ, aK, w, x, aL, aM, y, aN int64
	var aO, aP, aQ, aR, z, A, aS, aT int64
	var aU, aV, aW, aX, B, aY, aZ, a0, C, a1, D, a2 float64
	E = m.G0
	b = E - 2448
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(F-(b+384)) < 131073 {
		goto f
	}
	Fn1428(m, b+384)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
f:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = 4634274385308418048
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = p
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ad != p {
		goto n
	}
	aU = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(aU, float64(65)) != 0 {
		goto g
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = 4640959416005296128
	r = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = r
	an = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if an != r {
		goto o
	}
	aW = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(aW, float64(192)) != 0 {
		goto h
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = 4638707616191610880
	u = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = u
	ax = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ax != u {
		goto p
	}
	aY = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_lt(aY, float64(128)) != 0 {
		goto i
	}
q:
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	i = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	j = 72
	k = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[16]))))
	h = i * 12
	f = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[17])))
	S = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[18])))
	if uint32(S) <= uint32(f) {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[17]))) = f + k
	T = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*uint8)(unsafe.Add(a, uint32(T+int32(uint32(f)>>4)))) = uint8(j)
	d = f
s:
	g = e + d
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = d + 16
	l = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = l
	aE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aF
	Fn3770(m, d, l, b+80)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(d)
	v = 72
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	aG = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aG
	Fn1696(m, b+368, b+64)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aI
	Fn2077(m, b+352, b+48)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if X != 72 {
		goto t
	}
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+368))
	Y = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(aZ))))
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+352))
	Z = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(a0))))
	D = base.F64_convert_i32_u(Z)
	o = Y
u:
	if base.F64_eq(D, base.F64_convert_i32_s(o)) != 0 {
		goto j
	}
k:
	aN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aO
v:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aQ
d:
	m.G0 = b + 2448
	return
a:
	return
e:
	z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = z
	A = 4629700416936869888
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = A
	aS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = z
	Fn1975(m, l0, b+144, b+128)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto d
l:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	a2 = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(a2, float64(32))
	goto d
m:
	aR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aR != 1 {
		goto e
	}
	goto l
g:
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = 4636033603912859648
	q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = q
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ai != q {
		goto w
	}
	aV = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_le(aV, float64(90)) == 0 {
		goto c
	}
	goto m
n:
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ah
	H = Fn3802(m, b+272, b+256)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if 1 < uint32(H) {
		goto c
	}
	goto g
w:
	aj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = am
	J = Fn3802(m, b+240, b+224)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J < 1 {
		goto m
	}
	goto c
h:
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = 4642014947167961088
	s = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = s
	as = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if as != s {
		goto x
	}
	aX = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_le(aX, float64(222)) == 0 {
		goto b
	}
y:
	B = *(*float64)(unsafe.Add(a, uint32(l1)))
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if t != 1 {
		goto z
	}
	if base.F64_ne(B, float64(215)) != 0 {
		goto l
	}
	goto b
o:
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ar
	L = Fn3802(m, b+208, b+192)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 1 < uint32(L) {
		goto b
	}
	goto h
x:
	at = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aw
	O = Fn3802(m, b+176, b+160)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if 0 < O {
		goto b
	}
	goto y
z:
	if base.I32_wrap_i64(t) != 1 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(B) != 215 {
		goto e
	}
	goto b
i:
	aC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aD
	goto d
p:
	ay = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aB
	Q = Fn3802(m, b+112, b+96)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != -1 {
		goto q
	}
	goto i
r:
	U = Fn3698(m, k, j)
	a = m.M
	d = U
	goto s
j:
	x = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = x
	aL = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aM
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = y
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	Fn2479(m, b+336, b+16, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto v
A:
	if base.I32_wrap_i64(w) != 1 {
		goto k
	}
	if n != base.I32_trunc_sat_f64_u(C) {
		goto k
	}
	goto j
t:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aK
	Fn2466(m, b+2432, b+32)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+368))
	n = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(a1))))
	w = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	if w != 1 {
		goto A
	}
	D = C
	o = n
	goto u
}
func Fn2361(m *base.Module) {
	a := m.M
	var U, b, j, k, h, f, V, W, X, Y, g, Z, l, aa, n, ab int32
	var ac, o, e, p, ad, q, ae, af, ag, ah, ai, r, aj, c, ak, al int32
	var am, an, s, t, ao, u, ap, aq, v, ar, w, as, x, at, au, y int32
	var z, av, A, aw, B, C, ax, D, ay, az, E, aA, aB, aC, F, aD int32
	var G, aE int32
	var H, I, aF, aG, J, aH, d, K, aI, aJ, L, N, aK, aL, O, aM int64
	var aN, aO, aP, aQ, P, aR, aS, aT, Q, aU, aV, aW, R, aX, aY, aZ int64
	var S, a0, a1, a2, i, T, a3, a4, a5 int64
	var a6, a7, a8 float64
	_, _, _, _, _, _ = af, ag, ai, aq, au, az
	U = m.G0
	b = U - 288
	m.G0 = b
	j = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(j<<1)+uint32(_consts[16]))))
	h = j * 12
	f = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[17])))
	V = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[18])))
	if uint32(V) <= uint32(f) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[17]))) = f + k
	W = *(*int32)(unsafe.Add(a, _consts[19]))
	X = 37
	*(*uint8)(unsafe.Add(a, uint32(W+int32(uint32(f)>>4)))) = uint8(X)
	g = f
c:
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(Z+g))) = 0
	l = 0
	aa = *(*int32)(unsafe.Add(a, _consts[1]))
	n = aa + g + l
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(l)
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ab+g)+4)) = 1
	H = 6
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = H
	I = 4692265789653254144
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = H
	Fn2331(m, b+256, b+176)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, _consts[78])) = aF
	o = 0
	aG = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, _consts[79])) = aG
	e = *(*int32)(unsafe.Add(a, _consts[80]))
	p = Fn3676(m, o, 6)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, _consts[1]))
	q = p + ad
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(q))) = e + 52
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(p)
	J = 6
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = J
	aH = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aH
	Fn2331(m, b+256, b+160)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = 8
	d = 195
	*(*int64)(unsafe.Add(a, _consts[81])) = d
	ag = 0
	*(*int64)(unsafe.Add(a, _consts[82])) = 4690127376976183296
	*(*int64)(unsafe.Add(a, _consts[83])) = d
	*(*int64)(unsafe.Add(a, _consts[84])) = 4690127789293043712
	K = 4690128064170950656
	*(*int64)(unsafe.Add(a, _consts[85])) = K
	*(*int64)(unsafe.Add(a, _consts[86])) = d
	aI = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, _consts[87])) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, _consts[88])) = aJ
	L = 4690139609043042304
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	N = 4690139746481995776
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = N
	Fn2022(m, b+272, b+144, b+128, b+112)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, _consts[86]))
	ai = 0
	a6 = *(*float64)(unsafe.Add(a, _consts[85]))
	r = 9
	Fn1512(m, b+256, r)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, _consts[1]))
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+256))
	c = aj + base.I32_trunc_sat_f64_u(a7)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4690135898191298560
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4690132737095368704
	ak = 50115
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(ak)
	a8 = *(*float64)(unsafe.Add(a, uint32(b)+272))
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = a8
	aL = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 4690140021359902720
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(aL)
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 4690140296237809664
	al = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(al)
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 4690141533188390912
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 4690141808066297856
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = 4690142220383158272
	*(*float64)(unsafe.Add(a, uint32(c)+96)) = a6
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = -1010580541
	*(*uint8)(unsafe.Add(a, uint32(c)+88)) = uint8(aK)
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(r)
	am = Fn3776(m, 372672)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(am)
	O = 72
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = O
	aM = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aO
	Fn2021(m, b+192, b+96, 1717640, b+80)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	s = 0
	aP = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, _consts[89])) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, _consts[90])) = aQ
	t = Fn3676(m, s, 6)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, _consts[1]))
	u = t + ao
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(u))) = e + 54
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(t)
	P = 6
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
	aR = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aR
	Fn2331(m, b+192, b+64)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = 8
	aS = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, _consts[91])) = aS
	v = 0
	aT = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, _consts[92])) = aT
	ar = Fn3776(m, 372976)
	a = m.M
	*(*int64)(unsafe.Add(a, _consts[93])) = 72
	*(*float64)(unsafe.Add(a, _consts[94])) = base.F64_convert_i32_u(ar)
	w = Fn3676(m, v, 6)
	a = m.M
	as = *(*int32)(unsafe.Add(a, _consts[1]))
	x = w + as
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(x))) = e + 59
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(w)
	Q = 6
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	aU = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aU
	Fn2331(m, b+192, b+48)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = 8
	aV = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, _consts[95])) = aV
	y = 0
	aW = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, _consts[96])) = aW
	*(*int64)(unsafe.Add(a, _consts[97])) = 195
	*(*int64)(unsafe.Add(a, _consts[98])) = 4690155002205831168
	z = Fn3676(m, y, 6)
	a = m.M
	av = *(*int32)(unsafe.Add(a, _consts[1]))
	A = z + av
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(A))) = e + 64
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(z)
	R = 6
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = R
	aX = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aX
	Fn2329(m, b+192, b+32)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, _consts[99])) = aY
	B = 0
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, _consts[100])) = aZ
	C = Fn3676(m, B, 6)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, _consts[1]))
	D = C + ax
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(D))) = e + 65
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(C)
	S = 6
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = S
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a0
	Fn2329(m, b+192, b+16)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = 8
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, _consts[101])) = a1
	E = 0
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, _consts[102])) = a2
	aA = Fn3776(m, 374320)
	a = m.M
	i = 72
	*(*int64)(unsafe.Add(a, _consts[103])) = i
	*(*float64)(unsafe.Add(a, _consts[104])) = base.F64_convert_i32_u(aA)
	aB = Fn3776(m, 374504)
	a = m.M
	*(*int64)(unsafe.Add(a, _consts[105])) = i
	*(*float64)(unsafe.Add(a, _consts[106])) = base.F64_convert_i32_u(aB)
	aC = Fn3776(m, 375176)
	a = m.M
	*(*int64)(unsafe.Add(a, _consts[107])) = i
	*(*float64)(unsafe.Add(a, _consts[108])) = base.F64_convert_i32_u(aC)
	F = Fn3676(m, E, 6)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, _consts[1]))
	G = F + aD
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(G))) = e + 66
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(F)
	T = 6
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = T
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b))) = a3
	Fn2329(m, b+192, b)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, _consts[109])) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, _consts[110])) = a5
	m.G0 = b + 288
	return
b:
	Y = Fn3698(m, k, 37)
	a = m.M
	g = Y
	goto c
a:
	return
}
func Fn2460(m *base.Module) {
	a := m.M
	var z, p, A, f, d, B, C, g, k, D, h, q, b, E, c, F int32
	var G, H, I, J, K, L, N, r, l, s, O, n, o, t, u, P int32
	var i, v, Q, R, w int32
	var S, j, T, x, e, U, y int64
	var V, W, X, Y, Z, aa, ab, ac float64
	z = 0
	p = *(*int32)(unsafe.Add(a, _consts[111]))
	if p == z {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	f = p
d:
	d = *(*int32)(unsafe.Add(a, uint32(f)+116))
	if d == 0 {
		b = f
		goto e
	}
	if 1 <= d {
		goto f
	}
	q = 0
g:
	if q == 0 {
		goto h
	}
	b = A + d
e:
	E = m.G0
	c = E - 16
	m.G0 = c
	V = *(*float64)(unsafe.Add(a, uint32(b)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn3708(m, V, F)
	a = m.M
	W = *(*float64)(unsafe.Add(a, uint32(b)+16))
	G = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn3708(m, W, G)
	a = m.M
	X = *(*float64)(unsafe.Add(a, uint32(b)+32))
	H = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn3708(m, X, H)
	a = m.M
	Y = *(*float64)(unsafe.Add(a, uint32(b)+48))
	I = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn3708(m, Y, I)
	a = m.M
	Z = *(*float64)(unsafe.Add(a, uint32(b)+64))
	J = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn3708(m, Z, J)
	a = m.M
	aa = *(*float64)(unsafe.Add(a, uint32(b)+80))
	K = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn3708(m, aa, K)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if L != 1 {
		goto i
	}
	ab = *(*float64)(unsafe.Add(a, uint32(b)+96))
	N = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn3708(m, ab, N)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if uint32(r) < 2 {
		goto j
	}
	Fn3708(m, base.F64_convert_i32_u(r), 72)
	a = m.M
j:
	l = b + 168
	s = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if s < 1 {
		goto k
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+128))
	n = l + O
	o = s
	t = 0
l:
	e = *(*int64)(unsafe.Add(a, uint32(n)))
	if uint64(e) < 18444492273895866368 {
		i = o
		goto b
	}
	if e&4398046511104 == 0 {
		goto m
	}
	Fn3677(m, c, e)
	a = m.M
	U = *(*int64)(unsafe.Add(a, uint32(c)+8))
	y = U
n:
	u = base.I32_wrap_i64(y)
	if uint32(u) < 3 {
		i = o
		goto b
	}
	ac = *(*float64)(unsafe.Add(a, uint32(c)))
	Fn3708(m, ac, u)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(b)+132))
	i = P
b:
	v = t + 1
	if v < i {
		n = n + 8
		o = i
		t = v
		goto l
	}
k:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if Q != 2 {
		goto o
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+128))
	Fn3763(m, l, l+R)
	a = m.M
o:
	m.G0 = c + 16
h:
	w = *(*int32)(unsafe.Add(a, uint32(f)+112))
	if w != 0 {
		f = w
		goto d
	}
c:
	return
f:
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[53]))
	g = C + int32(uint32(d)>>5)&67108832
	S = *(*int64)(unsafe.Add(a, uint32(g)))
	j = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(d)>>4))) % 64)
	if S&j == 0 {
		h = B
		goto a
	}
	k = 0
	D = *(*int32)(unsafe.Add(a, _consts[112]))
	if D == k {
		goto p
	}
	T = *(*int64)(unsafe.Add(a, uint32(g)+16))
	if T&j == 0 {
		h = k
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[113])) = 1
p:
	x = *(*int64)(unsafe.Add(a, uint32(g)+8))
	if x&j != 0 {
		h = k
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = x | j
	h = 1
a:
	q = h
	goto g
m:
	*(*float64)(unsafe.Add(a, uint32(c))) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	y = int64(uint64(e)>>43) & 255
	goto n
}
func Fn2485(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var p, b, q, r, s, t, u, v, w, x, h, i, y, z, A, B int32
	var C, D, E, j, k, F, G, H, f, I, J, K, g, L, N, O int32
	var c, P, Q, l, R, S, T, U, V, W, X, Y, Z, aa, ab, ac int64
	var d, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar int64
	var as, at, au, av, aw, ax, ay, az, aA, e, aB, aC, aD, aE, aF, aG int64
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ int64
	var n, o, aR, aS float64
	_, _ = J, N
	p = m.G0
	b = p - 2608
	m.G0 = b
	if 33030144 <= uint32(b+528) {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(q-(b+528)) < 131073 {
		goto c
	}
	Fn1428(m, b+528)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch s + -12 {
	case 0:
		goto g
	default:
	case 19:
		goto h
	}
	ar = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = as
	Fn3808(m, b+496, b+144, 3128, 1724272)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if C == 6 {
		goto i
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aA
	Fn2469(m, b+448, b+128, b+112, b+96, b+80)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
d:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aI
e:
	m.G0 = b + 2608
	return
a:
	return
f:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aQ
	goto e
b:
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aO
	Fn2128(m, b+512, b+192, b+176, b+160)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto f
j:
	K = m.G0
	g = K - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 33561488
	*(*int32)(unsafe.Add(a, uint32(g))) = 33561850
	L = *(*int32)(unsafe.Add(a, _consts[58]))
	N = Fn3670(m, L, 33561868, g)
	a = m.M
	Fn2090(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	H = m.G0
	f = H - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 33561488
	*(*int32)(unsafe.Add(a, uint32(f))) = 33561850
	I = *(*int32)(unsafe.Add(a, _consts[58]))
	J = Fn3670(m, I, 33561868, f)
	a = m.M
	Fn2090(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	al = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aq
	Fn2227(m, l0, b+432, b+416, b+400)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto e
g:
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = Q
	Fn1928(m, b+464, b+384)
	a = m.M
	l = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if 1 < uint64(l+-1) {
		goto l
	}
	n = *(*float64)(unsafe.Add(a, uint32(b)+464))
	o = float64(0)
	if base.F64_gt(n, o)|base.F64_lt(n, o) != 1 {
		goto b
	}
m:
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = U
	Fn3808(m, b+480, b+352, 3128, 1724200)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if v == 6 {
		goto n
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ac
	Fn2469(m, b+448, b+336, b+320, b+304, b+288)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
o:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ak
	goto f
l:
	if l == 0 {
		goto b
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = S
	t = Fn3682(m, b+368)
	a = m.M
	if t == 0 {
		goto b
	}
	goto m
n:
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	aR = *(*float64)(unsafe.Add(a, uint32(b)+480))
	h = base.I32_trunc_sat_f64_u(aR)
	i = *(*int32)(unsafe.Add(a, uint32(x+h)))
	if 2647 <= uint32(i) {
		goto k
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = d
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	y = *(*int32)(unsafe.Add(a, uint32(i<<2)+uint32(_consts[114])))
	m.T0[y].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+448, base.I64_extend_i32_u(h)|8589934592, b+272, b+256, b+240, b+224, b+208)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto o
i:
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	aS = *(*float64)(unsafe.Add(a, uint32(b)+496))
	j = base.I32_trunc_sat_f64_u(aS)
	k = *(*int32)(unsafe.Add(a, uint32(E+j)))
	if 2647 <= uint32(k) {
		goto j
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = e
	aB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	F = *(*int32)(unsafe.Add(a, uint32(k<<2)+uint32(_consts[114])))
	m.T0[F].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+448, base.I64_extend_i32_u(j)|8589934592, b+64, b+48, b+32, b+16, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn3782(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bx, by, z, c, l, av, e, d, A, aw, bz, bA, ax, bB, ay, R int32
	var bC, bD, bE, r, bF, bG, bH, az, s, bI, bJ, bK, aA, t, bL, bM int32
	var bN, aB, u, bO, bP, bQ, aC, v, bR, bS, bT, aD, w, bU, bV, bW int32
	var aE, aF, g, f, aG, S, bX, T, B, U, V, b, aH, aI, aJ, bY int32
	var n, x, bZ, b0, b1, W, b2, C, X, h, b3, b4, b5, aK, aL, aM int32
	var b6, b7, D, b8, b9, ca, cb, aN, aO, Y, E, cc, cd, ce, o, y int32
	var cf, cg, ch, Z, ci, F, aa, i, cj, ck, cl, aP, aQ, aR, cm, cn int32
	var G, co, cp, cq, cr, j, p, aS, ab, aT, ac, H, I, J, cs, aU int32
	var ct, aV, cu, cv, ad, ae, aW, af, ag, aX, cw, aY, aZ, a0, cx, cy int32
	var ah, a1, a2, q, k, a3, a4, a5, ai, a6, aj, K, L, N, cz, a7 int32
	var cA, a8, cB, cC, ak, al, a9, ba, am, an, bb, cD, bc, cE int32
	var cF, cG float64
	var cH, cI, ao, bd, O, cJ, cK, be, ap, cL, cM, bf, bg, aq, bh, ar int64
	var bi, bj, P, bk, bl, bm, cN, cO, cP, bn, as, cQ, cR, bo, bp, at int64
	var bq, au, br, bs, Q, bt, bu, bv, cS, bw int64
	_, _, _, _, _, _, _ = b0, b8, cb, cg, co, cr, cx
	bx = 0
	by = m.G0
	z = by - 16
	m.G0 = z
	cF = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = base.I32_trunc_sat_f64_u(cF)
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = c
	cG = *(*float64)(unsafe.Add(a, uint32(l2)))
	l = base.I32_trunc_sat_f64_u(cG)
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = l
	av = *(*int32)(unsafe.Add(a, _consts[1]))
	e = *(*int32)(unsafe.Add(a, uint32(av+l)))
	if e != 0 {
		goto p
	}
	cH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cI
q:
	m.G0 = z + 16
	return
p:
	d = *(*int32)(unsafe.Add(a, uint32(av+c)))
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bd = 67
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	A = base.B2i32(ao == bd) | base.B2i32(O == bd)
	aw = 0
	bz = *(*int32)(unsafe.Add(a, _consts[115]))
	if bz == aw {
		ay = bx
		R = aw
		goto r
	}
	bA = 0
	ax = 8
	bB = *(*int32)(unsafe.Add(a, _consts[116]))
	if bB == c {
		g = ax
		f = bA
		goto a
	}
	ay = 1
	R = ax
r:
	bC = 0
	bD = *(*int32)(unsafe.Add(a, _consts[117]))
	if bD == bC {
		r = ay
		goto s
	}
	bE = *(*int32)(unsafe.Add(a, _consts[118]))
	if bE == c {
		goto t
	}
	r = R
s:
	bF = 0
	bG = *(*int32)(unsafe.Add(a, _consts[119]))
	if bG == bF {
		goto u
	}
	bH = *(*int32)(unsafe.Add(a, _consts[120]))
	if bH == c {
		goto v
	}
	s = r
w:
	bI = 0
	bJ = *(*int32)(unsafe.Add(a, _consts[121]))
	if bJ == bI {
		goto x
	}
	bK = *(*int32)(unsafe.Add(a, _consts[122]))
	if bK != c {
		t = s
		goto h
	}
	g = s
	f = 3
a:
	aG = 0
	S = e + d
	bX = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[115])))
	if uint32(bX) < uint32(S) {
		T = S
		B = g
		U = f
		V = aG
		goto f
	}
	if base.B2i32(ao == 195)&base.B2i32(O == 67) != 0 {
		T = S
		B = g
		U = f
		V = aG
		goto f
	}
	q = c
y:
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	a3 = k + q + 4
	if A != 0 {
		goto z
	}
	if e == 0 {
		goto A
	}
	base.MemoryCopy(m, a3+d, k+l+4, e)
A:
	bw = 195
B:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bw
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(q)
	cE = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(cE+q))) = e + d
	goto q
f:
	if A != 0 {
		goto C
	}
	b = 195
D:
	aH = T<<1 + 16
	aI = aH << (uint(A) % 32)
	aJ = int32(int64(aI) + int64(int32(4)))
	if uint32(aJ) < 8193 {
		goto E
	}
	bY = m.G0
	n = bY - 32
	m.G0 = n
	x = aJ
i:
	bZ = *(*int32)(unsafe.Add(a, _consts[51]))
	if bZ != 0 {
		goto F
	}
	Fn3700(m)
	a = m.M
	goto i
t:
	g = R
	f = 1
	goto a
u:
	if r == 8 {
		goto G
	}
	az = r
H:
	s = az
	goto w
v:
	g = r
	f = 2
	goto a
G:
	az = 2
	goto H
h:
	bL = 0
	bM = *(*int32)(unsafe.Add(a, _consts[123]))
	if bM == bL {
		goto I
	}
	bN = *(*int32)(unsafe.Add(a, _consts[124]))
	if bN != c {
		u = t
		goto j
	}
	g = t
	f = 4
	goto a
x:
	if s == 8 {
		goto J
	}
	aA = s
K:
	t = aA
	goto h
J:
	aA = 3
	goto K
j:
	bO = 0
	bP = *(*int32)(unsafe.Add(a, _consts[125]))
	if bP == bO {
		goto L
	}
	bQ = *(*int32)(unsafe.Add(a, _consts[126]))
	if bQ != c {
		v = u
		goto k
	}
	g = u
	f = 5
	goto a
I:
	if t == 8 {
		goto M
	}
	aB = t
N:
	u = aB
	goto j
M:
	aB = 4
	goto N
k:
	bR = 0
	bS = *(*int32)(unsafe.Add(a, _consts[127]))
	if bS == bR {
		goto O
	}
	bT = *(*int32)(unsafe.Add(a, _consts[128]))
	if bT != c {
		w = v
		goto l
	}
	g = v
	f = 6
	goto a
L:
	if u == 8 {
		goto P
	}
	aC = u
Q:
	v = aC
	goto k
P:
	aC = 5
	goto Q
l:
	bU = 0
	bV = *(*int32)(unsafe.Add(a, _consts[129]))
	if bV == bU {
		goto R
	}
	bW = *(*int32)(unsafe.Add(a, _consts[130]))
	if bW != c {
		aF = w
		goto m
	}
	g = w
	f = 7
	goto a
O:
	if v == 8 {
		goto S
	}
	aD = v
T:
	w = aD
	goto l
S:
	aD = 6
	goto T
m:
	T = e + d
	B = aF
	U = 8
	V = 1
	goto f
R:
	if w == 8 {
		goto U
	}
	aE = w
V:
	aF = aE
	goto m
U:
	aE = 7
	goto V
C:
	b = 67
	goto D
g:
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	if ao != 195 {
		goto n
	}
	if O != 67 {
		goto n
	}
	if d == 0 {
		goto b
	}
	aS = d & 3
	if uint32(d) < 4 {
		ae = 0
		goto W
	}
	ab = j
	aT = 0
	ac = c
X:
	H = p + ab
	I = 4
	J = p + ac
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(J+I))))
	*(*uint16)(unsafe.Add(a, uint32(H+I))) = uint16(cs)
	aU = 6
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(J+5))))
	*(*uint16)(unsafe.Add(a, uint32(H+aU))) = uint16(ct)
	aV = 8
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(J+aU))))
	*(*uint16)(unsafe.Add(a, uint32(H+aV))) = uint16(cu)
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(J+7))))
	*(*uint16)(unsafe.Add(a, uint32(H+10))) = uint16(cv)
	ad = aT + I
	if d&-4 != ad {
		ab = ab + aV
		aT = ad
		ac = ac + I
		goto X
	}
	if aS == 0 {
		goto b
	}
	ae = ad
W:
	aW = 4
	af = ae + c + p + aW
	ag = j + ae<<1 + p + aW
	aX = aS
Y:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	*(*uint16)(unsafe.Add(a, uint32(ag))) = uint16(cw)
	aY = aX + -1
	if aY != 0 {
		af = af + 1
		ag = ag + 2
		aX = aY
		goto Y
	}
b:
	if V == 0 {
		a1 = U
		goto Z
	}
	cx = 0
	cy = *(*int32)(unsafe.Add(a, _consts[131]))
	if B == 8 {
		goto aa
	}
	ah = B
ab:
	*(*int32)(unsafe.Add(a, _consts[131])) = ah
	a1 = ah
Z:
	a2 = a1 << 2
	*(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[115]))) = aH
	*(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[116]))) = j
	q = j
	goto y
E:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(int32(int64(aI)+int64(int32(11))))>>3))+uint32(_consts[55]))))
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(aN<<1)+uint32(_consts[16]))))
	Y = aN * 12
	E = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[17])))
	cc = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[18])))
	if uint32(cc) <= uint32(E) {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[17]))) = E + aO
	cd = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*uint8)(unsafe.Add(a, uint32(cd+int32(uint32(E)>>4)))) = uint8(b)
	j = E
	goto g
ad:
	j = D
	goto g
ae:
	b8 = 0
	b9 = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(n+16))) = b9
	*(*int32)(unsafe.Add(a, uint32(n))) = x
	cN = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = int64(uint64(cN) >> 20)
	ca = *(*int32)(unsafe.Add(a, _consts[58]))
	cb = Fn3670(m, ca, 33562026, n)
	a = m.M
	Fn2090(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = n + 32
	goto ad
af:
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[17]))) = h + C
	b4 = 0
	b5 = *(*int32)(unsafe.Add(a, _consts[19]))
	if b == 250 {
		goto ag
	}
	aK = b4
ah:
	if uint32(b) < 196 {
		goto ai
	}
	aL = aK
aj:
	if b != 0 {
		goto ak
	}
	aM = -2
al:
	*(*uint8)(unsafe.Add(a, uint32(b5+int32(uint32(h)>>4)))) = uint8(aM)
	if b != 0 {
		D = h
		goto c
	}
	if C == 0 {
		D = h
		goto c
	}
	b6 = 0
	b7 = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, b7+h, b6, C)
	D = h
	goto c
F:
	b0 = 0
	cJ = *(*int64)(unsafe.Add(a, _consts[59]))
	cK = *(*int64)(unsafe.Add(a, _consts[60]))
	be = cJ + cK
	ap = int64(*(*uint32)(unsafe.Add(a, _consts[61])))
	cL = *(*int64)(unsafe.Add(a, _consts[62]))
	if cL < 51 {
		ar = ap
		goto am
	}
	cM = *(*int64)(unsafe.Add(a, _consts[63]))
	bf = cM << 1
	bg = 134217728
	if bf < bg {
		goto an
	}
	aq = bg
ao:
	if ap < aq {
		goto ap
	}
	bh = ap
aq:
	ar = bh
am:
	bi = 134217728
	bj = int64(*(*uint32)(unsafe.Add(a, _consts[56])))
	if uint64(bj) < uint64(bi) {
		goto ar
	}
	P = 0
as:
	bk = 1048576
	if uint64(bk) < uint64(P) {
		goto at
	}
	bl = bk
au:
	if uint64(P) < uint64(ar) {
		goto av
	}
	bm = ar
aw:
	if be < bm {
		goto ax
	}
	*(*int64)(unsafe.Add(a, _consts[59])) = 0
	Fn3719(m, be)
	a = m.M
ax:
	if uint32(x) < 8193 {
		goto ay
	}
	b1 = Fn3720(m, x, b)
	a = m.M
	D = b1
	goto c
an:
	aq = bf
	goto ao
ap:
	bh = aq
	goto aq
ar:
	P = int64(uint64(bi-bj) >> 2)
	goto as
at:
	bl = P
	goto au
av:
	bm = bl
	goto aw
ay:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(x+7)>>3))+uint32(_consts[55]))))
	b2 = Fn3718(m, W)
	a = m.M
	if b2 == 0 {
		goto ae
	}
	C = int32(*(*uint16)(unsafe.Add(a, uint32(W<<1)+uint32(_consts[16]))))
	X = W * 12
	h = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[17])))
	b3 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[18])))
	if uint32(b3) <= uint32(h) {
		x = C
		goto i
	}
	goto af
ag:
	aK = b
	goto ah
ai:
	aL = b
	goto aj
ak:
	aM = aL
	goto al
ac:
	ce = m.G0
	o = ce - 32
	m.G0 = o
	y = aO
o:
	cf = *(*int32)(unsafe.Add(a, _consts[51]))
	if cf != 0 {
		goto az
	}
	Fn3700(m)
	a = m.M
	goto o
aA:
	j = G
	goto g
aB:
	co = 0
	cp = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(o+16))) = cp
	*(*int32)(unsafe.Add(a, uint32(o))) = y
	cS = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = int64(uint64(cS) >> 20)
	cq = *(*int32)(unsafe.Add(a, _consts[58]))
	cr = Fn3670(m, cq, 33562026, o)
	a = m.M
	Fn2090(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = o + 32
	goto aA
aC:
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[17]))) = i + F
	ck = 0
	cl = *(*int32)(unsafe.Add(a, _consts[19]))
	if b == 250 {
		goto aD
	}
	aP = ck
aE:
	if uint32(b) < 196 {
		goto aF
	}
	aQ = aP
aG:
	if b != 0 {
		goto aH
	}
	aR = -2
aI:
	*(*uint8)(unsafe.Add(a, uint32(cl+int32(uint32(i)>>4)))) = uint8(aR)
	if b != 0 {
		G = i
		goto d
	}
	if F == 0 {
		G = i
		goto d
	}
	cm = 0
	cn = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, cn+i, cm, F)
	G = i
	goto d
az:
	cg = 0
	cO = *(*int64)(unsafe.Add(a, _consts[59]))
	cP = *(*int64)(unsafe.Add(a, _consts[60]))
	bn = cO + cP
	as = int64(*(*uint32)(unsafe.Add(a, _consts[61])))
	cQ = *(*int64)(unsafe.Add(a, _consts[62]))
	if cQ < 51 {
		au = as
		goto aJ
	}
	cR = *(*int64)(unsafe.Add(a, _consts[63]))
	bo = cR << 1
	bp = 134217728
	if bo < bp {
		goto aK
	}
	at = bp
aL:
	if as < at {
		goto aM
	}
	bq = as
aN:
	au = bq
aJ:
	br = 134217728
	bs = int64(*(*uint32)(unsafe.Add(a, _consts[56])))
	if uint64(bs) < uint64(br) {
		goto aO
	}
	Q = 0
aP:
	bt = 1048576
	if uint64(bt) < uint64(Q) {
		goto aQ
	}
	bu = bt
aR:
	if uint64(Q) < uint64(au) {
		goto aS
	}
	bv = au
aT:
	if bn < bv {
		goto aU
	}
	*(*int64)(unsafe.Add(a, _consts[59])) = 0
	Fn3719(m, bn)
	a = m.M
aU:
	if uint32(y) < 8193 {
		goto aV
	}
	ch = Fn3720(m, y, b)
	a = m.M
	G = ch
	goto d
aK:
	at = bo
	goto aL
aM:
	bq = at
	goto aN
aO:
	Q = int64(uint64(br-bs) >> 2)
	goto aP
aQ:
	bu = Q
	goto aR
aS:
	bv = bu
	goto aT
aV:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(y+7)>>3))+uint32(_consts[55]))))
	ci = Fn3718(m, Z)
	a = m.M
	if ci == 0 {
		goto aB
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(Z<<1)+uint32(_consts[16]))))
	aa = Z * 12
	i = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[17])))
	cj = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[18])))
	if uint32(cj) <= uint32(i) {
		y = F
		goto o
	}
	goto aC
aD:
	aP = b
	goto aE
aF:
	aQ = b
	goto aG
aH:
	aR = aQ
	goto aI
n:
	aZ = d << (uint(A) % 32)
	if aZ == 0 {
		goto b
	}
	a0 = 4
	base.MemoryCopy(m, p+j+a0, p+c+a0, aZ)
	goto b
aa:
	ah = cy
	goto ab
z:
	if O != 67 {
		goto aW
	}
	a4 = e << 1
	if a4 == 0 {
		goto e
	}
	base.MemoryCopy(m, a3+d<<1, k+l+4, a4)
e:
	bw = 67
	goto B
aW:
	a5 = e & 3
	if uint32(e) < 4 {
		al = 0
		goto aX
	}
	ai = q + d<<1
	a6 = 0
	aj = l
aY:
	K = k + ai
	L = 4
	N = k + aj
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(N+L))))
	*(*uint16)(unsafe.Add(a, uint32(K+L))) = uint16(cz)
	a7 = 6
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(N+5))))
	*(*uint16)(unsafe.Add(a, uint32(K+a7))) = uint16(cA)
	a8 = 8
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(N+a7))))
	*(*uint16)(unsafe.Add(a, uint32(K+a8))) = uint16(cB)
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(N+7))))
	*(*uint16)(unsafe.Add(a, uint32(K+10))) = uint16(cC)
	ak = a6 + L
	if e&-4 != ak {
		ai = ai + a8
		a6 = ak
		aj = aj + L
		goto aY
	}
	if a5 == 0 {
		goto e
	}
	al = ak
aX:
	a9 = 1
	ba = 4
	am = q + al<<(uint(a9)%32) + d<<(uint(a9)%32) + k + ba
	an = al + l + k + ba
	bb = a5
aZ:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	*(*uint16)(unsafe.Add(a, uint32(am))) = uint16(cD)
	bc = bb + -1
	if bc != 0 {
		am = am + 2
		an = an + 1
		bb = bc
		goto aZ
	}
	goto e
	goto e
}
