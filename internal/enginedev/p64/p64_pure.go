package p64

import (
	base "github.com/rin2yh/goreact/internal/enginedev/base"
	_ "github.com/rin2yh/goreact/internal/enginedev/p63"
	"unsafe"
)

func Fn76(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var A, aA, b, B, k, C, aB, aC, D, E, s, l, aD, aE, aF, aG int32
	var g, aH, F, aI, G, aJ, aK, H, I, aL, aM, J, t, u, h, K int32
	var aN, aO, L, aP, N, aQ, O, P, c, Q, e, i, v, aR, aS, aT int32
	var aU, aV, aW, aX, aY, R, aZ, S, a0, a1, T, a2, a3, a4, U, a5 int32
	var a6, a7, V, a8, W, a9, X, ba, Y, Z, bb, bc, bd, aa, be, ab int32
	var ac, bf, bg, bh, bi, bj, ad, ae, af, w, n, bk, bl, bm, j, o int32
	var ag, bn, bo, bp, bq, br, p, bs, ah, bt, bu, bv, bw, ai, aj, x int32
	var ak, al, bx, y, by, bz, bA, bB, bC int32
	var d, z, bD, bE, bF, bG, am, bH, bI, bJ, bK, bL, bM, an, f, bN int64
	var bO, bP, ao, ap, bQ, bR, bS, aq, q, bT, bU, bV, ar, bW, bX, bY int64
	var as, bZ, at, b0, au, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb int64
	var av, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq int64
	var cr, cs, ct, cu, cv, aw, cw, cx, cy, r, cz, cA, cB, cC, cD, cE int64
	var cF, cG, cH, ax int64
	var ay, az, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR float64
	_, _, _, _, _, _ = aK, aM, aN, aR, a2, bA
	A = 0
	aA = m.G0
	b = aA - 3024
	m.G0 = b
	B = -1
	k = A
	C = A
j:
	if B == 1 {
		c = k
		Q = C
		goto c
	}
	if 33030144 <= uint32(b+960) {
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aB-(b+960)) < 131073 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3020)) = k
	Fn1437(m, b+960)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3020)) = k
	D = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(D<<1)+uint32(_consts[2]))))
	s = D * 12
	l = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[3])))
	aD = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[4])))
	if uint32(aD) <= uint32(l) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[3]))) = l + E
	aE = *(*int32)(unsafe.Add(a, _consts[5]))
	aF = 37
	*(*uint8)(unsafe.Add(a, uint32(aE+int32(uint32(l)>>4)))) = uint8(aF)
	g = l
l:
	aH = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(aH+g))) = l1
	F = 0
	aI = *(*int32)(unsafe.Add(a, _consts[6]))
	G = aI + g + F
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(G)+16)) = uint8(F)
	aJ = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(aJ+g)+4)) = 1
	aK = 0
	H = *(*int32)(unsafe.Add(a, _consts[7]))
	I = H + 1
	*(*int32)(unsafe.Add(a, _consts[7])) = I
	aL = *(*int32)(unsafe.Add(a, _consts[8]))
	if H < aL {
		N = I
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3020)) = g
	aM = 0
	J = *(*int32)(unsafe.Add(a, _consts[7]))
	t = *(*int32)(unsafe.Add(a, _consts[8]))
	if J <= t {
		K = t
		goto m
	}
	u = t
n:
	if u != 0 {
		goto o
	}
	h = 8
p:
	if h < J {
		u = h
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = h
	K = h
m:
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[9]))
	L = Fn1433(m, aO, K*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[9])) = L
	if L != 0 {
		goto q
	}
	Fn2099(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bC = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bC == 0 {
		goto r
	}
	cG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cH
s:
	m.G0 = b + 3024
	return
t:
	bA = 0
	bB = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, _consts[7])) = bB + -1
	goto f
b:
	goto t
a:
	bw = int32(m.ExcTag)
	cF = int64(m.ExcVals[0])
	m.ExcPending = 0
	if bw == 0 {
		goto u
	}
	m.ExcPending = 1
v:
	return
c:
	if Q != 0 {
		goto w
	}
	e = *(*int32)(unsafe.Add(a, _consts[6]))
	i = e + c
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	z = int64(*(*uint32)(unsafe.Add(a, uint32(l5)+8)))
	aR = base.B2i32(z != 9)
	if z != 9 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3020)) = c
	bD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bE
	Fn2008(m, b+944, b+472)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
y:
	am = *(*int64)(unsafe.Add(a, uint32(b)+952))
	if 1 < uint64(am+-1) {
		goto z
	}
	ay = *(*float64)(unsafe.Add(a, uint32(b)+944))
	az = float64(0)
	if base.F64_gt(ay, az)|base.F64_lt(ay, az) == 1 {
		goto g
	}
h:
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 7
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ar
	X = e + v
	ba = 7
	*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[10]))) = uint8(ba)
	*(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[11]))) = ar
A:
	*(*int32)(unsafe.Add(a, uint32(b)+3020)) = c
	Fn3743(m, v)
	a = m.M
B:
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	Z = e + Y
	bb = 7
	*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[12]))) = uint8(bb)
	*(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[13]))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+3020)) = c
	Fn3743(m, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+3020)) = c
	bW = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bX
	Fn3826(m, b+736, b+344, 3152, 1158560)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bY
	cL = *(*float64)(unsafe.Add(a, uint32(b)+736))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = cL
	bd = *(*int32)(unsafe.Add(a, uint32(i)))
	aa = e + bd
	as = int64(*(*uint8)(unsafe.Add(a, uint32(aa)+912)))
	cM = *(*float64)(unsafe.Add(a, uint32(aa)+904))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+3020)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = as
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bZ
	Fn3826(m, b+720, b+328, 85768, 1158632)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = at
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = b0
	if base.I32_wrap_i64(at) != 7 {
		goto C
	}
	cN = *(*float64)(unsafe.Add(a, uint32(b)+928))
	if base.I32_trunc_sat_f64_u(cN) == 0 {
		goto D
	}
C:
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 37
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(ab)
	*(*int32)(unsafe.Add(a, uint32(b)+3020)) = c
	ac = e + ab
	au = int64(*(*uint8)(unsafe.Add(a, uint32(ac)+912)))
	cO = *(*float64)(unsafe.Add(a, uint32(ac)+904))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = au
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = b1
	Fn3826(m, b+848, b+312, 85888, 1158704)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b)+856))
	if bg != 72 {
		goto E
	}
	cP = *(*float64)(unsafe.Add(a, uint32(b)+848))
	bh = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(cP))+12))
	if bh == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3020)) = c
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = b3
	Fn3826(m, b+800, b+232, 88560, 1158776)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3020)) = c
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b9
	Fn2474(m, b+816, b+216, b+200, b+184)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto b
k:
	aG = Fn3716(m, E, 37)
	a = m.M
	g = aG
	goto l
e:
	aQ = *(*int32)(unsafe.Add(a, _consts[9]))
	O = aQ + N*164 + -164
	P = b + 572
	if P == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	c = g
	Q = 0
	goto c
q:
	aP = *(*int32)(unsafe.Add(a, _consts[7]))
	N = aP
	goto e
o:
	h = u << 1
	goto p
G:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	a2 = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, _consts[7])) = a3 + -1
	a4 = *(*int32)(unsafe.Add(a, _consts[6]))
	U = a4 + c
	cJ = *(*float64)(unsafe.Add(a, _consts[14]))
	*(*float64)(unsafe.Add(a, uint32(U)+8)) = cJ
	ap = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*uint8)(unsafe.Add(a, uint32(U)+16)) = uint8(ap)
	if uint32(base.I32_wrap_i64(ap)) < 3 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3020)) = c
	Fn3743(m, c)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+3020)) = c
	bQ = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bQ
	bR = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bR
	Fn3826(m, b+608, b+552, 99232, 1158992)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bS
	cK = *(*float64)(unsafe.Add(a, uint32(b)+608))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+3020)) = c
	a6 = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[18]))
	V = Fn3694(m, a6, 6)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, _consts[6]))
	W = V + a8
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(W))) = a7 + 674
	aq = 6
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aq
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_u(V)
	*(*int32)(unsafe.Add(a, uint32(b)+3020)) = c
	bT = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = q
	bV = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aq
	Fn2474(m, b+576, b+536, b+520, b+504)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto f
x:
	*(*int32)(unsafe.Add(a, uint32(b)+3020)) = c
	bF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bG
	Fn3826(m, b+944, b+488, 48496, 1158416)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto y
g:
	if z != 9 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3020)) = c
	bJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bK
	Fn2008(m, b+912, b+424)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b)+3020)) = c
	aX = 0
	aY = *(*int32)(unsafe.Add(a, _consts[18]))
	R = Fn3694(m, aX, 6)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, _consts[6]))
	S = R + aZ
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(S))) = aY + 211
	an = 6
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = an
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3020)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(R)
	a0 = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = an
	bN = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = f
	bO = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bP
	Fn66(m, b+928, b+408, a0, b+392, b+376, b+360)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	cI = *(*float64)(unsafe.Add(a, uint32(b)+928))
	T = e + v
	ao = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[10]))) = uint8(ao)
	*(*float64)(unsafe.Add(a, uint32(T)+uint32(_consts[11]))) = cI
	if uint32(base.I32_wrap_i64(ao)) < 3 {
		goto B
	}
	goto A
z:
	if am == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3020)) = c
	bH = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bI
	aU = Fn3700(m, b+456)
	a = m.M
	if aU == 0 {
		goto h
	}
	goto g
I:
	*(*int32)(unsafe.Add(a, uint32(b)+3020)) = c
	bL = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bM
	Fn3826(m, b+912, b+440, 48496, 1158488)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto J
D:
	*(*int32)(unsafe.Add(a, uint32(b)+3020)) = c
	cn = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = co
	Fn3826(m, b+688, b+120, 146128, 1158848)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cq
	*(*int32)(unsafe.Add(a, uint32(b)+3020)) = c
	cr = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cs
	Fn3826(m, b+864, b+104, 144384, 1158920)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+3020)) = c
	Fn1521(m, b+832, 2)
	a = m.M
	cQ = *(*float64)(unsafe.Add(a, uint32(b)+832))
	p = e + base.I32_trunc_sat_f64_u(cQ)
	cR = *(*float64)(unsafe.Add(a, uint32(b)+848))
	*(*float64)(unsafe.Add(a, uint32(p)+24)) = cR
	cv = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*uint8)(unsafe.Add(a, uint32(p)+16)) = uint8(cv)
	bs = 1
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(bs)
	ah = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[19])))
	if ah != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3020)) = c
	bt = Fn3794(m, 146176)
	a = m.M
	aw = 72
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aw
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(bt)
	*(*int32)(unsafe.Add(a, uint32(b)+3020)) = c
	cw = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aw
	Fn2030(m, b+656, b+88, 1063736, b+72)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
L:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3020)) = c
	cz = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	cB = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cE
	Fn2479(m, b+624, b+56, b+40, b+24, b+8)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto b
E:
	*(*int32)(unsafe.Add(a, uint32(b)+3020)) = c
	cf = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cg
	Fn3826(m, b+784, b+296, 88560, 1673936)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3020)) = c
	ch = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cm
	Fn2474(m, b+832, b+280, b+264, b+248)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto b
F:
	*(*int32)(unsafe.Add(a, uint32(b)+3020)) = c
	ad = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	ae = 72
	af = int32(*(*uint16)(unsafe.Add(a, uint32(ad<<1)+uint32(_consts[2]))))
	w = ad * 12
	n = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[3])))
	bk = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[4])))
	if uint32(bk) <= uint32(n) {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[3]))) = n + af
	bl = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(bl+int32(uint32(n)>>4)))) = uint8(ae)
	j = n
N:
	o = e + j
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = j + 16
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+3020)) = c
	ca = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cb
	Fn3788(m, j, ag, b+168)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o))) = 1
	av = 72
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+3020)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(j)
	cc = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = av
	Fn1784(m, b+816, b+152, b+136)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto b
M:
	bm = Fn3716(m, af, ae)
	a = m.M
	j = bm
	goto N
K:
	*(*uint16)(unsafe.Add(a, uint32(p)+6)) = uint16(ah)
	goto L
u:
	ai = int32(cF)
	m.G0 = b
	aj = *(*int32)(unsafe.Add(a, uint32(ai+4)))
	x = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = b + 572
	al = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if al == 0 {
		goto i
	}
	if ak == 0 {
		goto i
	}
	bx = *(*int32)(unsafe.Add(a, uint32(x)))
	if bx == ak {
		goto O
	}
	y = 0
P:
	if y != 0 {
		by = *(*int32)(unsafe.Add(a, uint32(b)+3020))
		B = y
		k = by
		C = aj
		goto j
	}
	Fn21(m, x, aj)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	y = al
	goto P
r:
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ax
	*(*int64)(unsafe.Add(a, uint32(l0))) = ax
	goto s
}
func Fn271(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ax, b, f, t, u, ay, az, aA, v, w, aB, aC, x, g, h, d int32
	var y, aD, aE, z, aF, A, aG, B, C, D, aH, aI, i, aJ, aK, aL int32
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, E, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, a5, a6, a7, a8, a9, j, ba, bb, bc, F, G, k int32
	var H, I, bd, l, be int32
	var c, bf, J, K, L, bg, bh, bi, bj, N, O, bk, bl, P, Q, R int64
	var bm, bn, bo, bp, n, bq, o, S, T, br, e, bs, bt, bu, bv, bw int64
	var bx, by, bz, p, bA, bB, bC, bD, bE, bF, bG, bH, bI, q, bJ, bK int64
	var bL, bM, bN, bO, bP, U, bQ, bR, bS, bT, r, s, V, W, bU, bV int64
	var bW, bX, bY, bZ, b0, b1, b2, X, Y, b3, b4, b5, b6, b7, b8, b9 int64
	var ca, cb, Z, aa, cc, cd, ce, cf, cg, ch, ci, ab, cj, ac, ad, ae int64
	var ck, cl, cm, cn, af, ag, co, cp, cq, ah int64
	var cr, cs, ct, ai, aj, ak, al, am, cu, an, ao, ap, aq, ar, as, at float64
	var au, av, cv, cw, cx, aw, cy float64
	_, _, _, _, _ = aA, aC, aD, aL, aN
	ax = m.G0
	b = ax - 7200
	m.G0 = b
	f = 33030144
	t = -1
	u = 0
u:
	if t == 1 {
		D = u
		goto h
	}
	if uint32(f) <= uint32(b+960) {
		goto i
	}
	ay = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ay-(b+960)) < 131073 {
		goto i
	}
	Fn1437(m, b+960)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
i:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = c
	aA = 0
	v = *(*int32)(unsafe.Add(a, _consts[7]))
	w = v + 1
	*(*int32)(unsafe.Add(a, _consts[7])) = w
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = c
	aB = *(*int32)(unsafe.Add(a, _consts[8]))
	if v < aB {
		A = w
		goto j
	}
	aC = 0
	x = *(*int32)(unsafe.Add(a, _consts[7]))
	g = *(*int32)(unsafe.Add(a, _consts[8]))
	if x <= g {
		y = g
		goto v
	}
	h = g
w:
	if h != 0 {
		goto x
	}
	d = 8
y:
	if d < x {
		h = d
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = d
	y = d
v:
	aD = 0
	aE = *(*int32)(unsafe.Add(a, _consts[9]))
	z = Fn1433(m, aE, y*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[9])) = z
	if z != 0 {
		goto z
	}
	Fn2099(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.G0 = b + 7200
	return
A:
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ah
	*(*int64)(unsafe.Add(a, uint32(l0))) = ah
	goto k
b:
	goto A
a:
	bc = int32(m.ExcTag)
	cq = int64(m.ExcVals[0])
	m.ExcPending = 0
	if bc == 0 {
		goto B
	}
	m.ExcPending = 1
C:
	return
h:
	if D != 0 {
		goto D
	}
	bf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cr = *(*float64)(unsafe.Add(a, uint32(l2)))
	if uint32(f) <= uint32(b+3056) {
		goto l
	}
	aH = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aH-(b+3056)) < 131073 {
		goto l
	}
	Fn1437(m, b+3056)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
l:
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = J
	i = base.I32_wrap_i64(bf)
	if i < 6 {
		goto c
	}
	if base.B2i32(i == 7)&base.B2i32(base.I32_trunc_sat_f64_u(cr) == 0) != 0 {
		goto c
	}
	if i|128 == 195 {
		goto c
	}
	K = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = K
	L = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = L
	bg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = K
	Fn1775(m, b+3040, b+584, b+568)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
E:
	N = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = N
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = O
	bk = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bl
	Fn1720(m, b+800, b+552, b+536)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, _consts[7])) = aM + -1
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = 0
	P = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = P
	cs = *(*float64)(unsafe.Add(a, uint32(b)+3056))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = P
F:
	R = *(*int64)(unsafe.Add(a, uint32(b)+952))
	if 1 < uint64(R+-1) {
		goto G
	}
	ai = *(*float64)(unsafe.Add(a, uint32(b)+944))
	aj = float64(0)
	if base.F64_gt(ai, aj)|base.F64_lt(ai, aj) == 1 {
		goto m
	}
	goto b
j:
	aG = *(*int32)(unsafe.Add(a, _consts[9]))
	B = aG + A*164 + -164
	C = b + 604
	if C == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	D = 0
	goto h
z:
	aF = *(*int32)(unsafe.Add(a, _consts[7]))
	A = aF
	goto j
x:
	d = h << 1
	goto y
H:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, _consts[7])) = aO + -1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 4607182418800017408
	Q = 2
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = Q
	ct = *(*float64)(unsafe.Add(a, uint32(b)+792))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = Q
	goto F
c:
	bi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = bj
	goto E
m:
	bo = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bo
	bp = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bp
	Fn3826(m, b+768, b+504, 84560, 1093544)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	ak = *(*float64)(unsafe.Add(a, uint32(b)+768))
	*(*float64)(unsafe.Add(a, uint32(b)+936)) = ak
	n = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = n
	bq = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bq
	Fn3826(m, b+752, b+488, 84576, 1093616)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	al = *(*float64)(unsafe.Add(a, uint32(b)+752))
	*(*float64)(unsafe.Add(a, uint32(b)+936)) = al
	o = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = al
	aS = *(*int32)(unsafe.Add(a, _consts[21]))
	if aS != 0 {
		am = float64(73824)
		goto I
	}
	aT = Fn1852(m)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	am = base.F64_convert_i32_u(aT)
I:
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+936)) = am
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = S
	T = 4673067354559610880
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = T
	aV = 8
	E = Fn3806(m, b+472, 26696, aV)
	a = m.M
	br = *(*int64)(unsafe.Add(a, _consts[22]))
	if E != 0 {
		goto J
	}
	e = 2
K:
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = e
	cu = *(*float64)(unsafe.Add(a, _consts[23]))
	if E != 0 {
		goto L
	}
	an = float64(0)
M:
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = an
	if 1 < uint64(e+-1) {
		goto N
	}
	ao = *(*float64)(unsafe.Add(a, uint32(b)+880))
	ap = float64(0)
	if base.F64_gt(ao, ap)|base.F64_lt(ao, ap) == 1 {
		goto n
	}
d:
	p = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = p
	bA = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bA
	if 1 < uint64(p+-1) {
		goto O
	}
	aq = *(*float64)(unsafe.Add(a, uint32(b)+880))
	ar = float64(0)
	if base.F64_gt(aq, ar)|base.F64_lt(aq, ar) != 1 {
		goto e
	}
o:
	q = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = q
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bJ
	if 1 < uint64(q+-1) {
		goto P
	}
	as = *(*float64)(unsafe.Add(a, uint32(b)+864))
	at = float64(0)
	if base.F64_gt(as, at)|base.F64_lt(as, at) != 1 {
		goto f
	}
p:
	bM = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bN
	if base.I32_wrap_i64(o) != 6 {
		goto Q
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bP
	Fn1937(m, b+720, b+248)
	a = m.M
	U = *(*int64)(unsafe.Add(a, uint32(b)+728))
	if 1 < uint64(U+-1) {
		goto R
	}
	au = *(*float64)(unsafe.Add(a, uint32(b)+720))
	av = float64(0)
	if base.F64_gt(au, av)|base.F64_lt(au, av) == 1 {
		goto q
	}
r:
	Z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = Z
	aa = 4680767234488926208
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aa
	cc = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Z
	cg = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ch
	Fn2479(m, b+656, b+120, b+104, b+88, b+72)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+664))
	cx = *(*float64)(unsafe.Add(a, uint32(b)+656))
	ab = ci
	aw = cx
S:
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+936)) = aw
T:
	cj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cy = *(*float64)(unsafe.Add(a, uint32(l2)))
	if uint32(f) <= uint32(b+5152) {
		goto s
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(a8-(b+5152)) < 131073 {
		goto s
	}
	Fn1437(m, b+5152)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
s:
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ac
	j = base.I32_wrap_i64(cj)
	if j < 6 {
		goto g
	}
	if base.B2i32(j == 7)&base.B2i32(base.I32_trunc_sat_f64_u(cy) == 0) != 0 {
		goto g
	}
	if j|128 == 195 {
		goto g
	}
	ad = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = ad
	ae = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ae
	ck = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ad
	Fn1775(m, b+5136, b+56, b+40)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
U:
	af = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = af
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ag
	co = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cp
	Fn1720(m, l0, b+24, b+8)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto k
G:
	if R == 0 {
		goto b
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bn
	aP = Fn3700(m, b+520)
	a = m.M
	if aP == 0 {
		goto b
	}
	goto m
J:
	e = br
	goto K
L:
	an = cu
	goto M
n:
	bu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bv
	bw = *(*int64)(unsafe.Add(a, _consts[23]))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bw
	bx = *(*int64)(unsafe.Add(a, _consts[22]))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bx
	Fn1769(m, b+864, b+440, b+424)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bz
	goto d
N:
	if e == 0 {
		goto d
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bt
	aW = Fn3700(m, b+456)
	a = m.M
	if aW == 0 {
		goto d
	}
	goto n
e:
	bD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bE
	Fn3826(m, b+848, b+392, 80, 1093688)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bG
	Fn3826(m, b+832, b+376, 368, 1093760)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bI
	goto o
O:
	if p == 0 {
		goto e
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bC
	aY = Fn3700(m, b+408)
	a = m.M
	if aY != 0 {
		goto o
	}
	goto e
f:
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = 4680766134977298432
	goto p
P:
	if q == 0 {
		goto f
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bL
	a1 = Fn3700(m, b+360)
	a = m.M
	if a1 != 0 {
		goto p
	}
	goto f
Q:
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = b2
	Fn3826(m, b+816, b+344, 84024, 1670192)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	X = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = X
	Y = 4680767234488926208
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = Y
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = X
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ca
	Fn3653(m, b+624, b+328, b+312, b+296, b+280, b+264)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	cw = *(*float64)(unsafe.Add(a, uint32(b)+624))
	*(*float64)(unsafe.Add(a, uint32(b)+936)) = cw
	cb = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cb
	goto T
q:
	bS = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bT
	Fn3826(m, b+704, b+216, 84024, 1093832)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = r
	V = 195
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = V
	W = 4680767234488926208
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = s
	bU = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = V
	bY = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bZ
	Fn3653(m, b+688, b+200, b+184, b+168, b+152, b+136)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	cv = *(*float64)(unsafe.Add(a, uint32(b)+688))
	ab = b0
	aw = cv
	goto S
R:
	if U == 0 {
		goto r
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bR
	a2 = Fn3700(m, b+232)
	a = m.M
	if a2 == 0 {
		goto r
	}
	goto q
g:
	cm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = cn
	goto U
B:
	F = int32(cq)
	m.G0 = b
	G = *(*int32)(unsafe.Add(a, uint32(F+4)))
	k = *(*int32)(unsafe.Add(a, uint32(F)))
	H = b + 604
	I = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if I == 0 {
		goto t
	}
	if H == 0 {
		goto t
	}
	bd = *(*int32)(unsafe.Add(a, uint32(k)))
	if bd == H {
		goto V
	}
	l = 0
W:
	if l != 0 {
		goto X
	}
	Fn21(m, k, G)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	t = l
	u = G
	goto u
t:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	l = I
	goto W
}
func Fn324(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var al, b, am, an, t, f, j, ao, k, p, ap, u, v, w, aq, l int32
	var e, ar, as, at, x, au, y, av, aw, ax, z, ay, az, aA, aB, aC int32
	var aD, A, aE, aF, aG, aH, aI, aJ, aK, aL, aM, B, aN, aO, aP, aQ int32
	var aR, aS, aT, aU int32
	var c, aV, aW, aX, aY, q, C, g, aZ, r, D, a0, a1, s, a2, a3 int64
	var a4, a5, d, E, F, a6, a7, a8, a9, G, H, I, J, K, ba, bb int64
	var bc, L, h, N, O, bd, P, be, Q, R, S, bf, bg, bh, bi, T int64
	var bj, U, V, bk, bl, bm, bn, bo, bp, W, i, X, Y, bq, Z, br int64
	var aa, bs, bt, bu, bv, ab, ac, bw, bx, by, bz, bA, bB, bC, bD, bE int64
	var bF, bG, bH, n, o, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, ad int64
	var bS, bT, bU, bV, bW, ae, bX, af, ag, ah, bY, ai, aj, bZ, ak float64
	al = m.G0
	b = al - 2992
	m.G0 = b
	if 33030144 <= uint32(b+928) {
		goto e
	}
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(am-(b+928)) < 131073 {
		goto e
	}
	Fn1437(m, b+928)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
e:
	c = 0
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
	t = 0
	f = *(*int32)(unsafe.Add(a, _consts[6]))
	bS = *(*float64)(unsafe.Add(a, uint32(l3)))
	aV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aV == 7 {
		goto k
	}
	j = t
l:
	if j == 0 {
		k = t
		goto m
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(f+j)+6)))
	k = ao
m:
	if k == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(f+k<<2&28)+uint32(_consts[30])))
	if int32(uint32(p)>>16) != k {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(f+j)+12))
	u = f + ap
	v = p & 65535
	w = v << 3
	aW = int64(*(*uint8)(unsafe.Add(a, uint32(u+v+w&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = aW
	bT = *(*float64)(unsafe.Add(a, uint32(u+w+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = bT
n:
	q = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = q
	C = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = q
	if base.I32_wrap_i64(q) != 7 {
		goto o
	}
	bU = *(*float64)(unsafe.Add(a, uint32(b)+912))
	if base.I32_trunc_sat_f64_u(bU) == 0 {
		goto p
	}
o:
	bV = *(*float64)(unsafe.Add(a, uint32(l5)))
	l = base.I32_trunc_sat_f64_u(bV)
	e = f + l
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(ar) < 2 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(as) < 2 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = *(*int64)(unsafe.Add(a, uint32(f+at)+8))
	if g == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(g) {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = g
	z = 1
r:
	if z == 6 {
		goto s
	}
	ag = float64(0)
t:
	ah = ag
u:
	if base.F64_eq(ah, float64(0)) != 0 {
		goto v
	}
	a8 = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a8
	a9 = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a9
	Fn3826(m, b+880, b+272, 84560, 1447496)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = G
	Fn3826(m, b+2976, b+256, 84576, 1447568)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	bY = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = bY
	I = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = I
	J = 4686074851994107904
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = J
	K = 195
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = I
	ba = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bc
	Fn2474(m, b+2976, b+240, b+224, b+208)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
g:
	bE = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bF
	Fn3826(m, b+896, b+192, 91560, 1448144)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bH
	Fn299(m, b+800, l1, b+176)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	n = 7
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = n
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = o
	bI = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = o
	Fn319(m, b+2976, l1, b+160, b+144, b+128, b+112, b+96, b+80)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aU == 0 {
		goto w
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bR
x:
	m.G0 = b + 2992
	return
a:
	return
k:
	j = base.I32_trunc_sat_f64_u(bS)
	goto l
f:
	aX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aY
	Fn1564(m, b+2976, b+560, 198856, 1447424)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto n
p:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = d
	E = 4686073477604573184
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = E
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	Fn1519(m, b+784, b+64, b+48, b+32, b+16)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b))) = a7
	Fn3712(m, b)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = s
	y = base.I32_wrap_i64(s)
	if y != 33 {
		z = y
		goto r
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a3
	Fn1906(m, b+688, b+528)
	a = m.M
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a5
	av = Fn3806(m, b+512, 26696, 8)
	a = m.M
	ah = base.F64_convert_i32_s(av)
	goto u
b:
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(l)
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = D
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a0
	Fn2167(m, b+2976, b+544, 1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	bX = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	s = a1
	af = bX
	goto h
q:
	if g&4398046511104 == 0 {
		goto y
	}
	x = b + 2976
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(x))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	bW = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	r = aZ
	ae = bW
z:
	if base.I32_wrap_i64(r) != 0 {
		s = r
		af = ae
		goto h
	}
	goto b
y:
	r = int64(uint64(g)>>43) & 255
	ae = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto z
s:
	ag = float64(1)
	goto t
v:
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(aB) < 2 {
		goto A
	}
	aC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 1 < uint32(aC) {
		goto B
	}
A:
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = L
c:
	O = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = O
	bd = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bd
	if base.I32_wrap_i64(O) != 0 {
		goto C
	}
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(l)
	P = 72
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = P
	be = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = be
	Fn2167(m, b+864, b+496, 1)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
C:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = Q
	Fn283(m, b+2976, b+480)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	if 1 < uint64(S+-1) {
		goto D
	}
	ai = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	aj = float64(0)
	if base.F64_gt(ai, aj)|base.F64_lt(ai, aj) == 1 {
		goto i
	}
j:
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(aK) < 2 {
		goto E
	}
	aL = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 1 < uint32(aL) {
		goto F
	}
E:
	W = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = W
d:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = Y
	bq = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bq
	if base.I32_wrap_i64(Y) == 0 {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = 4607182418800017408
H:
	bs = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bs
	bt = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bt
	Fn3826(m, b+832, b+352, 84560, 1448000)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bv
	Fn3826(m, b+816, b+336, 84576, 1448072)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	ab = 4686085022476664832
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ab
	ac = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ac
	bw = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bz
	Fn2474(m, b+2976, b+320, b+304, b+288)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bB
I:
	bC = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bD
	goto g
B:
	aD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	h = *(*int64)(unsafe.Add(a, uint32(f+aD)+8))
	if h == 0 {
		N = 0
		*(*int64)(unsafe.Add(a, uint32(b)+2984)) = N
		*(*int64)(unsafe.Add(a, uint32(b)+2976)) = N
		goto c
	}
	if !(18444492273895866367 < uint64(h)) {
		*(*int64)(unsafe.Add(a, uint32(b)+2984)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+2976)) = h
		goto c
	}
	if h&4398046511104 != 0 {
		A = b + 2976
		*(*int64)(unsafe.Add(a, uint32(A)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(A))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto c
i:
	bh = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bh
	bi = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bi
	Fn3826(m, b+2976, b+448, 84560, 1447856)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bZ = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = bZ
	T = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = T
	bj = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bj
	Fn3826(m, b+832, b+432, 84576, 1447928)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	U = 4686079799796432896
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = U
	V = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = V
	bk = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bn
	Fn2474(m, b+2976, b+416, b+400, b+384)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bp
	goto g
D:
	if S == 0 {
		goto j
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bg
	aG = Fn3700(m, b+464)
	a = m.M
	if aG == 0 {
		goto j
	}
	goto i
F:
	aM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	i = *(*int64)(unsafe.Add(a, uint32(f+aM)+8))
	if i == 0 {
		X = 0
		*(*int64)(unsafe.Add(a, uint32(b)+2984)) = X
		*(*int64)(unsafe.Add(a, uint32(b)+2976)) = X
		goto d
	}
	if !(18444492273895866367 < uint64(i)) {
		*(*int64)(unsafe.Add(a, uint32(b)+2984)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+2976)) = i
		goto d
	}
	if i&4398046511104 != 0 {
		B = b + 2976
		*(*int64)(unsafe.Add(a, uint32(B)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(B))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto d
G:
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(l)
	Z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = Z
	br = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = br
	Fn2167(m, b+848, b+368, 1)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aa = int64(*(*uint32)(unsafe.Add(a, uint32(b)+856)))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 2
	if aa != 0 {
		goto J
	}
	ak = float64(0)
K:
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = ak
	if aa == 0 {
		goto I
	}
	goto H
J:
	ak = float64(1)
	goto K
w:
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ad
	*(*int64)(unsafe.Add(a, uint32(l0))) = ad
	goto x
}
func Fn499(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, aO, b, R, d, c, e, i, C, y, S, aP, aQ, aR, q, aS int32
	var aT, aU, aV, r, aW, T, D, U, A, aX, V, W, aY, aZ, X, E int32
	var F, z, Y, a0, a1, Z, a2, aa, a3, ab, ac, h, g, s, ad, a4 int32
	var ae, a5, a6, a7, a8, a9, ba, af, bb, bc, bd, be, B, bf, bg, ag int32
	var G, H, ah, bh, j, k, l, ai, n, bi, aj, I, ak, t, al, bj int32
	var bk, bl, am, J, an, ao, bm, bn, ap, aq, K, ar, as, bo, L, bp int32
	var bq, br, bs, bt, bu, bv int32
	var o, at, bw, bx, by, bz, bA, bB, bC, au, bD, bE, f, av, bF, bG int64
	var bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, aw int64
	var ax, ay, bW, bX, bY, bZ, b0, az, b1, b2, b3, b4, b5, aA, b6, b7 int64
	var aB, aC, b8, b9, aD, ca, cb, cc, aE, cd, ce, cf, cg, aF int64
	var u, aG, N, aH, ch, v, aI, O, aJ, w, aK, P, aL, x, aM, Q float64
	var aN float64
	_, _, _, _, _ = aX, aZ, a0, a7, a9
	p = 0
	aO = m.G0
	b = aO - 2864
	m.G0 = b
	R = -1
	d = p
	c = p
	e = p
	i = p
	C = p
	y = p
	S = p
i:
	if R == 1 {
		h = i
		g = C
		s = y
		ad = S
		goto b
	}
	if 33030144 <= uint32(b+784) {
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aP-(b+784)) < 131073 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2844)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2840)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2848)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2852)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2860)) = C
	aQ = y & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+2859)) = uint8(aQ)
	Fn1437(m, b+784)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
c:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = o
	q = l2 + 8
	at = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if at != 9 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2844)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2840)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2848)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2852)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2860)) = q
	aS = y & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+2859)) = uint8(aS)
	bw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bx
	Fn2006(m, b+752, b+376)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
k:
	bC = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bC
	au = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = au
	r = base.B2i32(au == 1)
	if r == 0 {
		goto l
	}
	T = b + 768
m:
	u = *(*float64)(unsafe.Add(a, uint32(T)))
	if base.F64_lt(base.F64_abs(u), float64(9.223372036854776e+18)) == 0 {
		goto n
	}
	U = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(u))
	A = i
o:
	if U&2 == 0 {
		j = e
		k = A
		l = q
		ai = r
		aA = at
		goto d
	}
	aX = 0
	V = *(*int32)(unsafe.Add(a, _consts[7]))
	W = V + 1
	*(*int32)(unsafe.Add(a, _consts[7])) = W
	aY = *(*int32)(unsafe.Add(a, _consts[8]))
	if V < aY {
		aa = W
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2844)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2840)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2848)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2852)) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+2859)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+2860)) = q
	aZ = 0
	X = *(*int32)(unsafe.Add(a, _consts[7]))
	E = *(*int32)(unsafe.Add(a, _consts[8]))
	if X <= E {
		Y = E
		goto p
	}
	F = E
q:
	if F != 0 {
		goto r
	}
	z = 8
s:
	if z < X {
		F = z
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = z
	Y = z
p:
	a0 = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[9]))
	Z = Fn1433(m, a1, Y*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[9])) = Z
	if Z != 0 {
		goto t
	}
	Fn2099(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	aF = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aF
	*(*int64)(unsafe.Add(a, uint32(l0))) = aF
	m.G0 = b + 2864
	return
g:
	goto u
a:
	bn = int32(m.ExcTag)
	cg = int64(m.ExcVals[0])
	m.ExcPending = 0
	if bn == 0 {
		goto v
	}
	m.ExcPending = 1
w:
	return
d:
	n = ai & 1
	if n == 0 {
		goto x
	}
	aj = b + 768
y:
	w = *(*float64)(unsafe.Add(a, uint32(aj)))
	if base.F64_lt(base.F64_abs(w), float64(9.223372036854776e+18)) == 0 {
		goto z
	}
	ak = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(w))
	t = d
A:
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 1
	al = ak & 4096
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(al)
	if al == 0 {
		goto g
	}
	if base.I32_wrap_i64(aA) != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2844)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2840)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2848)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2852)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2860)) = l
	*(*uint8)(unsafe.Add(a, uint32(b)+2859)) = uint8(n)
	Fn3714(m, 42, 85048)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto f
b:
	if ad != 0 {
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(l1)
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = f
	a4 = *(*int32)(unsafe.Add(a, _consts[6]))
	ae = a4 + l1
	av = int64(*(*uint8)(unsafe.Add(a, uint32(ae)+uint32(_consts[31]))))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = av
	ch = *(*float64)(unsafe.Add(a, uint32(ae)+uint32(_consts[32])))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+2840)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2844)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2848)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2852)) = h
	a5 = s & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+2859)) = uint8(a5)
	*(*int32)(unsafe.Add(a, uint32(b)+2860)) = g
	bF = *(*int64)(unsafe.Add(a, uint32(l2)))
	bG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bH = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = av
	bI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	Fn467(m, b+592, l1, b+280, b+264, b+248, b+232, b+216, b+200, b+184)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, _consts[7])) = a8 + -1
D:
	aw = int64(*(*uint32)(unsafe.Add(a, uint32(g))))
	if aw != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2844)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2840)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2848)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2852)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2860)) = g
	bd = s & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+2859)) = uint8(bd)
	Fn3714(m, 42, 85048)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto f
j:
	*(*int32)(unsafe.Add(a, uint32(b)+2840)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2844)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2848)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2852)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2860)) = q
	aU = y & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+2859)) = uint8(aU)
	by = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bz
	Fn3826(m, b+688, b+392, 48512, 1241864)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bB
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(b)+2844)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2840)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2848)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2852)) = i
	*(*uint8)(unsafe.Add(a, uint32(b)+2859)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+2860)) = q
	bD = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bE
	Fn1533(m, b+672, b+360)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	T = b + 672
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(b)+2844)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2840)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2848)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2852)) = i
	*(*uint8)(unsafe.Add(a, uint32(b)+2859)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+2860)) = q
	if 9218868437227405311 < base.I64_reinterpret_f64(u)&9223372036854775807 {
		D = 0
		goto F
	}
	aG = float64(4.294967296e+09)
	N = base.F64_copysign(base.F64_sub(u, base.F64_mul(base.F64_trunc(base.F64_mul(u, float64(2.3283064365386963e-10))), aG)), u)
	if base.F64_lt(N, float64(0)) != 0 {
		goto G
	}
	aH = N
H:
	D = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aH))
F:
	U = D
	A = D
	goto o
G:
	aH = base.F64_add(N, aG)
	goto H
e:
	a3 = *(*int32)(unsafe.Add(a, _consts[9]))
	ab = a3 + aa*164 + -164
	ac = b + 412
	if ac == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac
	h = A
	g = q
	s = r
	ad = 0
	goto b
t:
	a2 = *(*int32)(unsafe.Add(a, _consts[7]))
	aa = a2
	goto e
r:
	z = F << 1
	goto s
I:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	a9 = 0
	ba = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, _consts[7])) = ba + -1
	*(*int32)(unsafe.Add(a, uint32(b)+2840)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2844)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2848)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2852)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2860)) = g
	bK = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bK
	bL = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bN
	af = s & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+2859)) = uint8(af)
	bO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bP
	Fn3826(m, b+736, b+344, 5712, 1249208)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2840)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2844)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2848)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2852)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2860)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+2859)) = uint8(af)
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bV
	Fn1403(m, b+576, l1, b+328, b+312, b+296)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto D
E:
	ax = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ax
	ay = 4676900252094038016
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+2840)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2844)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2848)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2852)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2860)) = g
	B = s & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+2859)) = uint8(B)
	bW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ax
	Fn1787(m, b+704, b+168, b+152, -1554927784)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+712))
	if bY != 1 {
		goto J
	}
	ag = b + 704
K:
	v = *(*float64)(unsafe.Add(a, uint32(ag)))
	if base.F64_lt(base.F64_abs(v), float64(9.223372036854776e+18)) == 0 {
		goto L
	}
	H = e
	ah = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(v))
M:
	az = 1
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+2840)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2844)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2848)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+2852)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2860)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+2859)) = uint8(B)
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_s(ah & -3)
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = az
	Fn1569(m, b+544, b+120, 48512, b+104, 1249280, 1)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = b5
	j = H
	k = h
	l = g
	ai = s
	aA = aw
	goto d
J:
	*(*int32)(unsafe.Add(a, uint32(b)+2844)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2840)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2848)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2852)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2860)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+2859)) = uint8(B)
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b0
	Fn1533(m, b+512, b+136)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	ag = b + 512
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(b)+2844)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2840)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2848)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2852)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2860)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+2859)) = uint8(B)
	if 9218868437227405311 < base.I64_reinterpret_f64(v)&9223372036854775807 {
		G = 0
		goto N
	}
	aI = float64(4.294967296e+09)
	O = base.F64_copysign(base.F64_sub(v, base.F64_mul(base.F64_trunc(base.F64_mul(v, float64(2.3283064365386963e-10))), aI)), v)
	if base.F64_lt(O, float64(0)) != 0 {
		goto O
	}
	aJ = O
P:
	G = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aJ))
N:
	H = G
	ah = G
	goto M
O:
	aJ = base.F64_add(O, aI)
	goto P
x:
	*(*int32)(unsafe.Add(a, uint32(b)+2844)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2840)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2848)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2852)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2860)) = l
	*(*uint8)(unsafe.Add(a, uint32(b)+2859)) = uint8(n)
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b7
	Fn1533(m, b+496, b+88)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	aj = b + 496
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(b)+2844)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2840)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2848)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2852)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2860)) = l
	*(*uint8)(unsafe.Add(a, uint32(b)+2859)) = uint8(n)
	if 9218868437227405311 < base.I64_reinterpret_f64(w)&9223372036854775807 {
		I = 0
		goto Q
	}
	aK = float64(4.294967296e+09)
	P = base.F64_copysign(base.F64_sub(w, base.F64_mul(base.F64_trunc(base.F64_mul(w, float64(2.3283064365386963e-10))), aK)), w)
	if base.F64_lt(P, float64(0)) != 0 {
		goto R
	}
	aL = P
S:
	I = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aL))
Q:
	ak = I
	t = I
	goto A
R:
	aL = base.F64_add(P, aK)
	goto S
B:
	aB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aB
	aC = 4676900252094038016
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+2840)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2844)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2848)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2852)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2860)) = l
	*(*uint8)(unsafe.Add(a, uint32(b)+2859)) = uint8(n)
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aB
	Fn1787(m, b+480, b+72, b+56, -1554927784)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aD
	ca = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ca
	if aD != 1 {
		goto T
	}
	am = b + 704
U:
	x = *(*float64)(unsafe.Add(a, uint32(am)))
	if base.F64_lt(base.F64_abs(x), float64(9.223372036854776e+18)) == 0 {
		goto V
	}
	an = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(x))
	ao = c
W:
	aE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+2840)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+2844)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2848)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2852)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2860)) = l
	*(*uint8)(unsafe.Add(a, uint32(b)+2859)) = uint8(n)
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_s(an & -4097)
	cd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aE
	Fn1569(m, b+448, b+24, 48512, b+8, 1249352, 1)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto g
T:
	*(*int32)(unsafe.Add(a, uint32(b)+2844)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2840)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2848)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2852)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2860)) = l
	*(*uint8)(unsafe.Add(a, uint32(b)+2859)) = uint8(n)
	cb = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cc
	Fn1533(m, b+416, b+40)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	am = b + 416
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(b)+2844)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2840)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2848)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2852)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2860)) = l
	*(*uint8)(unsafe.Add(a, uint32(b)+2859)) = uint8(n)
	if 9218868437227405311 < base.I64_reinterpret_f64(x)&9223372036854775807 {
		J = 0
		goto X
	}
	aM = float64(4.294967296e+09)
	Q = base.F64_copysign(base.F64_sub(x, base.F64_mul(base.F64_trunc(base.F64_mul(x, float64(2.3283064365386963e-10))), aM)), x)
	if base.F64_lt(Q, float64(0)) != 0 {
		goto Y
	}
	aN = Q
Z:
	J = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aN))
X:
	an = J
	ao = J
	goto W
Y:
	aN = base.F64_add(Q, aM)
	goto Z
v:
	ap = int32(cg)
	m.G0 = b
	aq = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	K = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = b + 412
	as = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if as == 0 {
		goto h
	}
	if ar == 0 {
		goto h
	}
	bo = *(*int32)(unsafe.Add(a, uint32(K)))
	if bo == ar {
		goto aa
	}
	L = 0
ab:
	if L != 0 {
		bp = *(*int32)(unsafe.Add(a, uint32(b)+2860))
		bq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2859)))
		br = *(*int32)(unsafe.Add(a, uint32(b)+2852))
		bs = *(*int32)(unsafe.Add(a, uint32(b)+2848))
		bt = *(*int32)(unsafe.Add(a, uint32(b)+2844))
		bu = *(*int32)(unsafe.Add(a, uint32(b)+2840))
		R = L
		d = bt
		c = bu
		e = bs
		i = br
		C = bp
		y = bq
		S = aq
		goto i
	}
	Fn21(m, K, aq)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	L = as
	goto ab
}
func Fn568(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var ar, b, as, at, au, av, x, y, z, aw, A, ax, ay, az, aA, aB int32
	var aC, B, aD, aE, aF, aG, aH, C, D, E, aI, aJ, aK, aL, aM, aN int32
	var aO, F, aP, aQ, aR, aS, G, aT, aU, aV, aW, aX, aY, H, aZ, a0 int32
	var a1, a2, a3 int32
	var c, a4, a5, a6, a7, a8, a9, ba, I, J, K, p, l, e, bb, bc int64
	var bd, be, bf, i, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br int64
	var bs, bt, bu, bv, bw, bx, by, bz, bA, bB, L, N, bC, bD, bE, bF int64
	var q, r, s, bG, bH, bI, O, P, bJ, bK, Q, R, bL, bM, S, T int64
	var bN, bO, bP, bQ, bR, bS, bT, bU, t, U, o, V, bV, bW, bX, bY int64
	var bZ, b0, W, b1, b2, b3, b4, b5, b6, f, X, b7, b8, b9, ca, Y int64
	var g, h, cb, cc, Z, u, cd, ce, aa, d, ab, ac, cf, cg int64
	var j, ad, v, ae, af, ch, ci, ag, cj, k, ah, w, ai, aj, n, ak float64
	var al, am, ck, an, ao, ap, aq float64
	ar = m.G0
	b = ar - 3104
	m.G0 = b
	if 33030144 <= uint32(b+1056) {
		goto e
	}
	as = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(as-(b+1056)) < 131073 {
		goto e
	}
	Fn1437(m, b+1056)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = c
	a4 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = a5
	Fn3826(m, b+1040, b+688, 147848, 1499264)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	if a6 == 1 {
		x = b + 1040
		goto k
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = a8
	Fn1533(m, b+896, b+672)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	x = b + 896
k:
	j = *(*float64)(unsafe.Add(a, uint32(x)))
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto l
	}
	z = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
m:
	if z&18874368 == 0 {
		goto f
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ba
	Fn3826(m, b+896, b+656, 145080, 1499336)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	af = *(*float64)(unsafe.Add(a, uint32(b)+896))
	I = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = I
	*(*float64)(unsafe.Add(a, uint32(l5))) = af
	J = I & 4294967295
	if J != 7 {
		goto n
	}
	if base.I32_trunc_sat_f64_u(af) == 0 {
		goto f
	}
n:
	A = *(*int32)(unsafe.Add(a, _consts[18]))
	K = 0
	p = J
	l = K
	e = K
g:
	bb = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bc
	Fn3826(m, b+896, b+640, 86328, 1499408)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+904))
	if bd != 1 {
		goto h
	}
	ch = *(*float64)(unsafe.Add(a, uint32(b)+896))
	if base.F64_ne(ch, float64(22)) != 0 {
		goto h
	}
	be = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bf
	Fn3826(m, b+896, b+624, 148144, 1499480)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+904))
	if az != 7 {
		g = l
		h = e
		goto b
	}
	ci = *(*float64)(unsafe.Add(a, uint32(b)+896))
	if base.I32_trunc_sat_f64_u(ci) != 0 {
		g = l
		h = e
		goto b
	}
h:
	if l != 6 {
		aA = 0
		aB = Fn3694(m, aA, 6)
		a = m.M
		aC = *(*int32)(unsafe.Add(a, _consts[6]))
		B = aB + aC
		*(*int32)(unsafe.Add(a, uint32(B)+4)) = l2
		*(*int32)(unsafe.Add(a, uint32(B))) = A + 763
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = i
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = i
	bi = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bj
	Fn568(m, b+896, b+608, l2, b+592, b+576, b+560)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bl
	Fn3826(m, b+896, b+544, 86328, 1499552)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	ag = float64(0)
	bm = *(*int64)(unsafe.Add(a, uint32(b)+904))
	if bm != 1 {
		n = ag
		goto i
	}
	cj = *(*float64)(unsafe.Add(a, uint32(b)+896))
	if base.F64_ne(cj, float64(30)) != 0 {
		n = ag
		goto i
	}
	if p != 9 {
		goto o
	}
	bn = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bo
	Fn2006(m, b+1008, b+512)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
p:
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	if bt == 1 {
		C = b + 1008
		goto q
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bv
	Fn1533(m, b+896, b+496)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	C = b + 896
q:
	k = *(*float64)(unsafe.Add(a, uint32(C)))
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) == 0 {
		goto r
	}
	E = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
s:
	if E&18874368 != 0 {
		goto t
	}
	aj = float64(0)
u:
	n = aj
i:
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = n
	ak = float64(0)
	if base.F64_gt(n, ak)|base.F64_lt(n, ak) != 1 {
		goto v
	}
	bw = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bx
	Fn3826(m, b+992, b+480, 146200, 1499696)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bz
	Fn3826(m, b+976, b+464, 176320, 1499768)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bB
v:
	L = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	if 1 < uint64(L+-1) {
		goto w
	}
	al = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	am = float64(0)
	if base.F64_gt(al, am)|base.F64_lt(al, am) == 1 {
		goto j
	}
	Y = e
x:
	g = 6
	h = Y
b:
	cb = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cc
	Fn3826(m, b+896, b, 148128, 1500344)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	aq = *(*float64)(unsafe.Add(a, uint32(b)+896))
	Z = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = Z
	*(*float64)(unsafe.Add(a, uint32(l5))) = aq
	u = Z & 4294967295
	if u != 7 {
		p = u
		l = g
		e = h
		goto g
	}
	if base.I32_trunc_sat_f64_u(aq) != 0 {
		p = u
		l = g
		e = h
		goto g
	}
f:
	a1 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a1 == 0 {
		goto y
	}
	cd = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ce
z:
	m.G0 = b + 3104
	return
a:
	return
l:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		y = 0
		goto A
	}
	ad = float64(4.294967296e+09)
	v = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), ad)), j)
	if base.F64_lt(v, float64(0)) != 0 {
		goto B
	}
	ae = v
C:
	y = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ae))
A:
	z = y
	goto m
B:
	ae = base.F64_add(v, ad)
	goto C
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = d
	ab = 4686422572546392064
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ab
	ac = 195
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	Fn1519(m, b+848, b+80, b+64, b+48, b+32)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cg
	Fn3712(m, b+16)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bp = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bq
	Fn3826(m, b+896, b+528, 48512, 1499624)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bs
	goto p
r:
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		D = 0
		goto D
	}
	ah = float64(4.294967296e+09)
	w = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), ah)), k)
	if base.F64_lt(w, float64(0)) != 0 {
		goto E
	}
	ai = w
F:
	D = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ai))
D:
	E = D
	goto s
E:
	ai = base.F64_add(w, ah)
	goto F
t:
	aj = float64(1)
	goto u
j:
	bE = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bF
	Fn3826(m, b+896, b+432, 158616, 1499840)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = q
	Fn3826(m, b+896, b+416, 368, 1499912)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = s
	bG = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bG
	if s == 0 {
		goto c
	}
	if s != 7 {
		goto G
	}
	ck = *(*float64)(unsafe.Add(a, uint32(b)+992))
	if base.I32_trunc_sat_f64_u(ck) == 0 {
		goto c
	}
G:
	bH = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bI
	Fn3826(m, b+896, b+400, 368, 1499984)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = O
	aO = Fn3806(m, b+384, 161216, 4)
	a = m.M
	if aO != 0 {
		goto c
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bK
	F = 368
	Fn3826(m, b+896, b+F, F, 1500056)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = Q
	bL = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bM
	Fn3826(m, b+896, b+352, 6328, 1500128)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = S
	bN = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bO
	Fn3826(m, b+928, b+336, 206536, 1500200)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bS
	Fn563(m, b+960, l2, b+320, b+304)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bU
	G = Fn3806(m, b+288, 171576, 4)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = 2
	if G != 0 {
		goto H
	}
	an = float64(1)
I:
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = an
	t = 6
	if G != 0 {
		g = t
		h = e
		goto b
	}
	U = 7
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = U
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = o
	V = 2
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = o
	bV = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = o
	Fn565(m, b+976, l2, b+272, b+256, b+240, b+224, b+208)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+984))
	if 1 < uint64(W+-1) {
		goto J
	}
	ao = *(*float64)(unsafe.Add(a, uint32(b)+976))
	ap = float64(0)
	if base.F64_gt(ao, ap)|base.F64_lt(ao, ap) != 1 {
		goto d
	}
	g = t
	h = e
	goto b
w:
	N = 6
	if L == 0 {
		g = N
		h = e
		goto b
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bD
	aK = Fn3700(m, b+448)
	a = m.M
	if aK == 0 {
		g = N
		h = e
		goto b
	}
	goto j
H:
	an = float64(0)
	goto I
d:
	b3 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b4
	Fn3826(m, b+896, b+176, 145080, 1500272)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = b6
	if e != 6 {
		aW = 0
		aX = Fn3694(m, aW, 6)
		a = m.M
		aY = *(*int32)(unsafe.Add(a, _consts[6]))
		H = aX + aY
		*(*int32)(unsafe.Add(a, uint32(H)+4)) = l2
		*(*int32)(unsafe.Add(a, uint32(H))) = A + 762
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = f
	X = 2
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = X
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f
	Fn566(m, b+896, b+160, l2, b+144, b+128, b+112, b+96)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	Y = 6
	goto x
J:
	if W == 0 {
		goto d
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b2
	aU = Fn3700(m, b+192)
	a = m.M
	if aU != 0 {
		g = t
		h = e
		goto b
	}
	goto d
y:
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
	*(*int64)(unsafe.Add(a, uint32(l0))) = aa
	goto z
}
func Fn600(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aB, b, aC, aD, aE, c, aF, aG, aH, aI, aJ, aK, E, F, aL, G int32
	var H, aM, I, J, aN, K, L, aO, N, aP, aQ, n, O, aR, o, v int32
	var aS, aT, P, w, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, p, Q int32
	var a4, q, R, a5, a6 int32
	var d, S, T, a7, a8, a9, ba, U, r, bb, V, bc, bd, W, be, bf int64
	var X, Y, Z, bg, bh, bi, bj, bk, bl, i, j, bm, bn, bo, bp, bq int64
	var br, bs, bt, aa, bu, bv, bw, bx, ab, ac, by, bz, bA, bB, ad, s int64
	var bC, ae, bD, bE, af, bF, bG, ag, ah, ai, bH, bI, bJ, bK, k, aj int64
	var bL, bM, bN, bO, bP, bQ, bR, bS, ak, al int64
	var am, e, bT, bU, bV, bW, an, ao, ap, bX, f, aq, x, ar, bY, g float64
	var as, y, at, bZ, h, au, z, av, b0, b1, t, l, A, B, aw, ax float64
	var ay, b2, b3, b4, b5, az, u, C, aA, D, b6 float64
	aB = m.G0
	b = aB - 2592
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto i
	}
	aC = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aC-(b+512)) < 131073 {
		goto i
	}
	Fn1437(m, b+512)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
i:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	aE = *(*int32)(unsafe.Add(a, _consts[6]))
	c = aE + l1
	am = *(*float64)(unsafe.Add(a, uint32(c)+3960))
	S = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3968)))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = S
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = am
	T = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = T
	e = base.F64_convert_i32_u(l1)
	if S != T {
		goto t
	}
	if base.F64_lt(am, float64(0)) != 0 {
		goto j
	}
e:
	ay = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[33])))
	ab = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = ay
	ac = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = ac
	if ab != ac {
		goto u
	}
	if base.F64_lt(ay, float64(0)) != 0 {
		goto k
	}
d:
	al = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	*(*int64)(unsafe.Add(a, uint32(l0))) = al
	m.G0 = b + 2592
	return
a:
	return
j:
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 37
	bT = *(*float64)(unsafe.Add(a, uint32(c)+3976))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = bT
	U = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3984)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = U
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = r
	bb = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bb
	Fn2485(m, b+2576, b+352, b+336)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bU = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	V = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*uint8)(unsafe.Add(a, uint32(c)+3968)) = uint8(V)
	*(*float64)(unsafe.Add(a, uint32(c)+3960)) = bU
	if uint32(base.I32_wrap_i64(V)) < 3 {
		goto v
	}
	Fn3743(m, l1)
	a = m.M
v:
	bc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bd
	Fn3826(m, b+496, b+320, 88496, 1205216)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if W == 0 {
		goto w
	}
	if W != 7 {
		goto l
	}
	bV = *(*float64)(unsafe.Add(a, uint32(b)+496))
	if base.I32_trunc_sat_f64_u(bV) != 0 {
		goto l
	}
w:
	aJ = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+4000)) = uint8(aJ)
	*(*int64)(unsafe.Add(a, uint32(c)+3992)) = 0
x:
	Fn3743(m, l1)
	a = m.M
y:
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(c)+4064)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = Y
	an = *(*float64)(unsafe.Add(a, uint32(c)+4056))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = e
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4080)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))))
	ao = *(*float64)(unsafe.Add(a, uint32(c)+4072))
	ap = *(*float64)(unsafe.Add(a, uint32(c)+4088))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = ap
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = ao
	Z = 255
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = base.I64_extend_i32_u(F) & Z
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = base.I64_extend_i32_u(E) & Z
	if Y == 1 {
		f = an
		goto z
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bh
	Fn1533(m, b+2576, b+288)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	bX = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	f = bX
z:
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto A
	}
	H = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
B:
	if E&255 == 1 {
		g = ao
		goto C
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bj
	Fn1533(m, b+2560, b+272)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	bY = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	g = bY
C:
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto D
	}
	J = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
E:
	if F&255 == 1 {
		h = ap
		goto F
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bl
	Fn1533(m, b+416, b+256)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	bZ = *(*float64)(unsafe.Add(a, uint32(b)+416))
	h = bZ
F:
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto G
	}
	L = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
H:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[36]))))
	if aO != 1 {
		goto I
	}
	b0 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[37])))
	if base.F64_eq(b0, base.F64_convert_i32_s((L|J)&H)) != 0 {
		goto m
	}
I:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[38]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[39]))) = uint8(N)
	b1 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[40])))
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[41]))) = b1
	if uint32(N) < 3 {
		goto m
	}
	Fn3743(m, l1)
	a = m.M
m:
	Fn598(m, b+2576, l1)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	i = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	Fn599(m, b+2576, l1)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	l = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	A = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[42])))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[43]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = base.I64_extend_i32_u(n)
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = A
	if i != 1 {
		goto J
	}
	if n != 1 {
		goto c
	}
	if base.F64_eq(t, A) != 0 {
		goto f
	}
c:
	aT = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[43]))) = uint8(aT)
	aa = -4615739258092021350
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[42]))) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aa
K:
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[44]))) = uint8(i)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[45]))) = t
	if uint32(base.I32_wrap_i64(i)) < 3 {
		goto L
	}
	Fn3743(m, l1)
	a = m.M
L:
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[46]))) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[47]))) = l
	if uint32(base.I32_wrap_i64(j)) < 3 {
		goto e
	}
	Fn3743(m, l1)
	a = m.M
	goto e
t:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ba
	aF = Fn3820(m, b+384, b+368)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF != 1 {
		goto e
	}
	goto j
l:
	be = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bf
	Fn3826(m, b+2576, b+304, 88496, 1205288)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	bW = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	X = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*uint8)(unsafe.Add(a, uint32(c)+4000)) = uint8(X)
	*(*float64)(unsafe.Add(a, uint32(c)+3992)) = bW
	if uint32(base.I32_wrap_i64(X)) < 3 {
		goto y
	}
	goto x
A:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		G = 0
		goto M
	}
	aq = float64(4.294967296e+09)
	x = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), aq)), f)
	if base.F64_lt(x, float64(0)) != 0 {
		goto N
	}
	ar = x
O:
	G = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ar))
M:
	H = G
	goto B
N:
	ar = base.F64_add(x, aq)
	goto O
D:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		I = 0
		goto P
	}
	as = float64(4.294967296e+09)
	y = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), as)), g)
	if base.F64_lt(y, float64(0)) != 0 {
		goto Q
	}
	at = y
R:
	I = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(at))
P:
	J = I
	goto E
Q:
	at = base.F64_add(y, as)
	goto R
G:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		K = 0
		goto S
	}
	au = float64(4.294967296e+09)
	z = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), au)), h)
	if base.F64_lt(z, float64(0)) != 0 {
		goto T
	}
	av = z
U:
	K = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(av))
S:
	L = K
	goto H
T:
	av = base.F64_add(z, au)
	goto U
n:
	bw = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bx
	goto K
o:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[38]))))
	ax = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[40])))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = ax
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[41]))) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = base.I64_extend_i32_u(w)
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[39]))) = uint8(w)
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = e
	if uint32(w) < 3 {
		goto V
	}
	Fn3743(m, l1)
	a = m.M
V:
	bu = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bv
	goto n
W:
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 2
	P = base.I32_trunc_sat_f64_u(l)
	if P != 0 {
		goto X
	}
	aw = float64(0)
Y:
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = aw
	if P == 0 {
		goto n
	}
	goto o
p:
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = 4607182418800017408
	goto o
q:
	if v == 7 {
		goto W
	}
	goto p
f:
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 37
	B = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[47])))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[46]))))
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = base.I64_extend_i32_u(o)
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = j
	if j != 1 {
		goto Z
	}
	if o != 1 {
		goto c
	}
	if base.F64_eq(l, B) != 0 {
		goto p
	}
	goto c
J:
	O = base.I32_wrap_i64(i)
	if O&-129 != 67 {
		goto aa
	}
	if n&127 == 67 {
		goto ab
	}
aa:
	if O != n {
		goto c
	}
	if base.I32_trunc_sat_f64_u(t) == base.I32_trunc_sat_f64_u(A) {
		goto f
	}
	goto c
ab:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bp
	aR = Fn3807(m, b+240, b+224)
	a = m.M
	if aR == 0 {
		goto c
	}
	goto f
Z:
	v = base.I32_wrap_i64(j)
	if v&-129 != 67 {
		goto ac
	}
	if o&127 == 67 {
		goto ad
	}
ac:
	if v != o {
		goto c
	}
	if base.I32_trunc_sat_f64_u(l) != base.I32_trunc_sat_f64_u(B) {
		goto c
	}
	goto q
ad:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bt
	aS = Fn3807(m, b+208, b+192)
	a = m.M
	if aS != 0 {
		goto q
	}
	goto c
X:
	aw = float64(1)
	goto Y
k:
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 37
	b2 = *(*float64)(unsafe.Add(a, uint32(c)+3976))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = b2
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3984)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ad
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = s
	bC = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bC
	Fn2485(m, b+2576, b+144, b+128)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	b3 = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	ae = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = uint8(ae)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[33]))) = b3
	if uint32(base.I32_wrap_i64(ae)) < 3 {
		goto ae
	}
	Fn3743(m, l1)
	a = m.M
ae:
	bD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bE
	Fn3826(m, b+448, b+112, 88496, 1205360)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if af == 0 {
		goto af
	}
	if af != 7 {
		goto r
	}
	b4 = *(*float64)(unsafe.Add(a, uint32(b)+448))
	if base.I32_trunc_sat_f64_u(b4) != 0 {
		goto r
	}
af:
	aY = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[48]))) = uint8(aY)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[49]))) = 0
ag:
	Fn3743(m, l1)
	a = m.M
ah:
	az = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[50])))
	ah = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[51]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = ah
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = az
	ai = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = ai
	if ah != ai {
		goto ai
	}
	if base.F64_lt(az, float64(0)) != 0 {
		goto s
	}
	goto d
u:
	by = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bB
	aU = Fn3820(m, b+176, b+160)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU != 1 {
		goto d
	}
	goto k
r:
	bF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bG
	Fn3826(m, b+2576, b+96, 88496, 1205432)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	b5 = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[48]))) = uint8(ag)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[49]))) = b5
	if uint32(base.I32_wrap_i64(ag)) < 3 {
		goto ah
	}
	goto ag
s:
	Fn598(m, l2, l1)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	Fn599(m, b+2576, l1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	u = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	C = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[52])))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[53]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = base.I64_extend_i32_u(p)
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = C
	aA = *(*float64)(unsafe.Add(a, uint32(l2)))
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aj != 1 {
		goto aj
	}
	if p != 1 {
		goto b
	}
	if base.F64_eq(aA, C) != 0 {
		goto g
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = e
	a6 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[53]))) = uint8(a6)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[52]))) = -4615739258092021350
h:
	b6 = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[54]))) = b6
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[55]))) = uint8(ak)
	if uint32(base.I32_wrap_i64(ak)) < 3 {
		goto ak
	}
	Fn3743(m, l1)
	a = m.M
ak:
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[56]))) = uint8(k)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[57]))) = u
	if uint32(base.I32_wrap_i64(k)) < 3 {
		goto d
	}
	Fn3743(m, l1)
	a = m.M
	goto d
ai:
	bH = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bK
	a0 = Fn3820(m, b+80, b+64)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 != 1 {
		goto d
	}
	goto s
g:
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 37
	D = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[57])))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[56]))))
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = base.I64_extend_i32_u(q)
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = k
	if k != 1 {
		goto al
	}
	if q != 1 {
		goto b
	}
	if base.F64_ne(u, D) != 0 {
		goto b
	}
	goto h
aj:
	Q = base.I32_wrap_i64(aj)
	if Q&-129 != 67 {
		goto am
	}
	if p&127 == 67 {
		goto an
	}
am:
	if Q != p {
		goto b
	}
	if base.I32_trunc_sat_f64_u(aA) == base.I32_trunc_sat_f64_u(C) {
		goto g
	}
	goto b
an:
	bL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bO
	a4 = Fn3807(m, b+48, b+32)
	a = m.M
	if a4 == 0 {
		goto b
	}
	goto g
al:
	R = base.I32_wrap_i64(k)
	if R&-129 != 67 {
		goto ao
	}
	if q&127 == 67 {
		goto ap
	}
ao:
	if R != q {
		goto b
	}
	if base.I32_trunc_sat_f64_u(u) != base.I32_trunc_sat_f64_u(D) {
		goto b
	}
	goto h
ap:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b))) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bS
	a5 = Fn3807(m, b+16, b)
	a = m.M
	if a5 != 0 {
		goto h
	}
	goto b
	goto b
}
func Fn721(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ax, b, f, t, u, ay, az, aA, v, w, aB, aC, x, g, h, d int32
	var y, aD, aE, z, aF, A, aG, B, C, D, aH, aI, i, aJ, aK, aL int32
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, E, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, a5, a6, a7, a8, a9, j, ba, bb, bc, F, G, k int32
	var H, I, bd, l, be int32
	var c, bf, J, K, L, bg, bh, bi, bj, N, O, bk, bl, P, Q, R int64
	var bm, bn, bo, bp, n, bq, o, S, T, br, e, bs, bt, bu, bv, bw int64
	var bx, by, bz, p, bA, bB, bC, bD, bE, bF, bG, bH, bI, q, bJ, bK int64
	var bL, bM, bN, bO, bP, U, bQ, bR, bS, bT, r, s, V, W, bU, bV int64
	var bW, bX, bY, bZ, b0, b1, b2, X, Y, b3, b4, b5, b6, b7, b8, b9 int64
	var ca, cb, Z, aa, cc, cd, ce, cf, cg, ch, ci, ab, cj, ac, ad, ae int64
	var ck, cl, cm, cn, af, ag, co, cp, cq, ah int64
	var cr, cs, ct, ai, aj, ak, al, am, cu, an, ao, ap, aq, ar, as, at float64
	var au, av, cv, cw, cx, aw, cy float64
	_, _, _, _, _ = aA, aC, aD, aL, aN
	ax = m.G0
	b = ax - 7200
	m.G0 = b
	f = 33030144
	t = -1
	u = 0
u:
	if t == 1 {
		D = u
		goto h
	}
	if uint32(f) <= uint32(b+960) {
		goto i
	}
	ay = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ay-(b+960)) < 131073 {
		goto i
	}
	Fn1437(m, b+960)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
i:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = c
	aA = 0
	v = *(*int32)(unsafe.Add(a, _consts[7]))
	w = v + 1
	*(*int32)(unsafe.Add(a, _consts[7])) = w
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = c
	aB = *(*int32)(unsafe.Add(a, _consts[8]))
	if v < aB {
		A = w
		goto j
	}
	aC = 0
	x = *(*int32)(unsafe.Add(a, _consts[7]))
	g = *(*int32)(unsafe.Add(a, _consts[8]))
	if x <= g {
		y = g
		goto v
	}
	h = g
w:
	if h != 0 {
		goto x
	}
	d = 8
y:
	if d < x {
		h = d
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = d
	y = d
v:
	aD = 0
	aE = *(*int32)(unsafe.Add(a, _consts[9]))
	z = Fn1433(m, aE, y*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[9])) = z
	if z != 0 {
		goto z
	}
	Fn2099(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.G0 = b + 7200
	return
A:
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ah
	*(*int64)(unsafe.Add(a, uint32(l0))) = ah
	goto k
b:
	goto A
a:
	bc = int32(m.ExcTag)
	cq = int64(m.ExcVals[0])
	m.ExcPending = 0
	if bc == 0 {
		goto B
	}
	m.ExcPending = 1
C:
	return
h:
	if D != 0 {
		goto D
	}
	bf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cr = *(*float64)(unsafe.Add(a, uint32(l2)))
	if uint32(f) <= uint32(b+3056) {
		goto l
	}
	aH = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aH-(b+3056)) < 131073 {
		goto l
	}
	Fn1437(m, b+3056)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
l:
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = J
	i = base.I32_wrap_i64(bf)
	if i < 6 {
		goto c
	}
	if base.B2i32(i == 7)&base.B2i32(base.I32_trunc_sat_f64_u(cr) == 0) != 0 {
		goto c
	}
	if i|128 == 195 {
		goto c
	}
	K = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = K
	L = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = L
	bg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = K
	Fn1775(m, b+3040, b+584, b+568)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
E:
	N = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = N
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = O
	bk = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bl
	Fn1720(m, b+800, b+552, b+536)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, _consts[7])) = aM + -1
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = 0
	P = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = P
	cs = *(*float64)(unsafe.Add(a, uint32(b)+3056))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = P
F:
	R = *(*int64)(unsafe.Add(a, uint32(b)+952))
	if 1 < uint64(R+-1) {
		goto G
	}
	ai = *(*float64)(unsafe.Add(a, uint32(b)+944))
	aj = float64(0)
	if base.F64_gt(ai, aj)|base.F64_lt(ai, aj) == 1 {
		goto m
	}
	goto b
j:
	aG = *(*int32)(unsafe.Add(a, _consts[9]))
	B = aG + A*164 + -164
	C = b + 604
	if C == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	D = 0
	goto h
z:
	aF = *(*int32)(unsafe.Add(a, _consts[7]))
	A = aF
	goto j
x:
	d = h << 1
	goto y
H:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, _consts[7])) = aO + -1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 4607182418800017408
	Q = 2
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = Q
	ct = *(*float64)(unsafe.Add(a, uint32(b)+792))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = Q
	goto F
c:
	bi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = bj
	goto E
m:
	bo = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bo
	bp = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bp
	Fn3826(m, b+768, b+504, 84560, 1467944)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	ak = *(*float64)(unsafe.Add(a, uint32(b)+768))
	*(*float64)(unsafe.Add(a, uint32(b)+936)) = ak
	n = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = n
	bq = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bq
	Fn3826(m, b+752, b+488, 84576, 1468016)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	al = *(*float64)(unsafe.Add(a, uint32(b)+752))
	*(*float64)(unsafe.Add(a, uint32(b)+936)) = al
	o = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = al
	aS = *(*int32)(unsafe.Add(a, _consts[21]))
	if aS != 0 {
		am = float64(73824)
		goto I
	}
	aT = Fn1852(m)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	am = base.F64_convert_i32_u(aT)
I:
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+936)) = am
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = S
	T = 4673067354559610880
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = T
	aV = 8
	E = Fn3806(m, b+472, 26696, aV)
	a = m.M
	br = *(*int64)(unsafe.Add(a, _consts[22]))
	if E != 0 {
		goto J
	}
	e = 2
K:
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = e
	cu = *(*float64)(unsafe.Add(a, _consts[23]))
	if E != 0 {
		goto L
	}
	an = float64(0)
M:
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = an
	if 1 < uint64(e+-1) {
		goto N
	}
	ao = *(*float64)(unsafe.Add(a, uint32(b)+880))
	ap = float64(0)
	if base.F64_gt(ao, ap)|base.F64_lt(ao, ap) == 1 {
		goto n
	}
d:
	p = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = p
	bA = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bA
	if 1 < uint64(p+-1) {
		goto O
	}
	aq = *(*float64)(unsafe.Add(a, uint32(b)+880))
	ar = float64(0)
	if base.F64_gt(aq, ar)|base.F64_lt(aq, ar) != 1 {
		goto e
	}
o:
	q = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = q
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bJ
	if 1 < uint64(q+-1) {
		goto P
	}
	as = *(*float64)(unsafe.Add(a, uint32(b)+864))
	at = float64(0)
	if base.F64_gt(as, at)|base.F64_lt(as, at) != 1 {
		goto f
	}
p:
	bM = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bN
	if base.I32_wrap_i64(o) != 6 {
		goto Q
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bP
	Fn1937(m, b+720, b+248)
	a = m.M
	U = *(*int64)(unsafe.Add(a, uint32(b)+728))
	if 1 < uint64(U+-1) {
		goto R
	}
	au = *(*float64)(unsafe.Add(a, uint32(b)+720))
	av = float64(0)
	if base.F64_gt(au, av)|base.F64_lt(au, av) == 1 {
		goto q
	}
r:
	Z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = Z
	aa = 4680767234488926208
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aa
	cc = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Z
	cg = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ch
	Fn2479(m, b+656, b+120, b+104, b+88, b+72)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+664))
	cx = *(*float64)(unsafe.Add(a, uint32(b)+656))
	ab = ci
	aw = cx
S:
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+936)) = aw
T:
	cj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cy = *(*float64)(unsafe.Add(a, uint32(l2)))
	if uint32(f) <= uint32(b+5152) {
		goto s
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(a8-(b+5152)) < 131073 {
		goto s
	}
	Fn1437(m, b+5152)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
s:
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ac
	j = base.I32_wrap_i64(cj)
	if j < 6 {
		goto g
	}
	if base.B2i32(j == 7)&base.B2i32(base.I32_trunc_sat_f64_u(cy) == 0) != 0 {
		goto g
	}
	if j|128 == 195 {
		goto g
	}
	ad = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = ad
	ae = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ae
	ck = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ad
	Fn1775(m, b+5136, b+56, b+40)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
U:
	af = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = af
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ag
	co = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cp
	Fn1720(m, l0, b+24, b+8)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto k
G:
	if R == 0 {
		goto b
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bn
	aP = Fn3700(m, b+520)
	a = m.M
	if aP == 0 {
		goto b
	}
	goto m
J:
	e = br
	goto K
L:
	an = cu
	goto M
n:
	bu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bv
	bw = *(*int64)(unsafe.Add(a, _consts[23]))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bw
	bx = *(*int64)(unsafe.Add(a, _consts[22]))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bx
	Fn1769(m, b+864, b+440, b+424)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bz
	goto d
N:
	if e == 0 {
		goto d
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bt
	aW = Fn3700(m, b+456)
	a = m.M
	if aW == 0 {
		goto d
	}
	goto n
e:
	bD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bE
	Fn3826(m, b+848, b+392, 80, 1468088)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bG
	Fn3826(m, b+832, b+376, 368, 1468160)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bI
	goto o
O:
	if p == 0 {
		goto e
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bC
	aY = Fn3700(m, b+408)
	a = m.M
	if aY != 0 {
		goto o
	}
	goto e
f:
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = 4680766134977298432
	goto p
P:
	if q == 0 {
		goto f
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bL
	a1 = Fn3700(m, b+360)
	a = m.M
	if a1 != 0 {
		goto p
	}
	goto f
Q:
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = b2
	Fn3826(m, b+816, b+344, 84024, 1694024)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	X = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = X
	Y = 4680767234488926208
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = Y
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = X
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ca
	Fn3653(m, b+624, b+328, b+312, b+296, b+280, b+264)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	cw = *(*float64)(unsafe.Add(a, uint32(b)+624))
	*(*float64)(unsafe.Add(a, uint32(b)+936)) = cw
	cb = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cb
	goto T
q:
	bS = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bT
	Fn3826(m, b+704, b+216, 84024, 1468232)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = r
	V = 195
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = V
	W = 4680767234488926208
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = s
	bU = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = V
	bY = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bZ
	Fn3653(m, b+688, b+200, b+184, b+168, b+152, b+136)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	cv = *(*float64)(unsafe.Add(a, uint32(b)+688))
	ab = b0
	aw = cv
	goto S
R:
	if U == 0 {
		goto r
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bR
	a2 = Fn3700(m, b+232)
	a = m.M
	if a2 == 0 {
		goto r
	}
	goto q
g:
	cm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = cn
	goto U
B:
	F = int32(cq)
	m.G0 = b
	G = *(*int32)(unsafe.Add(a, uint32(F+4)))
	k = *(*int32)(unsafe.Add(a, uint32(F)))
	H = b + 604
	I = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if I == 0 {
		goto t
	}
	if H == 0 {
		goto t
	}
	bd = *(*int32)(unsafe.Add(a, uint32(k)))
	if bd == H {
		goto V
	}
	l = 0
W:
	if l != 0 {
		goto X
	}
	Fn21(m, k, G)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	t = l
	u = G
	goto u
t:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	l = I
	goto W
}
func Fn748(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aj, b, ak, al, i, c, j, am, an, k, ao, ap, aq, ar, l, as int32
	var at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI int32
	var aJ, aK, aL, aM, aN, n, aO, aP, aQ, aR, aS, aT, aU, y, z, A int32
	var o, e, aV, aW, aX, d, f, B, aY int32
	var g, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, C, a9, ba, h, bb int64
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, p, bn, bo, bp, bq int64
	var D, br, bs, bt, bu, q, bv, bw, bx, by, bz, r, bA, bB, bC, bD int64
	var bE, E, bF, bG, bH, bI, s, bJ, bK, bL, bM, bN, F, bO, bP, bQ int64
	var G, H, bR, bS, bT, bU, bV, bW, I, J, bX, bY, bZ, b0, K, L int64
	var b1, b2, b3, b4, b5, b6, b7, b8, t, b9, ca, cb, cc, cd, ce, cf int64
	var cg, ch, N, ci int64
	var u, O, P, v, Q, R, S, w, T, U, V, W, X, Y, Z, aa float64
	var ab, ac, ad, cj, ae, af, x, ag, ah, ai float64
	aj = m.G0
	b = aj - 2688
	m.G0 = b
	if 33030144 <= uint32(b+608) {
		goto m
	}
	ak = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ak-(b+608)) < 131073 {
		goto m
	}
	Fn1437(m, b+608)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
m:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = g
	i = *(*int32)(unsafe.Add(a, _consts[6]))
	c = i + l1
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2432)))
	u = *(*float64)(unsafe.Add(a, uint32(c)+2424))
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = base.I64_extend_i32_u(j) & 255
	if 1 < uint32((j+-1)&255) {
		goto s
	}
	O = float64(0)
	if base.F64_gt(u, O)|base.F64_lt(u, O) == 1 {
		goto n
	}
o:
	bf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bg
	at = Fn3806(m, b+448, 153624, 5)
	a = m.M
	if at != 0 {
		goto t
	}
	bh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bi
	au = Fn3806(m, b+432, 136896, 8)
	a = m.M
	if au != 0 {
		goto u
	}
	bj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bk
	av = Fn3806(m, b+64, 154384, 14)
	a = m.M
	if av != 0 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
c:
	m.G0 = b + 2688
	return
a:
	return
n:
	P = base.F64_convert_i32_u(l1)
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a2
	an = Fn3806(m, b+528, 154384, 14)
	a = m.M
	if an != 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = P
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2448)))
	v = *(*float64)(unsafe.Add(a, uint32(c)+2440))
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = base.I64_extend_i32_u(k) & 255
	if 1 < uint32((k+-1)&255) {
		goto w
	}
	Q = float64(0)
	if base.F64_gt(v, Q)|base.F64_lt(v, Q) != 1 {
		goto i
	}
g:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = 0
x:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(l0))) = be
	goto c
s:
	if j&255 == 0 {
		goto o
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a0
	am = Fn3700(m, b+544)
	a = m.M
	if am == 0 {
		goto o
	}
	goto n
h:
	Fn1142(m, l2, l1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = P
	l = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+2272)) = uint8(l)
	h = 0
	*(*int64)(unsafe.Add(a, uint32(c)+2264)) = h
	Fn3743(m, l1)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+2256)) = uint8(l)
	*(*int64)(unsafe.Add(a, uint32(c)+2248)) = h
	Fn3743(m, l1)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+2240)) = uint8(l)
	*(*int64)(unsafe.Add(a, uint32(c)+2232)) = h
	Fn3743(m, l1)
	a = m.M
	as = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+2432)) = uint8(as)
	*(*int64)(unsafe.Add(a, uint32(c)+2424)) = h
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bc
	goto x
i:
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a8
	Fn745(m, b+2672, l1, b+496, b+480)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	if 1 < uint64(C+-1) {
		goto y
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	S = float64(0)
	if base.F64_gt(R, S)|base.F64_lt(R, S) != 1 {
		goto g
	}
	goto h
w:
	if k&255 == 0 {
		goto i
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a4
	ao = Fn3700(m, b+512)
	a = m.M
	if ao != 0 {
		goto g
	}
	goto i
y:
	if C == 0 {
		goto g
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ba
	aq = Fn3700(m, b+464)
	a = m.M
	if aq == 0 {
		goto g
	}
	goto h
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
d:
	b7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b8
	Fn3826(m, b+2672, b+144, 137032, 1203488)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = t
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = b9
	if 1 < uint64(t+-1) {
		goto z
	}
	ah = *(*float64)(unsafe.Add(a, uint32(b)+592))
	ai = float64(0)
	if base.F64_gt(ah, ai)|base.F64_lt(ah, ai) != 1 {
		goto b
	}
A:
	cc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cd
	Fn3826(m, b+2672, b+112, 137032, 1203560)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cf
	y = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	z = 72
	A = int32(*(*uint16)(unsafe.Add(a, uint32(y<<1)+uint32(_consts[2]))))
	o = y * 12
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[3])))
	aV = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[4])))
	if uint32(aV) <= uint32(e) {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[3]))) = e + A
	aW = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(aW+int32(uint32(e)>>4)))) = uint8(z)
	d = e
C:
	f = i + d
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = d + 16
	B = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	cg = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ch
	Fn3788(m, d, B, b+96)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(d)
	N = 72
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = N
	ci = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ci
	Fn2224(m, l0, b+80)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto c
v:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2464)))
	x = *(*float64)(unsafe.Add(a, uint32(c)+2456))
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = base.I64_extend_i32_u(n) & 255
	if 1 < uint32((n+-1)&255) {
		goto D
	}
	ag = float64(0)
	if base.F64_gt(x, ag)|base.F64_lt(x, ag) == 1 {
		goto p
	}
j:
	b1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = b2
	Fn3826(m, b+576, b, 100296, 1203704)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = b4
E:
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b6
	goto c
u:
	bl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bm
	Fn3826(m, b+2672, b+416, 135080, 1202912)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	w = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	p = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = w
	if 1 < uint64(p+-1) {
		goto F
	}
	T = float64(0)
	if base.F64_gt(w, T)|base.F64_lt(w, T) != 1 {
		goto k
	}
e:
	by = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bz
	Fn3826(m, b+2672, b+320, 135080, 1203128)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = r
	bA = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bA
	if 1 < uint64(r+-1) {
		goto G
	}
	Y = *(*float64)(unsafe.Add(a, uint32(b)+592))
	Z = float64(0)
	if base.F64_gt(Y, Z)|base.F64_lt(Y, Z) == 1 {
		goto q
	}
	goto b
t:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
f:
	bH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bI
	Fn3826(m, b+2672, b+256, 156848, 1203272)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = s
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bJ
	if 1 < uint64(s+-1) {
		goto H
	}
	ac = *(*float64)(unsafe.Add(a, uint32(b)+592))
	ad = float64(0)
	if base.F64_gt(ac, ad)|base.F64_lt(ac, ad) == 1 {
		goto r
	}
	goto d
k:
	bp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bq
	Fn3826(m, b+592, b+384, 135112, 1202984)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if 1 < uint64(D+-1) {
		goto I
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+592))
	V = float64(0)
	if base.F64_gt(U, V)|base.F64_lt(U, V) != 1 {
		goto l
	}
	goto e
F:
	if p == 0 {
		goto k
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bo
	ax = Fn3700(m, b+400)
	a = m.M
	if ax != 0 {
		goto e
	}
	goto k
l:
	bt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bu
	Fn3826(m, b+2672, b+352, 135128, 1203056)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = q
	bv = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bv
	if 1 < uint64(q+-1) {
		goto J
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+592))
	X = float64(0)
	if base.F64_gt(W, X)|base.F64_lt(W, X) == 1 {
		goto e
	}
	goto f
I:
	if D == 0 {
		goto l
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bs
	az = Fn3700(m, b+368)
	a = m.M
	if az != 0 {
		goto e
	}
	goto l
J:
	if q == 0 {
		goto f
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bx
	aB = Fn3700(m, b+336)
	a = m.M
	if aB == 0 {
		goto f
	}
	goto e
q:
	bD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bE
	Fn3826(m, b+576, b+288, 135112, 1203200)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if 1 < uint64(E+-1) {
		goto K
	}
	aa = *(*float64)(unsafe.Add(a, uint32(b)+576))
	ab = float64(0)
	if base.F64_gt(aa, ab)|base.F64_lt(aa, ab) != 1 {
		goto b
	}
	goto f
G:
	if r == 0 {
		goto b
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bC
	aD = Fn3700(m, b+304)
	a = m.M
	if aD == 0 {
		goto b
	}
	goto q
K:
	if E == 0 {
		goto b
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bG
	aF = Fn3700(m, b+272)
	a = m.M
	if aF == 0 {
		goto b
	}
	goto f
r:
	bM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bN
	Fn3826(m, b+2672, b+224, 156848, 1203344)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = F
	bO = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bO
	if base.I32_wrap_i64(F) != 72 {
		goto L
	}
	cj = *(*float64)(unsafe.Add(a, uint32(b)+576))
	aJ = *(*int32)(unsafe.Add(a, uint32(i+base.I32_trunc_sat_f64_u(cj))))
	af = base.F64_convert_i32_u(aJ)
M:
	if base.F64_gt(af, float64(1)) == 0 {
		goto d
	}
N:
	bV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bW
	Fn3826(m, b+2672, b+160, 156848, 1203416)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = J
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
	goto c
H:
	if s == 0 {
		goto d
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bL
	aH = Fn3700(m, b+240)
	a = m.M
	if aH == 0 {
		goto d
	}
	goto r
O:
	bR = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bU
	aL = Fn3820(m, b+192, b+176)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL != -1 {
		goto d
	}
	goto N
L:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bQ
	Fn2475(m, b+2672, b+208)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	ae = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	G = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = G
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = ae
	H = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = H
	if G != H {
		goto O
	}
	af = ae
	goto M
p:
	bZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b0
	Fn3826(m, b+2672, b+32, 137016, 1203632)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = K
	aQ = Fn3806(m, b+16, 156776, 2)
	a = m.M
	if aQ != 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = 0
	goto E
D:
	if n&255 == 0 {
		goto j
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bY
	aO = Fn3700(m, b+48)
	a = m.M
	if aO == 0 {
		goto j
	}
	goto p
z:
	if t == 0 {
		goto b
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cb
	aT = Fn3700(m, b+128)
	a = m.M
	if aT == 0 {
		goto b
	}
	goto A
B:
	aX = Fn3716(m, A, z)
	a = m.M
	d = aX
	goto C
}
func Fn891(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aF, b, aG, aH, E, d, F, G, t, j, aI, aJ, aK, aL, f, aM int32
	var H, k, I, l, J, g, K, n, aN, aO, aP, aQ, aR, aS, o, aT int32
	var L, aU, aV, aW, aX, aY, aZ, N, O, P, u, v, a0, w, a1, Q int32
	var p, h, x, a2, a3, a4, R, S, a5, a6, a7, a8, a9, ba, bb, bc int32
	var bd, be, bf, T, U, y, q, bg, bh, bi, i, r, V, bj, W, X int32
	var bk, Y, bl, Z, bm, bn, bo, bp, bq, br, bs, bt, z, bu, bv, bw int32
	var bx, by, bz int32
	var c, aa, bA, ab, bB, bC, bD, bE, e, ac, ad, bF, bG, bH, bI, bJ int64
	var bK, ae, bL, bM, bN, bO, bP, bQ, af, bR, bS, bT, bU, bV, bW, bX int64
	var bY, bZ, b0, b1, b2, ag, b3, b4, b5, b6, b7, b8, b9, ah, ai, aj int64
	var ak, al, am, ca, cb, cc, cd, ce, cf, s, cg, ch, ci, cj, ck, cl int64
	var an, cm, cn, ao, co, cp, ap, aq, cq, cr, cs, ct, cu, cv, cw, cx int64
	var A, B, ar, as, at, au, cy, cz, cA, cB, cC, cD, cE, cF, C, D int64
	var av, aw, ax, ay, cG, cH, cI, cJ, cK, cL, az int64
	var cM, cN, aA, aB, aC, aD, aE float64
	_, _ = aP, aW
	aF = m.G0
	b = aF - 3024
	m.G0 = b
	if 33030144 <= uint32(b+976) {
		goto h
	}
	aG = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aG-(b+976)) < 131073 {
		goto h
	}
	Fn1437(m, b+976)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
h:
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
	E = 0
	d = *(*int32)(unsafe.Add(a, _consts[6]))
	F = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(F<<1)+uint32(_consts[2]))))
	t = F * 12
	j = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[3])))
	aI = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[4])))
	if uint32(aI) <= uint32(j) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[3]))) = j + G
	aJ = *(*int32)(unsafe.Add(a, _consts[5]))
	aK = 72
	*(*uint8)(unsafe.Add(a, uint32(aJ+int32(uint32(j)>>4)))) = uint8(aK)
	f = j
k:
	aM = 0
	H = *(*int32)(unsafe.Add(a, _consts[6]))
	k = H + f
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aM
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 4
	I = f + 16
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(k))) = E
	base.MemoryFill(m, H+I, int32(0), int32(32))
	l = d + f
	J = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(f)
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aa
	bA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bA
	ab = aa & 4294967295
	if ab != 7 {
		o = J
		goto d
	}
	cM = *(*float64)(unsafe.Add(a, uint32(b)+944))
	g = base.I32_trunc_sat_f64_u(cM)
	K = d + g
	n = int32(*(*uint16)(unsafe.Add(a, uint32(K)+6)))
	if n == 0 {
		o = g
		goto d
	}
	bB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bC
	aN = Fn1806(m, b+672)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN != 0 {
		o = g
		goto d
	}
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[6]))
	aR = *(*int32)(unsafe.Add(a, _consts[59]))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+aR+n*24)+22)))
	if aS == 0 {
		goto l
	}
	o = g
d:
	bD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bE
	Fn1604(m, b+928, b+656)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	cN = *(*float64)(unsafe.Add(a, uint32(b)+928))
	L = base.I32_trunc_sat_f64_u(cN)
	aU = *(*int32)(unsafe.Add(a, uint32(d+L)))
	N = E
	O = o
	P = L
	u = 65536
	v = aU
m:
	a0 = *(*int32)(unsafe.Add(a, _consts[60]))
	if v == 0 {
		goto n
	}
	w = d + P
	a1 = 4
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	p = 0
	h = N + d + a1
	x = d
o:
	if u != 65536 {
		goto p
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(a2) <= uint32(p) {
		goto e
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if uint32(a3) <= uint32(p) {
		goto e
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	e = *(*int64)(unsafe.Add(a, uint32(x+a4)))
	if e == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(e) {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = e
f:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bG
r:
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(d+O)+6)))
	if u == a7 {
		goto c
	}
	if ab != 7 {
		goto s
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[60]))
	if a8 == a0 {
		goto c
	}
s:
	bH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bK
	Fn1887(m, b+800, b+640, b+624)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+808))
	if 1 < uint64(ae+-1) {
		goto t
	}
	aA = *(*float64)(unsafe.Add(a, uint32(b)+800))
	aB = float64(0)
	if base.F64_gt(aA, aB)|base.F64_lt(aA, aB) == 1 {
		goto c
	}
b:
	W = p + 1
	if v != W {
		p = W
		h = h + 12
		x = x + 8
		goto o
	}
n:
	X = 0
	bk = *(*int32)(unsafe.Add(a, _consts[18]))
	Y = Fn3694(m, X, 6)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, _consts[6]))
	Z = Y + bl
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(Z))) = bk + 342
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(Y)
	bm = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if bm == 0 {
		goto u
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ai
	aj = 4680856294930776064
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aj
	ak = 195
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ak
	Fn1787(m, b+816, b+432, b+416, -2005222134)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = al
	ca = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cd
	Fn2474(m, b+816, b+400, b+384, b+368)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cf
v:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+936))
	if bq != 72 {
		goto w
	}
	an = 195
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = an
	cm = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cn
	ao = 4680844200302870528
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = an
	Fn1670(m, b+912, b+240, b+224)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
x:
	cu = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(l3))) = cv
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if z != 1 {
		goto y
	}
	cw = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cw
	cx = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cx
	Fn3826(m, b+816, b+96, 84560, 1252088)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = A
	Fn3826(m, b+816, b+80, 84576, 1252160)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = as
	at = 195
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = at
	au = 4684851095552393216
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ar
	cy = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cD
	Fn3653(m, b+944, b+64, b+48, b+32, b+16, b)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
i:
	az = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = az
	*(*int64)(unsafe.Add(a, uint32(l0))) = az
	m.G0 = b + 3024
	return
a:
	return
j:
	aL = Fn3716(m, G, 72)
	a = m.M
	f = aL
	goto k
l:
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	aW = 0
	aX = *(*int32)(unsafe.Add(a, _consts[6]))
	aY = *(*int32)(unsafe.Add(a, _consts[59]))
	aZ = *(*int32)(unsafe.Add(a, uint32(aX+aY+n*24)+8))
	N = aZ + 8
	O = g
	P = 0
	u = n
	v = aV
	goto m
e:
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ad
	goto f
p:
	S = 4
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(h+S))))
	if a5&S == 0 {
		goto b
	}
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(h+5))))
	if ac == 5 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ac
	a6 = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(a6)
	goto r
q:
	if e&4398046511104 != 0 {
		R = b + 816
		*(*int64)(unsafe.Add(a, uint32(R)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(R))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto f
c:
	bN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bQ
	Fn890(m, b+896, l1, b+592, b+576)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+904))
	if 1 < uint64(af+-1) {
		goto z
	}
	aC = *(*float64)(unsafe.Add(a, uint32(b)+896))
	aD = float64(0)
	if base.F64_gt(aC, aD)|base.F64_lt(aC, aD) != 1 {
		goto g
	}
	goto b
t:
	if ae == 0 {
		goto b
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bM
	ba = Fn3700(m, b+608)
	a = m.M
	if ba == 0 {
		goto b
	}
	goto c
g:
	bd = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if bd == 0 {
		goto A
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bU
	Fn3826(m, b+848, b+544, 88560, 1252016)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = b0
	Fn2474(m, b+864, b+528, b+512, b+496)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
B:
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = b9
	goto b
z:
	if af == 0 {
		goto g
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bS
	bc = Fn3700(m, b+560)
	a = m.M
	if bc != 0 {
		goto b
	}
	goto g
A:
	T = 72
	U = int32(*(*uint16)(unsafe.Add(a, uint32(Q<<1)+uint32(_consts[2]))))
	y = Q * 12
	q = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[3])))
	bg = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[4])))
	if uint32(bg) <= uint32(q) {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[3]))) = q + U
	bh = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(bh+int32(uint32(q)>>4)))) = uint8(T)
	i = q
D:
	r = d + i
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = i + 16
	V = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = V
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = b2
	Fn3788(m, i, V, b+480)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(i)
	ag = 72
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ag
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = b5
	Fn1784(m, b+816, b+464, b+448)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = b7
	goto B
C:
	bi = Fn3716(m, U, T)
	a = m.M
	i = bi
	goto D
u:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = s
	cg = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = s
	Fn1934(m, b+816, b+352, b+336, b+320)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cl
	goto v
w:
	co = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cp
	Fn3826(m, b+832, b+304, 48888, 1681496)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	ap = 195
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ap
	aq = 4680844200302870528
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ap
	cq = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ct
	Fn2474(m, b+912, b+288, b+272, b+256)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto x
y:
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 2
	if z != 0 {
		goto E
	}
	aE = float64(0)
F:
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = aE
	if z == 0 {
		goto i
	}
	cE = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cE
	cF = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cF
	Fn3826(m, b+816, b+208, 84560, 1252232)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = C
	Fn3826(m, b+880, b+192, 84576, 1252304)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aw
	ax = 195
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ax
	ay = 4684854394087276544
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = av
	cG = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cL
	Fn3653(m, b+816, b+176, b+160, b+144, b+128, b+112)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto i
E:
	aE = float64(1)
	goto F
}
func Fn955(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var X, b, Y, Z, aa, q, v, ab, ac, ad, ae, w, x, y, r, j int32
	var af, ag, ah, i, k, z, ai, aj, ak, al, am, s, g, an, ao, ap int32
	var aq, A, B, d, C, t, ar, as, at, D, au, av, aw, ax, ay, az int32
	var aA, aB, aC, aD, E, l, aE, aF, aG, n int32
	var c, F, G, aH, aI, aJ, aK, aL, H, I, aM, aN, aO, aP, aQ, aR int64
	var J, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6 int64
	var a7, a8, a9, ba, bb, bc, bd, be, bf, o, K, bg, bh, bi, bj, bk int64
	var bl, f, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz int64
	var bA, bB, bC, bD, L, N, bE, O, bF, bG, bH, P, Q, bI, bJ, R int64
	var bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ int64
	var b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf int64
	var cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv int64
	var cw, cx, cy, cz, cA, cB, cC, S, cD, cE, T int64
	var cF, cG, e, cH, U, h, V, u, W, p, cI, cJ, cK, cL float64
	_ = an
	X = m.G0
	b = X - 2928
	m.G0 = b
	if 33030144 <= uint32(b+848) {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(Y-(b+848)) < 131073 {
		goto f
	}
	Fn1437(m, b+848)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
f:
	c = 0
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
	F = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if F != 72 {
		goto m
	}
	aa = 0
	q = *(*int32)(unsafe.Add(a, _consts[6]))
	cF = *(*float64)(unsafe.Add(a, uint32(l2)))
	v = q + base.I32_trunc_sat_f64_u(cF)
	ab = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(ab)
	G = 1
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = G
	aH = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aH
	ac = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if ac == aa {
		goto n
	}
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aL
	Fn3826(m, b+768, b+592, 88560, 1131200)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = I
	aM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aP
	Fn2474(m, b+800, b+576, b+560, b+544)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
o:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aY
	s = q
p:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+840))
	cG = *(*float64)(unsafe.Add(a, uint32(b)+832))
	g = base.I32_wrap_i64(F)
	an = base.B2i32(g != 72)
	o = bf
	e = cG
q:
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = 0
	K = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = K
	if o != K {
		goto r
	}
	if base.F64_gt(e, float64(0)) != 0 {
		goto g
	}
b:
	T = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
	m.G0 = b + 2928
	return
a:
	return
m:
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = a0
	Fn2475(m, b+816, b+672)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = a6
	Fn3826(m, b+720, b+656, 88560, 1672136)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bc
	Fn2474(m, b+2912, b+640, b+624, b+608)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = be
	am = *(*int32)(unsafe.Add(a, _consts[6]))
	s = am
	goto p
n:
	w = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	x = 72
	y = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[2]))))
	r = w * 12
	j = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[3])))
	af = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[4])))
	if uint32(af) <= uint32(j) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[3]))) = j + y
	ag = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(ag+int32(uint32(j)>>4)))) = uint8(x)
	i = j
t:
	k = q + i
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = i + 16
	z = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = z
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aR
	Fn3788(m, i, z, b+528)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	J = 72
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = J
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(i)
	aS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aT = *(*int64)(unsafe.Add(a, uint32(l2)))
	aU = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aS
	Fn1784(m, b+2912, b+512, b+496)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aW
	goto o
s:
	ah = Fn3716(m, y, x)
	a = m.M
	i = ah
	goto t
g:
	if o == 1 {
		U = e
		goto u
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bl
	Fn1533(m, b+2912, b+448)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	cH = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	U = cH
u:
	h = base.F64_add(U, float64(-1))
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto v
	}
	B = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
w:
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 1
	d = int32(uint32(B) >> 1)
	p = base.F64_convert_i32_u(d)
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = p
	if g != 72 {
		goto x
	}
	if d == 2147483647 {
		goto y
	}
	cI = *(*float64)(unsafe.Add(a, uint32(l2)))
	C = base.I32_trunc_sat_f64_u(cI)
	t = s + C
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(ar) <= uint32(d) {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if uint32(as) <= uint32(d) {
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(t)+4))
	f = *(*int64)(unsafe.Add(a, uint32(s+at+d<<3)))
	if f == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(f) {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = f
d:
	N = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = N
	bE = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bE
	if base.I32_wrap_i64(N) != 0 {
		goto A
	}
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(C)
	O = 72
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = O
	bF = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bF
	Fn2167(m, b+784, b+368, d)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
A:
	bG = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bH
e:
	P = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = P
	bI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bJ
	Fn956(m, b+2912, b+320, b+304)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = 0
	R = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = R
	bK = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	if bK != R {
		goto B
	}
	cJ = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	if base.F64_gt(cJ, float64(0)) == 0 {
		goto b
	}
C:
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = p
	if g == 72 {
		goto D
	}
	if g != 0 {
		goto E
	}
	Fn3714(m, 42, 85048)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bj
	ao = Fn3820(m, b+480, b+464)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao != -1 {
		goto b
	}
	goto g
v:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		A = 0
		goto F
	}
	V = float64(4.294967296e+09)
	u = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), V)), h)
	if base.F64_lt(u, float64(0)) != 0 {
		goto G
	}
	W = u
H:
	A = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(W))
F:
	B = A
	goto w
G:
	W = base.F64_add(u, V)
	goto H
c:
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = L
	goto d
x:
	if g&-129 != 67 {
		goto I
	}
	bs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bv
	Fn1689(m, b+2912, b+400, b+384)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bx
	goto e
y:
	bm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bp
	Fn2481(m, b+2912, b+352, b+336)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = br
	goto e
z:
	if f&4398046511104 != 0 {
		D = b + 2912
		*(*int64)(unsafe.Add(a, uint32(D)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(D))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto d
I:
	by = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bB
	Fn2481(m, b+2912, b+432, b+416)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bD
	goto e
B:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bO
	az = Fn3820(m, b+288, b+272)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az != -1 {
		goto b
	}
	goto C
h:
	if base.I32_wrap_i64(o) != 1 {
		goto J
	}
	if g != 72 {
		goto K
	}
	cL = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(e, float64(-1)) == 0 {
		goto i
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto i
	}
	l = base.I32_trunc_sat_f64_u(e)
L:
	if 2147483646 < uint32(l) {
		goto j
	}
	if base.F64_ne(e, base.F64_convert_i32_u(l)) != 0 {
		goto j
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b))) = cc
	Fn3791(m, base.I32_trunc_sat_f64_u(cL), l, b)
	a = m.M
	cd = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ce
k:
	cl = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cm
	n = b + 768
l:
	S = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = S
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = p
	cD = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cE
	o = S
	e = p
	goto q
E:
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b8
	Fn1774(m, b+2912, b+192, b+176, b+160)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ca
	goto h
D:
	if d == 2147483647 {
		goto M
	}
	cK = *(*float64)(unsafe.Add(a, uint32(l2)))
	bP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bQ
	Fn3791(m, base.I32_trunc_sat_f64_u(cK), d, b+256)
	a = m.M
	bR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bS
N:
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = b2
	goto h
M:
	bT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bY
	Fn1774(m, b+2912, b+240, b+224, b+208)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = b0
	goto N
J:
	cv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cA
	Fn1774(m, b+2912, b+144, b+128, b+112)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cC
	n = b + 752
	goto l
K:
	cn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cs
	Fn1774(m, b+2912, b+96, b+80, b+64)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cu
	n = b + 768
	goto l
i:
	if base.F64_gt(e, float64(0)) != 0 {
		goto O
	}
	E = 0
P:
	l = E
	goto L
O:
	E = -1
	goto P
j:
	cf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ck
	Fn1774(m, b+752, b+48, b+32, b+16)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto k
	goto k
}
func Fn1085(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var ag, b, ah, ai, aj, h, e, ak, al, am, an, ao, ap, aq, ar, A int32
	var B, as, at, au, av, aw, ax, ay, i, C, D, t, j, az, aA, aB int32
	var k, u, E, F, v, l, aC, aD, aE, f, g, G, aF, aG, aH, aI int32
	var aJ, aK, aL, aM, aN, aO, aP, H, aQ, aR, aS, w, x, y int32
	var c, aT, aU, aV, aW, I, n, aX, aY, aZ, J, a0, a1, a2, a3, a4 int64
	var o, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, K, L, N, O, bf int64
	var bg, bh, p, bi, bj, P, bk, bl, bm, bn, bo, bp, bq, br, bs, bt int64
	var bu, bv, Q, R, bw, bx, by, bz, q, S, bA, bB, bC, T, bD, bE int64
	var bF, bG, z, r, U, bH, bI, bJ, bK, bL, bM, bN, bO, V, W, bP int64
	var bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, X int64
	var Y, b5, b6, b7, b8, Z, aa, b9, ca, d, cb, cc, cd, ce, cf, cg int64
	var ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw int64
	var cx, cy, cz, cA int64
	var cB, ab, ac, cC, cD, cE, s, cF, ad, cG, ae, af, cH, cI float64
	ag = m.G0
	b = ag - 3376
	m.G0 = b
	if 33030144 <= uint32(b+1312) {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ah-(b+1312)) < 131073 {
		goto c
	}
	Fn1437(m, b+1312)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = c
	aT = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aW
	Fn2481(m, b+1296, b+896, b+880)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[6]))
	e = h + l2
	I = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	cB = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = cB
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = n
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aZ
	Fn2474(m, b+1120, b+864, b+848, b+832)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	if 1 < uint64(J+-1) {
		goto j
	}
	ab = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	ac = float64(0)
	if base.F64_gt(ab, ac)|base.F64_lt(ab, ac) == 1 {
		goto d
	}
e:
	a4 = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = a4
	cC = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = cC
	Fn1521(m, b+1216, 2)
	a = m.M
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = o
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ba
	Fn2479(m, b+3360, b+784, b+768, b+752, b+736)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = bc
k:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = be
	K = 1
	L = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	if L != K {
		goto l
	}
	cD = *(*float64)(unsafe.Add(a, uint32(l8)))
	p = K
	s = base.F64_add(cD, float64(1))
m:
	ap = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if ap != 72 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = 1
	cF = *(*float64)(unsafe.Add(a, uint32(l6)))
	aq = *(*int32)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(cF))))
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = base.F64_convert_i32_u(aq)
o:
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = p
	P = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	ad = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	if p != 1 {
		goto p
	}
	if P != 1 {
		goto b
	}
	if base.F64_ne(s, ad) != 0 {
		goto b
	}
f:
	bo = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = br
	Fn2481(m, b+1232, b+640, b+624)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bv
	Fn2481(m, b+3360, b+608, b+592)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = R
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = Q
	Fn2476(m, b+3360, b+576, b+560, b+544)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	cG = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = cG
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = q
	S = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = q
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bC
	Fn2474(m, b+1056, b+528, b+512, b+496)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	if 1 < uint64(T+-1) {
		goto q
	}
	ae = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	af = float64(0)
	if base.F64_gt(ae, af)|base.F64_lt(ae, af) == 1 {
		goto g
	}
h:
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bY
	Fn1549(m, b+960, b+288)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = b2
	Fn1548(m, b+1184, b+272, b+256)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
r:
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = b4
s:
	aS = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aS == 0 {
		goto t
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cw
	w = b + 16
	x = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if x < 6 {
		goto i
	}
	if x&2147483519 == 67 {
		goto i
	}
	cI = *(*float64)(unsafe.Add(a, uint32(w)))
	if base.B2i32(x != 7)|base.B2i32(base.I32_trunc_sat_f64_u(cI) != 0) != 0 {
		y = w
		goto u
	}
i:
	y = b
u:
	cx = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cy
v:
	m.G0 = b + 3376
	return
a:
	return
d:
	a2 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = a3
	Fn2483(m, b+1248, b+800)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto k
j:
	if J == 0 {
		goto e
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = a1
	al = Fn3700(m, b+816)
	a = m.M
	if al == 0 {
		goto e
	}
	goto d
l:
	N = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = N
	O = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = O
	bf = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	bg = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bf
	Fn1984(m, b+3360, b+720, b+704)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	cE = *(*float64)(unsafe.Add(a, uint32(b)+3360))
	p = bh
	s = cE
	goto m
n:
	bi = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bj
	Fn2475(m, b+1264, b+688)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto o
b:
	X = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = Y
	b5 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = X
	Fn2481(m, b+3360, b+240, b+224)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = b8
	if L != 1 {
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = 1
	cH = *(*float64)(unsafe.Add(a, uint32(l8)))
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = base.F64_add(cH, float64(1))
x:
	aM = 0
	aN = *(*int32)(unsafe.Add(a, _consts[18]))
	aO = Fn3694(m, aM, 6)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, _consts[6]))
	H = aO + aP
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(H))) = aN + 176
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ck
	Fn1085(m, b+1168, b+176, l2, b+160, b+144, b+128, b+112, b+96, b+80)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cq
	Fn2476(m, b+3360, b+64, b+48, b+32)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = cs
	goto s
p:
	A = base.I32_wrap_i64(P)
	B = base.I32_wrap_i64(p)
	if B&-129 != 67 {
		goto y
	}
	if A&-129 == 67 {
		goto z
	}
y:
	if B != A {
		goto b
	}
	if base.I32_trunc_sat_f64_u(s) == base.I32_trunc_sat_f64_u(ad) {
		goto f
	}
	goto b
z:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bn
	as = Fn3807(m, b+672, b+656)
	a = m.M
	if as == 0 {
		goto b
	}
	goto f
g:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+1288))
	if ay != 72 {
		goto A
	}
	i = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	C = 72
	D = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[2]))))
	t = i * 12
	j = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[3])))
	az = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[4])))
	if uint32(az) <= uint32(j) {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[3]))) = j + D
	aA = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(aA+int32(uint32(j)>>4)))) = uint8(C)
	k = j
C:
	u = h + k
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = k + 16
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	E = 72
	F = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[2]))))
	v = i * 12
	l = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[3])))
	aC = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[4])))
	if uint32(aC) <= uint32(l) {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[3]))) = l + F
	aD = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(aD+int32(uint32(l)>>4)))) = uint8(E)
	f = l
E:
	g = h + f
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = f + 16
	G = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bG
	Fn3788(m, f, G, b+384)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g))) = 2
	z = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_u(k)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = r
	U = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_convert_i32_u(f)
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = r
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = z
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = r
	bM = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bM
	Fn1945(m, b+1168, b+368, b+352, b+336, b+320, b+304)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
F:
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = bW
	goto r
q:
	if T == 0 {
		goto h
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bE
	ax = Fn3700(m, b+480)
	a = m.M
	if ax == 0 {
		goto h
	}
	goto g
A:
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bO
	Fn3826(m, b+1136, b+464, 229288, 1692944)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	V = 1
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = V
	W = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = V
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bU
	Fn2479(m, b+1168, b+448, b+432, b+416, b+400)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto F
B:
	aB = Fn3716(m, D, C)
	a = m.M
	k = aB
	goto C
D:
	aE = Fn3716(m, F, E)
	a = m.M
	f = aE
	goto E
w:
	Z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = Z
	aa = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aa
	b9 = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Z
	Fn1984(m, b+1184, b+208, b+192)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto x
t:
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cA
	goto v
}
func Fn1225(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var aj, b, ak, al, am, h, e, an, ao, ap, aq, ar, as, at, au, C int32
	var D, av, aw, ax, ay, i, E, F, r, j, az, aA, aB, k, s, G int32
	var H, t, l, aC, aD, aE, f, g, I, aF, aG, aH, aI, aJ, aK, u int32
	var v, w, aL, aM, aN, aO, aP, aQ, J, aR, aS, aT, x, y, z int32
	var c, aU, aV, aW, aX, K, n, aY, aZ, a0, L, a1, a2, a3, a4, a5 int64
	var o, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, N, O, P, bg, bh int64
	var bi, bj, Q, R, bk, bl, bm, bn, p, S, bo, bp, bq, T, br, bs int64
	var bt, bu, A, q, U, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, V int64
	var W, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT int64
	var bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, X, Y, b5, b6, b7 int64
	var b8, Z, aa, b9, ca, d, cb, cc, cd, ce, cf, cg, ch, ci, ab, ac int64
	var cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu int64
	var B, cv, ad, ae, cw, cx, cy, af, ag, cz, ah, ai, cA, cB, cC float64
	aj = m.G0
	b = aj - 3264
	m.G0 = b
	if 33030144 <= uint32(b+1216) {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ak-(b+1216)) < 131073 {
		goto d
	}
	Fn1437(m, b+1216)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = c
	aU = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aX
	Fn2481(m, b+1200, b+800, b+784)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = 37
	B = base.F64_convert_i32_u(l2)
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = B
	h = *(*int32)(unsafe.Add(a, _consts[6]))
	e = h + l2
	K = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	cv = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = cv
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = n
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = a0
	Fn2474(m, b+1040, b+768, b+752, b+736)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	if 1 < uint64(L+-1) {
		goto l
	}
	ad = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	ae = float64(0)
	if base.F64_gt(ad, ae)|base.F64_lt(ad, ae) == 1 {
		goto e
	}
f:
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = B
	a5 = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	cw = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = a5
	Fn1521(m, b+1088, 2)
	a = m.M
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = o
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bb
	Fn2479(m, b+1008, b+688, b+672, b+656, b+640)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bd
m:
	be = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = bf
	N = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if N != 1 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = 1
	cx = *(*float64)(unsafe.Add(a, uint32(l7)))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = base.F64_add(cx, float64(1))
o:
	as = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if as != 72 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 1
	cy = *(*float64)(unsafe.Add(a, uint32(l6)))
	at = *(*int32)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(cy))))
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = base.F64_convert_i32_u(at)
q:
	af = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	Q = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	ag = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	R = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	if R != 1 {
		goto r
	}
	if Q != 1 {
		goto b
	}
	if base.F64_ne(af, ag) != 0 {
		goto b
	}
g:
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 37
	cz = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = cz
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = p
	S = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = p
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bq
	Fn2474(m, b+960, b+544, b+528, b+512)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+968))
	if 1 < uint64(T+-1) {
		goto s
	}
	ah = *(*float64)(unsafe.Add(a, uint32(b)+960))
	ai = float64(0)
	if base.F64_gt(ah, ai)|base.F64_lt(ah, ai) == 1 {
		goto h
	}
i:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bQ
	Fn1549(m, b+864, b+304)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bU
	Fn1548(m, b+1104, b+288, b+272)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
t:
	aK = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aK == 0 {
		goto u
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bY
	u = b + 256
	v = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if v < 6 {
		goto j
	}
	if v&2147483519 == 67 {
		goto j
	}
	cA = *(*float64)(unsafe.Add(a, uint32(u)))
	if base.B2i32(v != 7)|base.B2i32(base.I32_trunc_sat_f64_u(cA) != 0) != 0 {
		w = u
		goto v
	}
j:
	w = b + 240
v:
	bZ = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b0
c:
	m.G0 = b + 3264
	return
a:
	return
e:
	a3 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = a4
	Fn2483(m, b+1136, b+704)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto m
l:
	if L == 0 {
		goto f
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = a2
	ao = Fn3700(m, b+720)
	a = m.M
	if ao == 0 {
		goto f
	}
	goto e
n:
	O = 1
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = O
	P = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = P
	bg = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = O
	Fn1984(m, b+1168, b+624, b+608)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto o
p:
	bi = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bj
	Fn2475(m, b+1152, b+592)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto q
b:
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = b4
	X = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = Y
	b5 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Y
	Fn2481(m, b+1008, b+224, b+208)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = b8
	if N != 1 {
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = 1
	cB = *(*float64)(unsafe.Add(a, uint32(l7)))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_add(cB, float64(1))
x:
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[18]))
	aP = Fn3694(m, aN, 6)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, _consts[6]))
	J = aP + aQ
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(J))) = aO + 177
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ci
	Fn1225(m, b+1008, b+160, l2, b+144, b+128, b+112, b+96, b+80)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ac
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ab
	Fn2476(m, b+1008, b+64, b+48, b+32)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aT == 0 {
		goto y
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cq
	x = b + 16
	y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if y < 6 {
		goto k
	}
	if y&2147483519 == 67 {
		goto k
	}
	cC = *(*float64)(unsafe.Add(a, uint32(x)))
	if base.B2i32(y != 7)|base.B2i32(base.I32_trunc_sat_f64_u(cC) != 0) != 0 {
		z = x
		goto z
	}
k:
	z = b
z:
	cr = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cs
	goto c
r:
	C = base.I32_wrap_i64(Q)
	D = base.I32_wrap_i64(R)
	if D&-129 != 67 {
		goto A
	}
	if C&-129 == 67 {
		goto B
	}
A:
	if D != C {
		goto b
	}
	if base.I32_trunc_sat_f64_u(af) == base.I32_trunc_sat_f64_u(ag) {
		goto g
	}
	goto b
B:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bn
	av = Fn3807(m, b+576, b+560)
	a = m.M
	if av == 0 {
		goto b
	}
	goto g
h:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+1192))
	if ay != 72 {
		goto C
	}
	i = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	E = 72
	F = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[2]))))
	r = i * 12
	j = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[3])))
	az = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[4])))
	if uint32(az) <= uint32(j) {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[3]))) = j + F
	aA = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(aA+int32(uint32(j)>>4)))) = uint8(E)
	k = j
E:
	s = h + k
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = k + 16
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	G = 72
	H = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[2]))))
	t = i * 12
	l = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[3])))
	aC = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[4])))
	if uint32(aC) <= uint32(l) {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[3]))) = l + H
	aD = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(aD+int32(uint32(l)>>4)))) = uint8(G)
	f = l
G:
	g = h + f
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = f + 16
	I = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bu
	Fn3788(m, f, I, b+400)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g))) = 2
	A = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(k)
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = q
	U = 1
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(f)
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = q
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = A
	bz = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = q
	bA = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bA
	Fn1945(m, b+1008, b+384, b+368, b+352, b+336, b+320)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bC
H:
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bO
	goto t
s:
	if T == 0 {
		goto i
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bs
	ax = Fn3700(m, b+496)
	a = m.M
	if ax == 0 {
		goto i
	}
	goto h
C:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bE
	Fn3826(m, b+1056, b+480, 229288, 1692872)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	V = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = V
	W = 1
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = W
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bK
	Fn2479(m, b+1008, b+464, b+448, b+432, b+416)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bM
	goto H
D:
	aB = Fn3716(m, F, E)
	a = m.M
	k = aB
	goto E
F:
	aE = Fn3716(m, H, G)
	a = m.M
	f = aE
	goto G
u:
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b2
	goto c
w:
	Z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = Z
	aa = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aa
	b9 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Z
	Fn1984(m, b+1104, b+192, b+176)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto x
y:
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cu
	goto c
}
func Fn1332(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var at, b, au, av, aw, ax, ay, w, g, az, aA, aB, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, i, l, aM, c, x, aN, y, n, aO, aP int32
	var aQ, aR, aS, aT, aU, aV, aW, aX, z, aY, o, A, B, aZ, C, a0 int32
	var p, D, E, a1, a2, a3, a4, a5, a6, a7, a8, a9, F, ba, bb, bc int32
	var bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn int32
	var d, bo, bp, bq, br, G, H, bs, bt, I, J, bu, bv, bw, bx, by int64
	var bz, bA, bB, bC, K, L, bD, bE, k, bF, bG, bH, bI, bJ, bK, N int64
	var O, h, P, Q, R, S, bL, bM, bN, bO, bP, bQ, bR, bS, T, U int64
	var V, W, q, X, Y, Z, aa, r, ab, ac, bT, bU, ad, bV, bW, ae int64
	var bX, s, t, af, ag, bY, bZ, b0, b1, ah, b2, ai, b3, b4, b5, b6 int64
	var b7, b8, b9, aj, ca, u, v, ak, al, cb, cc, cd, ce, cf, cg, ch int64
	var ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs int64
	var am, ct, an, ao, ap, cu, cv, e, cw, f, cx, cy, aq, ar, cz, cA float64
	var cB, cC, cD, cE, as, cF, cG, j float64
	at = m.G0
	b = at - 4976
	m.G0 = b
	if 33030144 <= uint32(b+848) {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(au-(b+848)) < 131073 {
		goto g
	}
	Fn1437(m, b+848)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
g:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = d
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
	bo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bp
	Fn3826(m, b+2928, b+656, 157600, 1229264)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	am = float64(0)
	ax = *(*int32)(unsafe.Add(a, uint32(b)+2936))
	if ax != 7 {
		j = am
		goto b
	}
	ct = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	if base.I32_trunc_sat_f64_u(ct) != 0 {
		j = am
		goto b
	}
	bq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = br
	Fn3826(m, b+2928, b+640, 157656, 1229336)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = G
	an = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = an
	w = *(*int32)(unsafe.Add(a, _consts[6]))
	g = w + l1
	H = G & 4294967295
h:
	if H != 72 {
		goto s
	}
	az = *(*int32)(unsafe.Add(a, uint32(w+base.I32_trunc_sat_f64_u(an))))
	ap = base.F64_convert_i32_u(az)
t:
	if base.F64_gt(ap, float64(0)) != 0 {
		goto i
	}
	j = float64(1)
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = j
	m.G0 = b + 4976
	return
a:
	return
d:
	Fn3714(m, 42, 86776)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	by = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bz
	Fn3826(m, b+2928, b+576, 134520, 1229408)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	cu = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	bA = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = bA
	*(*float64)(unsafe.Add(a, uint32(b)+2896)) = cu
	if 33030144 <= uint32(b+2928) {
		goto j
	}
	aE = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aE-(b+2928)) < 131073 {
		goto j
	}
	Fn1437(m, b+2928)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
j:
	bB = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bC
	Fn743(m, b+2912, b+560)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = K
	Fn759(m, b+816, l1, b+544)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+824))
	if aI != 7 {
		goto k
	}
	cv = *(*float64)(unsafe.Add(a, uint32(b)+816))
	if base.I32_trunc_sat_f64_u(cv) != 0 {
		goto k
	}
	bD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bE
	Fn3826(m, b+2928, b+464, 134520, 1229480)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = e
	k = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = k
	bF = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bF
	Fn3826(m, b+2928, b+448, 80, 1229552)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bG
	cw = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = cw
	bH = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bI
	Fn3826(m, b+2928, b+432, 86568, 1229624)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bK
	N = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	f = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	i = b + 720
	l = b + 416
	aM = m.G0
	c = aM - 48
	m.G0 = c
	x = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if x == 6 {
		goto u
	}
	if x != 33 {
		goto v
	}
	aN = 0
	y = *(*int32)(unsafe.Add(a, _consts[6]))
	cx = *(*float64)(unsafe.Add(a, uint32(l)))
	n = y + base.I32_trunc_sat_f64_u(cx)
	aO = *(*int32)(unsafe.Add(a, uint32(n)))
	if aO == aN {
		goto w
	}
	aP = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if aP != 0 {
		goto x
	}
w:
	O = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = O
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = O
c:
	Q = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = R
	*(*int64)(unsafe.Add(a, uint32(c))) = R
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = Q
	Fn1901(m, i, c)
	a = m.M
l:
	m.G0 = c + 48
	S = *(*int64)(unsafe.Add(a, uint32(b)+728))
	if 1 < uint64(S+-1) {
		goto y
	}
	aq = *(*float64)(unsafe.Add(a, uint32(b)+720))
	ar = float64(0)
	if base.F64_gt(aq, ar)|base.F64_lt(aq, ar) == 1 {
		goto m
	}
	goto d
z:
	bu = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bx
	aB = Fn3820(m, b+608, b+592)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == -1 {
		goto i
	}
	j = float64(1)
	goto b
s:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bt
	Fn2475(m, b+2928, b+624)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	ao = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	I = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = ao
	J = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = J
	if I != J {
		goto z
	}
	ap = ao
	goto t
A:
	cn = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = co
	Fn3826(m, b+736, b+48, 229528, 1679480)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cs
	Fn2485(m, b+2928, b+32, b+16)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto h
k:
	cf = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cg
	Fn595(m, b+832, l1, b+528)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b)+840))
	if bg != 7 {
		goto B
	}
	cG = *(*float64)(unsafe.Add(a, uint32(b)+832))
	if base.I32_trunc_sat_f64_u(cG) == 0 {
		goto C
	}
B:
	ch = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ci
	Fn1326(m, b+2928, l1, b+512)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
C:
	bi = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bi == 0 {
		goto D
	}
	cj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cm
	Fn1569(m, b+784, b+496, 157600, b+480, 1230200, 1)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	j = float64(0)
	goto b
u:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	aR = *(*int32)(unsafe.Add(a, _consts[6]))
	cy = *(*float64)(unsafe.Add(a, uint32(l)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR+base.I32_trunc_sat_f64_u(cy))))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+uint32(_consts[61]))))
	*(*float64)(unsafe.Add(a, uint32(i))) = base.F64_convert_i32_u(int32(uint32(aT)>>4) & 1)
	goto l
v:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
	goto l
x:
	aQ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	h = *(*int64)(unsafe.Add(a, uint32(y+aQ)))
	if h == 0 {
		P = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = P
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = P
		goto c
	}
	if !(18444492273895866367 < uint64(h)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = h
		goto c
	}
	if h&4398046511104 != 0 {
		Fn3695(m, c+32, h)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto c
m:
	Fn1521(m, b+768, 4)
	a = m.M
	bN = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bO
	Fn3826(m, b+752, b+384, 376, 1229696)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bS
	Fn1796(m, b+2928, b+368, b+352)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	T = N + -1
	if 3 < uint64(T) {
		goto e
	}
	switch base.I32_wrap_i64(T) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto E
	}
	U = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(U) {
		goto F
	}
	V = U
G:
	q = V
n:
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = q
	X = k + -1
	if 3 < uint64(X) {
		goto f
	}
	switch base.I32_wrap_i64(X) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto H
	}
	Y = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(Y) {
		goto I
	}
	Z = Y
J:
	r = Z
o:
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = r
	ab = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ac
	bT = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ac
	Fn2523(m, b+800, b+336, b+320, b+304, 2, b+704)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+808))
	cz = *(*float64)(unsafe.Add(a, uint32(b)+800))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[62]))))
	if a2 == 7 {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = 4607182418800017408
L:
	bV = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bV
	bW = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bW
	Fn3826(m, b+2928, b+288, 84560, 1229768)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	cB = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = cB
	ae = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ae
	bX = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bX
	Fn3826(m, b+2928, b+272, 84576, 1229840)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = t
	af = 4684760385843101696
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = af
	ag = 195
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = s
	bY = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bZ
	Fn2474(m, b+2928, b+256, b+240, b+224)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
M:
	*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[62]))) = uint8(ad)
	*(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[63]))) = cz
	if uint32(base.I32_wrap_i64(ad)) < 3 {
		goto N
	}
	Fn3743(m, l1)
	a = m.M
N:
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b1
	Fn3826(m, b+2928, b+208, 120928, 1229912)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	cC = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = cC
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ah
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b2
	Fn3826(m, b+2928, b+192, 86808, 1229984)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	cD = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = cD
	ai = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ai
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b7
	Fn2474(m, b+2928, b+176, b+160, b+144)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[62]))))
	if a9 == 7 {
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = 0
p:
	bd = 7
	*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[62]))) = uint8(bd)
	*(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[63]))) = 0
	Fn3743(m, l1)
	a = m.M
	if H != 72 {
		goto A
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b))) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ce
	Fn1939(m, b+2928, b)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto h
y:
	if S == 0 {
		goto d
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bM
	aU = Fn3700(m, b+400)
	a = m.M
	if aU == 0 {
		goto d
	}
	goto m
e:
	q = N<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto n
E:
	if base.F64_ge(f, float64(0)) == 0 {
		goto P
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto e
	}
P:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto q
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto q
	}
	B = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
Q:
	q = base.I64_extend_i32_u(B) | -2212217395085312
	goto n
F:
	V = 9221120237041090560
	goto G
q:
	aX = 0
	z = Fn3694(m, aX, 4)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, _consts[6]))
	o = z + aY
	W = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(o))) = base.F64_lt(f, float64(0))
	if uint64(W) < 4294967296 {
		goto R
	}
	A = 2
S:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = A
	B = z
	goto Q
R:
	A = 1
	goto S
f:
	r = k<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto o
H:
	if base.F64_ge(e, float64(0)) == 0 {
		goto T
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto f
	}
T:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto r
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto r
	}
	E = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
U:
	r = base.I64_extend_i32_u(E) | -2212217395085312
	goto o
I:
	Z = 9221120237041090560
	goto J
r:
	aZ = 0
	C = Fn3694(m, aZ, 4)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, _consts[6]))
	p = C + a0
	aa = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(p))) = base.F64_lt(e, float64(0))
	if uint64(aa) < 4294967296 {
		goto V
	}
	D = 2
W:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = D
	E = C
	goto U
V:
	D = 1
	goto W
K:
	cA = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[63])))
	if base.I32_trunc_sat_f64_u(cA) == 0 {
		goto M
	}
	goto L
O:
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 2
	cE = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[63])))
	F = base.I32_trunc_sat_f64_u(cE)
	if F != 0 {
		goto X
	}
	as = float64(1)
Y:
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = as
	if F != 0 {
		goto p
	}
	b8 = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b8
	b9 = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b9
	Fn3826(m, b+2928, b+128, 84560, 1230056)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	cF = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = cF
	aj = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aj
	ca = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ca
	Fn3826(m, b+2928, b+112, 84576, 1230128)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = v
	ak = 4684764509011705856
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ak
	al = 195
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = u
	cb = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cc
	Fn2474(m, b+2928, b+96, b+80, b+64)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto p
X:
	as = float64(0)
	goto Y
D:
	Fn3714(m, 42, 85048)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1347(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ax, b, z, A, ay, az, aA, aB, aC, aD, B, q, aE, aF, aG, C int32
	var D, aH, aI, E, r, s, h, F, aJ, aK, G, aL, H, aM, I, J int32
	var K, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, L int32
	var i, d, a1, a2, N, a3, a4, a5, e, a6, a7, a8, a9, ba, O, P int32
	var Q, t, j, bb, bc, bd, f, k, R, be, bf, bg, S, T, u, l int32
	var bh, bi, bj, bk, g, U, bl, n, bm, bn, V, W, v, X, Y, bo int32
	var w, bp int32
	var c, o, bq, br, bs, bt, bu, bv, Z, aa, p, bw, bx, by, bz, bA int64
	var bB, ab, ac, ad, ae, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM int64
	var bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, x, bY, bZ, af, b0 int64
	var b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, ag, cb, cc, ah, cd, ce int64
	var cf, cg, ai, aj, ak, ch, ci, cj, ck, cl, cm, cn, co, cp, al, am int64
	var an, ao, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, ap, aq, ar int64
	var cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, as, at, cM, cN, cO int64
	var cP, y, au, cQ, cR, cS, cT, av, aw, cU, cV, cW, cX float64
	_, _, _, _, _ = aG, aI, aJ, aO, aR
	ax = m.G0
	b = ax - 3216
	m.G0 = b
	z = -1
	A = 0
k:
	if z == 1 {
		K = A
		goto c
	}
	if 33030144 <= uint32(b+1152) {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ay-(b+1152)) < 131073 {
		goto d
	}
	Fn1437(m, b+1152)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = c
	Fn1344(m, b+1136, l1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if aB != 0 {
		goto l
	}
	cP = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(cP) == 0 {
		goto m
	}
l:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = o
	bq = *(*int64)(unsafe.Add(a, uint32(l4)))
	br = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = o
	bs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bt
	Fn2474(m, b+1120, b+680, b+664, b+648)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_u(l1)
	aD = *(*int32)(unsafe.Add(a, _consts[6]))
	B = aD + l1
	q = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[64]))))
	y = *(*float64)(unsafe.Add(a, uint32(B)+uint32(_consts[65])))
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = base.I64_extend_i32_u(q) & 255
	if 1 < uint32((q+-1)&255) {
		goto n
	}
	au = float64(0)
	if base.F64_gt(y, au)|base.F64_lt(y, au) == 1 {
		goto e
	}
b:
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bJ
	aV = *(*int32)(unsafe.Add(a, uint32(b)+1144))
	if aV != 0 {
		goto o
	}
	Fn3714(m, 42, 85048)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
f:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(g)
	m.G0 = b + 3216
	return
a:
	bn = int32(m.ExcTag)
	cO = int64(m.ExcVals[0])
	m.ExcPending = 0
	if bn == 0 {
		goto q
	}
	m.ExcPending = 1
r:
	return
m:
	bG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bH
	goto b
c:
	if K != 0 {
		goto s
	}
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = p
	bw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l4)))
	bz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = p
	bA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bB
	Fn2474(m, b+896, b+568, b+552, b+536)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = 0
	aP = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, _consts[7])) = aP + -1
	ab = 2
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ab
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ac
	Fn1341(m, b+864, l1, b+520)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto b
e:
	Z = 2
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = Z
	aa = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aa
	Fn1341(m, b+928, l1, b+616)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = 0
	C = *(*int32)(unsafe.Add(a, _consts[7]))
	D = C + 1
	*(*int32)(unsafe.Add(a, _consts[7])) = D
	aH = *(*int32)(unsafe.Add(a, _consts[8]))
	if C < aH {
		H = D
		goto g
	}
	aI = 0
	E = *(*int32)(unsafe.Add(a, _consts[7]))
	r = *(*int32)(unsafe.Add(a, _consts[8]))
	if E <= r {
		F = r
		goto t
	}
	s = r
u:
	if s != 0 {
		goto v
	}
	h = 8
w:
	if h < E {
		s = h
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = h
	F = h
t:
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, _consts[9]))
	G = Fn1433(m, aK, F*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[9])) = G
	if G != 0 {
		goto x
	}
	Fn2099(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	if q&255 == 0 {
		goto b
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bv
	aE = Fn3700(m, b+632)
	a = m.M
	if aE == 0 {
		goto b
	}
	goto e
g:
	aM = *(*int32)(unsafe.Add(a, _consts[9]))
	I = aM + H*164 + -164
	J = b + 700
	if J == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	K = 0
	goto c
x:
	aL = *(*int32)(unsafe.Add(a, _consts[7]))
	H = aL
	goto g
v:
	h = s << 1
	goto w
y:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aR = 0
	aS = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, _consts[7])) = aS + -1
	ad = 2
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ad
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ae
	bC = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bC
	bD = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ae
	Fn1341(m, b+864, l1, b+600)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bF
	Fn3712(m, b+584)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto f
o:
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bN
	Fn1569(m, b+1072, b+504, 157224, b+488, 1390832, 1)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+1112))
	if aY != 0 {
		goto z
	}
	Fn3714(m, 42, 85048)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto f
z:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bR
	Fn1569(m, b+1056, b+472, 148144, b+456, 1390904, 1)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bV
	L = 5
	Fn1521(m, b+848, L)
	a = m.M
	bW = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bX
	i = *(*int32)(unsafe.Add(a, _consts[6]))
	cQ = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	d = i + base.I32_trunc_sat_f64_u(cQ)
	x = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = x
	a1 = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(a1)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = x
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = x
	a2 = 1793
	*(*uint16)(unsafe.Add(a, uint32(d)+17)) = uint16(a2)
	cR = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = cR
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(bY)
	cS = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = cS
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(bZ)
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(L)
	N = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[66])))
	if N != 0 {
		goto A
	}
	a3 = Fn3794(m, 187104)
	a = m.M
	af = 72
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = af
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(a3)
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = af
	Fn2030(m, b+816, b+440, 1071296, b+424)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
B:
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(l2))) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = b8
	Fn1569(m, b+1104, b+408, 157256, b+392, 1390976, 1)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 37
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ca
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = base.F64_convert_i32_u(l1)
	e = i + l1
	ag = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[67]))))
	cT = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[68])))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ag
	if ag != 6 {
		goto C
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cc
	Fn1937(m, b+800, b+280)
	a = m.M
	ah = *(*int64)(unsafe.Add(a, uint32(b)+808))
	if 1 < uint64(ah+-1) {
		goto D
	}
	av = *(*float64)(unsafe.Add(a, uint32(b)+800))
	aw = float64(0)
	if base.F64_gt(av, aw)|base.F64_lt(av, aw) == 1 {
		goto h
	}
i:
	cw = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[69]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cw
	cX = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[70])))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = cX
	O = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	P = 72
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(O<<1)+uint32(_consts[2]))))
	t = O * 12
	j = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[3])))
	bb = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[4])))
	if uint32(bb) <= uint32(j) {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[3]))) = j + Q
	bc = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(bc+int32(uint32(j)>>4)))) = uint8(P)
	f = j
F:
	k = i + f
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = f + 16
	R = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = R
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cy
	Fn3788(m, f, R, b+152)
	a = m.M
	cz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cA
	Fn3788(m, f, 1, b+136)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k))) = 2
	ap = 7
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ap
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aq
	ar = 72
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ar
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(f)
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ap
	cD = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ar
	Fn1786(m, b+1024, b+120, b+104, b+88)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
G:
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cF
H:
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cJ
	Fn1569(m, l2, b+72, 157104, b+56, 1071440, 1)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = 2
	S = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	T = int32(*(*uint16)(unsafe.Add(a, uint32(S<<1)+uint32(_consts[2]))))
	u = S * 12
	l = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[3])))
	bh = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[4])))
	if uint32(bh) <= uint32(l) {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[3]))) = l + T
	bi = *(*int32)(unsafe.Add(a, _consts[5]))
	bj = 72
	*(*uint8)(unsafe.Add(a, uint32(bi+int32(uint32(l)>>4)))) = uint8(bj)
	g = l
J:
	U = 0
	bl = *(*int32)(unsafe.Add(a, _consts[6]))
	n = bl + g
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = bg
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = g + 16
	*(*int32)(unsafe.Add(a, uint32(n))) = U
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cL
	Fn3826(m, b+704, b+40, 148144, 1392128)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = at
	Fn3791(m, g, 0, b+24)
	a = m.M
	cM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cN
	Fn3791(m, g, 1, b+8)
	a = m.M
	goto p
A:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(N)
	goto B
C:
	co = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cp
	Fn3826(m, b+736, b+376, 86128, 1690064)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = al
	cV = *(*float64)(unsafe.Add(a, uint32(b)+736))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = cV
	am = 7
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = am
	an = 0
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = an
	ao = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[69]))))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ao
	cW = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[70])))
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ao
	cq = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = al
	cr = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = am
	cu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cv
	Fn3653(m, b+1040, b+360, b+344, b+328, b+312, b+296)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto H
h:
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cg
	Fn3826(m, b+1008, b+248, 86128, 1392056)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	ai = 7
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ai
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aj
	ak = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[69]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ak
	cU = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[70])))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ak
	ch = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ai
	cm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cn
	Fn3653(m, b+1024, b+232, b+216, b+200, b+184, b+168)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto G
D:
	if ah == 0 {
		goto i
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ce
	a6 = Fn3700(m, b+264)
	a = m.M
	if a6 == 0 {
		goto i
	}
	goto h
E:
	bd = Fn3716(m, Q, P)
	a = m.M
	f = bd
	goto F
I:
	bk = Fn3716(m, T, 72)
	a = m.M
	g = bk
	goto J
q:
	V = int32(cO)
	m.G0 = b
	W = *(*int32)(unsafe.Add(a, uint32(V+4)))
	v = *(*int32)(unsafe.Add(a, uint32(V)))
	X = b + 700
	Y = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if Y == 0 {
		goto j
	}
	if X == 0 {
		goto j
	}
	bo = *(*int32)(unsafe.Add(a, uint32(v)))
	if bo == X {
		goto K
	}
	w = 0
L:
	if w != 0 {
		goto M
	}
	Fn21(m, v, W)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	z = w
	A = W
	goto k
j:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	w = Y
	goto L
}
func Fn1453(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ae, b, af, ag, ah, ai, r, s, n, f, aj, ak, al, am, d, an int32
	var g, t, u, ao, v, ap, w, x, aq, h, e, y, z, ar, as, at int32
	var au, A, B, av, aw, ax, ay, C, az, D, aA, aB, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, E, aK, F, aL, G, aM, aN, aO, aP, aQ, aR, aS int32
	var aT, aU, aV, aW, aX, aY, aZ, a0, o, a1, a2, a3, a4, H, a5, I int32
	var a6 int32
	var c, J, K, L, N, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, O int64
	var P, bh, bi, bj, bk, bl, bm, bn, bo, Q, bp, bq, br, bs, bt, bu int64
	var bv, bw, bx, by, bz, bA, bB, bC, R, bD, bE, bF, bG, bH, bI, bJ int64
	var bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, i, bY int64
	var bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce int64
	var cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, S, j, cs int64
	var ct, cu, cv, cw, k, cx, cy, cz, cA, cB, cC, T, cD, cE, cF, cG int64
	var cH, cI, l, cJ, cK, cL, cM, cN, cO int64
	var cP, U, V, W, X, Y, Z, aa, p, cQ, ab, ac, cR, ad, q float64
	_, _ = aV, aW
	ae = m.G0
	b = ae - 3104
	m.G0 = b
	if 33030144 <= uint32(b+1040) {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(af-(b+1040)) < 131073 {
		goto e
	}
	Fn1437(m, b+1040)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = c
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[6]))
	r = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	s = int32(*(*uint16)(unsafe.Add(a, uint32(r<<1)+uint32(_consts[2]))))
	n = r * 12
	f = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[3])))
	aj = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[4])))
	if uint32(aj) <= uint32(f) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[3]))) = f + s
	ak = *(*int32)(unsafe.Add(a, _consts[5]))
	al = 37
	*(*uint8)(unsafe.Add(a, uint32(ak+int32(uint32(f)>>4)))) = uint8(al)
	d = f
o:
	an = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(an+d))) = ah
	g = d + 32
	t = 0
p:
	u = 0
	ao = *(*int32)(unsafe.Add(a, _consts[6]))
	v = ao + g
	*(*uint8)(unsafe.Add(a, uint32(v+-16))) = uint8(u)
	J = 0
	*(*int64)(unsafe.Add(a, uint32(v+-24))) = J
	ap = *(*int32)(unsafe.Add(a, _consts[6]))
	w = ap + g
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(u)
	*(*int64)(unsafe.Add(a, uint32(w+-8))) = J
	x = t + 2
	if 2 != x {
		g = g + 32
		t = x
		goto p
	}
	aq = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(aq+d)+4)) = 2
	h = ai + d
	cP = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(h)+8)) = cP
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(K)
	e = base.I32_wrap_i64(K)
	if uint32(e) < 3 {
		goto q
	}
	Fn3743(m, d)
	a = m.M
q:
	U = *(*float64)(unsafe.Add(a, uint32(l3)))
	L = *(*int64)(unsafe.Add(a, _consts[72]))
	V = *(*float64)(unsafe.Add(a, _consts[73]))
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if N != 1 {
		goto r
	}
	if L != 1 {
		goto c
	}
	if base.F64_ne(U, V) != 0 {
		goto c
	}
f:
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bc
	bd = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bd
	be = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = be
	Fn1769(m, b+1024, b+752, b+736)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bg
b:
	m.G0 = b + 3104
	return
a:
	return
n:
	am = Fn3716(m, s, 37)
	a = m.M
	d = am
	goto o
c:
	au = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if au != 5 {
		goto s
	}
	W = *(*float64)(unsafe.Add(a, uint32(l3)))
	O = *(*int64)(unsafe.Add(a, _consts[74]))
	X = *(*float64)(unsafe.Add(a, _consts[75]))
	P = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if P != 1 {
		goto t
	}
	if O != 1 {
		goto d
	}
	if base.F64_ne(W, X) != 0 {
		goto d
	}
g:
	ax = 0
	ay = *(*int32)(unsafe.Add(a, _consts[76]))
	C = Fn3694(m, ax, 6)
	a = m.M
	az = *(*int32)(unsafe.Add(a, _consts[6]))
	D = C + az
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(D))) = ay + 24
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(C)
	goto b
r:
	y = base.I32_wrap_i64(L)
	z = base.I32_wrap_i64(N)
	if z&-129 != 67 {
		goto u
	}
	if y&-129 == 67 {
		goto v
	}
u:
	if z != y {
		goto c
	}
	if base.I32_trunc_sat_f64_u(U) == base.I32_trunc_sat_f64_u(V) {
		goto f
	}
	goto c
v:
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = a8
	ar = 0
	a9 = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = a9
	ba = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ba
	as = Fn3807(m, b+784, b+768)
	a = m.M
	if as == ar {
		goto c
	}
	goto f
d:
	b8 = *(*int64)(unsafe.Add(a, _consts[77]))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = b8
	b9 = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cb
	Fn2491(m, b+1008, b+336, b+320)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+1016))
	if aT != 0 {
		goto h
	}
	cQ = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	if base.I32_trunc_sat_f64_u(cQ) != 0 {
		goto h
	}
	cc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cf
	Fn2481(m, l0, b+16, b)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto b
s:
	bl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bo
	Fn1451(m, b+3088, b+720, b+704)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	if 1 < uint64(Q+-1) {
		goto w
	}
	Y = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	Z = float64(0)
	if base.F64_gt(Y, Z)|base.F64_lt(Y, Z) == 1 {
		goto i
	}
j:
	if e != 33 {
		goto x
	}
	bv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bw
	Fn1906(m, b+816, b+640)
	a = m.M
	bx = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = by
	aD = Fn3806(m, b+624, 81240, 8)
	a = m.M
	p = base.F64_convert_i32_s(aD)
y:
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = p
	if base.F64_eq(p, float64(0)) != 0 {
		goto k
	}
	bz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bA
	aE = Fn3806(m, b+608, 81120, 4)
	a = m.M
	if aE != 0 {
		goto z
	}
	bB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bC
	aF = Fn3806(m, b+592, 81128, 5)
	a = m.M
	if aF == 0 {
		goto A
	}
z:
	aG = Fn1831(m)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(aG)
	R = 7
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = R
	bD = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bF
	Fn1769(m, b+960, b+576, b+560)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bH
	goto b
t:
	A = base.I32_wrap_i64(O)
	B = base.I32_wrap_i64(P)
	if B&-129 != 67 {
		goto B
	}
	if A&-129 == 67 {
		goto C
	}
B:
	if B != A {
		goto d
	}
	if base.I32_trunc_sat_f64_u(W) == base.I32_trunc_sat_f64_u(X) {
		goto g
	}
	goto d
C:
	bh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bi
	av = 0
	bj = *(*int64)(unsafe.Add(a, _consts[75]))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bj
	bk = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bk
	aw = Fn3807(m, b+368, b+352)
	a = m.M
	if aw == av {
		goto d
	}
	goto g
i:
	br = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bu
	Fn2481(m, l0, b+672, b+656)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto b
w:
	if Q == 0 {
		goto j
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bq
	aB = Fn3700(m, b+688)
	a = m.M
	if aB == 0 {
		goto j
	}
	goto i
x:
	if e == 6 {
		goto D
	}
	aa = float64(0)
E:
	p = aa
	goto y
D:
	aa = float64(1)
	goto E
k:
	bK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bL
	bM = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bM
	bN = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bN
	Fn1769(m, b+1024, b+528, b+512)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bR
	Fn1447(m, b+912, b+496, b+480)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bT
	aO = Fn3806(m, b+464, 2904, 8)
	a = m.M
	if aO != 0 {
		goto l
	}
	bU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bV
	aP = Fn3806(m, b+448, 2920, 7)
	a = m.M
	if aP != 0 {
		goto l
	}
	bW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bX
	aQ = Fn3806(m, b+432, 81152, 4)
	a = m.M
	if aQ == 0 {
		goto F
	}
l:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = i
	bY = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bZ
	b0 = *(*int64)(unsafe.Add(a, _consts[79]))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = b0
	b1 = *(*int64)(unsafe.Add(a, _consts[80]))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = b1
	Fn2474(m, b+3088, b+416, b+400, b+384)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = b3
G:
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b7
	goto b
A:
	bI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bJ
	aJ = Fn3806(m, b+544, 81144, 4)
	a = m.M
	if aJ == 0 {
		goto k
	}
	E = 0
	aK = *(*int32)(unsafe.Add(a, _consts[76]))
	F = Fn3694(m, E, 6)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, _consts[6]))
	G = F + aL
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(G))) = aK + 26
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(F)
	goto b
F:
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = b5
	goto G
h:
	aV = 0
	cg = *(*int64)(unsafe.Add(a, _consts[81]))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cg
	aW = 8
	ch = *(*int64)(unsafe.Add(a, _consts[82]))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ch
	ci = *(*int64)(unsafe.Add(a, _consts[83]))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ci
	cj = *(*int64)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cl = *(*int64)(unsafe.Add(a, uint32(l2)))
	cm = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cm
	cn = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ck
	Fn1769(m, b+960, b+304, b+288)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if e != 33 {
		goto H
	}
	co = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cp
	Fn1906(m, b+896, b+272)
	a = m.M
	cq = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cr
	aY = Fn3806(m, b+256, 81240, 8)
	a = m.M
	ac = base.F64_convert_i32_s(aY)
I:
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = ac
	S = 2
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = S
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = j
	cs = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = j
	cu = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = S
	cw = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cw
	Fn2479(m, b+928, b+240, b+224, b+208, b+192)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = k
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cC
	Fn2479(m, b+992, b+176, b+160, b+144, b+128)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	cR = *(*float64)(unsafe.Add(a, uint32(b)+992))
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = cR
	T = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*uint8)(unsafe.Add(a, uint32(h)+32)) = uint8(T)
	o = base.I32_wrap_i64(T)
	if uint32(o) < 3 {
		goto J
	}
	Fn3743(m, d)
	a = m.M
J:
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cE
	a1 = Fn3806(m, b+112, 81032, 8)
	a = m.M
	if a1 == 0 {
		goto m
	}
	if o != 33 {
		goto K
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cG
	Fn1906(m, b+848, b+96)
	a = m.M
	cH = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cI
	a2 = Fn3806(m, b+80, 81240, 8)
	a = m.M
	q = base.F64_convert_i32_s(a2)
L:
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = q
	if base.F64_eq(q, float64(0)) != 0 {
		goto m
	}
	a3 = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[76]))
	H = Fn3694(m, a3, 6)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, _consts[6]))
	I = H + a5
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(I))) = a4 + 25
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(H)
M:
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cO
	goto b
H:
	if e == 6 {
		goto N
	}
	ab = float64(0)
O:
	ac = ab
	goto I
N:
	ab = float64(1)
	goto O
m:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cK
	cL = *(*int64)(unsafe.Add(a, _consts[79]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cL
	cM = *(*int64)(unsafe.Add(a, _consts[80]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cM
	Fn2474(m, b+1024, b+64, b+48, b+32)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto M
K:
	if o == 6 {
		goto P
	}
	ad = float64(0)
Q:
	q = ad
	goto L
P:
	ad = float64(1)
	goto Q
}
func Fn1544(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, K, e, aP, aQ, aR, aS, aT, Z, aU, aV, aW, aX, f, aa, L int64
	var N, aY, aZ, ab, a0, a1, ac, ad, a2, a3, g, a4, a5, a6, a7, a8 int64
	var a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, ae int64
	var bo, bp, bq, br, af, O, bs, bt, ag, bu, bv, bw, bx, by, bz, bA int64
	var bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, h, ah, ai, aj int64
	var i, ak, al, am, bN, bO, bP, bQ, bR, bS int64
	var bT, b, P, Q, bU, t, bV, bW, u, j, v, o, w, an, x, y int32
	var ao, bX, ap, aq, R, z, bY, bZ, b0, b1, k, ar, as, A, at, S int32
	var B, au, C, D, av, b2, aw, ax, T, E, b3, b4, b5, b6, l, ay int32
	var az, F, aA, U, aB, d, G, V, b7, b8, b9, aC, ca, cb, cc, cd int32
	var ce, aD, p, cf, cg, ch, aE, ci, cj, ck, cl, W, cm, aF, H, cn int32
	var aG, aH, I, aI, co, n, aJ, cp, cq, cr, cs, X, Y, q, J, ct int32
	var cu, cv, aK, cw, cx, cy, aL, cz, aM int32
	var cA, cB, cC, cD, cE, cF, aN, aO, s, cG, r float64
	_ = cm
	c = 0
	bT = m.G0
	b = bT - 704
	m.G0 = b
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
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if P&-129 == 67 {
		goto d
	}
	if P < 6 {
		goto d
	}
	cA = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(P == 7)&base.B2i32(base.I32_trunc_sat_f64_u(cA) == 0) != 0 {
		goto d
	}
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if K == 0 {
		goto p
	}
	if K != 7 {
		goto A
	}
	cB = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(cB) == 0 {
		goto p
	}
A:
	Q = base.I32_wrap_i64(K)
	if uint32(Q+-1) < 2 {
		goto q
	}
	if Q == 195 {
		goto q
	}
	if Q != 67 {
		goto B
	}
q:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = e
	aP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aQ
	Fn1919(m, b+496, b+448, b+432, b+416)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
C:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aT
	Z = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = Z
	t = base.I32_wrap_i64(Z)
	if t&-129 == 67 {
		goto e
	}
	if t < 6 {
		goto e
	}
	cC = *(*float64)(unsafe.Add(a, uint32(b)+656))
	if base.B2i32(t == 7)&base.B2i32(base.I32_trunc_sat_f64_u(cC) == 0) != 0 {
		goto e
	}
	if t != 33 {
		goto D
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aV
	Fn1607(m, b+688, b+384)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
E:
	u = 0
	j = *(*int32)(unsafe.Add(a, _consts[6]))
	cD = *(*float64)(unsafe.Add(a, uint32(b)+688))
	v = j + base.I32_trunc_sat_f64_u(cD)
	o = *(*int32)(unsafe.Add(a, uint32(v)))
	if u < o {
		goto F
	}
	w = u
G:
	an = 4
	if an < w {
		goto H
	}
	x = an
I:
	if 16777217 <= w {
		goto J
	}
	y = x << 3
	ao = y + 16
	if uint32(ao) < 8193 {
		goto K
	}
	bX = Fn3716(m, ao, 72)
	a = m.M
	k = bX
r:
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[6]))
	A = as + k
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = x
	at = k + 16
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(A))) = u
	if y == ar {
		goto L
	}
	base.MemoryFill(m, as+at, int32(0), y)
L:
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(k)
	S = 0
	if S < o {
		goto M
	}
	B = S
N:
	au = 4
	if au < B {
		goto O
	}
	C = au
P:
	if 16777217 <= B {
		goto Q
	}
	D = C << 3
	av = D + 16
	if uint32(av) < 8193 {
		goto R
	}
	b2 = Fn3716(m, av, 72)
	a = m.M
	l = b2
s:
	ay = 0
	az = *(*int32)(unsafe.Add(a, _consts[6]))
	F = az + l
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = C
	aA = l + 16
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(F))) = S
	if D == ay {
		goto S
	}
	base.MemoryFill(m, az+aA, int32(0), D)
S:
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(l)
	if o < 1 {
		goto f
	}
	cE = *(*float64)(unsafe.Add(a, uint32(b)+656))
	U = j + base.I32_trunc_sat_f64_u(cE)
	aB = *(*int32)(unsafe.Add(a, uint32(b)+664))
	d = u
	G = 0
	V = j
T:
	b7 = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(b7) <= uint32(G) {
		goto g
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if uint32(b8) <= uint32(G) {
		goto g
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	f = *(*int64)(unsafe.Add(a, uint32(V+b9)))
	if f == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(f) {
		goto U
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = f
h:
	L = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = L
	aY = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = L
	Fn1789(m, b+576, b+368, b+352)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(b)+584))
	if cb != 0 {
		goto V
	}
	cF = *(*float64)(unsafe.Add(a, uint32(b)+576))
	if base.I32_trunc_sat_f64_u(cF) == 0 {
		n = d
		goto b
	}
V:
	ab = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ab
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a1
	ac = 4659044183258955776
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ab
	Fn1787(m, b+592, b+336, b+320, -2091850227)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if 1 < uint64(ad+-1) {
		goto W
	}
	aN = *(*float64)(unsafe.Add(a, uint32(b)+592))
	aO = float64(0)
	if base.F64_gt(aN, aO)|base.F64_lt(aN, aO) == 1 {
		goto t
	}
	n = d
b:
	aJ = G + 1
	if o == aJ {
		goto X
	}
	d = n
	G = aJ
	V = V + 8
	goto T
f:
	bR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bS
	m.G0 = b + 704
	return
X:
	if n < 1 {
		goto f
	}
	X = j + l
	Y = j + k
	q = 0
	J = j
Y:
	bL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bM
	ct = *(*int32)(unsafe.Add(a, uint32(Y)))
	if uint32(ct) <= uint32(q) {
		goto i
	}
	cu = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if uint32(cu) <= uint32(q) {
		goto i
	}
	cv = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	h = *(*int64)(unsafe.Add(a, uint32(J+cv)))
	if h == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(h) {
		goto Z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = h
j:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ai
	cw = *(*int32)(unsafe.Add(a, uint32(X)))
	if uint32(cw) <= uint32(q) {
		goto k
	}
	cx = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if uint32(cx) <= uint32(q) {
		goto k
	}
	cy = *(*int32)(unsafe.Add(a, uint32(X)+4))
	i = *(*int64)(unsafe.Add(a, uint32(J+cy)))
	if i == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(i) {
		goto aa
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = i
l:
	al = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = am
	bN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b))) = am
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = al
	Fn1788(m, b+688, b+32, b+16, b)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	aM = q + 1
	if n != aM {
		q = aM
		J = J + 8
		goto Y
	}
	goto f
d:
	Fn3714(m, 42, 4784)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn3714(m, 42, 4816)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aS
	goto C
a:
	return
e:
	Fn3714(m, 42, 5040)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aX
	Fn1794(m, b+688, b+400, 3)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto E
F:
	w = o
	goto G
H:
	x = w
	goto I
J:
	Fn3784(m, base.I64_extend_i32_u(x))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(y+23)>>3))+uint32(_consts[85]))))
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(ap<<1)+uint32(_consts[2]))))
	R = ap * 12
	z = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[3])))
	bY = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[4])))
	if !(uint32(bY) <= uint32(z)) {
		*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[3]))) = z + aq
		bZ = *(*int32)(unsafe.Add(a, _consts[5]))
		b0 = 72
		*(*uint8)(unsafe.Add(a, uint32(bZ+int32(uint32(z)>>4)))) = uint8(b0)
		k = z
		goto r
	}
	b1 = Fn3716(m, aq, 72)
	a = m.M
	k = b1
	goto r
M:
	B = o
	goto N
O:
	C = B
	goto P
Q:
	Fn3784(m, base.I64_extend_i32_u(C))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(D+23)>>3))+uint32(_consts[85]))))
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(aw<<1)+uint32(_consts[2]))))
	T = aw * 12
	E = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[3])))
	b3 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[4])))
	if !(uint32(b3) <= uint32(E)) {
		*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[3]))) = E + ax
		b4 = *(*int32)(unsafe.Add(a, _consts[5]))
		b5 = 72
		*(*uint8)(unsafe.Add(a, uint32(b4+int32(uint32(E)>>4)))) = uint8(b5)
		l = E
		goto s
	}
	b6 = Fn3716(m, ax, 72)
	a = m.M
	l = b6
	goto s
ab:
	Fn3714(m, 42, 5072)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aa
	goto h
U:
	if f&4398046511104 != 0 {
		aC = b + 688
		*(*int64)(unsafe.Add(a, uint32(aC)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aC))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto h
m:
	goto ab
t:
	ce = *(*int32)(unsafe.Add(a, uint32(b)+616))
	if ce != 1 {
		goto ac
	}
	switch aB + -67 {
	case 0:
		goto u
	case 1, 2, 3, 4:
		goto ad
	case 5:
		goto ae
	default:
	}
	if aB == 195 {
		goto u
	}
ad:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bb
	Fn1769(m, b+688, b+192, b+176)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bd
n:
	af = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = af
	O = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = O
	W = base.I32_wrap_i64(O)
	if W&-129 == 67 {
		goto m
	}
	if W < 6 {
		goto m
	}
	cG = *(*float64)(unsafe.Add(a, uint32(b)+560))
	if base.B2i32(W == 7)&base.B2i32(base.I32_trunc_sat_f64_u(cG) == 0) != 0 {
		goto m
	}
	r = base.F64_convert_i32_s(d)
	cm = base.B2i32(-1 < d)
	if -1 < d {
		H = d
		goto af
	}
	if base.F64_gt(r, float64(0)) != 0 {
		goto ag
	}
	aF = 0
ah:
	H = aF
af:
	if 2147483646 < uint32(H) {
		goto v
	}
	if base.F64_ne(r, base.F64_convert_i32_u(H)) != 0 {
		goto v
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bt
	Fn3791(m, k, H, b+112)
	a = m.M
ai:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = r
	aG = d + 1
	if -1 < d {
		I = d
		goto aj
	}
	if base.F64_gt(r, float64(0)) != 0 {
		goto ak
	}
	aH = 0
al:
	I = aH
aj:
	if aG < d {
		goto am
	}
	aI = aG
an:
	if 2147483646 < uint32(I) {
		goto w
	}
	if base.F64_ne(r, base.F64_convert_i32_u(I)) != 0 {
		goto w
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bA
	Fn3791(m, l, I, b+48)
	a = m.M
	bB = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bC
ao:
	n = aI
	goto b
W:
	if ad == 0 {
		n = d
		goto b
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a3
	cd = Fn3700(m, b+304)
	a = m.M
	if cd == 0 {
		n = d
		goto b
	}
	goto t
x:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = br
	goto n
c:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bp
	goto x
o:
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ae
	goto c
u:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bn
	Fn1689(m, b+544, b+256, b+240)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto n
ac:
	be = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bh
	Fn1769(m, b+688, b+288, b+272)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bj
	goto n
ae:
	s = *(*float64)(unsafe.Add(a, uint32(b)+608))
	if base.F64_gt(s, float64(-1)) == 0 {
		goto y
	}
	if base.F64_lt(s, float64(4.294967296e+09)) == 0 {
		goto y
	}
	p = base.I32_trunc_sat_f64_u(s)
ap:
	if 2147483646 < uint32(p) {
		goto z
	}
	if base.F64_ne(s, base.F64_convert_i32_u(p)) != 0 {
		goto z
	}
	cf = *(*int32)(unsafe.Add(a, uint32(U)))
	if uint32(cf) <= uint32(p) {
		goto o
	}
	cg = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if uint32(cg) <= uint32(p) {
		goto o
	}
	ch = *(*int32)(unsafe.Add(a, uint32(U)+4))
	g = *(*int64)(unsafe.Add(a, uint32(j+ch+p<<3)))
	if g == 0 {
		goto o
	}
	if 18444492273895866367 < uint64(g) {
		goto aq
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = g
	goto c
y:
	if base.F64_gt(s, float64(0)) != 0 {
		goto ar
	}
	aD = 0
as:
	p = aD
	goto ap
ar:
	aD = -1
	goto as
z:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a7
	Fn1769(m, b+528, b+224, b+208)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto x
aq:
	if g&4398046511104 != 0 {
		aE = b + 688
		*(*int64)(unsafe.Add(a, uint32(aE)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aE))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto c
ag:
	aF = -1
	goto ah
v:
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = r
	ag = 1
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ag
	bu = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ag
	bw = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = by
	Fn1774(m, b+688, b+160, b+144, b+128)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	goto ai
ak:
	aH = -1
	goto al
am:
	aI = 2147483647
	goto an
w:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bI
	Fn1774(m, b+688, b+96, b+80, b+64)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bK
	goto ao
i:
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ah
	goto j
Z:
	if h&4398046511104 != 0 {
		aK = b + 688
		*(*int64)(unsafe.Add(a, uint32(aK)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aK))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto j
k:
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ak
	goto l
aa:
	if i&4398046511104 != 0 {
		aL = b + 688
		*(*int64)(unsafe.Add(a, uint32(aL)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aL))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto l
}
func Fn1764(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, av, aw, ax, ay, g, az, aA, aB, aC, aD, aE, aF, aG, aH, aI int64
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY int64
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be int64
	var bf, bg, bh, bi, bj, bk, bl, bm, bn, N, bo, bp, bq, br, bs, bt int64
	var bu, bv, bw, bx, by, bz, bA, bB, O, p, bC, bD, bE, bF, bG, bH int64
	var bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, q, P, bT, bU, bV int64
	var bW, bX, bY, bZ, Q, R, b0, b1, S, b2, b3, b4, b5, b6, b7, b8 int64
	var b9, ca, cb, cc, cd, T, U, ce, cf int64
	var cg, b, E, V, ch, W, ci, X, cj, ck, r, s, Y, cl, t, u int32
	var j, Z, aa, k, F, ab, ac, G, ad, ae, af, H, cm, cn, co, v int32
	var ag, cp, w, x, l, ah, ai, n, I, aj, ak, J, al, am, an, y int32
	var cq, cr, cs, ao, ap, o, ct, cu, cv, cw, cx, cy, cz, aq, ar, K int32
	var z, cA, cB, cC, cD, A, cE, as, B, at, cF, cG, cH, cI int32
	var cJ, L, cK, C, h, c, cL, D, i, d, cM, e, au, cN float64
	f = 0
	cg = m.G0
	b = cg - 880
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = f
	E = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if E&-129 == 67 {
		goto b
	}
	if E < 6 {
		goto b
	}
	cJ = *(*float64)(unsafe.Add(a, uint32(l2)))
	V = 0
	if base.B2i32(E != 7)|base.B2i32(base.I32_trunc_sat_f64_u(cJ) != V) == V {
		goto b
	}
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aw
	ax = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ax
	ay = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ay
	Fn1812(m, b+864, b+720, b+704)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	L = *(*float64)(unsafe.Add(a, uint32(b)+864))
	g = *(*int64)(unsafe.Add(a, uint32(b)+872))
	if g == 1 {
		goto e
	}
	if base.I32_wrap_i64(g) != 6 {
		goto s
	}
	W = base.I32_trunc_sat_f64_u(L)
	if W != 79608 {
		X = W
		goto j
	}
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aE
	Fn1593(m, l0, b+96, b+80, b+64)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
f:
	m.G0 = b + 880
	return
b:
	aM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aM&4294967167 == 67 {
		goto t
	}
	aN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aN&4294967167 != 67 {
		goto u
	}
	aO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aP
v:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(l1))) = aT
t:
	r = *(*int32)(unsafe.Add(a, _consts[6]))
	cK = *(*float64)(unsafe.Add(a, uint32(l1)))
	s = r + base.I32_trunc_sat_f64_u(cK)
	Y = *(*int32)(unsafe.Add(a, uint32(s)))
	if Y != -1 {
		H = Y
		goto k
	}
	C = float64(0)
	cl = *(*int32)(unsafe.Add(a, uint32(s)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	u = *(*int32)(unsafe.Add(a, uint32(r+(cl-t)+-4)))
	if u < 0 {
		c = C
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 83 <= j {
		goto w
	}
	k = 1
g:
	F = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if -1 < F {
		goto x
	}
	if u < t {
		c = C
		goto c
	}
	h = base.F64_floor(base.F64_div(base.F64_convert_i32_s(u-t), base.F64_convert_i32_u(k)))
	if base.F64_gt(h, float64(-2.147483649e+09)) == 0 {
		goto l
	}
	if base.F64_lt(h, float64(2.147483648e+09)) == 0 {
		goto l
	}
	G = base.I32_trunc_sat_f64_s(h)
y:
	if G < 0 {
		c = C
		goto c
	}
	ad = G
z:
	c = base.F64_convert_i32_u(ad)
c:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto m
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto m
	}
	H = base.I32_trunc_sat_f64_s(c)
k:
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aU&4294967167 != 67 {
		goto A
	}
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aW
B:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(l2))) = a0
	cn = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cn == 6 {
		goto C
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if a1&4294967167 != 67 {
		goto D
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = a3
E:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(l3))) = a7
C:
	cL = *(*float64)(unsafe.Add(a, uint32(l2)))
	v = r + base.I32_trunc_sat_f64_u(cL)
	ag = *(*int32)(unsafe.Add(a, uint32(v)))
	if ag != -1 {
		y = ag
		goto n
	}
	D = float64(0)
	cp = *(*int32)(unsafe.Add(a, uint32(v)+4))
	w = *(*int32)(unsafe.Add(a, uint32(v)+8))
	x = *(*int32)(unsafe.Add(a, uint32(r+(cp-w)+-4)))
	if x < 0 {
		d = D
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if 83 <= l {
		goto F
	}
	n = 1
h:
	I = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if -1 < I {
		goto G
	}
	if x < w {
		d = D
		goto d
	}
	i = base.F64_floor(base.F64_div(base.F64_convert_i32_s(x-w), base.F64_convert_i32_u(n)))
	if base.F64_gt(i, float64(-2.147483649e+09)) == 0 {
		goto o
	}
	if base.F64_lt(i, float64(2.147483648e+09)) == 0 {
		goto o
	}
	J = base.I32_trunc_sat_f64_s(i)
H:
	if J < 0 {
		d = D
		goto d
	}
	al = J
I:
	d = base.F64_convert_i32_u(al)
d:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto p
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto p
	}
	y = base.I32_trunc_sat_f64_s(d)
n:
	if y != 0 {
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = 0
	e = float64(0)
K:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto q
	}
	o = base.I32_trunc_sat_f64_s(e)
L:
	if o != -1 {
		goto M
	}
	bm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bn
	goto f
a:
	return
e:
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = g
	aF = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aL
	Fn2479(m, l0, b+48, b+32, b+16, b)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	goto f
j:
	if g != 7 {
		goto e
	}
	if X == 0 {
		goto b
	}
	goto e
s:
	if g == 0 {
		goto b
	}
	X = base.I32_trunc_sat_f64_u(L)
	goto j
u:
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aR
	Fn1516(m, b+864, b+688)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto v
w:
	if !(85 <= uint32(j)) {
		k = 2
		goto g
	}
	if !(87 <= uint32(j)) {
		k = 4
		goto g
	}
	if j == 90 {
		goto N
	}
	Z = 8
O:
	if j == 89 {
		goto P
	}
	aa = Z
Q:
	k = aa
	goto g
N:
	Z = 4
	goto O
P:
	aa = 2
	goto Q
l:
	if base.F64_lt(h, float64(0)) != 0 {
		goto R
	}
	ab = 2147483647
S:
	if base.F64_ne(h, h) != 0 {
		goto T
	}
	ac = ab
U:
	G = ac
	goto y
x:
	if F*k+t <= u {
		ad = F
		goto z
	}
	c = C
	goto c
R:
	ab = -2147483648
	goto S
T:
	ac = 0
	goto U
m:
	if base.F64_lt(c, float64(0)) != 0 {
		goto V
	}
	ae = 2147483647
W:
	if base.F64_ne(c, c) != 0 {
		goto X
	}
	af = ae
Y:
	H = af
	goto k
V:
	ae = -2147483648
	goto W
X:
	af = 0
	goto Y
A:
	aX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aY
	Fn1516(m, b+864, b+672)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	goto B
D:
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = a5
	Fn1516(m, b+864, b+656)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto E
F:
	if !(85 <= uint32(l)) {
		n = 2
		goto h
	}
	if !(87 <= uint32(l)) {
		n = 4
		goto h
	}
	if l == 90 {
		goto Z
	}
	ah = 8
aa:
	if l == 89 {
		goto ab
	}
	ai = ah
ac:
	n = ai
	goto h
Z:
	ah = 4
	goto aa
ab:
	ai = 2
	goto ac
o:
	if base.F64_lt(i, float64(0)) != 0 {
		goto ad
	}
	aj = 2147483647
ae:
	if base.F64_ne(i, i) != 0 {
		goto af
	}
	ak = aj
ag:
	J = ak
	goto H
G:
	if I*n+w <= x {
		al = I
		goto I
	}
	d = D
	goto d
ad:
	aj = -2147483648
	goto ae
af:
	ak = 0
	goto ag
p:
	if base.F64_lt(d, float64(0)) != 0 {
		goto ah
	}
	am = 2147483647
ai:
	if base.F64_ne(d, d) != 0 {
		goto aj
	}
	an = am
ak:
	y = an
	goto n
ah:
	am = -2147483648
	goto ai
aj:
	an = 0
	goto ak
J:
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = 0
	cq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cq != 195 {
		goto al
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bd
	Fn1675(m, b+848, b+592, b+576, b+560)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
am:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bl
	cM = *(*float64)(unsafe.Add(a, uint32(b)+800))
	e = cM
	goto K
al:
	be = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bj
	Fn1713(m, b+848, b+640, b+624, b+608)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	goto am
q:
	if base.F64_lt(e, float64(0)) != 0 {
		goto an
	}
	ao = 2147483647
ao:
	if base.F64_ne(e, e) != 0 {
		goto ap
	}
	ap = ao
aq:
	o = ap
	goto L
an:
	ao = -2147483648
	goto ao
ap:
	ap = 0
	goto aq
M:
	N = 1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = N
	au = base.F64_convert_i32_s(o)
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = au
	ct = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ct != 195 {
		goto ar
	}
	bo = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bt
	Fn2118(m, b+832, b+496, b+480, b+464)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
as:
	bA = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = au
	cw = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = O
	if cw != 6 {
		goto at
	}
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = p
	bC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = p
	bE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bF = *(*int64)(unsafe.Add(a, uint32(l2)))
	bG = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bE
	bI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bJ
	Fn3653(m, b+864, b+352, b+336, b+320, b+304, b+288)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+872))
	if bK&4294967167 != 67 {
		goto au
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bM
i:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = R
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = R
	Fn1719(m, b+784, b+256, b+240)
	a = m.M
	S = 1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = S
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_s(o + y)
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = S
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_s(H)
	cG = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cG != 195 {
		goto av
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b7
	Fn2118(m, b+832, b+176, b+160, b+144)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
r:
	T = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = U
	ce = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = U
	Fn1719(m, l0, b+128, b+112)
	a = m.M
	goto f
ar:
	bu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bz
	Fn2175(m, b+832, b+544, b+528, b+512)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	goto as
at:
	bP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bQ
	Fn1696(m, b+848, b+448, 36)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	cN = *(*float64)(unsafe.Add(a, uint32(b)+848))
	if base.F64_ne(cN, float64(0)) != 0 {
		goto aw
	}
	bR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bS
	goto i
au:
	bN = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bO
	Fn1516(m, b+736, b+272)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	goto i
aw:
	aq = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(aq<<1)+uint32(_consts[2]))))
	K = aq * 12
	z = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[3])))
	cA = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[4])))
	if uint32(cA) <= uint32(z) {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[3]))) = z + ar
	cB = *(*int32)(unsafe.Add(a, _consts[5]))
	cC = 72
	*(*uint8)(unsafe.Add(a, uint32(cB+int32(uint32(z)>>4)))) = uint8(cC)
	A = z
ay:
	cE = 0
	as = *(*int32)(unsafe.Add(a, _consts[6]))
	B = as + A
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = cE
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 4
	at = A + 16
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	base.MemoryFill(m, as+at, int32(0), int32(32))
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = q
	P = 72
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = P
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(A)
	bT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bV
	bX = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = q
	bY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bZ
	Fn1746(m, b+736, b+432, b+416, o, b+400, b+384, b+368)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	goto i
ax:
	cD = Fn3716(m, ar, 72)
	a = m.M
	A = cD
	goto ay
av:
	b8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cd
	Fn2175(m, b+832, b+224, b+208, b+192)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	goto r
	goto r
}
func Fn1827(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, c, W, k, z, d, A, X, Y, B, C, Z, aa, o, D, E int64
	var ab, ac, ad, F, ae, af, ag, ah, ai, aj, ak, al, am, p, an, ao int64
	var G, ap, aq, ar, H, as, at, au, av, l, aw, ax int64
	var ay, b, h, e, az, aA, aB, I, aC, aD, aE, J, aF, q, K, aG int32
	var aH, aI, aJ, aK, aL, aM, r, s, L, aN, aO, aP, aQ, aR, aS, aT int32
	var aU, aV int32
	var aW, aX, t, N, u, aY, O, P, aZ, f, v, Q, w, R, S, x float64
	var a0, T, U, a1, g, y, V, n, i float64
	j = 0
	ay = m.G0
	b = ay - 320
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = j
	h = *(*int32)(unsafe.Add(a, _consts[6]))
	aW = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = h + base.I32_trunc_sat_f64_u(aW)
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(az) < 2 {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(aA) < 2 {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = *(*int64)(unsafe.Add(a, uint32(h+aB)+8))
	if c == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(c) {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
m:
	aD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aD != 0 {
		goto n
	}
o:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = z
c:
	X = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = Y
	B = 4677294976768409600
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = B
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = C
	Z = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = C
	Fn1897(m, b+304, b+208, b+192)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+304))
	o = *(*int64)(unsafe.Add(a, uint32(b)+312))
	D = o & 4294967295
	if D != 0 {
		goto h
	}
	if base.I32_trunc_sat_f64_u(N) != 0 {
		goto h
	}
	u = float64(0)
	q = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if q&-129 == 67 {
		i = u
		goto d
	}
	if q < 6 {
		i = u
		goto d
	}
	aY = *(*float64)(unsafe.Add(a, uint32(b)+256))
	if base.B2i32(q == 7)&base.B2i32(base.I32_trunc_sat_f64_u(aY) == 0) != 0 {
		i = u
		goto d
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = E
	ab = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ab
	K = base.I32_wrap_i64(E)
	if K == 7 {
		goto i
	}
	if K != 33 {
		goto p
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ad
	Fn1827(m, b+304, b+32)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if 1 < uint64(F+-1) {
		goto q
	}
	O = *(*float64)(unsafe.Add(a, uint32(b)+304))
	P = float64(0)
	f = base.F64_convert_i32_u(base.F64_gt(O, P) | base.F64_lt(O, P) ^ 1)
e:
	v = float64(0)
	if base.F64_gt(f, v)|base.F64_lt(f, v) != 0 {
		goto r
	}
	Q = float64(1)
s:
	i = Q
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = i
	m.G0 = b + 320
	return
b:
	Fn3714(m, 42, 26296)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = *(*int64)(unsafe.Add(a, uint32(h+aE)))
	if d != 0 {
		goto t
	}
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = A
	goto c
l:
	if c&4398046511104 == 0 {
		goto u
	}
	I = b + 304
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(I))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
	W = *(*int64)(unsafe.Add(a, uint32(b)+312))
	aX = *(*float64)(unsafe.Add(a, uint32(b)+304))
	k = W
	t = aX
v:
	if k == 0 {
		goto b
	}
	if k != 7 {
		goto w
	}
	if base.I32_trunc_sat_f64_u(t) == 0 {
		goto b
	}
w:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = t
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if aC == 0 {
		goto o
	}
	goto m
u:
	k = int64(uint64(c)>>43) & 255
	t = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto v
t:
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(b)+312)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
		goto c
	}
	if d&4398046511104 != 0 {
		J = b + 304
		*(*int64)(unsafe.Add(a, uint32(J)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(J))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto c
a:
	return
h:
	if D != 6 {
		goto x
	}
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	ai = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = am
	Fn2474(m, b+304, b+176, b+160, b+144)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	w = *(*float64)(unsafe.Add(a, uint32(b)+304))
	p = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = w
	if 1 < uint64(p+-1) {
		goto y
	}
	R = float64(0)
	r = base.F64_gt(w, R) | base.F64_lt(w, R)
j:
	S = base.F64_convert_i32_s(r)
	x = float64(0)
	s = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if s&-129 == 67 {
		n = x
		goto g
	}
	if s < 6 {
		n = x
		goto g
	}
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+256))
	if base.B2i32(s == 7)&base.B2i32(base.I32_trunc_sat_f64_u(a0) == 0) != 0 {
		n = x
		goto g
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = G
	ap = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ap
	L = base.I32_wrap_i64(G)
	if L == 7 {
		goto k
	}
	if L != 33 {
		goto z
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ar
	Fn1827(m, b+304, b+112)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if 1 < uint64(H+-1) {
		goto A
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+304))
	U = float64(0)
	g = base.F64_convert_i32_u(base.F64_gt(T, U) | base.F64_lt(T, U) ^ 1)
f:
	y = float64(0)
	if base.F64_gt(g, y)|base.F64_lt(g, y) != 0 {
		goto B
	}
	V = float64(1)
C:
	n = V
g:
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = S
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = n
	l = 2
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = l
	aw = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ax
	aS = Fn3821(m, b+64, b+48)
	a = m.M
	switch aS {
	case 0, 2:
		goto D
	default:
		i = S
		goto d
	}
i:
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+288))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(aZ))+4)))
	f = base.F64_convert_i32_u(aK & 1)
	goto e
p:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b))) = ah
	Fn1777(m, b+288, b)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if aJ != 7 {
		f = float64(0)
		goto e
	}
	goto i
q:
	if base.B2i32(F == 0) != 0 {
		f = base.F64_convert_i32_u(int32(1))
		goto e
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = af
	aH = Fn3700(m, b+16)
	a = m.M
	f = base.F64_convert_i32_u(base.B2i32(aH == 0))
	goto e
r:
	Q = v
	goto s
D:
	Fn3714(m, 42, 64528)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn3714(m, 42, 64456)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	if base.B2i32(p == 0) != 0 {
		r = 0
		goto j
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ao
	aM = Fn3700(m, b+128)
	a = m.M
	r = aM
	goto j
k:
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+288))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(a1))+4)))
	g = base.F64_convert_i32_u(aR & 1)
	goto f
z:
	au = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = av
	Fn1777(m, b+288, b+80)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if aQ != 7 {
		g = float64(0)
		goto f
	}
	goto k
A:
	if base.B2i32(H == 0) != 0 {
		g = base.F64_convert_i32_u(int32(1))
		goto f
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = at
	aO = Fn3700(m, b+96)
	a = m.M
	g = base.F64_convert_i32_u(base.B2i32(aO == 0))
	goto f
B:
	V = y
	goto C
}
func Fn2028(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, z, e, A, B, C, D, E, aI, aJ, aK, aL, F, aM, aN, G int64
	var H, aO, aP, I, J, K, L, aQ, aR, aS, aT, j, k, aU, aV, N int64
	var O, l, aW, P, Q, aX, R, aY, S, T, U, aZ, n, V, a0, a1 int64
	var a2, W, X, Y, a3, Z, a4, a5, a6, a7, a8, a9, ba, aa, f, ab int64
	var ac, ad, ae, af, bb, bc, bd, be, ag, ah, bf, bg, bh, bi, ai, bj int64
	var bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz int64
	var bA, aj int64
	var bB, b, h, c, s, t, bC, bD, bE, ak, bF, bG, bH, u, bI, bJ int32
	var al, am, an, ao, ap, aq, ar, v, o, bK, bL, bM, p, w, as, at int32
	var au, bN, bO, bP, bQ, x, y, bR, bS, bT, av, bU, bV, aw, ax, q int32
	var bW, bX, ay, az, aA, bY int32
	var aB, aC, aD, aE, r, bZ, b0, b1, aF, b2, aG, aH, i, b3, b4, g float64
	d = 0
	bB = m.G0
	b = bB - 832
	m.G0 = b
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
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = d
	h = *(*int32)(unsafe.Add(a, _consts[6]))
	c = h + l1
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	aB = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = base.I64_extend_i32_u(s)
	switch s + -67 {
	case 0:
		goto e
	case 1, 2, 3, 4:
		goto n
	case 5:
		goto o
	default:
	}
	if s == 195 {
		goto e
	}
n:
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = D
	E = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = E
	aI = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = E
	Fn1769(m, b+816, b+512, b+496)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aL
f:
	H = *(*int64)(unsafe.Add(a, uint32(b)+776))
	if 1 < uint64(H+-1) {
		goto p
	}
	aC = *(*float64)(unsafe.Add(a, uint32(b)+768))
	aD = float64(0)
	if base.F64_gt(aC, aD)|base.F64_lt(aC, aD) != 1 {
		goto d
	}
g:
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aj
	*(*int64)(unsafe.Add(a, uint32(l0))) = aj
	m.G0 = b + 832
	return
e:
	F = 1
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = F
	aM = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aN
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = F
	Fn1689(m, b+768, b+544, b+528)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto f
o:
	t = h + base.I32_trunc_sat_f64_u(aB)
	bC = *(*int32)(unsafe.Add(a, uint32(t)))
	if bC == 0 {
		goto q
	}
	bD = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if bD != 0 {
		goto r
	}
q:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = z
b:
	B = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = B
	goto f
r:
	bE = *(*int32)(unsafe.Add(a, uint32(t)+4))
	e = *(*int64)(unsafe.Add(a, uint32(h+bE)))
	if e == 0 {
		A = 0
		*(*int64)(unsafe.Add(a, uint32(b)+824)) = A
		*(*int64)(unsafe.Add(a, uint32(b)+816)) = A
		goto b
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(b)+824)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+816)) = e
		goto b
	}
	if e&4398046511104 != 0 {
		ak = b + 816
		*(*int64)(unsafe.Add(a, uint32(ak)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ak))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto b
a:
	return
d:
	aE = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = aE
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = base.I64_extend_i32_u(u)
	if u == 72 {
		goto s
	}
	if u == 0 {
		goto t
	}
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = I
	J = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = J
	K = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = K
	L = 2
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = L
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = L
	Fn1774(m, b+816, b+448, b+432, b+416)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aT
u:
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 37
	r = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = r
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aV
	N = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	bZ = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = N
	O = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = O
	l = 1
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = O
	aW = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aW
	al = Fn3821(m, b+400, b+384)
	a = m.M
	P = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	b0 = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = P
	Q = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = Q
	aX = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aX
	am = Fn3821(m, b+368, b+352)
	a = m.M
	if am == 2 {
		goto v
	}
	an = am
w:
	if al == 2 {
		goto x
	}
	ao = al
y:
	if an|ao == 0 {
		goto z
	}
	ap = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	aq = 7
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(ap<<1)+uint32(_consts[2]))))
	v = ap * 12
	o = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[3])))
	bK = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[4])))
	if uint32(bK) <= uint32(o) {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[3]))) = o + ar
	bL = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(bL+int32(uint32(o)>>4)))) = uint8(aq)
	p = o
B:
	w = h + p
	*(*int64)(unsafe.Add(a, uint32(w))) = 281474976841728
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 0
	as = p + 16
	at = 2147483647
	if uint32(as) < uint32(at) {
		goto C
	}
	au = at
D:
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = au
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(p)
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = r
	R = 7
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = R
	aY = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = R
	S = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	b1 = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = b1
	T = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = T
	U = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = U
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aZ
	bN = Fn3821(m, b+336, b+320)
	a = m.M
	if bN&-3 != 0 {
		goto E
	}
	aF = float64(53568)
F:
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = aF
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = n
	V = 4677597342466048000
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = n
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a2
	Fn1790(m, b+816, b+304, b+288, b+272, 1807609438)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = r
	W = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	b2 = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = W
	X = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = X
	Y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = X
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a3
	bP = Fn3821(m, b+256, b+240)
	a = m.M
	if bP&-3 != 0 {
		goto G
	}
	aG = float64(53600)
H:
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = aG
	Z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Z
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a8
	Fn1774(m, b+704, b+224, b+208, b+192)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ba
z:
	aH = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = aH
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = base.I64_extend_i32_u(x)
	switch x + -67 {
	case 0:
		goto h
	case 1, 2, 3, 4:
		goto I
	case 5:
		goto J
	default:
	}
	if x == 195 {
		goto h
	}
I:
	ae = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ae
	af = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = af
	bb = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = af
	Fn1769(m, b+816, b+144, b+128)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = be
i:
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 72
	ai = int64(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ai
	i = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = i
	b3 = *(*float64)(unsafe.Add(a, uint32(b)+768))
	aw = base.I32_trunc_sat_f64_u(b3)
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(aw)
	if ai != 1 {
		goto K
	}
	if base.F64_gt(i, float64(-1)) == 0 {
		goto j
	}
	if base.F64_lt(i, float64(4.294967296e+09)) == 0 {
		goto j
	}
	q = base.I32_trunc_sat_f64_u(i)
L:
	if 2147483646 < uint32(q) {
		goto k
	}
	if base.F64_ne(i, base.F64_convert_i32_u(q)) != 0 {
		goto k
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bk
	Fn3791(m, aw, q, b+16)
	a = m.M
l:
	bx = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 37
	b4 = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bx
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = b4
	by = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	g = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = by
	if base.F64_gt(g, float64(-2.147483649e+09)) == 0 {
		goto m
	}
	if base.F64_lt(g, float64(2.147483648e+09)) == 0 {
		goto m
	}
	aA = base.I32_trunc_sat_f64_s(g)
M:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b))) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bA
	Fn2029(m, b+816, b, aA)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto g
p:
	if H == 0 {
		goto d
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aP
	bH = Fn3700(m, b+480)
	a = m.M
	if bH != 0 {
		goto g
	}
	goto d
t:
	Fn3714(m, 42, 59240)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = j
	k = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = j
	Fn3791(m, base.I32_trunc_sat_f64_u(aE), 0, b+464)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = j
	goto u
v:
	an = 0
	goto w
x:
	ao = 0
	goto y
A:
	bM = Fn3716(m, ar, aq)
	a = m.M
	p = bM
	goto B
C:
	au = as
	goto D
E:
	aF = float64(53552)
	goto F
G:
	aG = float64(3152)
	goto H
h:
	ag = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ag
	ah = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ah
	bf = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ah
	Fn1689(m, b+816, b+176, b+160)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bi
	goto i
J:
	y = h + base.I32_trunc_sat_f64_u(aH)
	bR = *(*int32)(unsafe.Add(a, uint32(y)))
	if uint32(bR) < 2 {
		goto N
	}
	bS = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if 1 < uint32(bS) {
		goto O
	}
N:
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aa
c:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ac
	goto i
O:
	bT = *(*int32)(unsafe.Add(a, uint32(y)+4))
	f = *(*int64)(unsafe.Add(a, uint32(h+bT)+8))
	if f == 0 {
		ab = 0
		*(*int64)(unsafe.Add(a, uint32(b)+824)) = ab
		*(*int64)(unsafe.Add(a, uint32(b)+816)) = ab
		goto c
	}
	if !(18444492273895866367 < uint64(f)) {
		*(*int64)(unsafe.Add(a, uint32(b)+824)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+816)) = f
		goto c
	}
	if f&4398046511104 != 0 {
		av = b + 816
		*(*int64)(unsafe.Add(a, uint32(av)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(av))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto c
K:
	br = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bw
	Fn1774(m, b+816, b+112, b+96, b+80)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto l
j:
	if base.F64_gt(i, float64(0)) != 0 {
		goto P
	}
	ax = 0
Q:
	q = ax
	goto L
P:
	ax = -1
	goto Q
k:
	bl = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bq
	Fn1774(m, b+752, b+64, b+48, b+32)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto l
m:
	if base.F64_lt(g, float64(0)) != 0 {
		goto R
	}
	ay = 2147483647
S:
	if base.F64_ne(g, g) != 0 {
		goto T
	}
	az = ay
U:
	aA = az
	goto M
R:
	ay = -2147483648
	goto S
T:
	az = 0
	goto U
}
func Fn2286(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var ag, a, ah, ai, aj, d, e, ak, al, B, o, am, an, ao, C, g int32
	var ap, aq, ar, D, as, at, au, av, aw, ax, ay, az, aA, aB, E, h int32
	var F, p, aC, aD, aE, G, aF, aG, aH, aI, aJ, aK, aL, aM, aN, H int32
	var i, I, q, aO, aP, aQ, J, aR, aS, aT, aU, aV, aW int32
	var f, K, L, aX, aY, aZ, a0, N, O, a1, a2, a3, a4, j, a5, r int64
	var P, a6, a7, s, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj int64
	var bk, bl, bm, bn, bo, bp, Q, R, bq, br, bs, bt, k, bu, t, S int64
	var bv, bw, u, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ int64
	var bK, bL, bM, bN, bO, T, U, bP, bQ, bR, bS, l, bT, v, V, bU int64
	var bV, w, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9 int64
	var ca, cb, cc, cd, ce, cf, W, cg, ch int64
	var c, X, ci, cj, Y, ck, x, cl, Z, aa, cm, cn, ab, co, y, cp float64
	var ac, ad, cq, cr, ae, cs, z, A, af, n float64
	_, _ = ak, aB
	ag = m.G0
	a = ag - 2768
	m.G0 = a
	if 33030144 <= uint32(a+688) {
		goto j
	}
	ah = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(ah-(a+688)) < 131073 {
		goto j
	}
	Fn1437(m, a+688)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
j:
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = f
	K = 4690121054784323584
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = K
	L = 195
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = f
	aX = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = K
	Fn2250(m, a+672, a+528, a+512)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, _consts[6]))
	e = *(*int32)(unsafe.Add(b, uint32(a)+680))
	ak = base.B2i32(e&-129 != 67)
	c = float64(0)
x:
	if e == 72 {
		goto y
	}
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = a0
	Fn2475(m, a+2752, a+496)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	X = *(*float64)(unsafe.Add(b, uint32(a)+2752))
	N = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	*(*float64)(unsafe.Add(b, uint32(a)+2736)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = N
	*(*float64)(unsafe.Add(b, uint32(a)+2752)) = X
	O = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = O
	if N != O {
		goto z
	}
	if base.F64_lt(c, X) != 0 {
		goto k
	}
	n = float64(1)
c:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(b, uint32(l0))) = n
	m.G0 = a + 2768
	return
a:
	return
l:
	c = base.F64_add(c, float64(1))
	goto x
d:
	aw = *(*int32)(unsafe.Add(b, uint32(a)+648))
	if aw != 72 {
		goto A
	}
	cl = *(*float64)(unsafe.Add(b, uint32(a)+640))
	ax = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(cl))))
	aa = base.F64_convert_i32_u(ax)
B:
	if base.F64_lt(aa, float64(3)) == 0 {
		goto m
	}
b:
	n = float64(0)
	goto c
k:
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+656)) = c
	if e&-129 != 67 {
		goto C
	}
	bc = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = bd
	be = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = bf
	Fn1689(m, a+2752, a+416, a+400)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = bg
	bh = *(*int64)(unsafe.Add(b, uint32(a)+2752))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = bh
	goto d
D:
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+656)) = c
	if base.F64_gt(c, float64(-1)) == 0 {
		goto n
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto n
	}
	g = base.I32_trunc_sat_f64_u(c)
E:
	if 2147483646 < uint32(g) {
		goto o
	}
	if base.F64_ne(c, base.F64_convert_i32_u(g)) != 0 {
		goto o
	}
	ap = *(*int32)(unsafe.Add(b, uint32(o)))
	if uint32(ap) <= uint32(g) {
		goto e
	}
	aq = *(*int32)(unsafe.Add(b, uint32(o)+8))
	if uint32(aq) <= uint32(g) {
		goto e
	}
	ar = *(*int32)(unsafe.Add(b, uint32(o)+4))
	j = *(*int64)(unsafe.Add(b, uint32(d+ar+g<<3)))
	if j == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(j) {
		goto F
	}
	x = base.F64_reinterpret_i64(j)
	s = 1
p:
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = s
	*(*float64)(unsafe.Add(b, uint32(a)+640)) = x
	goto d
z:
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+2744))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+2736))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+2752))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = a4
	an = Fn3820(m, a+480, a+464)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == -1 {
		goto k
	}
	n = float64(1)
	goto c
y:
	ci = *(*float64)(unsafe.Add(b, uint32(a)+672))
	B = base.I32_trunc_sat_f64_u(ci)
	o = d + B
	am = *(*int32)(unsafe.Add(b, uint32(o)))
	if base.F64_lt(c, base.F64_convert_i32_u(am)) != 0 {
		goto D
	}
	n = float64(1)
	goto c
n:
	if base.F64_gt(c, float64(0)) != 0 {
		goto G
	}
	C = 0
H:
	g = C
	goto E
G:
	C = -1
	goto H
o:
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = bb
	Fn2481(m, a+640, a+384, a+368)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto d
e:
	*(*float64)(unsafe.Add(b, uint32(a)+576)) = base.F64_convert_i32_u(B)
	P = 72
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = P
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = a6
	Fn2167(m, a+2752, a+352, g)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	ck = *(*float64)(unsafe.Add(b, uint32(a)+2752))
	x = ck
	s = a7
	goto p
F:
	if j&4398046511104 == 0 {
		goto I
	}
	D = a + 2752
	*(*int64)(unsafe.Add(b, uint32(D)+8)) = 4
	*(*float64)(unsafe.Add(b, uint32(D))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	cj = *(*float64)(unsafe.Add(b, uint32(a)+2752))
	Y = cj
	r = a5
J:
	if base.I32_wrap_i64(r) != 0 {
		x = Y
		s = r
		goto p
	}
	goto e
I:
	Y = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	r = int64(uint64(j)>>43) & 255
	goto J
C:
	bi = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = bi
	bj = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = bl
	Fn2481(m, a+2752, a+448, a+432)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(a)+2752))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = bn
	goto d
m:
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+624)) = c
	aB = base.B2i32(e != 72)
	if e != 72 {
		goto K
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto q
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto q
	}
	h = base.I32_trunc_sat_f64_u(c)
L:
	if 2147483646 < uint32(h) {
		goto r
	}
	if base.F64_ne(c, base.F64_convert_i32_u(h)) != 0 {
		goto r
	}
	cm = *(*float64)(unsafe.Add(b, uint32(a)+672))
	F = base.I32_trunc_sat_f64_u(cm)
	p = d + F
	aC = *(*int32)(unsafe.Add(b, uint32(p)))
	if uint32(aC) <= uint32(h) {
		goto f
	}
	aD = *(*int32)(unsafe.Add(b, uint32(p)+8))
	if uint32(aD) <= uint32(h) {
		goto f
	}
	aE = *(*int32)(unsafe.Add(b, uint32(p)+4))
	k = *(*int64)(unsafe.Add(b, uint32(d+aE+h<<3)))
	if k == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(k) {
		goto M
	}
	y = base.F64_reinterpret_i64(k)
	u = 1
s:
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = u
	*(*float64)(unsafe.Add(b, uint32(a)+608)) = y
h:
	aJ = *(*int32)(unsafe.Add(b, uint32(a)+616))
	if aJ != 72 {
		goto N
	}
	cp = *(*float64)(unsafe.Add(b, uint32(a)+608))
	aK = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(cp))))
	ad = base.F64_convert_i32_u(aK)
O:
	if base.F64_gt(ad, float64(8)) == 0 {
		goto t
	}
	goto b
P:
	bq = *(*int64)(unsafe.Add(b, uint32(a)+2744))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(a)+2736))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+2752))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = bs
	bt = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = bt
	az = Fn3820(m, a+320, a+304)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == -1 {
		goto b
	}
	goto m
A:
	bo = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = bp
	Fn2475(m, a+2752, a+336)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	Z = *(*float64)(unsafe.Add(b, uint32(a)+2752))
	Q = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = Q
	*(*float64)(unsafe.Add(b, uint32(a)+2736)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = 4613937818241073152
	R = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = R
	if Q != R {
		goto P
	}
	aa = Z
	goto B
K:
	if e&-129 != 67 {
		goto Q
	}
	bB = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = bB
	bC = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = bC
	bD = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = bD
	bE = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = bE
	Fn1689(m, a+2752, a+256, a+240)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = bF
	bG = *(*int64)(unsafe.Add(b, uint32(a)+2752))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = bG
	goto h
q:
	if base.F64_gt(c, float64(0)) != 0 {
		goto R
	}
	E = 0
S:
	h = E
	goto L
R:
	E = -1
	goto S
r:
	bx = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = by
	bz = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = bA
	Fn2481(m, a+608, a+224, a+208)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto h
f:
	*(*float64)(unsafe.Add(b, uint32(a)+560)) = base.F64_convert_i32_u(F)
	S = 72
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = S
	bv = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = bv
	Fn2167(m, a+2752, a+192, h)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	co = *(*float64)(unsafe.Add(b, uint32(a)+2752))
	y = co
	u = bw
	goto s
M:
	if k&4398046511104 == 0 {
		goto T
	}
	G = a + 2752
	*(*int64)(unsafe.Add(b, uint32(G)+8)) = 4
	*(*float64)(unsafe.Add(b, uint32(G))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
	bu = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	cn = *(*float64)(unsafe.Add(b, uint32(a)+2752))
	ab = cn
	t = bu
U:
	if base.I32_wrap_i64(t) != 0 {
		y = ab
		u = t
		goto s
	}
	goto f
T:
	ab = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	t = int64(uint64(k)>>43) & 255
	goto U
Q:
	bH = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = bH
	bI = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = bK
	Fn2481(m, a+2752, a+288, a+272)
	b = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = bL
	bM = *(*int64)(unsafe.Add(b, uint32(a)+2752))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = bM
	goto h
t:
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+624)) = c
	if e != 72 {
		goto V
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto u
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto u
	}
	i = base.I32_trunc_sat_f64_u(c)
W:
	if 2147483646 < uint32(i) {
		goto v
	}
	if base.F64_ne(c, base.F64_convert_i32_u(i)) != 0 {
		goto v
	}
	cq = *(*float64)(unsafe.Add(b, uint32(a)+672))
	I = base.I32_trunc_sat_f64_u(cq)
	q = d + I
	aO = *(*int32)(unsafe.Add(b, uint32(q)))
	if uint32(aO) <= uint32(i) {
		goto g
	}
	aP = *(*int32)(unsafe.Add(b, uint32(q)+8))
	if uint32(aP) <= uint32(i) {
		goto g
	}
	aQ = *(*int32)(unsafe.Add(b, uint32(q)+4))
	l = *(*int64)(unsafe.Add(b, uint32(d+aQ+i<<3)))
	if l == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(l) {
		goto X
	}
	z = base.F64_reinterpret_i64(l)
	w = 1
w:
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = w
	*(*float64)(unsafe.Add(b, uint32(a)+608)) = z
i:
	ce = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ce
	cf = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = cf
	Fn2285(m, a+2752, a+16)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	if 1 < uint64(W+-1) {
		goto Y
	}
	A = float64(0)
	af = *(*float64)(unsafe.Add(b, uint32(a)+2752))
	if base.F64_gt(af, A)|base.F64_lt(af, A) != 1 {
		n = A
		goto c
	}
	goto l
Z:
	bP = *(*int64)(unsafe.Add(b, uint32(a)+2744))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = bP
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+2736))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = bQ
	bR = *(*int64)(unsafe.Add(b, uint32(a)+2752))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = bR
	bS = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = bS
	aM = Fn3820(m, a+160, a+144)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 1 {
		goto b
	}
	goto t
N:
	bN = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = bN
	bO = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = bO
	Fn2475(m, a+2752, a+176)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	ac = *(*float64)(unsafe.Add(b, uint32(a)+2752))
	T = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = T
	*(*float64)(unsafe.Add(b, uint32(a)+2736)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = 4620693217682128896
	U = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = U
	if T != U {
		goto Z
	}
	ad = ac
	goto O
V:
	if e&-129 != 67 {
		goto aa
	}
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = b2
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = b3
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = b4
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = b5
	Fn1689(m, a+2752, a+96, a+80)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = b6
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+2752))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = b7
	goto i
u:
	if base.F64_gt(c, float64(0)) != 0 {
		goto ab
	}
	H = 0
ac:
	i = H
	goto W
ab:
	H = -1
	goto ac
v:
	bW = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = bW
	bX = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = bX
	bY = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = bY
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = bZ
	Fn2481(m, a+2752, a+64, a+48)
	b = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = b0
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+2752))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = b1
	goto i
g:
	*(*float64)(unsafe.Add(b, uint32(a)+544)) = base.F64_convert_i32_u(I)
	V = 72
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = V
	bU = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = bU
	Fn2167(m, a+2752, a+32, i)
	b = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	cs = *(*float64)(unsafe.Add(b, uint32(a)+2752))
	z = cs
	w = bV
	goto w
X:
	if l&4398046511104 == 0 {
		goto ad
	}
	J = a + 2752
	*(*int64)(unsafe.Add(b, uint32(J)+8)) = 4
	*(*float64)(unsafe.Add(b, uint32(J))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
	bT = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	cr = *(*float64)(unsafe.Add(b, uint32(a)+2752))
	ae = cr
	v = bT
ae:
	if base.I32_wrap_i64(v) != 0 {
		z = ae
		w = v
		goto w
	}
	goto g
ad:
	ae = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	v = int64(uint64(l)>>43) & 255
	goto ae
aa:
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = b8
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = b9
	ca = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = cb
	Fn2481(m, a+2752, a+128, a+112)
	b = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	cc = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = cc
	cd = *(*int64)(unsafe.Add(b, uint32(a)+2752))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = cd
	goto i
Y:
	if W == 0 {
		goto b
	}
	cg = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = cg
	ch = *(*int64)(unsafe.Add(b, uint32(a)+2752))
	*(*int64)(unsafe.Add(b, uint32(a))) = ch
	aW = Fn3700(m, a)
	b = m.M
	if aW != 0 {
		goto l
	}
	goto b
	goto b
}
func Fn2458(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var co, fu, b, fv, fw, fx, cp, cq, g, o, k, K, L, fy, aq, aN int32
	var cr, fz, fA, fB, aO, fC, fD, cs, ct, aP, fE, fF, aQ, cu, W, aR int32
	var aS, cv, cw, aT, cx, cy, cz, fG, aU, fH, fI, fJ, fK, aV, fL, fM int32
	var cA, cB, aW, fN, fO, aX, cC, X, aY, aZ, cD, cE, ar, a0, fP, fQ int32
	var cF, cG, a1, fR, fS, a2, cH, Y, a3, a4, cI, cJ, as, at, fT, fU int32
	var fV, fW, cK, fX, a5, fY, fZ, Z, B, d, a6, cL, cM, cN, cO, cP int32
	var cQ, cR, a7, a8, au, aa, a9, ba, f0, cS, n, C, e, f, ab, bb int32
	var f1, cT, cU, bc, f2, cV, cW, c, N, ac, f3, O, s, cX, cY, f4 int32
	var f5, f6, bd, f7, f8, cZ, c0, be, f9, ga, bf, c1, ad, bg, bh, c2 int32
	var c3, bi, c4, c5, c6, gb, av, gc, bj, bk, bl, c7, gd, c8, c9, bm int32
	var ge, gf, bn, da, ae, bo, bp, db, dc, gg, gh, bq, br, aw, gi, dd int32
	var de, df, dg, dh, di, ax, gj, gk, gl, gm, gn, x, bs, dj, dk, dl int32
	var dm, dn, ay, do, t, gp, y, dp, dq, dr, ds, bt, q, bu, dt, az int32
	var du, aA, dv, dw, bv, dx, dy, dz, aB, aC, af, gq, P, dA, bw, gr int32
	var bx, dB, dC, z, by, Q, bz, gs, gt, dD, dE, bA, gu, gv, bB, dF int32
	var ag, bC, bD, dG, dH, bE, gw, R, bF, dI, ah, aD, bG, bH, dJ, dK int32
	var dL, gx, dM, gy, dN, dO, aE, dP, dQ, bI, aF, dR, dS, gz, dT, dU int32
	var D, gA, ai, dV, dW, dX, dY, dZ, gB, d0, bJ, gC, bK, d1, S, bL int32
	var aG, bM, gD, gE, d2, d3, bN, gF, gG, bO, d4, aj, bP, bQ, d5, d6 int32
	var bR, gH, bS, d7, d8, d9, aH, bT, gI, gJ, ea, eb, bU, gK, gL, bV int32
	var ec, ak, bW, bX, ed, ee, bY, gM, bZ, gN, gO, ef, eg, b0, gP, gQ int32
	var b1, eh, al, b2, b3, ei, ej, ek, gR, aI, am, aJ, u, r, el, em int32
	var en, gS, gT, h, i, j, gU, gV, b4, b5, b6, b7, eo, ep, E, F int32
	var G, eq, T, an, H, I, er, aK, b8, es, et, gW, eu, ev, ew, gX int32
	var ex, aL, b9, ey, ez, gY, eA, eB, eC, gZ, eD, U, V int32
	var l, g0, ca, eE, eF, eG, eH, g1, g2, g3, cb, eI, eJ, eK, eL, g4 int64
	var cc, eM, eN, eO, eP, g5, g6, g7, cd, eQ, eR, eS, eT, g8, g9, ce int64
	var ao, ha, cf, eU, eV, eW, eX, hb, ap, hc, hd, J, p, v, cg, eY int64
	var eZ, e0, e1, he, hf, hg, e2, e3, ch, e4, A, ci, e5, e6, e7, e8 int64
	var e9, hh, aM, hi, hj, fa, w, hk, cj, fb, fc, fd, fe, hl, ck, ff int64
	var fg, fh, fi, hm, cl, fj, fk, fl, fm, hn, cm, fn, fo, fp, fq, ho int64
	var hp, fr, hq, cn, fs, ft int64
	_, _, _, _ = fw, f1, f2, f3
	co = 0
	fu = m.G0
	b = fu - 320
	m.G0 = b
	fv = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if fv != 0 {
		goto T
	}
	fw = Fn2447(m, l0)
	a = m.M
	fx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if fx == 0 {
		eD = b
		goto U
	}
T:
	cp = b + 32
	cq = cp | 10
	g = l1
	o = l2
	k = 0
	l = 0
	K = co
	L = co
d:
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	switch fy {
	case 0:
		U = b
		V = k
		goto g
	default:
	case 9, 10, 11, 12, 13, 32:
		goto V
	case 37:
		goto W
	}
X:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = 0
	fH = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	fI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = base.I64_extend_i32_s(fH - fI)
	fJ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = fJ
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if fK != 37 {
		goto Y
	}
q:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fL = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if aV == fL {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aV + 1
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	ar = fM
aa:
	if uint32(ar+-9) < 5 {
		goto q
	}
	if ar == 32 {
		goto q
	}
	as = g + 1
	at = ar
r:
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if at == fT {
		goto ab
	}
	g5 = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if g5 < 0 {
		goto ac
	}
	fU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fU + -1
ac:
	if -1 < at {
		U = b
		V = k
		goto g
	}
	if k != 0 {
		U = b
		V = k
		goto g
	}
	eD = b
U:
	U = eD
	V = -1
g:
	m.G0 = U + 320
	return V
h:
	if an == 0 {
		U = b
		V = T
		goto g
	}
	if H == 0 {
		goto s
	}
	fs = *(*int64)(unsafe.Add(a, uint32(H+-8)))
	er = int32(1) << (uint(base.I32_wrap_i64(fs)) % 32)
	aK = H - er
	b8 = int32(int64(base.I32_wrap_i64(int64(uint64(fs)>>5))) + int64(er))
	if 32768 < uint32(b8+4) {
		goto ad
	}
	es = 32 - base.I32_clz(b8+3)
	et = es & 65535 << 2
	gW = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(aK+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(es)&65535)%64))+-4))) = gW
	*(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[88]))) = aK
ae:
	if I == 0 {
		goto t
	}
	ft = *(*int64)(unsafe.Add(a, uint32(I+-8)))
	ex = int32(1) << (uint(base.I32_wrap_i64(ft)) % 32)
	aL = I - ex
	b9 = int32(int64(base.I32_wrap_i64(int64(uint64(ft)>>5))) + int64(ex))
	if 32768 < uint32(b9+4) {
		goto af
	}
	ey = 32 - base.I32_clz(b9+3)
	ez = ey & 65535 << 2
	gY = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(aL+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(ey)&65535)%64))+-4))) = gY
	*(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[88]))) = aL
ag:
	U = b
	V = T
	goto g
e:
	if k != 0 {
		goto ah
	}
	eq = -1
ai:
	T = eq
	an = E
	H = F
	I = G
	goto h
u:
	ep = 0
	E = 1
	F = ep
	G = ep
	goto e
v:
	E = n
	F = eo
	G = z
	goto e
aj:
	eo = 0
	goto v
n:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if uint32((a6+-48)&255) <= 9 {
		goto ak
	}
	au = Z
	aa = 0
	a9 = a6
al:
	if a9&255 == 109 {
		goto am
	}
	cS = a9
	n = 0
	C = au
	e = K
	f = L
an:
	ab = C + 1
	switch cS&255 + -65 {
	case 0, 2, 4, 5, 6, 18, 23, 26, 32, 34, 35, 36, 37, 38, 40, 45, 46, 47, 50, 52, 55:
		goto ao
	default:
		E = n
		F = e
		G = f
		goto e
	case 11:
		goto ap
	case 39:
		goto aq
	case 41:
		c = ab
		N = 3
		goto f
	case 43:
		goto ar
	case 51, 57:
		goto as
	}
at:
	cK = aU + -48
	if 9 < uint32(cK) {
		goto w
	}
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if fX != 36 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = o
	if 49 < uint32(aU) {
		goto au
	}
	a5 = o
av:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = a5 + 4
	fY = *(*int32)(unsafe.Add(a, uint32(a5)))
	Z = g + 3
	B = o
	d = fY
	goto n
aw:
	Z = g + 2
	B = o
	d = 0
	goto n
W:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	switch aU + -37 {
	case 0:
		goto X
	default:
		goto at
	case 5:
		goto aw
	}
V:
	aq = g
x:
	aN = aq + 1
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if uint32(cr+-9) < 5 {
		aq = aN
		goto x
	}
	if cr == 32 {
		aq = aN
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = 0
	fz = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	fA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = base.I64_extend_i32_s(fz - fA)
	fB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = fB
y:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fC = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if aO == fC {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aO + 1
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	aT = fD
ay:
	if uint32(aT+-9) < 5 {
		goto y
	}
	if aT == 32 {
		goto y
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g1 = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if g1 < 0 {
		cz = cx
		goto az
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cy
	cz = cy
az:
	g2 = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	fG = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	g = aq + 1
	l = g2 + l + base.I64_extend_i32_s(cz-fG)
	goto d
ax:
	g0 = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ca = g0 + base.I64_extend_i32_s(cs-ct)
	eE = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if eE == 0 {
		goto aA
	}
	if eE <= ca {
		aQ = cs
		cu = ct
		goto aB
	}
aA:
	aP = Fn2448(m, l0)
	a = m.M
	if -1 < aP {
		goto aC
	}
	fE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aQ = fE
	cu = fF
aB:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aQ
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = ca + base.I64_extend_i32_s(cu-aQ)
	cw = -1
aD:
	aT = cw
	goto ay
aC:
	eF = ca + 1
	W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	eG = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if eG == 0 {
		aS = aR
		goto z
	}
	eH = eG - eF
	if base.I64_extend_i32_s(aR-W) <= eH {
		aS = aR
		goto z
	}
	aS = W + base.I32_wrap_i64(eH)
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aS
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = eF + base.I64_extend_i32_s(cv-W)
	if uint32(cv) < uint32(W) {
		goto aE
	}
	*(*uint8)(unsafe.Add(a, uint32(W+-1))) = uint8(aP)
aE:
	cw = aP
	goto aD
Y:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if a0 == fP {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a0 + 1
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	as = g
	at = fQ
	goto r
Z:
	g3 = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	cb = g3 + base.I64_extend_i32_s(cA-cB)
	eI = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if eI == 0 {
		goto aG
	}
	if eI <= cb {
		aX = cA
		cC = cB
		goto aH
	}
aG:
	aW = Fn2448(m, l0)
	a = m.M
	if -1 < aW {
		goto aI
	}
	fN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fO = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aX = fN
	cC = fO
aH:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aX
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = cb + base.I64_extend_i32_s(cC-aX)
	cE = -1
aJ:
	ar = cE
	goto aa
aI:
	eJ = cb + 1
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	eK = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if eK == 0 {
		aZ = aY
		goto A
	}
	eL = eK - eJ
	if base.I64_extend_i32_s(aY-X) <= eL {
		aZ = aY
		goto A
	}
	aZ = X + base.I32_wrap_i64(eL)
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aZ
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = eJ + base.I64_extend_i32_s(cD-X)
	if uint32(cD) < uint32(X) {
		goto aK
	}
	*(*uint8)(unsafe.Add(a, uint32(X+-1))) = uint8(aW)
aK:
	cE = aW
	goto aJ
aF:
	g4 = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	cc = g4 + base.I64_extend_i32_s(cF-cG)
	eM = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if eM == 0 {
		goto aL
	}
	if eM <= cc {
		a2 = cF
		cH = cG
		goto aM
	}
aL:
	a1 = Fn2448(m, l0)
	a = m.M
	if -1 < a1 {
		goto aN
	}
	fR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fS = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	a2 = fR
	cH = fS
aM:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = a2
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = cc + base.I64_extend_i32_s(cH-a2)
	cJ = -1
aO:
	as = g
	at = cJ
	goto r
aN:
	eN = cc + 1
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	eO = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if eO == 0 {
		a4 = a3
		goto B
	}
	eP = eO - eN
	if base.I64_extend_i32_s(a3-Y) <= eP {
		a4 = a3
		goto B
	}
	a4 = Y + base.I32_wrap_i64(eP)
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = a4
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = eN + base.I64_extend_i32_s(cI-Y)
	if uint32(cI) < uint32(Y) {
		goto aP
	}
	*(*uint8)(unsafe.Add(a, uint32(Y+-1))) = uint8(a1)
aP:
	cJ = a1
	goto aO
ab:
	g6 = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	fV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fW = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	g = as + 1
	l = g6 + l + base.I64_extend_i32_s(fV-fW)
	goto d
w:
	fZ = *(*int32)(unsafe.Add(a, uint32(o)))
	Z = g + 1
	B = o + 4
	d = fZ
	goto n
au:
	a5 = o + cK<<2 + -4
	goto av
ak:
	cL = Z
	cM = 0
	cN = a6
aQ:
	cO = 10
	cP = 255
	cQ = -48
	cR = cM*cO + cN&cP + cQ
	a7 = cL + 1
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	if uint32((a8+cQ)&cP) < uint32(cO) {
		cL = a7
		cM = cR
		cN = a8
		goto aQ
	}
	au = a7
	aa = cR
	a9 = a8
	goto al
am:
	ba = 0
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(au)+1)))
	cS = f0
	n = base.B2i32(d != ba)
	C = au + 1
	e = ba
	f = ba
	goto an
f:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	f3 = base.B2i32(ac&47 == 3)
	if ac&47 == 3 {
		goto aR
	}
	O = N
aS:
	if ac&47 == 3 {
		goto aT
	}
	s = ac
aU:
	switch s + -91 {
	case 0:
		ce = l
		av = aa
		goto C
	default:
	case 8:
		goto aV
	case 19:
		goto aW
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = 0
	f4 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	f5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = base.I64_extend_i32_s(f4 - f5)
	f6 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = f6
D:
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f7 = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if bd == f7 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bd + 1
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	bi = f8
aY:
	if uint32(bi+-9) < 5 {
		goto D
	}
	if bi == 32 {
		goto D
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g8 = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if g8 < 0 {
		c6 = c4
		goto aZ
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c5
	c6 = c5
aZ:
	g9 = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	gb = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ce = g9 + l + base.I64_extend_i32_s(c6-gb)
	av = aa
C:
	ao = base.I64_extend_i32_s(av)
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = ao
	gc = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = base.I64_extend_i32_s(gc - bj)
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ao == 0 {
		bl = bk
		goto E
	}
	if base.I64_extend_i32_s(bk-bj) <= ao {
		bl = bk
		goto E
	}
	bl = bj + base.I32_wrap_i64(ao)
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bl
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gd = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if c7 == gd {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c7 + 1
a1:
	hb = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if hb < 0 {
		goto a2
	}
	gg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gg + -1
a2:
	switch s + -65 {
	case 0, 4, 5, 6, 32, 36, 37, 38:
		goto a3
	default:
		h = e
		i = f
		j = c
	case 23, 47, 55:
		ax = 16
		goto j
	case 26, 34, 50:
		goto a4
	case 35, 52:
		goto a5
	case 40:
		goto a6
	case 46:
		goto a7
	}
a:
	hq = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	gU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gV = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	b4 = k + base.B2i32(d != 0)
	cn = hq + ce + base.I64_extend_i32_s(gU-gV)
	b5 = h
	b6 = i
	b7 = j
F:
	g = b7 + 1
	o = B
	k = b4
	l = cn
	K = b5
	L = b6
	goto d
ao:
	c = C
	N = 0
	goto f
ap:
	c = ab
	N = 2
	goto f
as:
	c = ab
	N = 1
	goto f
ar:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	f2 = base.B2i32(bc == 108)
	if bc == 108 {
		goto a8
	}
	cV = ab
a9:
	if bc == 108 {
		goto ba
	}
	cW = 1
bb:
	c = cV
	N = cW
	goto f
aq:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	f1 = base.B2i32(bb == 104)
	if bb == 104 {
		goto bc
	}
	cT = ab
bd:
	if bb == 104 {
		goto be
	}
	cU = -1
bf:
	c = cT
	N = cU
	goto f
bc:
	cT = C + 2
	goto bd
be:
	cU = -2
	goto bf
a8:
	cV = C + 2
	goto a9
ba:
	cW = 3
	goto bb
aR:
	O = 1
	goto aS
aW:
	if d == 0 {
		b4 = k
		cn = l
		b5 = e
		b6 = f
		b7 = c
		goto F
	}
	switch O + 2 {
	case 0:
		goto bg
	case 1:
		goto bh
	case 2, 3:
		goto bi
	default:
		b4 = k
		cn = l
		b5 = e
		b6 = f
		b7 = c
		goto F
	case 5:
		goto bj
	}
aV:
	cX = 1
	if cX < aa {
		goto bk
	}
	cY = cX
bl:
	ce = l
	av = cY
	goto C
aT:
	s = ac | 32
	goto aU
bk:
	cY = aa
	goto bl
bj:
	*(*int64)(unsafe.Add(a, uint32(d))) = l
	g = c + 1
	o = B
	K = e
	L = f
	goto d
bi:
	*(*uint32)(unsafe.Add(a, uint32(d))) = uint32(l)
	g = c + 1
	o = B
	K = e
	L = f
	goto d
bh:
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(l)
	g = c + 1
	o = B
	K = e
	L = f
	goto d
bg:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(l)
	g = c + 1
	o = B
	K = e
	L = f
	goto d
aX:
	g7 = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	cd = g7 + base.I64_extend_i32_s(cZ-c0)
	eQ = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if eQ == 0 {
		goto bm
	}
	if eQ <= cd {
		bf = cZ
		c1 = c0
		goto bn
	}
bm:
	be = Fn2448(m, l0)
	a = m.M
	if -1 < be {
		goto bo
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ga = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bf = f9
	c1 = ga
bn:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bf
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = cd + base.I64_extend_i32_s(c1-bf)
	c3 = -1
bp:
	bi = c3
	goto aY
bo:
	eR = cd + 1
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	eS = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if eS == 0 {
		bh = bg
		goto G
	}
	eT = eS - eR
	if base.I64_extend_i32_s(bg-ad) <= eT {
		bh = bg
		goto G
	}
	bh = ad + base.I32_wrap_i64(eT)
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bh
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = eR + base.I64_extend_i32_s(c2-ad)
	if uint32(c2) < uint32(ad) {
		goto bq
	}
	*(*uint8)(unsafe.Add(a, uint32(ad+-1))) = uint8(be)
bq:
	c3 = be
	goto bp
a0:
	ha = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	cf = ha + base.I64_extend_i32_s(c8-c9)
	eU = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if eU == 0 {
		goto br
	}
	if eU <= cf {
		bn = c8
		da = c9
		goto bs
	}
br:
	bm = Fn2448(m, l0)
	a = m.M
	if -1 < bm {
		goto bt
	}
	ge = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gf = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bn = ge
	da = gf
bs:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bn
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = cf + base.I64_extend_i32_s(da-bn)
	dc = -1
bu:
	if dc < 0 {
		E = n
		F = e
		G = f
		goto e
	}
	goto a1
bt:
	eV = cf + 1
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	eW = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if eW == 0 {
		bp = bo
		goto H
	}
	eX = eW - eV
	if base.I64_extend_i32_s(bo-ae) <= eX {
		bp = bo
		goto H
	}
	bp = ae + base.I32_wrap_i64(eX)
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bp
	db = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = eV + base.I64_extend_i32_s(db-ae)
	if uint32(db) < uint32(ae) {
		goto bv
	}
	*(*uint8)(unsafe.Add(a, uint32(ae+-1))) = uint8(bm)
bv:
	dc = bm
	goto bu
o:
	gq = base.B2i32(s != 99)
	if s != 99 {
		goto bw
	}
	P = av + 1
bx:
	if O != 1 {
		goto by
	}
	if n == 0 {
		dB = d
		goto bz
	}
	dA = P << 2
	bw = Fn1431(m, dA+16, 4)
	a = m.M
	if bw == 0 {
		goto bA
	}
	*(*int64)(unsafe.Add(a, uint32(bw)+8)) = base.I64_extend_i32_u(dA)<<5 | 4
	bx = bw + 16
bB:
	if bx == 0 {
		goto u
	}
	dB = bx
bz:
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = 0
	dC = 0
	z = dB
	by = P
bC:
	Q = dC
p:
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gs = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if bz == gs {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bz + 1
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	bE = gt
bE:
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(b+32+bE+1))))
	if gw == 0 {
		goto bF
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(bE)
	R = b + 28
	bF = b + 27
	dI = b + 304
	if dI != 0 {
		goto bG
	}
	ah = 34165888
bH:
	aD = *(*int32)(unsafe.Add(a, uint32(ah)))
	if bF != 0 {
		goto bI
	}
	if aD != 0 {
		goto k
	}
	D = 0
i:
	if D == -2 {
		goto p
	}
	if D == -1 {
		goto aj
	}
	if z == 0 {
		ai = Q
		goto bJ
	}
	gA = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(z+Q<<2))) = gA
	ai = Q + 1
bJ:
	if n == 0 {
		Q = ai
		goto p
	}
	if ai != by {
		Q = ai
		goto p
	}
	dV = 1
	dW = by<<(uint(dV)%32) | dV
	dX = Fn1433(m, z, dW<<2)
	a = m.M
	if dX != 0 {
		dC = ai
		z = dX
		by = dW
		goto bC
	}
	E = 1
	F = 0
	G = z
	goto e
I:
	q = dd
	bu = ds
J:
	switch bu {
	case 0:
		goto bK
	default:
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if az == 45 {
		goto bL
	}
	if az == 0 {
		E = n
		F = e
		G = f
		goto e
	}
	if az != 93 {
		aB = q
		aC = az
		goto l
	}
	af = q
	goto o
bM:
	ds = 1
	bt = aw ^ 1
	goto I
a3:
	Fn2453(m, b, l0, O, 0)
	a = m.M
	hd = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	gl = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gm = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if hd == 0-base.I64_extend_i32_s(gl-gm) {
		T = k
		an = n
		H = e
		I = f
		goto h
	}
	if d == 0 {
		h = e
		i = f
		j = c
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+8))
	p = *(*int64)(unsafe.Add(a, uint32(b)))
	switch O {
	case 0:
		goto bN
	case 1:
		goto bO
	case 2:
		goto bP
	default:
		h = e
		i = f
		j = c
		goto a
	}
j:
	ap = Fn2452(m, l0, ax, 0, -1)
	a = m.M
	hc = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	gj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gk = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if hc == 0-base.I64_extend_i32_s(gj-gk) {
		T = k
		an = n
		H = e
		I = f
		goto h
	}
	if s != 112 {
		goto K
	}
	if d == 0 {
		goto K
	}
	*(*uint32)(unsafe.Add(a, uint32(d))) = uint32(ap)
	h = e
	i = f
	j = c
	goto a
a6:
	ax = 0
	goto j
a5:
	ax = 10
	goto j
a7:
	ax = 8
	goto j
a4:
	switch s + -99 {
	case 0, 16:
		goto bQ
	default:
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	aw = base.B2i32(br == 94)
	base.MemoryFill(m, b+32, aw, int32(257))
	gi = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(gi)
	if br == 94 {
		goto bR
	}
	dd = c + 1
bS:
	if br == 94 {
		goto bT
	}
	de = 1
bU:
	df = int32(*(*uint8)(unsafe.Add(a, uint32(c+de))))
	if df == 45 {
		goto bV
	}
	if df == 93 {
		goto bW
	}
	goto bM
bQ:
	base.MemoryFill(m, b+32, int32(255), int32(257))
	gh = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(gh)
	if s != 115 {
		af = c
		goto o
	}
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(cq))) = bq
	*(*uint8)(unsafe.Add(a, uint32(cq)+4)) = uint8(bq)
	*(*uint8)(unsafe.Add(a, uint32(b)+65)) = uint8(bq)
	af = c
	goto o
bR:
	dd = c + 2
	goto bS
L:
	ds = 0
	bt = di
	goto I
bW:
	dh = aw ^ 1
	*(*uint8)(unsafe.Add(a, uint32(b)+126)) = uint8(dh)
	di = dh
	goto L
bV:
	dg = aw ^ 1
	*(*uint8)(unsafe.Add(a, uint32(b)+78)) = uint8(dg)
	di = dg
	goto L
bT:
	de = 2
	goto bU
K:
	if d == 0 {
		h = e
		i = f
		j = c
		goto a
	}
	switch O + 2 {
	case 0:
		goto bX
	case 1:
		goto bY
	case 2, 3:
		goto bZ
	default:
		h = e
		i = f
		j = c
		goto a
	case 5:
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = ap
	h = e
	i = f
	j = c
	goto a
bZ:
	*(*uint32)(unsafe.Add(a, uint32(d))) = uint32(ap)
	h = e
	i = f
	j = c
	goto a
bY:
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(ap)
	h = e
	i = f
	j = c
	goto a
bX:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ap)
	h = e
	i = f
	j = c
	goto a
bP:
	*(*int64)(unsafe.Add(a, uint32(d))) = p
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = J
	h = e
	i = f
	j = c
	goto a
bO:
	gp = m.G0
	y = gp - 32
	m.G0 = y
	A = J & 9223372036854775807
	if uint64(A+-4899634919602388992) <= uint64(A+-4323737117252386816) {
		goto b0
	}
	ci = int64(uint64(p)>>60) | A<<4
	e5 = p & 1152921504606846975
	if uint64(e5) <= 576460752303423488 {
		goto b1
	}
	w = ci + 4611686018427387905
b:
	m.G0 = y + 32
	*(*float64)(unsafe.Add(a, uint32(d))) = base.F64_reinterpret_i64(w | J&int64(-9223372036854775807-1))
	h = e
	i = f
	j = c
	goto a
bN:
	gn = m.G0
	x = gn - 32
	m.G0 = x
	v = J & 9223372036854775807
	if uint64(v+-4647433340469641216) <= uint64(v+-4575938696385134592) {
		goto b2
	}
	bs = base.I32_wrap_i64(int64(uint64(v) >> 25))
	cg = v & 33554431
	eY = 16777216
	if cg == eY {
		goto b3
	}
	dj = base.B2i32(uint64(eY) < uint64(cg))
b4:
	if dj == 0 {
		goto b5
	}
	t = bs + 1073741825
c:
	m.G0 = x + 32
	*(*float32)(unsafe.Add(a, uint32(d))) = base.F32_reinterpret_i32(t | base.I32_wrap_i64(int64(uint64(J)>>32))&-2147483648)
	h = e
	i = f
	j = c
	goto a
b2:
	eZ = 9223090561878065152
	if v == eZ {
		goto b6
	}
	dl = base.B2i32(uint64(eZ) < uint64(v))
b7:
	if dl != 0 {
		goto b8
	}
	if uint64(v) <= 4647433340469641215 {
		goto b9
	}
	t = 2139095040
	goto c
b5:
	dk = bs + 1073741824
	if p|(cg^16777216) != 0 {
		t = dk
		goto c
	}
	t = dk + bs&1
	goto c
b3:
	dj = base.B2i32(p != 0)
	goto b4
b8:
	t = base.I32_wrap_i64(int64(uint64(v)>>25))&4194303 | 2143289344
	goto c
b6:
	dl = base.B2i32(p != 0)
	goto b7
b9:
	dm = base.I32_wrap_i64(int64(uint64(v) >> 48))
	dn = 16257 - dm
	if !(uint32(dn) <= 112) {
		t = 0
		goto c
	}
	e0 = J&281474976710655 | 281474976710656
	Fn3885(m, x+16, p, e0, (dm+-1)&127)
	a = m.M
	Fn3884(m, x, p, e0, dn)
	a = m.M
	e1 = *(*int64)(unsafe.Add(a, uint32(x)+8))
	ay = base.I32_wrap_i64(int64(uint64(e1) >> 25))
	he = *(*int64)(unsafe.Add(a, uint32(x)))
	hf = *(*int64)(unsafe.Add(a, uint32(x)+16))
	hg = *(*int64)(unsafe.Add(a, uint32(x)+24))
	e2 = 0
	e3 = he | base.I64_extend_i32_u(base.B2i32(hf|hg != e2))
	ch = e1 & 33554431
	e4 = 16777216
	if ch == e4 {
		goto ca
	}
	do = base.B2i32(uint64(ch) < uint64(e4))
cb:
	if do == 0 {
		t = ay + 1
		goto c
	}
	if e3|(ch^16777216) != 0 {
		t = ay
		goto c
	}
	t = ay&1 + ay
	goto c
ca:
	do = base.B2i32(e3 == e2)
	goto cb
b0:
	e7 = 9223090561878065152
	if A == e7 {
		goto cc
	}
	dp = base.B2i32(uint64(e7) < uint64(A))
cd:
	if dp != 0 {
		goto ce
	}
	if uint64(A) <= 4899634919602388991 {
		goto cf
	}
	w = 9218868437227405312
	goto b
b1:
	e6 = ci + 4611686018427387904
	if e5 != 576460752303423488 {
		w = e6
		goto b
	}
	w = e6 + ci&1
	goto b
ce:
	w = (int64(uint64(p)>>60)|A<<4)&2251799813685247 | 9221120237041090560
	goto b
cc:
	dp = base.B2i32(p != 0)
	goto cd
cf:
	dq = base.I32_wrap_i64(int64(uint64(A) >> 48))
	dr = 15361 - dq
	if !(uint32(dr) <= 112) {
		w = 0
		goto b
	}
	e8 = J&281474976710655 | 281474976710656
	Fn3885(m, y+16, p, e8, (dq+-1)&127)
	a = m.M
	Fn3884(m, y, p, e8, dr)
	a = m.M
	e9 = *(*int64)(unsafe.Add(a, uint32(y)))
	hh = *(*int64)(unsafe.Add(a, uint32(y)+8))
	aM = int64(uint64(e9)>>60) | hh<<4
	hi = *(*int64)(unsafe.Add(a, uint32(y)+16))
	hj = *(*int64)(unsafe.Add(a, uint32(y)+24))
	fa = e9&1152921504606846975 | base.I64_extend_i32_u(base.B2i32(hi|hj != 0))
	if !(uint64(fa) < 576460752303423489) {
		w = aM + 1
		goto b
	}
	if fa != 576460752303423488 {
		w = aM
		goto b
	}
	w = aM&1 + aM
	goto b
bK:
	dt = 1
	q = q + dt
	bu = dt
	goto J
l:
	*(*uint8)(unsafe.Add(a, uint32(b+32+aC)+1)) = uint8(bt)
	q = aB
	bu = 0
	goto J
bL:
	du = 45
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if aA == 0 {
		aB = q
		aC = du
		goto l
	}
	if aA == 93 {
		aB = q
		aC = du
		goto l
	}
	dv = q + 1
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(q+-1))))
	if uint32(dw) < uint32(aA) {
		goto cg
	}
	dz = aA
ch:
	aB = dv
	aC = dz
	goto l
cg:
	bv = dw
ci:
	*(*uint8)(unsafe.Add(a, uint32(cp|1+bv))) = uint8(bt)
	dx = bv + 1
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(dv))))
	if uint32(dx) < uint32(dy) {
		bv = dx
		goto ci
	}
	dz = dy
	goto ch
bw:
	P = 31
	goto bx
m:
	el = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ho = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if ho < 0 {
		en = el
		goto cj
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = em
	en = em
cj:
	hp = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	gS = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	fr = hp + base.I64_extend_i32_s(en-gS)
	if fr == 0 {
		T = k
		an = n
		H = u
		I = r
		goto h
	}
	if gq|base.B2i32(fr == ao) == 0 {
		T = k
		an = n
		H = u
		I = r
		goto h
	}
	if n == 0 {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
ck:
	if s == 99 {
		h = u
		i = r
		j = af
		goto a
	}
	if r == 0 {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(r+am<<2))) = 0
cl:
	if u != 0 {
		goto cm
	}
	h = 0
	i = r
	j = af
	goto a
by:
	if n == 0 {
		goto cn
	}
	bJ = Fn1431(m, P+16, 4)
	a = m.M
	if bJ == 0 {
		goto co
	}
	*(*int64)(unsafe.Add(a, uint32(bJ)+8)) = base.I64_extend_i32_u(P)<<5 | 4
	bK = bJ + 16
cp:
	if bK == 0 {
		goto u
	}
	d1 = 0
	S = bK
	bL = P
cq:
	aG = d1
cr:
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gD = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if bM == gD {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bM + 1
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	bR = gE
ct:
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(b+32+bR+1))))
	if gH != 0 {
		goto cu
	}
	am = aG
	aJ = S
	u = S
	r = 0
	goto m
bA:
	gr = 0
	*(*int32)(unsafe.Add(a, _consts[89])) = 48
	bx = gr
	goto bB
bF:
	dY = 0
	dZ = b + 304
	if dZ != 0 {
		goto cv
	}
	d0 = 1
cw:
	if d0 != 0 {
		am = Q
		aJ = z
		u = dY
		r = z
		goto m
	}
	eo = dY
	goto v
bD:
	hk = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	dD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	cj = hk + base.I64_extend_i32_s(dD-dE)
	fb = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if fb == 0 {
		goto cx
	}
	if fb <= cj {
		bB = dD
		dF = dE
		goto cy
	}
cx:
	bA = Fn2448(m, l0)
	a = m.M
	if -1 < bA {
		goto cz
	}
	gu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gv = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bB = gu
	dF = gv
cy:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bB
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = cj + base.I64_extend_i32_s(dF-bB)
	dH = -1
cA:
	bE = dH
	goto bE
cz:
	fc = cj + 1
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	fd = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if fd == 0 {
		bD = bC
		goto M
	}
	fe = fd - fc
	if base.I64_extend_i32_s(bC-ag) <= fe {
		bD = bC
		goto M
	}
	bD = ag + base.I32_wrap_i64(fe)
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bD
	dG = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = fc + base.I64_extend_i32_s(dG-ag)
	if uint32(dG) < uint32(ag) {
		goto cB
	}
	*(*uint8)(unsafe.Add(a, uint32(ag+-1))) = uint8(bA)
cB:
	dH = bA
	goto cA
bG:
	ah = dI
	goto bH
N:
	*(*int32)(unsafe.Add(a, uint32(ah))) = dU
	D = -2
	goto i
O:
	D = dT
	goto i
k:
	gz = 0
	*(*int32)(unsafe.Add(a, _consts[89])) = 25
	*(*int32)(unsafe.Add(a, uint32(ah))) = gz
	dT = -1
	goto O
bI:
	if aD == 0 {
		goto cC
	}
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	dO = int32(uint32(dN) >> 3)
	if 7 < uint32(dO+-16|(aD>>26+dO)) {
		goto k
	}
	aE = 0
	dP = aD
	dQ = dN
	bI = b + 28
cD:
	aF = dQ&255 + -128 | dP<<6
	if aF < 0 {
		goto cE
	}
	dR = 0
	*(*int32)(unsafe.Add(a, uint32(ah))) = dR
	if R == dR {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aF
cF:
	D = 1 - aE
	goto i
cC:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	bH = base.I32_extend8_s(bG)
	if bH < 0 {
		goto cG
	}
	if R == 0 {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bG
cH:
	D = base.B2i32(bH != 0)
	goto i
cG:
	dJ = *(*int32)(unsafe.Add(a, _consts[90]))
	if dJ != 0 {
		dL = dJ
		goto cI
	}
	dK = 34165860
	*(*int32)(unsafe.Add(a, _consts[90])) = dK
	dL = dK
cI:
	gx = *(*int32)(unsafe.Add(a, uint32(dL)))
	if gx != 0 {
		goto cJ
	}
	if R == 0 {
		dT = 1
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bH & 57343
	D = 1
	goto i
cJ:
	dM = bG + -194
	if 50 < uint32(dM) {
		goto k
	}
	gy = *(*int32)(unsafe.Add(a, uint32(dM<<2)+uint32(_consts[91])))
	dU = gy
	goto N
cE:
	if aE == 0 {
		dU = aF
		goto N
	}
	dS = int32(*(*int8)(unsafe.Add(a, uint32(bI))))
	if dS < -64 {
		aE = aE + -1
		dP = aF
		dQ = dS
		bI = bI + 1
		goto cD
	}
	goto k
cv:
	gB = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d0 = base.B2i32(gB == 0)
	goto cw
cn:
	if d == 0 {
		goto P
	}
	aH = 0
cK:
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gI = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if bT == gI {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bT + 1
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	bY = gJ
cM:
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(b+32+bY+1))))
	if gM != 0 {
		goto cN
	}
	am = aH
	aJ = d
	u = d
	r = 0
	goto m
co:
	gC = 0
	*(*int32)(unsafe.Add(a, _consts[89])) = 48
	bK = gC
	goto cp
cO:
	E = 1
	F = S
	G = 0
	goto e
cP:
	d7 = 1
	d8 = bL<<(uint(d7)%32) | d7
	d9 = Fn1433(m, S, d8)
	a = m.M
	if d9 != 0 {
		d1 = bS
		S = d9
		bL = d8
		goto cq
	}
	goto cO
cs:
	hl = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ck = hl + base.I64_extend_i32_s(d2-d3)
	ff = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if ff == 0 {
		goto cQ
	}
	if ff <= ck {
		bO = d2
		d4 = d3
		goto cR
	}
cQ:
	bN = Fn2448(m, l0)
	a = m.M
	if -1 < bN {
		goto cS
	}
	gF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gG = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bO = gF
	d4 = gG
cR:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bO
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = ck + base.I64_extend_i32_s(d4-bO)
	d6 = -1
cT:
	bR = d6
	goto ct
cS:
	fg = ck + 1
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	fh = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if fh == 0 {
		bQ = bP
		goto Q
	}
	fi = fh - fg
	if base.I64_extend_i32_s(bP-aj) <= fi {
		bQ = bP
		goto Q
	}
	bQ = aj + base.I32_wrap_i64(fi)
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bQ
	d5 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = fg + base.I64_extend_i32_s(d5-aj)
	if uint32(d5) < uint32(aj) {
		goto cU
	}
	*(*uint8)(unsafe.Add(a, uint32(aj+-1))) = uint8(bN)
cU:
	d6 = bN
	goto cT
cu:
	*(*uint8)(unsafe.Add(a, uint32(S+aG))) = uint8(bR)
	bS = aG + 1
	if bL != bS {
		aG = bS
		goto cr
	}
	goto cP
P:
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gN = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if bZ == gN {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bZ + 1
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(bZ))))
	ek = gO
cW:
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(b+32+ek+1))))
	if gR != 0 {
		goto P
	}
	aI = 0
	am = aI
	aJ = aI
	u = aI
	r = aI
	goto m
cL:
	hm = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	ea = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	cl = hm + base.I64_extend_i32_s(ea-eb)
	fj = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if fj == 0 {
		goto cX
	}
	if fj <= cl {
		bV = ea
		ec = eb
		goto cY
	}
cX:
	bU = Fn2448(m, l0)
	a = m.M
	if -1 < bU {
		goto cZ
	}
	gK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gL = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bV = gK
	ec = gL
cY:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bV
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = cl + base.I64_extend_i32_s(ec-bV)
	ee = -1
c0:
	bY = ee
	goto cM
cZ:
	fk = cl + 1
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	fl = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if fl == 0 {
		bX = bW
		goto R
	}
	fm = fl - fk
	if base.I64_extend_i32_s(bW-ak) <= fm {
		bX = bW
		goto R
	}
	bX = ak + base.I32_wrap_i64(fm)
R:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bX
	ed = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = fk + base.I64_extend_i32_s(ed-ak)
	if uint32(ed) < uint32(ak) {
		goto c1
	}
	*(*uint8)(unsafe.Add(a, uint32(ak+-1))) = uint8(bU)
c1:
	ee = bU
	goto c0
cN:
	*(*uint8)(unsafe.Add(a, uint32(d+aH))) = uint8(bY)
	aH = aH + 1
	goto cK
cV:
	hn = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	ef = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	cm = hn + base.I64_extend_i32_s(ef-eg)
	fn = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if fn == 0 {
		goto c2
	}
	if fn <= cm {
		b1 = ef
		eh = eg
		goto c3
	}
c2:
	b0 = Fn2448(m, l0)
	a = m.M
	if -1 < b0 {
		goto c4
	}
	gP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gQ = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	b1 = gP
	eh = gQ
c3:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = b1
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = cm + base.I64_extend_i32_s(eh-b1)
	ej = -1
c5:
	ek = ej
	goto cW
c4:
	fo = cm + 1
	al = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	fp = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if fp == 0 {
		b3 = b2
		goto S
	}
	fq = fp - fo
	if base.I64_extend_i32_s(b2-al) <= fq {
		b3 = b2
		goto S
	}
	b3 = al + base.I32_wrap_i64(fq)
S:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = b3
	ei = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = fo + base.I64_extend_i32_s(ei-al)
	if uint32(ei) < uint32(al) {
		goto c6
	}
	*(*uint8)(unsafe.Add(a, uint32(al+-1))) = uint8(b0)
c6:
	ej = b0
	goto c5
cm:
	gT = 0
	*(*uint8)(unsafe.Add(a, uint32(u+am))) = uint8(gT)
	h = u
	i = r
	j = af
	goto a
ah:
	eq = k
	goto ai
s:
	goto ae
ad:
	eu = 16
	ev = 32 - base.I32_clz(int32(uint32(b8+65543)>>(uint(eu)%32))+-1)
	ew = ev & 65535 << 2
	gX = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(aK+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(ev)&65535)%64))<<(uint(eu)%32)+-4))) = gX
	*(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[92]))) = aK
	goto s
t:
	goto ag
af:
	eA = 16
	eB = 32 - base.I32_clz(int32(uint32(b9+65543)>>(uint(eA)%32))+-1)
	eC = eB & 65535 << 2
	gZ = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(aL+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(eB)&65535)%64))<<(uint(eA)%32)+-4))) = gZ
	*(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[92]))) = aL
	goto t
}
