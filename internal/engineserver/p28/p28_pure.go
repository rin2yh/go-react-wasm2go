package p28

import (
	base "github.com/rin2yh/goreact/internal/engineserver/base"
	_ "github.com/rin2yh/goreact/internal/engineserver/p27"
	"math"
	"unsafe"
)

func Fn67(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aO, b, O, P, aP, aQ, aR, Q, R, aS, aT, S, t, u, f, T int32
	var aU, aV, U, aW, V, aX, W, X, Y, h, d, v, w, aY, aZ, a0 int32
	var i, a1, Z, a2, a3, a4, aa, a5, ab, ac, x, j, a6, a7, a8, a9 int32
	var k, ba, bb, l, ad, ae, af, ag, bc, ah, ai, y, n, bd, be, bf int32
	var bg, o, bh, bi, p, aj, ak, al, q, bj, am, bk, bl, e, bm, g int32
	var z, an, A, bn, bo, bp, B, C, D, bq, br, ao, ap, bs, bt, aq int32
	var bu, ar, as, bv, bw, bx, by, bz, bA, E, F, G, bB, bC, bD, at int32
	var bE, bF, bG, au, av, H, aw, ax, bH, I, bI, bJ, bK int32
	var c, bL, bM, J, K, r, ay, bN, bO, az, aA, bP, bQ, bR, bS, bT int64
	var bU, bV, aB, aC, bW, aD, bX, bY, bZ, aE, b0, b1, b2, b3, aF, s int64
	var b4, b5, b6, b7, b8, aG, b9, ca, cb, cc, cd, ce, cf, aH, aI, cg int64
	var ch, ci int64
	var L, aJ, aK, aL, N, aM, cj, ck, aN, cl, cm, cn float64
	_, _, _, _, _ = aR, aT, aU, bB, bJ
	aO = m.G0
	b = aO - 2672
	m.G0 = b
	O = -1
	P = 0
l:
	if O == 1 {
		Y = P
		goto e
	}
	if 33030144 <= uint32(b+608) {
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aP-(b+608)) < 131073 {
		goto f
	}
	Fn390(m, b+608)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
f:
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
	aR = 0
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	R = Q + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = R
	aS = *(*int32)(unsafe.Add(a, _consts[2]))
	if Q < aS {
		V = R
		goto g
	}
	aT = 0
	S = *(*int32)(unsafe.Add(a, _consts[1]))
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	if S <= t {
		T = t
		goto m
	}
	u = t
n:
	if u != 0 {
		goto o
	}
	f = 8
p:
	if f < S {
		u = f
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = f
	T = f
m:
	aU = 0
	aV = *(*int32)(unsafe.Add(a, _consts[3]))
	U = Fn386(m, aV, T*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[3])) = U
	if U != 0 {
		goto q
	}
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bJ = 0
	bK = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = bK + -1
	m.G0 = b + 2672
	return
s:
	ch = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ci
	goto h
a:
	bG = int32(m.ExcTag)
	cg = int64(m.ExcVals[0])
	m.ExcPending = 0
	if bG == 0 {
		goto t
	}
	m.ExcPending = 1
u:
	return
e:
	if Y != 0 {
		goto v
	}
	h = *(*int32)(unsafe.Add(a, _consts[4]))
	d = h + l1
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	L = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = base.I64_extend_i32_u(v) & 255
	if 1 < uint32((v+-1)&255) {
		goto w
	}
	aJ = float64(0)
	if base.F64_gt(L, aJ)|base.F64_lt(L, aJ) != 1 {
		goto b
	}
i:
	aG = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aG
	cm = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aG
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b9
	Fn1867(m, b+576, b+40, 66616, 1063128)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bA == 0 {
		goto s
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cd
	E = b + 24
	F = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if F < 6 {
		goto j
	}
	if F&2147483519 == 67 {
		goto j
	}
	cn = *(*float64)(unsafe.Add(a, uint32(E)))
	if base.B2i32(F != 7)|base.B2i32(base.I32_trunc_sat_f64_u(cn) != 0) != 0 {
		G = E
		goto x
	}
j:
	G = b + 8
x:
	ce = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cf
	goto h
g:
	aX = *(*int32)(unsafe.Add(a, _consts[3]))
	W = aX + V*164 + -164
	X = b + 316
	if X == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(W))) = X
	Y = 0
	goto e
q:
	aW = *(*int32)(unsafe.Add(a, _consts[1]))
	V = aW
	goto g
o:
	f = u << 1
	goto p
y:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	bB = 0
	bC = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = bC + -1
	aH = *(*int64)(unsafe.Add(a, _consts[5]))
	aI = *(*int64)(unsafe.Add(a, _consts[6]))
	bD = *(*int32)(unsafe.Add(a, _consts[4]))
	at = bD + l1
	*(*int64)(unsafe.Add(a, uint32(at)+8)) = 0
	bE = 1
	*(*uint8)(unsafe.Add(a, uint32(at)+16)) = uint8(bE)
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aI
	Fn1756(m, b+296)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto r
b:
	K = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 37
	aM = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(l1)
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = aM
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	Z = h + a1
	ay = int64(*(*uint8)(unsafe.Add(a, uint32(Z)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ay
	cj = *(*float64)(unsafe.Add(a, uint32(Z)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ay
	bN = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = r
	bO = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = K
	Fn1159(m, b+528, b+264, b+248, b+232)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	az = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = az
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aA
	bP = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = az
	Fn1160(m, b+512, b+216, b+200)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bU
	Fn1160(m, b+496, b+184, b+168)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	aa = b + 384
	a5 = 2
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(ab<<1)+uint32(_consts[8]))))
	x = ab * 12
	j = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[9])))
	a6 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[10])))
	if uint32(a6) <= uint32(j) {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[9]))) = j + ac
	a7 = *(*int32)(unsafe.Add(a, _consts[11]))
	a8 = 7
	*(*uint8)(unsafe.Add(a, uint32(a7+int32(uint32(j)>>4)))) = uint8(a8)
	k = j
A:
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aa))) = base.F64_convert_i32_u(k)
	ba = 0
	bb = *(*int32)(unsafe.Add(a, _consts[4]))
	l = bb + k
	*(*uint16)(unsafe.Add(a, uint32(l)+2)) = uint16(a5)
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(ba)
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = 65536
	ad = k + 16
	ae = 2147483647
	if uint32(ad) < uint32(ae) {
		goto B
	}
	af = ae
C:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = af
	bV = *(*int64)(unsafe.Add(a, uint32(b)+392))
	ck = *(*float64)(unsafe.Add(a, uint32(b)+384))
	ag = b + 480
	bc = 2
	ah = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(ah<<1)+uint32(_consts[8]))))
	y = ah * 12
	n = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[9])))
	bd = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[10])))
	if uint32(bd) <= uint32(n) {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[9]))) = n + ai
	be = *(*int32)(unsafe.Add(a, _consts[11]))
	bf = 7
	*(*uint8)(unsafe.Add(a, uint32(be+int32(uint32(n)>>4)))) = uint8(bf)
	o = n
E:
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(ag))) = base.F64_convert_i32_u(o)
	bh = 0
	bi = *(*int32)(unsafe.Add(a, _consts[4]))
	p = bi + o
	*(*uint16)(unsafe.Add(a, uint32(p)+2)) = uint16(bc)
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(bh)
	*(*int64)(unsafe.Add(a, uint32(p)+4)) = 65536
	aj = o + 16
	ak = 2147483647
	if uint32(aj) < uint32(ak) {
		goto F
	}
	al = ak
G:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = al
	aN = *(*float64)(unsafe.Add(a, uint32(b)+480))
	q = h + base.I32_trunc_sat_f64_u(aN)
	*(*uint8)(unsafe.Add(a, uint32(q)+16)) = uint8(bV)
	*(*float64)(unsafe.Add(a, uint32(q)+24)) = ck
	bj = 1
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(bj)
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[12])))
	if am != 0 {
		goto H
	}
	bk = 0
	bl = m.G0
	e = bl - 32
	m.G0 = e
	bm = *(*int32)(unsafe.Add(a, _consts[4]))
	g = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[13])))
	z = Fn1828(m, g, g)
	a = m.M
	an = g << 3
	if an == bk {
		goto I
	}
	A = *(*int32)(unsafe.Add(a, _consts[4]))
	bn = *(*int32)(unsafe.Add(a, uint32(A+z)+4))
	base.MemoryCopy(m, A+bn, A+66752, an)
I:
	if g < 1 {
		goto J
	}
	bo = 0
	bp = *(*int32)(unsafe.Add(a, _consts[4]))
	B = 66752
	C = bo
	D = bp
K:
	aB = *(*int64)(unsafe.Add(a, uint32(D+B)))
	if aB&-8796093022208 != -1618481116086272 {
		ao = D
		goto L
	}
	bq = Fn1837(m, base.I32_wrap_i64(aB))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = base.F64_convert_i32_u(bq)
	aC = 72
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aC
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aC
	bW = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = bW
	Fn1834(m, z, C, e)
	a = m.M
	br = *(*int32)(unsafe.Add(a, _consts[4]))
	ao = br
L:
	ap = C + 1
	if g != ap {
		B = B + 8
		C = ap
		D = ao
		goto K
	}
J:
	m.G0 = e + 32
	aD = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aD
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(z)
	bX = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aD
	Fn721(m, b+352, b+152, 1052184, b+136)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
M:
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = aN
	aE = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(aE)
	if uint32(base.I32_wrap_i64(aE)) < 3 {
		goto c
	}
	bt = 0
	aq = *(*int32)(unsafe.Add(a, _consts[14]))
	if aq == bt {
		goto c
	}
	if uint32(l1) < uint32(aq) {
		goto N
	}
	bu = *(*int32)(unsafe.Add(a, _consts[15]))
	ar = int32(uint32(l1) >> 5)
	as = bu + ar&134217472 + ar&224
	b0 = *(*int64)(unsafe.Add(a, uint32(as)))
	b1 = *(*int64)(unsafe.Add(a, uint32(as)+16))
	if b0&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(b1^-1) == 0 {
		goto c
	}
N:
	bv = *(*int32)(unsafe.Add(a, _consts[16]))
	bw = 1
	*(*uint8)(unsafe.Add(a, uint32(bv+int32(uint32(l1)>>9)))) = uint8(bw)
c:
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b3
	Fn1867(m, b+464, b+120, 66616, 1052256)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	aF = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aF
	cl = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = cl
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = s
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = s
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aF
	Fn1166(m, b+336, b+104, b+88, b+72, b+56)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto i
w:
	if v&255 == 0 {
		goto b
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bM
	w = b + 280
	J = *(*int64)(unsafe.Add(a, uint32(w)+8))
	if J != 1 {
		goto O
	}
	aK = *(*float64)(unsafe.Add(a, uint32(w)))
	aL = float64(0)
	i = base.F64_gt(aK, aL) | base.F64_lt(aK, aL)
d:
	if i != 0 {
		goto i
	}
	goto b
O:
	N = *(*float64)(unsafe.Add(a, uint32(w)))
	if J&-129 == 67 {
		aY = 0
		aZ = *(*int32)(unsafe.Add(a, _consts[4]))
		a0 = *(*int32)(unsafe.Add(a, uint32(aZ+base.I32_trunc_sat_f64_u(N))))
		i = base.B2i32(a0 != aY)
		goto d
	}
	if J == 4 {
		i = base.F64_ne(N, float64(0))
		goto d
	}
	i = base.B2i32(base.I32_trunc_sat_f64_u(N) != 0)
	goto d
z:
	a9 = Fn1760(m, ac, 7)
	a = m.M
	k = a9
	goto A
B:
	af = ad
	goto C
D:
	bg = Fn1760(m, ai, 7)
	a = m.M
	o = bg
	goto E
F:
	al = aj
	goto G
H:
	*(*uint16)(unsafe.Add(a, uint32(q)+6)) = uint16(am)
	goto M
t:
	au = int32(cg)
	m.G0 = b
	av = *(*int32)(unsafe.Add(a, uint32(au+4)))
	H = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = b + 316
	ax = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if ax == 0 {
		goto k
	}
	if aw == 0 {
		goto k
	}
	bH = *(*int32)(unsafe.Add(a, uint32(H)))
	if bH == aw {
		goto P
	}
	I = 0
Q:
	if I != 0 {
		goto R
	}
	Fn22(m, H, av)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	O = I
	P = av
	goto l
k:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	I = ax
	goto Q
}
func Fn77(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var am, b, an, ao, g, u, h, ap, aq, ar, H, as, at, au, av, aw int32
	var I, ax, i, ay, J, K, n, L, az, aA, v, aB, aC, aD, o, N int32
	var aE, O, P, w, p, aF, aG, aH, aI, q, aJ, aK, r, Q, R, S int32
	var c, aL, T, aM, aN, d, aO, k, x, U, y, aP, aQ, aR, z, A int32
	var B, aS, aT, V, W, aU, aV, C, D, E int32
	var s, X, l, aW, Y, Z, aX, f, aY, F, aa, aZ, a0, e, ab, a1 int64
	var a2, a3, a4, ac, a5, a6, ad, a7, a8, ae, af, a9, ba, bb, bc, bd int64
	var be, bf, ag, ah, bg, ai, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq int64
	var br int64
	var aj, bs, bt, bu, ak, bv, j, bw, G, al, bx, by, t, bz, bA, bB float64
	var bC, bD float64
	am = m.G0
	b = am - 2384
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(an-(b+320)) < 131073 {
		goto h
	}
	Fn390(m, b+320)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
h:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = s
	aj = float64(0)
	X = 7
	g = *(*int32)(unsafe.Add(a, _consts[4]))
	bs = *(*float64)(unsafe.Add(a, uint32(l7)))
	u = base.I32_trunc_sat_f64_u(bs)
	h = g + u
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	if 4 <= uint32(ap) {
		goto l
	}
	e = X
	j = float64(0)
c:
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = j
	i = g + l1
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(i)+32)))
	bw = *(*float64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e
	J = 7
	if e == 0 {
		t = aj
		o = J
		goto e
	}
	K = base.I32_trunc_sat_f64_u(j)
	if e != 7 {
		goto m
	}
	if K == 0 {
		t = aj
		o = J
		goto e
	}
m:
	G = *(*float64)(unsafe.Add(a, uint32(i)+40))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(i)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = base.I64_extend_i32_u(n)
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = G
	al = *(*float64)(unsafe.Add(a, uint32(b)+304))
	ab = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if ab != 1 {
		goto n
	}
	if n != 1 {
		goto b
	}
	if base.F64_ne(al, G) != 0 {
		goto b
	}
i:
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(l1)
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(i)+48)))
	bx = *(*float64)(unsafe.Add(a, uint32(i)+40))
	t = bx
	o = aA
e:
	bb = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bc
	bz = *(*float64)(unsafe.Add(a, uint32(l6)))
	bd = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	be = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	bA = *(*float64)(unsafe.Add(a, uint32(l4)))
	N = b + 272
	aE = 5
	O = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(O<<1)+uint32(_consts[8]))))
	w = O * 12
	p = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[9])))
	aF = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[10])))
	if uint32(aF) <= uint32(p) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[9]))) = p + P
	aG = *(*int32)(unsafe.Add(a, _consts[11]))
	aH = 7
	*(*uint8)(unsafe.Add(a, uint32(aG+int32(uint32(p)>>4)))) = uint8(aH)
	q = p
p:
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(N))) = base.F64_convert_i32_u(q)
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, _consts[4]))
	r = aK + q
	*(*uint16)(unsafe.Add(a, uint32(r)+2)) = uint16(aE)
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(aJ)
	*(*int64)(unsafe.Add(a, uint32(r)+4)) = 65536
	Q = q + 16
	R = 2147483647
	if uint32(Q) < uint32(R) {
		goto q
	}
	S = R
r:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = S
	bB = *(*float64)(unsafe.Add(a, uint32(b)+272))
	c = g + base.I32_trunc_sat_f64_u(bB)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = t
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(ay)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = bw
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = bA
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(be)
	bC = *(*float64)(unsafe.Add(a, uint32(b)+288))
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = bC
	bf = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(bf)
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(bd)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = bz
	aL = 5
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(aL)
	T = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[18])))
	if T != 0 {
		goto s
	}
	aM = 0
	aN = m.G0
	d = aN - 32
	m.G0 = d
	aO = *(*int32)(unsafe.Add(a, _consts[4]))
	k = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[19])))
	x = Fn1828(m, k, k)
	a = m.M
	U = k << 3
	if U == aM {
		goto t
	}
	y = *(*int32)(unsafe.Add(a, _consts[4]))
	aP = *(*int32)(unsafe.Add(a, uint32(y+x)+4))
	base.MemoryCopy(m, y+aP, y+71096, U)
t:
	if k < 1 {
		goto u
	}
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[4]))
	z = 71096
	A = aQ
	B = aR
v:
	ag = *(*int64)(unsafe.Add(a, uint32(B+z)))
	if ag&-8796093022208 != -1618481116086272 {
		V = B
		goto w
	}
	aS = Fn1837(m, base.I32_wrap_i64(ag))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = base.F64_convert_i32_u(aS)
	ah = 72
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ah
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ah
	bg = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = bg
	Fn1834(m, x, A, d)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, _consts[4]))
	V = aT
w:
	W = A + 1
	if k != W {
		z = z + 8
		A = W
		B = V
		goto v
	}
u:
	m.G0 = d + 32
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(x)
	ai = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ai
	bh = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bj
	Fn721(m, b+2368, b+48, 1054272, b+32)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
x:
	aV = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aV == 0 {
		goto y
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bn
	C = b + 16
	D = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if D < 6 {
		goto j
	}
	if D&2147483519 == 67 {
		goto j
	}
	bD = *(*float64)(unsafe.Add(a, uint32(C)))
	if base.B2i32(D != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bD) != 0) != 0 {
		E = C
		goto z
	}
j:
	E = b
z:
	bo = *(*int64)(unsafe.Add(a, uint32(E)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bp
A:
	m.G0 = b + 2384
	return
a:
	return
l:
	aq = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(aq) < 4 {
		goto k
	}
	ar = *(*int32)(unsafe.Add(a, uint32(h)+4))
	l = *(*int64)(unsafe.Add(a, uint32(g+ar)+24))
	if l == 0 {
		goto k
	}
	if uint64(l) <= 18444492273895866367 {
		goto f
	}
	if l&4398046511104 == 0 {
		goto B
	}
	H = b + 2368
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(H))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
	aW = int64(*(*uint32)(unsafe.Add(a, uint32(b)+2376)))
	Y = aW
C:
	if Y != 0 {
		goto f
	}
k:
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(u)
	Z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Z
	aX = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aX
	Fn1040(m, b+2368, b+176, 3)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+2376))
	if at != 0 {
		goto f
	}
	bt = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	if base.I32_trunc_sat_f64_u(bt) == 0 {
		e = X
		j = float64(0)
		goto c
	}
f:
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(au) < 4 {
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(av) < 4 {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(h)+4))
	f = *(*int64)(unsafe.Add(a, uint32(g+aw)+24))
	if f == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(f) {
		goto D
	}
	e = 1
	j = base.F64_reinterpret_i64(f)
	goto c
B:
	Y = int64(uint64(l)>>43) & 255
	goto C
d:
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(u)
	aa = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aa
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aZ
	Fn1040(m, b+2368, b+160, 3)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	bv = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	e = a0
	j = bv
	goto c
D:
	if f&4398046511104 == 0 {
		goto E
	}
	I = b + 2368
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(I))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
	aY = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	bu = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	F = aY
	ak = bu
F:
	if base.I32_wrap_i64(F) != 0 {
		e = F
		j = ak
		goto c
	}
	goto d
E:
	F = int64(uint64(f)>>43) & 255
	ak = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto F
b:
	v = base.I32_wrap_i64(e)
	if v < 6 {
		goto g
	}
	if base.B2i32(v == 7)&base.B2i32(K == 0) != 0 {
		goto g
	}
	if v|128 == 195 {
		goto g
	}
	ac = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ac
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a6
	ad = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ac
	Fn795(m, b+288, b+112, b+96)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
G:
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ae
	af = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = af
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ba
	Fn740(m, b+2368, b+80, b+64)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2376)))
	by = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	t = by
	o = aD
	goto e
n:
	L = base.I32_wrap_i64(ab)
	if L&-129 != 67 {
		goto H
	}
	if n&127 == 67 {
		goto I
	}
H:
	if L != n {
		goto b
	}
	if base.I32_trunc_sat_f64_u(al) == base.I32_trunc_sat_f64_u(G) {
		goto i
	}
	goto b
I:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a4
	az = Fn1850(m, b+144, b+128)
	a = m.M
	if az == 0 {
		goto b
	}
	goto i
g:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a8
	goto G
o:
	aI = Fn1760(m, P, 7)
	a = m.M
	q = aI
	goto p
q:
	S = Q
	goto r
s:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(T)
	goto x
y:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0))) = br
	goto A
}
func Fn113(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aF, b, aG, aH, P, g, aI, aJ, Q, aK, R, S, x, h, aL, aM int32
	var aN, aO, i, aP, aQ, j, T, U, V, aR, k, l, y, aS, aT, aU int32
	var n, z, aV, aW, aX, o, aY, A, aZ, a0, a1, p, W, a2, X, Y int32
	var B, q, a3, a4, a5, a6, r, a7, a8, s, Z, aa, ab, e, ac, ad int32
	var a9, ba, d, bb, f, C, ae, D, bc, bd, be, E, F, G, bf, bg int32
	var af, ag, bh, bi, bj int32
	var c, H, bk, t, ah, bl, bm, bn, u, bo, bp, bq, br, bs, bt, ai int64
	var bu, aj, bv, bw, I, ak, bx, by, J, bz, bA, al, bB, bC, K, bD int64
	var am, an, bE, ao, bF, bG, bH, v, ap, aq, bI, bJ, bK, bL, bM, bN int64
	var bO, bP, bQ, bR, bS, w, bT, bU, bV, bW, bX int64
	var ar, bY, bZ, b0, b1, as, b2, at, au, av, aw, L, ax, ay, az, aA float64
	var N, aB, aC, aD, aE, O, b3, b4 float64
	aF = m.G0
	b = aF - 2576
	m.G0 = b
	if 33030144 <= uint32(b+528) {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aG-(b+528)) < 131073 {
		goto g
	}
	Fn390(m, b+528)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
g:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	ar = *(*float64)(unsafe.Add(a, uint32(l2)))
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if H == c {
		goto h
	}
	if H != 7 {
		goto k
	}
	if base.I32_trunc_sat_f64_u(ar) == 0 {
		goto h
	}
k:
	P = *(*int32)(unsafe.Add(a, _consts[4]))
	g = P + l1
	bY = *(*float64)(unsafe.Add(a, uint32(g)+72))
	bk = int64(*(*uint8)(unsafe.Add(a, uint32(g)+80)))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 37
	bZ = *(*float64)(unsafe.Add(a, uint32(g)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = bZ
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bk
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = bY
	ah = int64(*(*uint8)(unsafe.Add(a, uint32(g)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ah
	bl = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bn
	Fn1159(m, b+464, b+320, b+304, b+288)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = u
	bo = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = br
	Fn1159(m, b+416, b+272, b+256, b+240)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+424))
	b0 = *(*float64)(unsafe.Add(a, uint32(b)+416))
	k = P
	as = b0
	ai = bs
l:
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = ai
	*(*float64)(unsafe.Add(a, uint32(l4))) = as
	l = k + l1
	bu = int64(*(*uint8)(unsafe.Add(a, uint32(l)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bu
	b2 = *(*float64)(unsafe.Add(a, uint32(l)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = b2
	aj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(aj+-1) {
		goto m
	}
	at = *(*float64)(unsafe.Add(a, uint32(l3)))
	au = float64(0)
	if base.F64_gt(at, au)|base.F64_lt(at, au) != 1 {
		goto c
	}
a:
	bD = int64(*(*uint8)(unsafe.Add(a, uint32(l)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bD
	b3 = *(*float64)(unsafe.Add(a, uint32(l)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = b3
	W = b + 448
	a2 = 2
	X = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(X<<1)+uint32(_consts[8]))))
	B = X * 12
	q = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[9])))
	a3 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[10])))
	if uint32(a3) <= uint32(q) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[9]))) = q + Y
	a4 = *(*int32)(unsafe.Add(a, _consts[11]))
	a5 = 7
	*(*uint8)(unsafe.Add(a, uint32(a4+int32(uint32(q)>>4)))) = uint8(a5)
	r = q
o:
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(W))) = base.F64_convert_i32_u(r)
	a7 = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[4]))
	s = a8 + r
	*(*uint16)(unsafe.Add(a, uint32(s)+2)) = uint16(a2)
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(a7)
	*(*int64)(unsafe.Add(a, uint32(s)+4)) = 65536
	Z = r + 16
	aa = 2147483647
	if uint32(Z) < uint32(aa) {
		goto p
	}
	ab = aa
q:
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = ab
	b4 = *(*float64)(unsafe.Add(a, uint32(b)+448))
	e = k + base.I32_trunc_sat_f64_u(b4)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(H)
	ac = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(ac)
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 4607182418800017408
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = ar
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(ac)
	ad = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[20])))
	if ad != 0 {
		goto r
	}
	a9 = 0
	ba = m.G0
	d = ba - 32
	m.G0 = d
	bb = *(*int32)(unsafe.Add(a, _consts[4]))
	f = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[21])))
	C = Fn1828(m, f, f)
	a = m.M
	ae = f << 3
	if ae == a9 {
		goto s
	}
	D = *(*int32)(unsafe.Add(a, _consts[4]))
	bc = *(*int32)(unsafe.Add(a, uint32(D+C)+4))
	base.MemoryCopy(m, D+bc, D+100296, ae)
s:
	if f < 1 {
		goto t
	}
	bd = 0
	be = *(*int32)(unsafe.Add(a, _consts[4]))
	E = 100296
	F = bd
	G = be
u:
	am = *(*int64)(unsafe.Add(a, uint32(G+E)))
	if am&-8796093022208 != -1618481116086272 {
		af = G
		goto v
	}
	bf = Fn1837(m, base.I32_wrap_i64(am))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = base.F64_convert_i32_u(bf)
	an = 72
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = an
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = an
	bE = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = bE
	Fn1834(m, C, F, d)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, _consts[4]))
	af = bg
v:
	ag = F + 1
	if f != ag {
		E = E + 8
		F = ag
		G = af
		goto u
	}
t:
	m.G0 = d + 32
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(C)
	ao = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ao
	bF = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bH
	Fn721(m, b+416, b+160, 1062624, b+144)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto b
	}
w:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = v
	ap = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ap
	aq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aq
	bI = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = v
	bK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	bL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bK
	bM = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bN
	Fn1696(m, b+416, b+128, b+112, b+96, b+80, b+64)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bP
x:
	bS = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bS
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = w
	bT = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	bU = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bX
	Fn1166(m, l0, b+48, b+32, b+16, b)
	a = m.M
	bj = m.ExcPending
	if bj == 0 {
		m.G0 = b + 2576
		return
	}
b:
	return
h:
	Q = b + 480
	aK = 2
	R = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	S = int32(*(*uint16)(unsafe.Add(a, uint32(R<<1)+uint32(_consts[8]))))
	x = R * 12
	h = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[9])))
	aL = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[10])))
	if uint32(aL) <= uint32(h) {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[9]))) = h + S
	aM = *(*int32)(unsafe.Add(a, _consts[11]))
	aN = 7
	*(*uint8)(unsafe.Add(a, uint32(aM+int32(uint32(h)>>4)))) = uint8(aN)
	i = h
z:
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(Q))) = base.F64_convert_i32_u(i)
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[4]))
	j = aQ + i
	*(*uint16)(unsafe.Add(a, uint32(j)+2)) = uint16(aK)
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(aP)
	*(*int64)(unsafe.Add(a, uint32(j)+4)) = 65536
	T = i + 16
	U = 2147483647
	if uint32(T) < uint32(U) {
		goto A
	}
	V = U
B:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = V
	bt = *(*int64)(unsafe.Add(a, uint32(b)+488))
	b1 = *(*float64)(unsafe.Add(a, uint32(b)+480))
	aR = *(*int32)(unsafe.Add(a, _consts[4]))
	k = aR
	as = b1
	ai = bt
	goto l
y:
	aO = Fn1760(m, S, 7)
	a = m.M
	i = aO
	goto z
A:
	V = T
	goto B
i:
	bQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bR
	goto x
c:
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(ak+-1) {
		goto C
	}
	ax = *(*float64)(unsafe.Add(a, uint32(l2)))
	ay = float64(0)
	if base.F64_gt(ax, ay)|base.F64_lt(ax, ay) == 1 {
		goto j
	}
	goto a
m:
	if aj == 0 {
		goto c
	}
	bv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bw
	y = b + 224
	I = *(*int64)(unsafe.Add(a, uint32(y)+8))
	if I != 1 {
		goto D
	}
	av = *(*float64)(unsafe.Add(a, uint32(y)))
	aw = float64(0)
	n = base.F64_gt(av, aw) | base.F64_lt(av, aw)
d:
	if n != 0 {
		goto a
	}
	goto c
D:
	L = *(*float64)(unsafe.Add(a, uint32(y)))
	if I&-129 == 67 {
		aS = 0
		aT = *(*int32)(unsafe.Add(a, _consts[4]))
		aU = *(*int32)(unsafe.Add(a, uint32(aT+base.I32_trunc_sat_f64_u(L))))
		n = base.B2i32(aU != aS)
		goto d
	}
	if I == 4 {
		n = base.F64_ne(L, float64(0))
		goto d
	}
	n = base.B2i32(base.I32_trunc_sat_f64_u(L) != 0)
	goto d
j:
	bz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bA
	Fn1867(m, b+496, b+192, 100264, 1251840)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if 1 < uint64(al+-1) {
		goto E
	}
	aB = *(*float64)(unsafe.Add(a, uint32(b)+496))
	aC = float64(0)
	if base.F64_gt(aB, aC)|base.F64_lt(aB, aC) != 1 {
		goto a
	}
	goto i
C:
	if ak == 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = by
	z = b + 208
	J = *(*int64)(unsafe.Add(a, uint32(z)+8))
	if J != 1 {
		goto F
	}
	az = *(*float64)(unsafe.Add(a, uint32(z)))
	aA = float64(0)
	o = base.F64_gt(az, aA) | base.F64_lt(az, aA)
e:
	if o == 0 {
		goto a
	}
	goto j
F:
	N = *(*float64)(unsafe.Add(a, uint32(z)))
	if J&-129 == 67 {
		aV = 0
		aW = *(*int32)(unsafe.Add(a, _consts[4]))
		aX = *(*int32)(unsafe.Add(a, uint32(aW+base.I32_trunc_sat_f64_u(N))))
		o = base.B2i32(aX != aV)
		goto e
	}
	if J == 4 {
		o = base.F64_ne(N, float64(0))
		goto e
	}
	o = base.B2i32(base.I32_trunc_sat_f64_u(N) != 0)
	goto e
E:
	if al == 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bC
	A = b + 176
	K = *(*int64)(unsafe.Add(a, uint32(A)+8))
	if K != 1 {
		goto G
	}
	aD = *(*float64)(unsafe.Add(a, uint32(A)))
	aE = float64(0)
	p = base.F64_gt(aD, aE) | base.F64_lt(aD, aE)
f:
	if p != 0 {
		goto i
	}
	goto a
G:
	O = *(*float64)(unsafe.Add(a, uint32(A)))
	if K&-129 == 67 {
		aZ = 0
		a0 = *(*int32)(unsafe.Add(a, _consts[4]))
		a1 = *(*int32)(unsafe.Add(a, uint32(a0+base.I32_trunc_sat_f64_u(O))))
		p = base.B2i32(a1 != aZ)
		goto f
	}
	if K == 4 {
		p = base.F64_ne(O, float64(0))
		goto f
	}
	p = base.B2i32(base.I32_trunc_sat_f64_u(O) != 0)
	goto f
n:
	a6 = Fn1760(m, Y, 7)
	a = m.M
	r = a6
	goto o
p:
	ab = Z
	goto q
r:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(ad)
	goto w
}
func Fn143(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aK, b, aL, aM, t, aN, aO, aP, j, aQ, aR, u, J, K, v, k int32
	var aS, aT, aU, aV, g, aW, L, l, N, aX, h, w, aY, c, O, aZ int32
	var P, x, a0, a1, a2, a3, a4, a5, y, a6, a7, a8, n, a9, o, Q int32
	var R, S, ba, bb, T, bc, U, V, bd, be, bf, W, bg, X, Y, z int32
	var p, bh, bi, bj, bk, q, bl, bm, r, Z, aa, ab, s, bn, bo, ac int32
	var bp, bq, d, br, i, A, ad, B, bs, bt, bu, C, D, E, bv, bw int32
	var ae, af, bx, by, bz, bA int32
	var f, ag, bB, bC, F, bD, bE, ah, bF, bG, bH, bI, bJ, ai, e, aj int64
	var ak, al, am, bK, bL, G, bM, bN, an, bO, bP, bQ, bR, bS, ao, ap int64
	var bT, bU, bV, bW, bX, bY, bZ, b0, aq, ar, b1, b2, b3, b4, b5, b6 int64
	var b7, b8, b9, ca, cb, cc, cd, ce, as, at, cf, au, cg, ch, ci, av int64
	var aw, cj, ck, cl, cm, cn, co int64
	var ax, ay, az, aA, H, aB, cp, cq, aC, aD, aE, aF, I, cr, aG, aH float64
	var aI, aJ, cs float64
	aK = m.G0
	b = aK - 2608
	m.G0 = b
	if 33030144 <= uint32(b+560) {
		goto i
	}
	aL = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aL-(b+560)) < 131073 {
		goto i
	}
	Fn390(m, b+560)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
i:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = f
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(ag+-1) {
		goto o
	}
	ax = *(*float64)(unsafe.Add(a, uint32(l2)))
	ay = float64(0)
	if base.F64_gt(ax, ay)|base.F64_lt(ax, ay) == 1 {
		goto j
	}
k:
	Fn1758(m, 42, 100616)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
j:
	bD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bE
	Fn715(m, b+544, b+352)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = 0
	u = *(*int32)(unsafe.Add(a, _consts[4]))
	J = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	K = int32(*(*uint16)(unsafe.Add(a, uint32(J<<1)+uint32(_consts[8]))))
	v = J * 12
	k = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[9])))
	aS = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[10])))
	if uint32(aS) <= uint32(k) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[9]))) = k + K
	aT = *(*int32)(unsafe.Add(a, _consts[11]))
	aU = 72
	*(*uint8)(unsafe.Add(a, uint32(aT+int32(uint32(k)>>4)))) = uint8(aU)
	g = k
q:
	aW = 0
	L = *(*int32)(unsafe.Add(a, _consts[4]))
	l = L + g
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aW
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 4
	N = g + 16
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l))) = aR
	base.MemoryFill(m, L+N, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(u+g))) = 0
	aB = base.F64_convert_i32_u(g)
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = aB
	ah = 72
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ah
	bF = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bH
	Fn611(m, b+480, b+336, b+320)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bJ
	h = b + 464
	w = b + 304
	aY = m.G0
	c = aY - 48
	m.G0 = c
	O = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if O == 6 {
		goto r
	}
	if O != 33 {
		goto s
	}
	aZ = 0
	P = *(*int32)(unsafe.Add(a, _consts[4]))
	cp = *(*float64)(unsafe.Add(a, uint32(w)))
	x = P + base.I32_trunc_sat_f64_u(cp)
	a0 = *(*int32)(unsafe.Add(a, uint32(x)))
	if a0 == aZ {
		goto t
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if a1 != 0 {
		goto u
	}
t:
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ai
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ai
f:
	ak = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = al
	*(*int64)(unsafe.Add(a, uint32(c))) = al
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ak
	Fn726(m, h, c)
	a = m.M
l:
	m.G0 = c + 48
	am = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if 1 < uint64(am+-1) {
		goto v
	}
	aC = *(*float64)(unsafe.Add(a, uint32(b)+464))
	aD = float64(0)
	if base.F64_gt(aC, aD)|base.F64_lt(aC, aD) == 1 {
		goto m
	}
n:
	Fn1758(m, 42, 100312)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	if ag == 0 {
		goto k
	}
	bB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bC
	t = b + 368
	F = *(*int64)(unsafe.Add(a, uint32(t)+8))
	if F != 1 {
		goto w
	}
	az = *(*float64)(unsafe.Add(a, uint32(t)))
	aA = float64(0)
	j = base.F64_gt(az, aA) | base.F64_lt(az, aA)
g:
	if j == 0 {
		goto k
	}
	goto j
w:
	H = *(*float64)(unsafe.Add(a, uint32(t)))
	if F&-129 == 67 {
		aN = 0
		aO = *(*int32)(unsafe.Add(a, _consts[4]))
		aP = *(*int32)(unsafe.Add(a, uint32(aO+base.I32_trunc_sat_f64_u(H))))
		j = base.B2i32(aP != aN)
		goto g
	}
	if F == 4 {
		j = base.F64_ne(H, float64(0))
		goto g
	}
	j = base.B2i32(base.I32_trunc_sat_f64_u(H) != 0)
	goto g
p:
	aV = Fn1760(m, K, 72)
	a = m.M
	g = aV
	goto q
r:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	a3 = *(*int32)(unsafe.Add(a, _consts[4]))
	cq = *(*float64)(unsafe.Add(a, uint32(w)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3+base.I32_trunc_sat_f64_u(cq))))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+uint32(_consts[23]))))
	*(*float64)(unsafe.Add(a, uint32(h))) = base.F64_convert_i32_u(int32(uint32(a5)>>4) & 1)
	goto l
s:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	goto l
u:
	a2 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	e = *(*int64)(unsafe.Add(a, uint32(P+a2)))
	if e == 0 {
		aj = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = aj
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = aj
		goto f
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
		goto f
	}
	if e&4398046511104 != 0 {
		Fn1739(m, c+32, e)
		a = m.M
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto f
m:
	bM = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bN
	an = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = an
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = aB
	bO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l2)))
	bS = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = an
	Fn1703(m, b+528, b+272, b+256, b+240, b+224)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+536))
	if o < 6 {
		goto b
	}
	if o&2147483519 == 67 {
		goto b
	}
	cr = *(*float64)(unsafe.Add(a, uint32(b)+528))
	Q = 0
	if base.B2i32(o != 7)|base.B2i32(base.I32_trunc_sat_f64_u(cr) != Q) == Q {
		goto b
	}
	ao = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aG = *(*float64)(unsafe.Add(a, uint32(l3)))
	aH = *(*float64)(unsafe.Add(a, uint32(b)+528))
	ap = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if ap != 1 {
		goto x
	}
	if ao != 1 {
		goto c
	}
	if base.F64_ne(aH, aG) != 0 {
		goto c
	}
b:
	W = b + 480
	bg = 2
	X = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(X<<1)+uint32(_consts[8]))))
	z = X * 12
	p = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[9])))
	bh = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[10])))
	if uint32(bh) <= uint32(p) {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[9]))) = p + Y
	bi = *(*int32)(unsafe.Add(a, _consts[11]))
	bj = 7
	*(*uint8)(unsafe.Add(a, uint32(bi+int32(uint32(p)>>4)))) = uint8(bj)
	q = p
z:
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(W))) = base.F64_convert_i32_u(q)
	bl = 0
	bm = *(*int32)(unsafe.Add(a, _consts[4]))
	r = bm + q
	*(*uint16)(unsafe.Add(a, uint32(r)+2)) = uint16(bg)
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(bl)
	*(*int64)(unsafe.Add(a, uint32(r)+4)) = 65536
	Z = q + 16
	aa = 2147483647
	if uint32(Z) < uint32(aa) {
		goto A
	}
	ab = aa
B:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = ab
	cd = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ce
	cs = *(*float64)(unsafe.Add(a, uint32(b)+544))
	s = u + base.I32_trunc_sat_f64_u(cs)
	bn = 7
	*(*uint8)(unsafe.Add(a, uint32(s)+16)) = uint8(bn)
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = 0
	bo = 1
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(bo)
	ac = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[24])))
	if ac != 0 {
		goto C
	}
	bp = 0
	bq = m.G0
	d = bq - 32
	m.G0 = d
	br = *(*int32)(unsafe.Add(a, _consts[4]))
	i = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[25])))
	A = Fn1828(m, i, i)
	a = m.M
	ad = i << 3
	if ad == bp {
		goto D
	}
	B = *(*int32)(unsafe.Add(a, _consts[4]))
	bs = *(*int32)(unsafe.Add(a, uint32(B+A)+4))
	base.MemoryCopy(m, B+bs, B+100688, ad)
D:
	if i < 1 {
		goto E
	}
	bt = 0
	bu = *(*int32)(unsafe.Add(a, _consts[4]))
	C = 100688
	D = bt
	E = bu
F:
	as = *(*int64)(unsafe.Add(a, uint32(E+C)))
	if as&-8796093022208 != -1618481116086272 {
		ae = E
		goto G
	}
	bv = Fn1837(m, base.I32_wrap_i64(as))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = base.F64_convert_i32_u(bv)
	at = 72
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = at
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = at
	cf = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = cf
	Fn1834(m, A, D, d)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, _consts[4]))
	ae = bw
G:
	af = D + 1
	if i != af {
		C = C + 8
		D = af
		E = ae
		goto F
	}
E:
	m.G0 = d + 32
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(A)
	au = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = au
	cg = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ci
	Fn721(m, b+480, b+64, 1062840, b+48)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
H:
	av = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = av
	aw = 4680410992721526784
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aw
	cj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = av
	cl = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b))) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cm
	Fn710(m, b+480, b+32, b+16, b)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = co
	m.G0 = b + 2608
	return
v:
	if am == 0 {
		goto n
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bL
	y = b + 288
	G = *(*int64)(unsafe.Add(a, uint32(y)+8))
	if G != 1 {
		goto I
	}
	aE = *(*float64)(unsafe.Add(a, uint32(y)))
	aF = float64(0)
	n = base.F64_gt(aE, aF) | base.F64_lt(aE, aF)
h:
	if n == 0 {
		goto n
	}
	goto m
I:
	I = *(*float64)(unsafe.Add(a, uint32(y)))
	if G&-129 == 67 {
		a6 = 0
		a7 = *(*int32)(unsafe.Add(a, _consts[4]))
		a8 = *(*int32)(unsafe.Add(a, uint32(a7+base.I32_trunc_sat_f64_u(I))))
		n = base.B2i32(a8 != a6)
		goto h
	}
	if G == 4 {
		n = base.F64_ne(I, float64(0))
		goto h
	}
	n = base.B2i32(base.I32_trunc_sat_f64_u(I) != 0)
	goto h
c:
	bX = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bY
	Fn1867(m, b+512, b+176, 328, 1251912)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	T = o + -6
	if 27 < uint32(T) {
		goto d
	}
	if int32(1)<<(uint(T)%32)&134217731 == 0 {
		goto d
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b0
	Fn741(m, b+432, b+160)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	aI = *(*float64)(unsafe.Add(a, uint32(b)+432))
	aq = *(*int64)(unsafe.Add(a, uint32(b)+520))
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+512))
	ar = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if ar != 1 {
		goto J
	}
	if aq != 1 {
		goto e
	}
	if base.F64_eq(aI, aJ) != 0 {
		goto d
	}
e:
	cb = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(l3))) = cc
	goto b
x:
	R = base.I32_wrap_i64(ao)
	S = base.I32_wrap_i64(ap)
	if S&-129 != 67 {
		goto K
	}
	if R&-129 == 67 {
		goto L
	}
K:
	if S != R {
		goto c
	}
	if base.I32_trunc_sat_f64_u(aH) != base.I32_trunc_sat_f64_u(aG) {
		goto c
	}
	goto b
L:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bW
	ba = Fn1850(m, b+208, b+192)
	a = m.M
	if ba != 0 {
		goto b
	}
	goto c
d:
	b5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b6
	Fn741(m, b+416, b+112)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ca
	Fn801(m, b+480, b+96, b+80)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto e
J:
	U = base.I32_wrap_i64(aq)
	V = base.I32_wrap_i64(ar)
	if V&-129 != 67 {
		goto M
	}
	if U&-129 == 67 {
		goto N
	}
M:
	if V != U {
		goto e
	}
	if base.I32_trunc_sat_f64_u(aI) == base.I32_trunc_sat_f64_u(aJ) {
		goto d
	}
	goto e
N:
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b4
	bd = Fn1850(m, b+144, b+128)
	a = m.M
	if bd == 0 {
		goto e
	}
	goto d
y:
	bk = Fn1760(m, Y, 7)
	a = m.M
	q = bk
	goto z
A:
	ab = Z
	goto B
C:
	*(*uint16)(unsafe.Add(a, uint32(s)+6)) = uint16(ac)
	goto H
}
func Fn150(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var W, b, X, Y, Z, aa, p, q, j, e, ab, ac, ad, ae, c, af int32
	var f, r, s, ag, t, ah, u, v, ai, g, aj, w, ak, x, y, al int32
	var am, an, ao, ap, z, aq, A, ar, B, C, as, at, au, D, E, av int32
	var F, aw, G, ax, H, ay, az, aA, aB, I, aC, aD, aE, aF, aG, aH int32
	var k, l, n, aI, aJ, aK, aL int32
	var d, J, o, aM, aN, aO, aP, aQ, aR, aS, h, aT, aU, i, aV, aW int64
	var aX, aY, aZ, a0, a1, a2, K, L, a3, a4, a5, a6, a7, a8, a9, ba int64
	var bb, bc, bd, N, O, P, be, bf, bg, bh, bi, bj, bk, bl, Q, bm int64
	var bn, bo, R, S, bp, bq, br, bs, bt, bu, bv, bw, T, U, bx, by int64
	var bz, bA, V, bB, bC, bD float64
	W = m.G0
	b = W - 2576
	m.G0 = b
	if 33030144 <= uint32(b+528) {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(X-(b+528)) < 131073 {
		goto e
	}
	Fn390(m, b+528)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
e:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d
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
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[4]))
	p = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(p<<1)+uint32(_consts[8]))))
	j = p * 12
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[9])))
	ab = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[10])))
	if uint32(ab) <= uint32(e) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[9]))) = e + q
	ac = *(*int32)(unsafe.Add(a, _consts[11]))
	ad = 37
	*(*uint8)(unsafe.Add(a, uint32(ac+int32(uint32(e)>>4)))) = uint8(ad)
	c = e
j:
	af = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(af+c))) = Z
	f = c + 32
	r = 0
k:
	s = 0
	ag = *(*int32)(unsafe.Add(a, _consts[4]))
	t = ag + f
	*(*uint8)(unsafe.Add(a, uint32(t+-16))) = uint8(s)
	J = 0
	*(*int64)(unsafe.Add(a, uint32(t+-24))) = J
	ah = *(*int32)(unsafe.Add(a, _consts[4]))
	u = ah + f
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(s)
	*(*int64)(unsafe.Add(a, uint32(u+-8))) = J
	v = r + 2
	if 2 != v {
		f = f + 32
		r = v
		goto k
	}
	ai = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(ai+c)+4)) = 2
	g = aa + c
	bz = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = bz
	o = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(o)
	if uint32(base.I32_wrap_i64(o)) < 3 {
		goto b
	}
	aj = 0
	w = *(*int32)(unsafe.Add(a, _consts[14]))
	if w == aj {
		goto b
	}
	if uint32(c) < uint32(w) {
		goto l
	}
	ak = *(*int32)(unsafe.Add(a, _consts[15]))
	x = int32(uint32(c) >> 5)
	y = ak + x&134217472 + x&224
	aM = *(*int64)(unsafe.Add(a, uint32(y)))
	aN = *(*int64)(unsafe.Add(a, uint32(y)+16))
	if aM&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(aN^-1) == 0 {
		goto b
	}
l:
	al = *(*int32)(unsafe.Add(a, _consts[16]))
	am = 1
	*(*uint8)(unsafe.Add(a, uint32(al+int32(uint32(c)>>9)))) = uint8(am)
b:
	aO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aP
	Fn1867(m, b+512, b+368, 69584, 1071552)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if aQ != 1 {
		goto c
	}
	bA = *(*float64)(unsafe.Add(a, uint32(b)+512))
	if base.F64_ne(bA, float64(-1)) != 0 {
		goto c
	}
	aR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aS
	Fn1867(m, b+496, b+352, 69600, 1071624)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = h
	aT = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aU
	Fn1170(m, b+480, b+336, b+320)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	V = *(*float64)(unsafe.Add(a, uint32(b)+480))
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = V
	i = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*uint8)(unsafe.Add(a, uint32(g)+32)) = uint8(i)
	z = base.I32_wrap_i64(i)
	if uint32(z) < 3 {
		goto m
	}
	aq = 0
	A = *(*int32)(unsafe.Add(a, _consts[14]))
	if A == aq {
		goto d
	}
	if uint32(c) < uint32(A) {
		goto n
	}
	ar = *(*int32)(unsafe.Add(a, _consts[15]))
	B = int32(uint32(c) >> 5)
	C = ar + B&134217472 + B&224
	aV = *(*int64)(unsafe.Add(a, uint32(C)))
	aW = *(*int64)(unsafe.Add(a, uint32(C)+16))
	if aV&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(aW^-1) == 0 {
		goto d
	}
n:
	as = *(*int32)(unsafe.Add(a, _consts[16]))
	at = 1
	*(*uint8)(unsafe.Add(a, uint32(as+int32(uint32(c)>>9)))) = uint8(at)
d:
	if i != 7 {
		goto o
	}
	if base.I32_trunc_sat_f64_u(V) == 0 {
		goto f
	}
o:
	au = 0
	D = *(*int32)(unsafe.Add(a, _consts[26]))
	E = Fn1738(m, au, 6)
	a = m.M
	av = *(*int32)(unsafe.Add(a, _consts[4]))
	F = E + av
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(F))) = D + 33
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(E)
	aw = 0
	G = Fn1738(m, aw, 6)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, _consts[4]))
	H = G + ax
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(H))) = D + 34
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(G)
	if z != 32 {
		goto p
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a2
	Fn734(m, b+400, b+224, b+208, b+192)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
q:
	bb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bc
	Fn1867(m, b+400, b+176, 69584, 1072704)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bd
	N = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 2
	bB = *(*float64)(unsafe.Add(a, uint32(b)+496))
	I = base.B2i32(N == 1) & base.F64_eq(bB, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(I)
	if I != 1 {
		goto c
	}
	if o&4294967295 == 0 {
		goto r
	}
	O = 1
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = O
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = P
	be = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = be
	Fn529(m, b+400, b+160, 69584, b+144, 1072776, 1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bj
	Fn529(m, b+448, b+128, 69600, b+112, 1072848, 1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
c:
	bk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bl
	Fn1867(m, b+400, b+96, 69584, 1072920)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = Q
	bm = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bm
	if Q != 1 {
		goto g
	}
	bC = *(*float64)(unsafe.Add(a, uint32(b)+512))
	if base.F64_ne(bC, float64(1)) != 0 {
		goto g
	}
	bn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bo
	Fn1867(m, b+400, b+80, 69600, 1072992)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = R
	Fn1867(m, b+464, b+64, 30584, 1073064)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aH == 0 {
		goto s
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bs
	k = b + 48
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if l < 6 {
		goto h
	}
	if l&2147483519 == 67 {
		goto h
	}
	bD = *(*float64)(unsafe.Add(a, uint32(k)))
	if base.B2i32(l != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bD) != 0) != 0 {
		n = k
		goto t
	}
h:
	n = b + 32
t:
	bt = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bu
u:
	m.G0 = b + 2576
	return
a:
	return
i:
	ae = Fn1760(m, q, 37)
	a = m.M
	c = ae
	goto j
r:
	Fn1758(m, 42, 67216)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn1758(m, 42, 68032)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	if i == 0 {
		goto f
	}
	goto d
p:
	K = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = K
	Fn1867(m, b+432, b+304, 31320, 1255440)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ba
	Fn1166(m, b+400, b+288, b+272, b+256, b+240)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto q
s:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l0))) = by
	goto u
g:
	bv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bw
	Fn1867(m, b+400, b+16, 69600, 1073136)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = U
	*(*int64)(unsafe.Add(a, uint32(b))) = U
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = T
	Fn1756(m, b)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn169(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var W, b, X, Y, Z, aa, ab, o, p, ac, ad, ae, af, ag, q, ah int32
	var ai, r, s, t, l, i, aj, ak, al, h, j, u, am, v, an, n int32
	var w, x, ao, ap, y, aq, ar, as, at, au, av, aw, z, ax, ay, az int32
	var aA, aB, aC int32
	var A, aD, aE, B, aF, aG, aH, aI, aJ, aK, aL, C, D, aM, aN, aO int64
	var aP, e, aQ, aR, aS, aT, aU, aV, E, F, G, H, I, J, K, k int64
	var L, f, N, O, P, aW, Q, R, c, aX, aY, g, aZ, a0, a1, a2 int64
	var a3, a4, a5, a6, S, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh int64
	var T int64
	var bi, U, V, d float64
	W = m.G0
	b = W - 2800
	m.G0 = b
	if 33030144 <= uint32(b+752) {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(X-(b+752)) < 131073 {
		goto d
	}
	Fn390(m, b+752)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
d:
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = A
	aD = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aE
	Fn1867(m, b+720, b+448, 94000, 1157952)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = B
	aF = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aF
	if base.I32_wrap_i64(B) != 7 {
		goto h
	}
	bi = *(*float64)(unsafe.Add(a, uint32(b)+736))
	if base.I32_trunc_sat_f64_u(bi) == 0 {
		goto i
	}
h:
	aG = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aH
	Fn1867(m, b+688, b+432, 94032, 1158024)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aL
	Fn1867(m, b+704, b+416, 94032, 1158096)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+720))
	C = *(*int64)(unsafe.Add(a, uint32(b)+712))
	V = *(*float64)(unsafe.Add(a, uint32(b)+704))
	D = *(*int64)(unsafe.Add(a, uint32(b)+728))
	if D != 1 {
		goto j
	}
	if C != 1 {
		goto b
	}
	if base.F64_ne(U, V) != 0 {
		goto b
	}
e:
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[26]))
	af = Fn1738(m, ad, 6)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, _consts[4]))
	q = af + ag
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(q))) = ae + 176
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = e
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aV
	Fn165(m, b+528, b+368, l2, b+352, b+336, b+320, b+304)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
k:
	a5 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a6
	Fn1867(m, b+528, b+208, 67256, 1158168)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = S
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a9
	Fn1867(m, b+528, b+192, 4392, 1158240)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bb
	if base.I32_wrap_i64(S) == 0 {
		goto l
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bf
	Fn529(m, b+528, b+176, 69208, b+160, 1158312, 1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aB == 0 {
		goto m
	}
	bg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bh
n:
	m.G0 = b + 2800
	return
a:
	return
b:
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[26]))
	av = Fn1738(m, at, 6)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, _consts[4]))
	z = av + aw
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(z))) = au + 180
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = g
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a4
	Fn169(m, b+528, b+288, l2, b+272, b+256, b+240, b+224)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto k
i:
	ai = *(*int32)(unsafe.Add(a, _consts[4]))
	r = 72
	s = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	t = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[8]))))
	l = s * 12
	i = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[9])))
	aj = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[10])))
	if uint32(aj) <= uint32(i) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[9]))) = i + t
	ak = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*uint8)(unsafe.Add(a, uint32(ak+int32(uint32(i)>>4)))) = uint8(r)
	h = i
p:
	j = ai + h
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = h + 16
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	E = 4645779674981466112
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = E
	F = 1
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = E
	u = b + 144
	d = *(*float64)(unsafe.Add(a, uint32(u)))
	G = *(*int64)(unsafe.Add(a, uint32(u)+8))
	H = G + -1
	if 3 < uint64(H) {
		goto c
	}
	switch base.I32_wrap_i64(H) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto q
	}
	I = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(I) {
		goto r
	}
	J = I
s:
	k = J
f:
	ao = 0
	ap = *(*int32)(unsafe.Add(a, _consts[4]))
	y = ap + h
	*(*int32)(unsafe.Add(a, uint32(y))) = 1
	if k == 0 {
		goto t
	}
	L = k
u:
	*(*int64)(unsafe.Add(a, uint32(y+ao)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = f
	N = 4645779674981466112
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = N
	O = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = O
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(h)
	P = 72
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = P
	aW = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aW
	Fn214(m, b+688, b+128, b+112, b+96, b+80)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = R
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	Fn471(m, b+592, b+64, b+48, b+32, b+16)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b))) = aY
	Fn1756(m, b)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	o = base.I32_wrap_i64(C)
	p = base.I32_wrap_i64(D)
	if p&-129 != 67 {
		goto v
	}
	if o&-129 == 67 {
		goto w
	}
v:
	if p != o {
		goto b
	}
	if base.I32_trunc_sat_f64_u(U) == base.I32_trunc_sat_f64_u(V) {
		goto e
	}
	goto b
w:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aP
	ac = Fn1850(m, b+400, b+384)
	a = m.M
	if ac == 0 {
		goto b
	}
	goto e
o:
	al = Fn1760(m, t, r)
	a = m.M
	h = al
	goto p
c:
	k = G<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto f
q:
	if base.F64_ge(d, float64(0)) == 0 {
		goto x
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto c
	}
x:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto g
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto g
	}
	x = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
y:
	k = base.I64_extend_i32_u(x) | -2212217395085312
	goto f
r:
	J = 9221120237041090560
	goto s
g:
	am = 0
	v = Fn1738(m, am, 4)
	a = m.M
	an = *(*int32)(unsafe.Add(a, _consts[4]))
	n = v + an
	K = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(n))) = base.F64_lt(d, float64(0))
	if uint64(K) < 4294967296 {
		goto z
	}
	w = 2
A:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = w
	x = v
	goto y
z:
	w = 1
	goto A
t:
	L = -2243003720663040
	goto u
l:
	Fn1758(m, 42, 67216)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	T = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
	goto n
}
func Fn179(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aj, b, ak, al, B, d, h, am, i, r, an, C, D, E, ao, ap int32
	var F, j, aq, k, s, ar, G, H, I, as, at, au, t, av, aw, ax int32
	var l, ay, az, aA, J, K, L, u, n, aB, aC, aD, g, o, N, aE int32
	var O, aF, v, P, Q, aG, aH, R, aI, aJ, aK, aL int32
	var c, aM, aN, aO, aP, w, aQ, aR, aS, aT, aU, aV, aW, aX, aY, x int64
	var aZ, a0, a1, a2, a3, a4, a5, a6, S, a7, a8, y, a9, ba, T, U int64
	var V, bb, bc, W, z, bd, be, bf, bg, bh, bi, X, Y, Z, aa, ab int64
	var p, ac, f, ad, bj, bk, bl, bm, bn, q, bo, bp, bq, br int64
	var bs, bt, bu, bv, bw, bx, by, ae, af, ag, ah, A, bz, ai, e float64
	aj = m.G0
	b = aj - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ak-(b+448)) < 131073 {
		goto d
	}
	Fn390(m, b+448)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	B = 0
	d = *(*int32)(unsafe.Add(a, _consts[4]))
	bs = *(*float64)(unsafe.Add(a, uint32(l1)))
	aM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aM == 7 {
		goto p
	}
	h = B
q:
	if h == 0 {
		i = B
		goto r
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(d+h)+6)))
	i = am
r:
	if i == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(d+i<<2&28)+uint32(_consts[28])))
	if int32(uint32(r)>>16) != i {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(d+h)+12))
	C = d + an
	D = r & 65535
	E = D << 3
	aN = int64(*(*uint8)(unsafe.Add(a, uint32(C+D+E&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aN
	bt = *(*float64)(unsafe.Add(a, uint32(C+E+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = bt
s:
	w = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aQ
	if w == 0 {
		goto f
	}
	if w != 7 {
		goto t
	}
	bu = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.I32_trunc_sat_f64_u(bu) == 0 {
		goto f
	}
t:
	aR = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aS
	Fn1867(m, b+416, b+256, 67664, 1252272)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aU
	F = 0
	bv = *(*float64)(unsafe.Add(a, uint32(l1)))
	aV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aV == 7 {
		goto u
	}
	j = F
v:
	if j == 0 {
		k = F
		goto w
	}
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(d+j)+6)))
	k = aq
w:
	if k == 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(d+k<<2&28)+uint32(_consts[29])))
	if int32(uint32(s)>>16) != k {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d+j)+12))
	G = d + ar
	H = s & 65535
	I = H << 3
	aW = int64(*(*uint8)(unsafe.Add(a, uint32(G+H+I&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aW
	bw = *(*float64)(unsafe.Add(a, uint32(G+I+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = bw
x:
	x = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aZ
	if x == 0 {
		goto h
	}
	if x != 7 {
		goto y
	}
	bx = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.I32_trunc_sat_f64_u(bx) == 0 {
		goto h
	}
y:
	a0 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a1
	Fn1867(m, b+368, b+224, 83768, 1252416)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a5
	Fn1867(m, b+368, b+208, 69144, 1252488)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	by = *(*float64)(unsafe.Add(a, uint32(b)+368))
	S = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if 1 < uint64(S+-1) {
		goto z
	}
	ae = *(*float64)(unsafe.Add(a, uint32(b)+432))
	af = float64(0)
	if base.F64_gt(ae, af)|base.F64_lt(ae, af) == 1 {
		goto i
	}
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a6
	*(*float64)(unsafe.Add(a, uint32(l0))) = by
A:
	m.G0 = b + 2496
	return
a:
	return
p:
	h = base.I32_trunc_sat_f64_u(bs)
	goto q
e:
	aO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aP
	Fn525(m, b+368, b+272, 82576, 1252200)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto s
h:
	Fn1758(m, 42, 100560)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn1758(m, 42, 100560)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	j = base.I32_trunc_sat_f64_u(bv)
	goto v
g:
	aX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aY
	Fn525(m, b+368, b+240, 67200, 1252344)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto x
i:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ba
	Fn1867(m, b+400, b+176, 100504, 1252560)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if T == 0 {
		goto B
	}
	if T != 7 {
		goto k
	}
	bz = *(*float64)(unsafe.Add(a, uint32(b)+400))
	if base.I32_trunc_sat_f64_u(bz) != 0 {
		goto k
	}
B:
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = U
l:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = be
	Fn1867(m, b+368, b+128, 100504, 1252632)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bg
	J = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	K = 72
	L = int32(*(*uint16)(unsafe.Add(a, uint32(J<<1)+uint32(_consts[8]))))
	u = J * 12
	n = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[9])))
	aB = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[10])))
	if uint32(aB) <= uint32(n) {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[9]))) = n + L
	aC = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*uint8)(unsafe.Add(a, uint32(aC+int32(uint32(n)>>4)))) = uint8(K)
	g = n
D:
	o = d + g
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = g + 16
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	bh = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bi
	N = b + 112
	e = *(*float64)(unsafe.Add(a, uint32(N)))
	X = *(*int64)(unsafe.Add(a, uint32(N)+8))
	Y = X + -1
	if 3 < uint64(Y) {
		goto b
	}
	switch base.I32_wrap_i64(Y) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto E
	}
	Z = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(Z) {
		goto F
	}
	aa = Z
G:
	p = aa
m:
	aG = 0
	aH = *(*int32)(unsafe.Add(a, _consts[4]))
	R = aH + g
	*(*int32)(unsafe.Add(a, uint32(R))) = 1
	if p == 0 {
		goto H
	}
	ac = p
I:
	*(*int64)(unsafe.Add(a, uint32(R+aG)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(o))) = 1
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(g)
	ad = 72
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	bj = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	bl = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bl
	Fn579(m, b+368, b+96, b+80, b+64, b+48)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bn
n:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = q
	bo = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	bq = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b))) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = br
	Fn1159(m, l0, b+32, b+16, b)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto A
z:
	if S == 0 {
		goto j
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a8
	t = b + 192
	y = *(*int64)(unsafe.Add(a, uint32(t)+8))
	if y != 1 {
		goto J
	}
	ag = *(*float64)(unsafe.Add(a, uint32(t)))
	ah = float64(0)
	l = base.F64_gt(ag, ah) | base.F64_lt(ag, ah)
c:
	if l == 0 {
		goto j
	}
	goto i
J:
	A = *(*float64)(unsafe.Add(a, uint32(t)))
	if y&-129 == 67 {
		av = 0
		aw = *(*int32)(unsafe.Add(a, _consts[4]))
		ax = *(*int32)(unsafe.Add(a, uint32(aw+base.I32_trunc_sat_f64_u(A))))
		l = base.B2i32(ax != av)
		goto c
	}
	if y == 4 {
		l = base.F64_ne(A, float64(0))
		goto c
	}
	l = base.B2i32(base.I32_trunc_sat_f64_u(A) != 0)
	goto c
k:
	V = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = V
	bb = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bc
	W = 4681650142326030336
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = V
	Fn789(m, b+384, b+160, b+144)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = z
	ai = *(*float64)(unsafe.Add(a, uint32(b)+384))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = ai
	if z == 0 {
		goto l
	}
	if z != 7 {
		goto n
	}
	if base.I32_trunc_sat_f64_u(ai) != 0 {
		goto n
	}
	goto l
C:
	aD = Fn1760(m, L, K)
	a = m.M
	g = aD
	goto D
b:
	p = X<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto m
E:
	if base.F64_ge(e, float64(0)) == 0 {
		goto K
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto b
	}
K:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto o
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto o
	}
	Q = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
L:
	p = base.I64_extend_i32_u(Q) | -2212217395085312
	goto m
F:
	aa = 9221120237041090560
	goto G
o:
	aE = 0
	O = Fn1738(m, aE, 4)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, _consts[4]))
	v = O + aF
	ab = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(v))) = base.F64_lt(e, float64(0))
	if uint64(ab) < 4294967296 {
		goto M
	}
	P = 2
N:
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = P
	Q = O
	goto L
M:
	P = 1
	goto N
H:
	ac = -2243003720663040
	goto I
}
func Fn220(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var T, b, U, V, W, e, X, Y, Z, p, q, r, n, f, aa, ab int32
	var ac, g, h, ad, ae, af, ag, d, s, ah, ai, aj, ak, al, am, t int32
	var u, v, o, i, an, ao, ap, j, k, w, aq, ar, as, at int32
	var c, x, au, av, y, z, aw, ax, ay, az, A, aA, aB, aC, aD, aE int64
	var B, C, aF, aG, aH, aI, D, l, aJ, aK, aL, E, F, aM, aN, aO int64
	var aP, G, H, aQ, aR, aS, aT, aU, aV, I, J, K, L, aW, aX, N int64
	var aY, aZ, a0, a1, a2, O, P, Q, R, a3, a4, a5, a6, S int64
	var a7, a8, a9 float64
	T = m.G0
	b = T - 2720
	m.G0 = b
	if 33030144 <= uint32(b+672) {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(U-(b+672)) < 131073 {
		goto b
	}
	Fn390(m, b+672)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c
	x = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	if x != 72 {
		goto e
	}
	W = 0
	e = *(*int32)(unsafe.Add(a, _consts[4]))
	a7 = *(*float64)(unsafe.Add(a, uint32(l3)))
	X = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(a7))+12))
	if X == W {
		goto f
	}
	au = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = av
	Fn1867(m, b+640, b+384, 68168, 1172856)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = y
	z = 4681335682000486400
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = z
	aw = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	az = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ay
	Fn1159(m, b+656, b+368, b+352, b+336)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	d = e
c:
	s = d + l1
	D = int64(*(*uint8)(unsafe.Add(a, uint32(s)+208)))
	a8 = *(*float64)(unsafe.Add(a, uint32(s)+200))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = a8
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = l
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aL
	Fn1159(m, b+576, b+288, b+272, b+256)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	E = 4644337115725824000
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = E
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = F
	aM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = F
	aO = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aP
	Fn218(m, b+576, l1, b+240, b+224, b+208)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	G = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = G
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = H
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = H
	aS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aT
	Fn218(m, b+576, l1, b+192, b+176, b+160)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if x != 72 {
		goto g
	}
	a9 = *(*float64)(unsafe.Add(a, uint32(l3)))
	ak = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(a9))+12))
	if ak == 0 {
		goto h
	}
	aU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aV
	Fn1867(m, b+576, b+80, 68168, 1172928)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = J
	K = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = K
	L = 4680383504930832384
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = I
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aW
	Fn1159(m, b+576, b+64, b+48, b+32)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
d:
	at = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if at == 0 {
		goto i
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a6
j:
	m.G0 = b + 2720
	return
a:
	return
e:
	aD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aE
	Fn1867(m, b+624, b+448, 68168, 1276608)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = B
	C = 4681335682000486400
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = C
	aF = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aH
	Fn1159(m, b+576, b+432, b+416, b+400)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, _consts[4]))
	d = ag
	goto c
f:
	p = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	q = 72
	r = int32(*(*uint16)(unsafe.Add(a, uint32(p<<1)+uint32(_consts[8]))))
	n = p * 12
	f = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[9])))
	aa = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[10])))
	if uint32(aa) <= uint32(f) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[9]))) = f + r
	ab = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*uint8)(unsafe.Add(a, uint32(ab+int32(uint32(f)>>4)))) = uint8(q)
	g = f
l:
	h = e + g
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = -536561674258656
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = g + 16
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	A = 72
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(g)
	aA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aB = *(*int64)(unsafe.Add(a, uint32(l3)))
	aC = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aA
	Fn804(m, b+656, b+320, b+304)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	d = e
	goto c
k:
	ac = Fn1760(m, r, q)
	a = m.M
	g = ac
	goto l
g:
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a2
	Fn1867(m, b+576, b+144, 68168, 1276680)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = P
	Q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = Q
	R = 4680383504930832384
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = O
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a3
	Fn1159(m, b+576, b+128, b+112, b+96)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto d
h:
	t = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	u = 72
	v = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[8]))))
	o = t * 12
	i = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[9])))
	an = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[10])))
	if uint32(an) <= uint32(i) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[9]))) = i + v
	ao = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*uint8)(unsafe.Add(a, uint32(ao+int32(uint32(i)>>4)))) = uint8(u)
	j = i
n:
	k = d + j
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = -536561674272512
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 2
	w = 16
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = j + w
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	N = 72
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = N
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(j)
	aY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b))) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aY
	Fn804(m, b+576, b+w, b)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto d
m:
	ap = Fn1760(m, v, u)
	a = m.M
	j = ap
	goto n
i:
	S = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(l0))) = S
	goto j
}
func Fn223(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ar, b, as, at, w, g, au, av, aw, ax, ay, p, az, aA, aB, j int32
	var q, aC, aD, aE, x, y, z, r, k, aF, aG, aH, h, l, A, aI int32
	var B, aJ, s, C, D, aK, aL, E, F, aM, G, aN, t, H, I, aO int32
	var J, aP, aQ, aR int32
	var i, K, aS, aT, aU, L, aV, aW, aX, aY, N, O, aZ, a0, a1, a2 int64
	var a3, a4, P, a5, a6, u, Q, R, a7, a8, a9, ba, S, T, bb, bc int64
	var bd, be, U, bf, bg, bh, bi, bj, V, W, X, Y, Z, aa, ab, n int64
	var ac, bk, bl, ad, ae, af, ag, ah, o, ai, f, aj, ak, al, bm, c int64
	var bn, bo, bp, bq int64
	var br, bs, am, bt, an, ao, ap, aq, v, bu, bv, d, e float64
	ar = m.G0
	b = ar - 2752
	m.G0 = b
	if 33030144 <= uint32(b+704) {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(as-(b+704)) < 131073 {
		goto g
	}
	Fn390(m, b+704)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
g:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = i
	w = *(*int32)(unsafe.Add(a, _consts[4]))
	g = w + l1
	br = *(*float64)(unsafe.Add(a, uint32(g)+296))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = br
	K = int64(*(*uint8)(unsafe.Add(a, uint32(g)+304)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = K
	aS = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aU
	Fn1157(m, l0, b+416, b+400)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if av != 0 {
		goto b
	}
	bs = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.I32_trunc_sat_f64_u(bs) != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 37
	am = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = am
	L = int64(*(*uint8)(unsafe.Add(a, uint32(g)+320)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = L
	bt = *(*float64)(unsafe.Add(a, uint32(g)+312))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = bt
	if L != 9 {
		goto n
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aY
	Fn551(m, b+656, b+320, b+304)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
o:
	P = *(*int64)(unsafe.Add(a, uint32(b)+664))
	if 1 < uint64(P+-1) {
		goto p
	}
	an = *(*float64)(unsafe.Add(a, uint32(b)+656))
	ao = float64(0)
	if base.F64_gt(an, ao)|base.F64_lt(an, ao) == 1 {
		goto h
	}
i:
	x = 72
	y = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	z = int32(*(*uint16)(unsafe.Add(a, uint32(y<<1)+uint32(_consts[8]))))
	r = y * 12
	k = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[9])))
	aF = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[10])))
	if uint32(aF) <= uint32(k) {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[9]))) = k + z
	aG = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*uint8)(unsafe.Add(a, uint32(aG+int32(uint32(k)>>4)))) = uint8(x)
	h = k
r:
	l = w + h
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = h + 16
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	V = 4634274385308418048
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = V
	W = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = V
	A = b + 160
	d = *(*float64)(unsafe.Add(a, uint32(A)))
	X = *(*int64)(unsafe.Add(a, uint32(A)+8))
	Y = X + -1
	if 3 < uint64(Y) {
		goto c
	}
	switch base.I32_wrap_i64(Y) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto s
	}
	Z = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(Z) {
		goto t
	}
	aa = Z
u:
	n = aa
j:
	aK = 0
	aL = *(*int32)(unsafe.Add(a, _consts[4]))
	E = aL + h
	*(*int32)(unsafe.Add(a, uint32(E))) = 1
	if n == 0 {
		goto v
	}
	ac = n
w:
	*(*int64)(unsafe.Add(a, uint32(E+aK)+16)) = ac
	bk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bl
	F = b + 144
	e = *(*float64)(unsafe.Add(a, uint32(F)))
	ad = *(*int64)(unsafe.Add(a, uint32(F)+8))
	ae = ad + -1
	if 3 < uint64(ae) {
		goto d
	}
	switch base.I32_wrap_i64(ae) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto x
	}
	af = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(af) {
		goto y
	}
	ag = af
z:
	o = ag
k:
	aO = *(*int32)(unsafe.Add(a, _consts[4]))
	J = aO + h
	*(*int32)(unsafe.Add(a, uint32(J))) = 2
	if o == 0 {
		goto A
	}
	ai = o
B:
	*(*int64)(unsafe.Add(a, uint32(J+8)+16)) = ai
	*(*int32)(unsafe.Add(a, uint32(l))) = 2
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = f
	aj = 4634274385308418048
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = f
	ak = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ak
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(h)
	al = 72
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = al
	bm = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bm
	Fn214(m, b+640, b+128, b+112, b+96, b+80)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	bn = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bo
	Fn471(m, b+528, b+64, b+48, b+32, b+16)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b))) = bq
	Fn1756(m, b)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	m.G0 = b + 2752
	return
n:
	N = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = N
	Fn1867(m, b+624, b+384, 42576, 1255584)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a4
	Fn1159(m, b+656, b+368, b+352, b+336)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto o
h:
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if q < 6 {
		goto e
	}
	bu = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.B2i32(q == 7)&base.B2i32(base.I32_trunc_sat_f64_u(bu) == 0) != 0 {
		goto e
	}
	if q|128 == 195 {
		goto e
	}
	Q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = Q
	R = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = R
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = Q
	Fn795(m, b+688, b+272, b+256)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
C:
	S = 4680248265000615936
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = S
	T = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = T
	bb = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bc
	Fn740(m, b+448, b+240, b+224)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0))) = be
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 37
	bv = *(*float64)(unsafe.Add(a, uint32(g)+296))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = bv
	U = int64(*(*uint8)(unsafe.Add(a, uint32(g)+304)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = U
	bf = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bj
	Fn1164(m, b+448, b+208, b+192, b+176)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto b
p:
	if P == 0 {
		goto i
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a6
	p = b + 288
	u = *(*int64)(unsafe.Add(a, uint32(p)+8))
	if u != 1 {
		goto D
	}
	ap = *(*float64)(unsafe.Add(a, uint32(p)))
	aq = float64(0)
	j = base.F64_gt(ap, aq) | base.F64_lt(ap, aq)
f:
	if j == 0 {
		goto i
	}
	goto h
D:
	v = *(*float64)(unsafe.Add(a, uint32(p)))
	if u&-129 == 67 {
		az = 0
		aA = *(*int32)(unsafe.Add(a, _consts[4]))
		aB = *(*int32)(unsafe.Add(a, uint32(aA+base.I32_trunc_sat_f64_u(v))))
		j = base.B2i32(aB != az)
		goto f
	}
	if u == 4 {
		j = base.F64_ne(v, float64(0))
		goto f
	}
	j = base.B2i32(base.I32_trunc_sat_f64_u(v) != 0)
	goto f
e:
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ba
	goto C
q:
	aH = Fn1760(m, z, x)
	a = m.M
	h = aH
	goto r
c:
	n = X<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto j
s:
	if base.F64_ge(d, float64(0)) == 0 {
		goto E
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto c
	}
E:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto l
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto l
	}
	D = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
F:
	n = base.I64_extend_i32_u(D) | -2212217395085312
	goto j
t:
	aa = 9221120237041090560
	goto u
l:
	aI = 0
	B = Fn1738(m, aI, 4)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, _consts[4]))
	s = B + aJ
	ab = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(s))) = base.F64_lt(d, float64(0))
	if uint64(ab) < 4294967296 {
		goto G
	}
	C = 2
H:
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = C
	D = B
	goto F
G:
	C = 1
	goto H
v:
	ac = -2243003720663040
	goto w
d:
	o = ad<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto k
x:
	if base.F64_ge(e, float64(0)) == 0 {
		goto I
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto d
	}
I:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto m
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto m
	}
	I = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
J:
	o = base.I64_extend_i32_u(I) | -2212217395085312
	goto k
y:
	ag = 9221120237041090560
	goto z
m:
	aM = 0
	G = Fn1738(m, aM, 4)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, _consts[4]))
	t = G + aN
	ah = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(t))) = base.F64_lt(e, float64(0))
	if uint64(ah) < 4294967296 {
		goto K
	}
	H = 2
L:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = H
	I = G
	goto J
K:
	H = 1
	goto L
A:
	ai = -2243003720663040
	goto B
}
func Fn265(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Q, b, R, S, T, U, V, v, W, i, X, Y, Z, c, aa, ab int32
	var ac, ad, ae, w, af, j, ag, ah, ai, d, aj, ak, al, am, an, x int32
	var ao, k, ap, aq, ar, e, as, at, au, av, aw, ax int32
	var y, ay, az, aA, aB, aC, aD, aE, l, aF, aG, n, aH, aI, aJ, aK int64
	var aL, aM, aN, aO, aP, aQ, o, aR, aS, p, aT, aU, aV, aW, aX, aY int64
	var aZ, a0, a1, a2, a3, a4, q, a5, a6, r, a7, a8, a9, ba, bb, bc int64
	var bd, be, z int64
	var bf, bg, A, B, f, C, D, E, s, bh, F, G, g, H, I, J float64
	var t, bi, K, L, h, N, O, P, u float64
	Q = m.G0
	b = Q - 2384
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto h
	}
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(R-(b+320)) < 131073 {
		goto h
	}
	Fn390(m, b+320)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
h:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = y
	ay = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = az
	Fn1867(m, b+2368, b+288, 82392, 1101792)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	bf = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	aA = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = aA
	*(*float64)(unsafe.Add(a, uint32(l1))) = bf
	aB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aC
	Fn1867(m, b+2368, b+272, 82408, 1101864)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+2376))
	if V != 7 {
		f = float64(0)
		goto i
	}
	bg = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	v = base.I32_trunc_sat_f64_u(bg)
	if v == 0 {
		goto o
	}
	if v != 0 {
		goto p
	}
	A = float64(1)
q:
	f = A
i:
	C = float64(0)
	if base.F64_gt(f, C)|base.F64_lt(f, C) == 1 {
		goto j
	}
b:
	aN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aO
	Fn1867(m, b+2368, b+176, 82424, 1102152)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+2376))
	if ae != 7 {
		g = float64(0)
		goto k
	}
	bh = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	w = base.I32_trunc_sat_f64_u(bh)
	if w == 0 {
		goto r
	}
	if w != 0 {
		goto s
	}
	F = float64(1)
t:
	g = F
k:
	H = float64(0)
	if base.F64_gt(g, H)|base.F64_lt(g, H) == 1 {
		goto l
	}
c:
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a2
	Fn1867(m, b+2368, b+80, 83712, 1102440)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+2376))
	if an != 7 {
		h = float64(0)
		goto m
	}
	bi = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	x = base.I32_trunc_sat_f64_u(bi)
	if x == 0 {
		goto u
	}
	if x != 0 {
		goto v
	}
	K = float64(1)
w:
	h = K
m:
	N = float64(0)
	if base.F64_gt(h, N)|base.F64_lt(h, N) == 1 {
		goto n
	}
d:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	m.G0 = b + 2384
	return
a:
	return
x:
	Fn1758(m, 42, 67216)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn1758(m, 42, 67216)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn1758(m, 42, 67216)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aI
	Fn1867(m, b+304, b+224, 82408, 1102008)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		goto z
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aM
	Fn529(m, b+2368, b+208, 82408, b+192, 1102080, 1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
A:
	if l == 0 {
		goto b
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aG
	i = b + 240
	n = *(*int64)(unsafe.Add(a, uint32(i)+8))
	if n != 1 {
		goto B
	}
	D = *(*float64)(unsafe.Add(a, uint32(i)))
	E = float64(0)
	c = base.F64_gt(D, E) | base.F64_lt(D, E)
e:
	if c == 0 {
		goto b
	}
	goto j
o:
	aD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aE
	Fn1867(m, b+2368, b+256, 82408, 1101936)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	l = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = B
	if 1 < uint64(l+-1) {
		goto A
	}
	f = B
	goto i
p:
	A = float64(0)
	goto q
B:
	s = *(*float64)(unsafe.Add(a, uint32(i)))
	if n&-129 == 67 {
		X = 0
		Y = *(*int32)(unsafe.Add(a, _consts[4]))
		Z = *(*int32)(unsafe.Add(a, uint32(Y+base.I32_trunc_sat_f64_u(s))))
		c = base.B2i32(Z != X)
		goto e
	}
	if n == 4 {
		c = base.F64_ne(s, float64(0))
		goto e
	}
	c = base.B2i32(base.I32_trunc_sat_f64_u(s) != 0)
	goto e
l:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aU
	Fn1867(m, b+2368, b+128, 82424, 1102296)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aW
	if aj == 0 {
		goto y
	}
	aX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a0
	Fn529(m, b+2368, b+112, 82424, b+96, 1102368, 1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto c
C:
	if o == 0 {
		goto c
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aS
	j = b + 144
	p = *(*int64)(unsafe.Add(a, uint32(j)+8))
	if p != 1 {
		goto D
	}
	I = *(*float64)(unsafe.Add(a, uint32(j)))
	J = float64(0)
	d = base.F64_gt(I, J) | base.F64_lt(I, J)
f:
	if d == 0 {
		goto c
	}
	goto l
r:
	aP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aQ
	Fn1867(m, b+2368, b+160, 82424, 1102224)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	o = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = G
	if 1 < uint64(o+-1) {
		goto C
	}
	g = G
	goto k
s:
	F = float64(0)
	goto t
D:
	t = *(*float64)(unsafe.Add(a, uint32(j)))
	if p&-129 == 67 {
		ag = 0
		ah = *(*int32)(unsafe.Add(a, _consts[4]))
		ai = *(*int32)(unsafe.Add(a, uint32(ah+base.I32_trunc_sat_f64_u(t))))
		d = base.B2i32(ai != ag)
		goto f
	}
	if p == 4 {
		d = base.F64_ne(t, float64(0))
		goto f
	}
	d = base.B2i32(base.I32_trunc_sat_f64_u(t) != 0)
	goto f
n:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a8
	Fn1867(m, b+2368, b+32, 83712, 1102584)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ba
	if as == 0 {
		goto x
	}
	bb = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b))) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = be
	Fn529(m, b+2368, b+16, 83712, b, 1102656, 1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto d
E:
	if q == 0 {
		goto d
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a6
	k = b + 48
	r = *(*int64)(unsafe.Add(a, uint32(k)+8))
	if r != 1 {
		goto F
	}
	O = *(*float64)(unsafe.Add(a, uint32(k)))
	P = float64(0)
	e = base.F64_gt(O, P) | base.F64_lt(O, P)
g:
	if e == 0 {
		goto d
	}
	goto n
u:
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a4
	Fn1867(m, b+2368, b+64, 83712, 1102512)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	L = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	q = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = L
	if 1 < uint64(q+-1) {
		goto E
	}
	h = L
	goto m
v:
	K = float64(0)
	goto w
F:
	u = *(*float64)(unsafe.Add(a, uint32(k)))
	if r&-129 == 67 {
		ap = 0
		aq = *(*int32)(unsafe.Add(a, _consts[4]))
		ar = *(*int32)(unsafe.Add(a, uint32(aq+base.I32_trunc_sat_f64_u(u))))
		e = base.B2i32(ar != ap)
		goto g
	}
	if r == 4 {
		e = base.F64_ne(u, float64(0))
		goto g
	}
	e = base.B2i32(base.I32_trunc_sat_f64_u(u) != 0)
	goto g
}
func Fn313(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var am, b, an, ao, ap, e, u, v, q, f, aq, ar, as, at, c, au int32
	var g, w, x, av, y, aw, z, A, ax, h, B, ay, C, az, D, E int32
	var aA, aB, aC, aD, aE, F, G, H, r, i, aF, aG, aH, j, k, aI int32
	var aJ, aK, I, aL, aM, J, aN, K, L, aO, aP, aQ, aR, aS, N, aT int32
	var O, aU, aV, aW, aX, P, Q, R, s, l, aY, aZ, a0, n, o, S int32
	var a1, a2, a3, a4 int32
	var d, T, U, a5, a6, a7, a8, a9, ba, V, W, bb, bc, bd, be, X int64
	var bf, bg, bh, bi, bj, bk, bl, Y, Z, bm, bn, bo, bp, bq, br, bs int64
	var bt, p, aa, ab, bu, bv, bw, bx, by, ac, ad, ae, af, bz, bA, ag int64
	var bB, bC, bD, bE, bF, ah, ai, aj, ak, bG, bH, al int64
	var t, bI float64
	am = m.G0
	b = am - 2608
	m.G0 = b
	if 33030144 <= uint32(b+560) {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(an-(b+560)) < 131073 {
		goto b
	}
	Fn390(m, b+560)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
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
	ap = 0
	e = *(*int32)(unsafe.Add(a, _consts[4]))
	u = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(u<<1)+uint32(_consts[8]))))
	q = u * 12
	f = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[9])))
	aq = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[10])))
	if uint32(aq) <= uint32(f) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[9]))) = f + v
	ar = *(*int32)(unsafe.Add(a, _consts[11]))
	as = 37
	*(*uint8)(unsafe.Add(a, uint32(ar+int32(uint32(f)>>4)))) = uint8(as)
	c = f
i:
	au = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(au+c))) = l1
	g = c + 32
	w = 0
j:
	x = 0
	av = *(*int32)(unsafe.Add(a, _consts[4]))
	y = av + g
	*(*uint8)(unsafe.Add(a, uint32(y+-16))) = uint8(x)
	T = 0
	*(*int64)(unsafe.Add(a, uint32(y+-24))) = T
	aw = *(*int32)(unsafe.Add(a, _consts[4]))
	z = aw + g
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(x)
	*(*int64)(unsafe.Add(a, uint32(z+-8))) = T
	A = w + 2
	if 2 != A {
		g = g + 32
		w = A
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(ax+c)+4)) = 2
	h = e + c
	t = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(h)+8)) = t
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(U)
	B = base.I32_wrap_i64(U)
	if uint32(B) < 3 {
		goto c
	}
	ay = 0
	C = *(*int32)(unsafe.Add(a, _consts[14]))
	if C == ay {
		goto d
	}
	if uint32(c) < uint32(C) {
		goto k
	}
	az = *(*int32)(unsafe.Add(a, _consts[15]))
	D = int32(uint32(c) >> 5)
	E = az + D&134217472 + D&224
	a5 = *(*int64)(unsafe.Add(a, uint32(E)))
	a6 = *(*int64)(unsafe.Add(a, uint32(E)+16))
	if a5&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(a6^-1) == 0 {
		goto d
	}
k:
	aA = *(*int32)(unsafe.Add(a, _consts[16]))
	aB = 1
	*(*uint8)(unsafe.Add(a, uint32(aA+int32(uint32(c)>>9)))) = uint8(aB)
d:
	if B != 72 {
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(t))+12))
	if aC == 0 {
		goto l
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ba
	Fn1867(m, b+496, b+288, 68168, 1132320)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	V = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = V
	W = 4664506557025746944
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = W
	bb = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	be = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bd
	Fn1159(m, b+528, b+272, b+256, b+240)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
m:
	bi = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bj
	I = 1
n:
	aL = 195
	*(*uint8)(unsafe.Add(a, uint32(h)+32)) = uint8(aL)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4664506557025746944
	aM = 0
	J = *(*int32)(unsafe.Add(a, _consts[14]))
	if J == aM {
		goto e
	}
	if uint32(c) < uint32(J) {
		goto o
	}
	aN = *(*int32)(unsafe.Add(a, _consts[15]))
	K = int32(uint32(c) >> 5)
	L = aN + K&134217472 + K&224
	bq = *(*int64)(unsafe.Add(a, uint32(L)))
	br = *(*int64)(unsafe.Add(a, uint32(L)+16))
	if bq&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(br^-1) == 0 {
		goto e
	}
o:
	aO = *(*int32)(unsafe.Add(a, _consts[16]))
	aP = 1
	*(*uint8)(unsafe.Add(a, uint32(aO+int32(uint32(c)>>9)))) = uint8(aP)
e:
	bs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bt
	Fn1867(m, b+416, b+192, 83064, 1132392)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = p
	aa = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aa
	if p == 0 {
		goto f
	}
	if p != 7 {
		goto p
	}
	bI = *(*float64)(unsafe.Add(a, uint32(b)+528))
	if base.I32_trunc_sat_f64_u(bI) == 0 {
		goto f
	}
p:
	aR = 0
	aS = *(*int32)(unsafe.Add(a, _consts[26]))
	N = Fn1738(m, aR, 6)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, _consts[4]))
	O = N + aT
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(O))) = aS + 155
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(N)
	ab = 6
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ab
	bu = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bw
	Fn1183(m, b+416, b+176, b+160)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if I == 0 {
		goto q
	}
	aV = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(t))+12))
	if aV == 0 {
		goto r
	}
	bx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = by
	Fn1867(m, b+416, b+80, 68168, 1134120)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ad
	ae = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ae
	af = 4664515353118769152
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ac
	bz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bz
	Fn1159(m, b+416, b+64, b+48, b+32)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
g:
	al = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	*(*int64)(unsafe.Add(a, uint32(l0))) = al
	m.G0 = b + 2608
	return
a:
	return
h:
	at = Fn1760(m, v, 37)
	a = m.M
	c = at
	goto i
c:
	bk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bl
	Fn1867(m, b+480, b+352, 68168, 1269840)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = Y
	Z = 4664506557025746944
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = Z
	bm = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bo
	Fn1159(m, b+544, b+336, b+320, b+304)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	I = ap
	goto n
l:
	F = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	G = 72
	H = int32(*(*uint16)(unsafe.Add(a, uint32(F<<1)+uint32(_consts[8]))))
	r = F * 12
	i = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[9])))
	aF = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[10])))
	if uint32(aF) <= uint32(i) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[9]))) = i + H
	aG = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*uint8)(unsafe.Add(a, uint32(aG+int32(uint32(i)>>4)))) = uint8(G)
	j = i
t:
	k = e + j
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = -536561674347608
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = j + 16
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	X = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = X
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(j)
	bf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bg = *(*int64)(unsafe.Add(a, uint32(l2)))
	bh = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bf
	Fn804(m, b+528, b+224, b+208)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto m
s:
	aH = Fn1760(m, H, G)
	a = m.M
	j = aH
	goto t
f:
	Fn1758(m, 42, 68032)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	bE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bF
	Fn1867(m, b+416, b+144, 68168, 1270848)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ai
	aj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aj
	ak = 4664515353118769152
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ah
	bG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bG
	Fn1159(m, b+416, b+128, b+112, b+96)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto g
r:
	P = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	Q = 72
	R = int32(*(*uint16)(unsafe.Add(a, uint32(P<<1)+uint32(_consts[8]))))
	s = P * 12
	l = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[9])))
	aY = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[10])))
	if uint32(aY) <= uint32(l) {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[9]))) = l + R
	aZ = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*uint8)(unsafe.Add(a, uint32(aZ+int32(uint32(l)>>4)))) = uint8(Q)
	n = l
v:
	o = e + n
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = -536561674347600
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 2
	S = 16
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = n + S
	*(*int32)(unsafe.Add(a, uint32(o))) = 1
	ag = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ag
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(n)
	bB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bC = *(*int64)(unsafe.Add(a, uint32(l2)))
	bD = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b))) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bB
	Fn804(m, b+416, b+S, b)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto g
u:
	a0 = Fn1760(m, R, Q)
	a = m.M
	n = a0
	goto v
}
func Fn318(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ah, b, ai, aj, o, ak, p, al, am, v, e, w, an, ao, x, ap int32
	var aq, ar, as, y, at, au, d, z, q, av, aw, ax, ay, az, aA, A int32
	var aB, aC, aD, B, C, r, i, aE, aF, aG, aH, h, D, aI, j, E int32
	var aJ, F, aK, s, G, H, aL, aM, I, aN, aO, aP, aQ, aR, aS int32
	var c, aT, aU, aV, aW, aX, aY, aZ, J, a0, a1, a2, t, K, k, L int64
	var N, a3, a4, O, P, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, Q int64
	var R, g, S, bf, bg, bh, bi, T, bj, U, V, bk, bl, bm, bn, bo int64
	var bp, W, X, Y, Z, aa, l, ab, bq, br, u, bs, bt, ac, ad, ae int64
	var af, bu, bv, n, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH int64
	var bI, bJ, bK, bL, f, ag float64
	_, _, _ = al, at, ay
	ah = m.G0
	b = ah - 2704
	m.G0 = b
	if 33030144 <= uint32(b+656) {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ai-(b+656)) < 131073 {
		goto e
	}
	Fn390(m, b+656)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
e:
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
	aT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = c
	o = base.I32_wrap_i64(aT)
	if uint32(o+-80) < 12 {
		k = c
		goto c
	}
	if o == 72 {
		k = 0
		goto c
	}
	if o == 195 {
		k = 0
		goto c
	}
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aV
	Fn469(m, b+640, b+368)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aX
	p = b + 352
	al = 0
	am = m.G0
	v = 48
	e = am - v
	m.G0 = e
	bI = *(*float64)(unsafe.Add(a, uint32(p)))
	aY = *(*int64)(unsafe.Add(a, _consts[30]))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aY
	aZ = *(*int64)(unsafe.Add(a, _consts[31]))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aZ
	w = base.I32_trunc_sat_f64_u(bI)
	Fn1834(m, w, 4, e+16)
	a = m.M
	an = *(*int32)(unsafe.Add(a, _consts[1]))
	ao = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_s(an - ao)
	J = 1
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = J
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = J
	a0 = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e))) = a0
	Fn1834(m, w, 5, e)
	a = m.M
	a1 = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, _consts[30])) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, _consts[31])) = a2
	m.G0 = e + v
	bJ = *(*float64)(unsafe.Add(a, uint32(b)+640))
	x = base.I32_trunc_sat_f64_u(bJ)
	t = *(*int64)(unsafe.Add(a, uint32(b)+648))
	K = t & 4294967295
	if K != 0 {
		goto f
	}
	if x != 0 {
		goto f
	}
	k = t
c:
	L = 1
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = L
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = N
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = L
	Fn1160(m, b+608, b+304, b+288)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	O = 1
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = O
	P = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = P
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a7
	Fn1160(m, b+592, b+272, b+256)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	y = 0
	Q = k
j:
	if Q != 0 {
		goto k
	}
	if y == 0 {
		goto l
	}
k:
	at = 0
	au = m.G0
	d = au - 16
	m.G0 = d
	z = *(*int32)(unsafe.Add(a, _consts[4]))
	bK = *(*float64)(unsafe.Add(a, _consts[31]))
	q = z + base.I32_trunc_sat_f64_u(bK)
	av = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(av) < 5 {
		goto m
	}
	aw = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if 4 < uint32(aw) {
		goto n
	}
m:
	R = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(d))) = R
b:
	ay = 0
	bf = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, _consts[30])) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, _consts[31])) = bg
	m.G0 = d + 16
	bh = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bi
	Fn839(m, b+448, b+240)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
l:
	aA = *(*int32)(unsafe.Add(a, _consts[4]))
	A = aA + l1
	bL = *(*float64)(unsafe.Add(a, uint32(A)+200))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bL
	T = int64(*(*uint8)(unsafe.Add(a, uint32(A)+208)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = T
	bj = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bj
	Fn1867(m, b+544, b+224, 70128, 1252704)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	U = 7
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = U
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = U
	bk = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bn
	Fn1159(m, b+576, b+208, b+192, b+176)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = 2
	B = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	C = int32(*(*uint16)(unsafe.Add(a, uint32(B<<1)+uint32(_consts[8]))))
	r = B * 12
	i = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[9])))
	aE = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[10])))
	if uint32(aE) <= uint32(i) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[9]))) = i + C
	aF = *(*int32)(unsafe.Add(a, _consts[11]))
	aG = 72
	*(*uint8)(unsafe.Add(a, uint32(aF+int32(uint32(i)>>4)))) = uint8(aG)
	h = i
p:
	D = 0
	aI = *(*int32)(unsafe.Add(a, _consts[4]))
	j = aI + h
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = h + 16
	*(*int32)(unsafe.Add(a, uint32(j))) = D
	bo = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bp
	E = b + 160
	f = *(*float64)(unsafe.Add(a, uint32(E)))
	W = *(*int64)(unsafe.Add(a, uint32(E)+8))
	X = W + -1
	if 3 < uint64(X) {
		goto d
	}
	switch base.I32_wrap_i64(X) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto q
	}
	Y = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(Y) {
		goto r
	}
	Z = Y
s:
	l = Z
g:
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[4]))
	I = aM + h
	*(*int32)(unsafe.Add(a, uint32(I))) = 1
	if l == 0 {
		goto t
	}
	ab = l
u:
	*(*int64)(unsafe.Add(a, uint32(I+aL)+16)) = ab
	bq = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = br
	Fn1867(m, b+448, b+144, 69448, 1252776)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = u
	ag = *(*float64)(unsafe.Add(a, uint32(b)+448))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = ag
	if u == 0 {
		goto v
	}
	if u != 7 {
		goto h
	}
	if base.I32_trunc_sat_f64_u(ag) != 0 {
		goto h
	}
v:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bt
	ac = 4678118510977613824
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ac
	ad = 6
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ad
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ae
	af = 7
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = af
	bu = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bv
	Fn485(m, b+528, b+128, b+112, b+96)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = n
	bw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	by = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bz
	Fn1159(m, b+512, b+80, b+64, b+48)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+552))
	if aQ == 0 {
		goto w
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bD
	Fn529(m, b+496, b+32, 69448, b+16, 1252848, 1)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bF
h:
	bG = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b))) = bH
	Fn1834(m, h, 1, b)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(h)
	m.G0 = b + 2704
	return
a:
	return
f:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ba
	Fn613(m, b+608, b+336)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = be
	Fn613(m, b+592, b+320)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	y = base.B2i32(K == 0) | base.B2i32(x != 0)
	Q = t
	goto j
n:
	ax = *(*int32)(unsafe.Add(a, uint32(q)+4))
	g = *(*int64)(unsafe.Add(a, uint32(z+ax)+32))
	if g == 0 {
		S = 0
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = S
		*(*int64)(unsafe.Add(a, uint32(d))) = S
		goto b
	}
	if !(18444492273895866367 < uint64(g)) {
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(d))) = g
		goto b
	}
	if g&4398046511104 != 0 {
		Fn1739(m, d, g)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d))) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto b
o:
	aH = Fn1760(m, C, 72)
	a = m.M
	h = aH
	goto p
d:
	l = W<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto g
q:
	if base.F64_ge(f, float64(0)) == 0 {
		goto x
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto d
	}
x:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto i
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto i
	}
	H = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
y:
	l = base.I64_extend_i32_u(H) | -2212217395085312
	goto g
r:
	Z = 9221120237041090560
	goto s
i:
	aJ = 0
	F = Fn1738(m, aJ, 4)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, _consts[4]))
	s = F + aK
	aa = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(s))) = base.F64_lt(f, float64(0))
	if uint64(aa) < 4294967296 {
		goto z
	}
	G = 2
A:
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = G
	H = F
	goto y
z:
	G = 1
	goto A
t:
	ab = -2243003720663040
	goto u
w:
	Fn1758(m, 42, 67216)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn492(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, x, H, af, ag, y, ah, ai, aj, ak, al, g, I, J, am, an int64
	var z, K, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB int64
	var aC, aD, aE, L, N, aF, aG, aH, aI int64
	var aJ, b, A, aK, aL, aM, aN, n, o, O, aO, p, q, h, P, Q int32
	var i, B, R, S, C, T, U, V, D, r, W, aP, s, t, j, X int32
	var Y, k, E, Z, aa, F, ab, ac, ad, G, aQ, aR int32
	var aS, ae, aT, u, aU, v, e, c, aV, w, f, d float64
	l = 0
	aJ = m.G0
	b = aJ - 304
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = l
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if A&-129 == 67 {
		goto d
	}
	if A < 6 {
		goto d
	}
	aS = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(A == 7)&base.B2i32(base.I32_trunc_sat_f64_u(aS) == 0) != 0 {
		goto d
	}
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = x
	H = 4644337115725824000
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = H
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = x
	Fn807(m, b+240, b+160, b+144, -2059810993)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	ae = *(*float64)(unsafe.Add(a, uint32(b)+240))
	y = *(*int64)(unsafe.Add(a, uint32(b)+248))
	if base.I32_wrap_i64(y) != 0 {
		goto o
	}
	if base.I32_trunc_sat_f64_u(ae) == 0 {
		g = x
		u = float64(32304)
		goto p
	}
o:
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = y
	if y&4294967167 != 67 {
		goto q
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ai
r:
	aT = *(*float64)(unsafe.Add(a, uint32(b)+272))
	al = *(*int64)(unsafe.Add(a, uint32(b)+280))
	g = al
	u = aT
p:
	I = 4644759328190889984
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = I
	J = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	am = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = J
	Fn807(m, b+288, b+112, b+96, 1841185875)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = z
	K = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = K
	if base.I32_wrap_i64(z) != 0 {
		goto g
	}
	aU = *(*float64)(unsafe.Add(a, uint32(b)+224))
	if base.I32_trunc_sat_f64_u(aU) != 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = 0
s:
	n = *(*int32)(unsafe.Add(a, _consts[4]))
	o = n + base.I32_trunc_sat_f64_u(u)
	O = *(*int32)(unsafe.Add(a, uint32(o)))
	if O != -1 {
		D = O
		goto h
	}
	v = float64(0)
	aO = *(*int32)(unsafe.Add(a, uint32(o)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	q = *(*int32)(unsafe.Add(a, uint32(n+(aO-p)+-4)))
	if q < 0 {
		c = v
		goto b
	}
	h = base.I32_wrap_i64(g)
	if 83 <= h {
		goto t
	}
	i = 1
e:
	B = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if -1 < B {
		goto u
	}
	if q < p {
		c = v
		goto b
	}
	e = base.F64_floor(base.F64_div(base.F64_convert_i32_s(q-p), base.F64_convert_i32_u(i)))
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto i
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto i
	}
	C = base.I32_trunc_sat_f64_s(e)
v:
	if C < 0 {
		c = v
		goto b
	}
	T = C
w:
	c = base.F64_convert_i32_u(T)
b:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto j
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto j
	}
	D = base.I32_trunc_sat_f64_s(c)
h:
	if D != 0 {
		goto x
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aw
k:
	m.G0 = b + 304
	return
d:
	Fn1758(m, 42, 33096)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
q:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ak
	Fn694(m, b+272, b+128)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto r
g:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+248))
	if ao&4294967167 != 67 {
		goto y
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aq
z:
	at = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = au
	goto s
y:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = as
	Fn694(m, b+288, b+80)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto z
t:
	if !(85 <= uint32(h)) {
		i = 2
		goto e
	}
	if !(87 <= uint32(h)) {
		i = 4
		goto e
	}
	if h == 90 {
		goto A
	}
	P = 8
B:
	if h == 89 {
		goto C
	}
	Q = P
D:
	i = Q
	goto e
A:
	P = 4
	goto B
C:
	Q = 2
	goto D
i:
	if base.F64_lt(e, float64(0)) != 0 {
		goto E
	}
	R = 2147483647
F:
	if base.F64_ne(e, e) != 0 {
		goto G
	}
	S = R
H:
	C = S
	goto v
u:
	if B*i+p <= q {
		T = B
		goto w
	}
	c = v
	goto b
E:
	R = -2147483648
	goto F
G:
	S = 0
	goto H
j:
	if base.F64_lt(c, float64(0)) != 0 {
		goto I
	}
	U = 2147483647
J:
	if base.F64_ne(c, c) != 0 {
		goto K
	}
	V = U
L:
	D = V
	goto h
I:
	U = -2147483648
	goto J
K:
	V = 0
	goto L
x:
	aV = *(*float64)(unsafe.Add(a, uint32(b)+224))
	r = n + base.I32_trunc_sat_f64_u(aV)
	W = *(*int32)(unsafe.Add(a, uint32(r)))
	if W != -1 {
		G = W
		goto l
	}
	w = float64(0)
	aP = *(*int32)(unsafe.Add(a, uint32(r)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	t = *(*int32)(unsafe.Add(a, uint32(n+(aP-s)+-4)))
	if t < 0 {
		d = w
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if 83 <= j {
		goto M
	}
	k = 1
f:
	E = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if -1 < E {
		goto N
	}
	if t < s {
		d = w
		goto c
	}
	f = base.F64_floor(base.F64_div(base.F64_convert_i32_s(t-s), base.F64_convert_i32_u(k)))
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto m
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto m
	}
	F = base.I32_trunc_sat_f64_s(f)
O:
	if F < 0 {
		d = w
		goto c
	}
	ab = F
P:
	d = base.F64_convert_i32_u(ab)
c:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto n
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto n
	}
	G = base.I32_trunc_sat_f64_s(d)
l:
	if G != 0 {
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*float64)(unsafe.Add(a, uint32(l0))) = u
	goto k
M:
	if !(85 <= uint32(j)) {
		k = 2
		goto f
	}
	if !(87 <= uint32(j)) {
		k = 4
		goto f
	}
	if j == 90 {
		goto R
	}
	X = 8
S:
	if j == 89 {
		goto T
	}
	Y = X
U:
	k = Y
	goto f
R:
	X = 4
	goto S
T:
	Y = 2
	goto U
m:
	if base.F64_lt(f, float64(0)) != 0 {
		goto V
	}
	Z = 2147483647
W:
	if base.F64_ne(f, f) != 0 {
		goto X
	}
	aa = Z
Y:
	F = aa
	goto O
N:
	if E*k+s <= t {
		ab = E
		goto P
	}
	d = w
	goto c
V:
	Z = -2147483648
	goto W
X:
	aa = 0
	goto Y
n:
	if base.F64_lt(d, float64(0)) != 0 {
		goto Z
	}
	ac = 2147483647
aa:
	if base.F64_ne(d, d) != 0 {
		goto ab
	}
	ad = ac
ac:
	G = ad
	goto l
Z:
	ac = -2147483648
	goto aa
ab:
	ad = 0
	goto ac
Q:
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = 4674789189768708096
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = g
	if g&4294967167 == 67 {
		goto ad
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ay
	Fn694(m, b+288, b+64)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aA
ad:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aE
	Fn739(m, b+288, b+48, b+32)
	a = m.M
	L = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	aF = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b))) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aG
	Fn1860(m, b+208, b+16, b)
	a = m.M
	aH = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aI
	goto k
}
func Fn517(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var Q, b, d, j, k, l, R, S, n, T, o, p, i, e, U, V int32
	var W, X, f, Y, Z, g, q, r, s, aa, ab, ac, ad, ae, af, t int32
	var h, ag, ah, ai, aj, ak, al int32
	var am, u, v, an, ao, ap, c float64
	var w, x, aq, ar, as, at, y, au, av, aw, ax, z, A, B, ay, az int64
	var aA, C, D, E, F, aB, aC, G, H, I, J, aD, aE, K, L, N int64
	var O, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT int64
	var aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, P int64
	Q = m.G0
	b = Q - 608
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d&-129 == 67 {
		goto d
	}
	if d < 6 {
		goto d
	}
	am = *(*float64)(unsafe.Add(a, uint32(l1)))
	j = base.I32_trunc_sat_f64_u(am)
	if base.B2i32(d == 7)&base.B2i32(j == 0) != 0 {
		goto d
	}
	u = *(*float64)(unsafe.Add(a, uint32(l1)))
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	v = *(*float64)(unsafe.Add(a, uint32(l2)))
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if x != 1 {
		goto i
	}
	if w != 1 {
		goto c
	}
	if base.F64_eq(u, v) != 0 {
		goto e
	}
c:
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if y == 0 {
		goto f
	}
	if y != 7 {
		goto j
	}
	an = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(an) == 0 {
		goto f
	}
j:
	au = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ax
	Fn821(m, b+592, b+416, b+400)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	ao = *(*float64)(unsafe.Add(a, uint32(b)+592))
	if base.F64_ne(ao, float64(0)) != 0 {
		goto k
	}
	n = b + 576
	T = 2
	o = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(o<<1)+uint32(_consts[8]))))
	i = o * 12
	e = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[9])))
	U = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[10])))
	if uint32(U) <= uint32(e) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[9]))) = e + p
	V = *(*int32)(unsafe.Add(a, _consts[11]))
	W = 7
	*(*uint8)(unsafe.Add(a, uint32(V+int32(uint32(e)>>4)))) = uint8(W)
	f = e
m:
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(n))) = base.F64_convert_i32_u(f)
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[4]))
	g = Z + f
	*(*uint16)(unsafe.Add(a, uint32(g)+2)) = uint16(T)
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(Y)
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = 65536
	q = f + 16
	r = 2147483647
	if uint32(q) < uint32(r) {
		goto n
	}
	s = r
o:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = s
	ap = *(*float64)(unsafe.Add(a, uint32(b)+576))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(ap))
	z = 7
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = z
	A = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = A
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = B
	ay = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aA
	Fn810(m, b+576, b+224, b+208, b+192, 344506837)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	C = 4663574171165392896
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = C
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = D
	E = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = E
	F = 2
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = F
	aB = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aC
	Fn810(m, b+576, b+176, b+160, b+144, 1217607948)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	G = 4663591763351437312
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = G
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = H
	I = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = I
	J = 2
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = J
	aD = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aE
	Fn810(m, b+576, b+128, b+112, b+96, -2091850227)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	K = 4663609355537481728
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = K
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = L
	N = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = N
	O = 2
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = O
	aF = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aG
	Fn810(m, b+576, b+80, b+64, b+48, 378559351)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b))) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aM
	Fn808(m, b+576, b+32, b+16, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
b:
	P = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
	m.G0 = b + 608
	return
e:
	Fn1758(m, 42, 43904)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn1758(m, 42, 37704)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn1758(m, 42, 43872)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	k = base.I32_wrap_i64(w)
	l = base.I32_wrap_i64(x)
	if l&-129 != 67 {
		goto p
	}
	if k&-129 == 67 {
		goto q
	}
p:
	if l != k {
		goto c
	}
	if base.I32_trunc_sat_f64_u(u) != base.I32_trunc_sat_f64_u(v) {
		goto c
	}
	goto e
q:
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = at
	R = Fn1850(m, b+448, b+432)
	a = m.M
	if R != 0 {
		goto e
	}
	goto c
a:
	return
k:
	af = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if af != 1 {
		goto r
	}
	if d != 72 {
		goto s
	}
	c = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_gt(c, float64(-1)) == 0 {
		goto g
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto g
	}
	h = base.I32_trunc_sat_f64_u(c)
t:
	if 2147483646 < uint32(h) {
		goto h
	}
	if base.F64_ne(c, base.F64_convert_i32_u(h)) != 0 {
		goto h
	}
	aN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aO
	Fn1834(m, j, h, b+240)
	a = m.M
	goto b
l:
	X = Fn1760(m, p, 7)
	a = m.M
	f = X
	goto m
n:
	s = q
	goto o
r:
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a6
	Fn794(m, b+592, b+384, b+368, b+352)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
s:
	aV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a0
	Fn794(m, b+592, b+336, b+320, b+304)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
g:
	if base.F64_gt(c, float64(0)) != 0 {
		goto u
	}
	t = 0
v:
	h = t
	goto t
u:
	t = -1
	goto v
h:
	aP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aU
	Fn794(m, b+592, b+288, b+272, b+256)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn518(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	Fn1758(m, 42, 37400)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn1758(m, 42, 37352)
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
	u = 4675364234350034944
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = u
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = v
	Y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = v
	Fn807(m, b+288, b+208, b+192, -811401934)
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
	Fn1159(m, b+256, b+160, b+144, b+128)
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
	Fn1166(m, b+288, b+96, b+80, b+64, b+48)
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
	Fn694(m, b+288, b+176)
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
	Fn694(m, b+288, b+112)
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
	P = *(*int32)(unsafe.Add(a, _consts[4]))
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
	Fn1758(m, 42, 37536)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	aX = *(*int32)(unsafe.Add(a, _consts[4]))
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
	Fn477(m, l0, b)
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
	Fn694(m, l0, b+16)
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
		Fn1739(m, c+32, d)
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
	Fn731(m, h, c)
	a = m.M
	goto h
y:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
	goto b
}
func Fn523(m *base.Module, l0 int32, l1 int32) int32 {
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
	f = *(*int32)(unsafe.Add(a, _consts[4]))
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
	co = *(*int32)(unsafe.Add(a, _consts[14]))
	if co != 0 {
		goto E
	}
	Fn1762(m)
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
	dT = *(*int32)(unsafe.Add(a, _consts[33]))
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
	c5 = *(*int32)(unsafe.Add(a, _consts[14]))
	if c5 != 0 {
		goto W
	}
	Fn1762(m)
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
	a5 = *(*int32)(unsafe.Add(a, _consts[14]))
	if a5 == cU {
		i = d
		goto a
	}
	a6 = int32(uint32(c) >> 4)
	if uint32(c) < uint32(a5) {
		goto ab
	}
	cV = *(*int32)(unsafe.Add(a, _consts[15]))
	a7 = int32(uint32(c) >> 5)
	a8 = cV + a7&134217472 + a7&224
	ef = *(*int64)(unsafe.Add(a, uint32(a8)))
	eg = *(*int64)(unsafe.Add(a, uint32(a8)+16))
	if ef&(int64(1)<<(uint(base.I64_extend_i32_u(a6))%64))&(eg^-1) == 0 {
		goto ac
	}
ab:
	cW = *(*int32)(unsafe.Add(a, _consts[16]))
	cX = 1
	*(*uint8)(unsafe.Add(a, uint32(cW+int32(uint32(c)>>9)))) = uint8(cX)
ac:
	cY = *(*int32)(unsafe.Add(a, _consts[11]))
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
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(P+7)>>3))+uint32(_consts[34]))))
	R = int32(*(*uint16)(unsafe.Add(a, uint32(aV<<1)+uint32(_consts[8]))))
	ai = aV * 12
	q = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[9])))
	cB = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[10])))
	if uint32(cB) <= uint32(q) {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[9]))) = q + R
	cC = 0
	cD = *(*int32)(unsafe.Add(a, _consts[11]))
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
	cy = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(o+16))) = cy
	*(*int32)(unsafe.Add(a, uint32(o))) = C
	d9 = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = int64(uint64(d9) >> 20)
	cz = *(*int32)(unsafe.Add(a, _consts[37]))
	cA = Fn1732(m, cz, 33561946, o)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.G0 = o + 32
	goto ae
ag:
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[9]))) = p + Q
	ct = *(*int32)(unsafe.Add(a, _consts[11]))
	cu = -2
	*(*uint8)(unsafe.Add(a, uint32(ct+int32(uint32(p)>>4)))) = uint8(cu)
	if Q == 0 {
		ah = p
		goto f
	}
	cv = 0
	cw = *(*int32)(unsafe.Add(a, _consts[4]))
	base.MemoryFill(m, cw+p, cv, Q)
	ah = p
	goto f
E:
	cp = 0
	d5 = *(*int64)(unsafe.Add(a, _consts[38]))
	d6 = *(*int64)(unsafe.Add(a, _consts[39]))
	bJ = d5 + d6
	aH = int64(*(*uint32)(unsafe.Add(a, _consts[40])))
	d7 = *(*int64)(unsafe.Add(a, _consts[41]))
	if d7 < 51 {
		aJ = aH
		goto ah
	}
	d8 = *(*int64)(unsafe.Add(a, _consts[42]))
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
	bO = int64(*(*uint32)(unsafe.Add(a, _consts[35])))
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
	*(*int64)(unsafe.Add(a, _consts[38])) = 0
	Fn1781(m, bJ)
	a = m.M
as:
	if uint32(C) < 8193 {
		goto at
	}
	cq = Fn1782(m, C, 0)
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
	af = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(C+7)>>3))+uint32(_consts[34]))))
	cr = Fn1780(m, af)
	a = m.M
	if cr == 0 {
		goto af
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(af<<1)+uint32(_consts[8]))))
	ag = af * 12
	p = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[9])))
	cs = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[10])))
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
	cG = *(*int32)(unsafe.Add(a, _consts[14]))
	if cG != 0 {
		goto au
	}
	Fn1762(m)
	a = m.M
	goto p
av:
	E = al
	goto d
aw:
	cP = 0
	cQ = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(r+16))) = cQ
	*(*int32)(unsafe.Add(a, uint32(r))) = D
	ee = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = int64(uint64(ee) >> 20)
	cR = *(*int32)(unsafe.Add(a, _consts[37]))
	cS = Fn1732(m, cR, 33561946, r)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	m.G0 = r + 32
	goto av
ax:
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[9]))) = s + S
	cL = *(*int32)(unsafe.Add(a, _consts[11]))
	cM = -2
	*(*uint8)(unsafe.Add(a, uint32(cL+int32(uint32(s)>>4)))) = uint8(cM)
	if S == 0 {
		al = s
		goto g
	}
	cN = 0
	cO = *(*int32)(unsafe.Add(a, _consts[4]))
	base.MemoryFill(m, cO+s, cN, S)
	al = s
	goto g
au:
	cH = 0
	ea = *(*int64)(unsafe.Add(a, _consts[38]))
	eb = *(*int64)(unsafe.Add(a, _consts[39]))
	bS = ea + eb
	aK = int64(*(*uint32)(unsafe.Add(a, _consts[40])))
	ec = *(*int64)(unsafe.Add(a, _consts[41]))
	if ec < 51 {
		aM = aK
		goto ay
	}
	ed = *(*int64)(unsafe.Add(a, _consts[42]))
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
	bX = int64(*(*uint32)(unsafe.Add(a, _consts[35])))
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
	*(*int64)(unsafe.Add(a, _consts[38])) = 0
	Fn1781(m, bS)
	a = m.M
aJ:
	if uint32(D) < 8193 {
		goto aK
	}
	cI = Fn1782(m, D, 0)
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
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(D+7)>>3))+uint32(_consts[34]))))
	cJ = Fn1780(m, aj)
	a = m.M
	if cJ == 0 {
		goto aw
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(aj<<1)+uint32(_consts[8]))))
	ak = aj * 12
	s = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[9])))
	cK = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[10])))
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
	bt = *(*int32)(unsafe.Add(a, _consts[4]))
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
	bC = *(*int32)(unsafe.Add(a, _consts[14]))
	if bC == dN {
		i = e
		goto a
	}
	bD = int32(uint32(c) >> 4)
	if uint32(c) < uint32(bC) {
		goto a5
	}
	dO = *(*int32)(unsafe.Add(a, _consts[15]))
	bE = int32(uint32(c) >> 5)
	bF = dO + bE&134217472 + bE&224
	ev = *(*int64)(unsafe.Add(a, uint32(bF)))
	ew = *(*int64)(unsafe.Add(a, uint32(bF)+16))
	if ev&(int64(1)<<(uint(base.I64_extend_i32_u(bD))%64))&(ew^-1) == 0 {
		goto a6
	}
a5:
	dP = *(*int32)(unsafe.Add(a, _consts[16]))
	dQ = 1
	*(*uint8)(unsafe.Add(a, uint32(dP+int32(uint32(c)>>9)))) = uint8(dQ)
a6:
	dR = *(*int32)(unsafe.Add(a, _consts[11]))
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
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(at+7)>>3))+uint32(_consts[34]))))
	U = int32(*(*uint16)(unsafe.Add(a, uint32(bn<<1)+uint32(_consts[8]))))
	ax = bn * 12
	w = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[9])))
	di = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[10])))
	if uint32(di) <= uint32(w) {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[9]))) = w + U
	dj = 0
	dk = *(*int32)(unsafe.Add(a, _consts[11]))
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
	df = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(u+16))) = df
	*(*int32)(unsafe.Add(a, uint32(u))) = J
	en = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = int64(uint64(en) >> 20)
	dg = *(*int32)(unsafe.Add(a, _consts[37]))
	dh = Fn1732(m, dg, 33561946, u)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.G0 = u + 32
	goto a8
ba:
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[9]))) = v + T
	da = *(*int32)(unsafe.Add(a, _consts[11]))
	db = -2
	*(*uint8)(unsafe.Add(a, uint32(da+int32(uint32(v)>>4)))) = uint8(db)
	if T == 0 {
		aw = v
		goto h
	}
	dc = 0
	dd = *(*int32)(unsafe.Add(a, _consts[4]))
	base.MemoryFill(m, dd+v, dc, T)
	aw = v
	goto h
W:
	c6 = 0
	ej = *(*int64)(unsafe.Add(a, _consts[38]))
	ek = *(*int64)(unsafe.Add(a, _consts[39]))
	b1 = ej + ek
	aN = int64(*(*uint32)(unsafe.Add(a, _consts[40])))
	el = *(*int64)(unsafe.Add(a, _consts[41]))
	if el < 51 {
		aP = aN
		goto bb
	}
	em = *(*int64)(unsafe.Add(a, _consts[42]))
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
	b6 = int64(*(*uint32)(unsafe.Add(a, _consts[35])))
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
	*(*int64)(unsafe.Add(a, _consts[38])) = 0
	Fn1781(m, b1)
	a = m.M
bm:
	if uint32(J) < 8193 {
		goto bn
	}
	c7 = Fn1782(m, J, 0)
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
	au = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(J+7)>>3))+uint32(_consts[34]))))
	c8 = Fn1780(m, au)
	a = m.M
	if c8 == 0 {
		goto a9
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(au<<1)+uint32(_consts[8]))))
	av = au * 12
	v = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[9])))
	c9 = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[10])))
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
	dn = *(*int32)(unsafe.Add(a, _consts[14]))
	if dn != 0 {
		goto bo
	}
	Fn1762(m)
	a = m.M
	goto t
bp:
	L = aA
	goto e
bq:
	dw = 0
	dx = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(x+16))) = dx
	*(*int32)(unsafe.Add(a, uint32(x))) = K
	es = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = int64(uint64(es) >> 20)
	dy = *(*int32)(unsafe.Add(a, _consts[37]))
	dz = Fn1732(m, dy, 33561946, x)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.G0 = x + 32
	goto bp
br:
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[9]))) = y + V
	ds = *(*int32)(unsafe.Add(a, _consts[11]))
	dt = -2
	*(*uint8)(unsafe.Add(a, uint32(ds+int32(uint32(y)>>4)))) = uint8(dt)
	if V == 0 {
		aA = y
		goto i
	}
	du = 0
	dv = *(*int32)(unsafe.Add(a, _consts[4]))
	base.MemoryFill(m, dv+y, du, V)
	aA = y
	goto i
bo:
	do = 0
	eo = *(*int64)(unsafe.Add(a, _consts[38]))
	ep = *(*int64)(unsafe.Add(a, _consts[39]))
	ca = eo + ep
	aQ = int64(*(*uint32)(unsafe.Add(a, _consts[40])))
	eq = *(*int64)(unsafe.Add(a, _consts[41]))
	if eq < 51 {
		aS = aQ
		goto bs
	}
	er = *(*int64)(unsafe.Add(a, _consts[42]))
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
	cf = int64(*(*uint32)(unsafe.Add(a, _consts[35])))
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
	*(*int64)(unsafe.Add(a, _consts[38])) = 0
	Fn1781(m, ca)
	a = m.M
bD:
	if uint32(K) < 8193 {
		goto bE
	}
	dp = Fn1782(m, K, 0)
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
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(K+7)>>3))+uint32(_consts[34]))))
	dq = Fn1780(m, ay)
	a = m.M
	if dq == 0 {
		goto bq
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(ay<<1)+uint32(_consts[8]))))
	az = ay * 12
	y = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[9])))
	dr = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[10])))
	if uint32(dr) <= uint32(y) {
		K = V
		goto t
	}
	goto br
aT:
	e = L
	goto aU
r:
	dH = Fn1747(m, O)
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
	d1 = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*uint8)(unsafe.Add(a, uint32(d1+int32(uint32(c)>>4)))) = uint8(dS)
	goto c
G:
	if c&8191 != 0 {
		goto c
	}
	goto u
F:
	dV = 0
	dW = *(*int32)(unsafe.Add(a, _consts[43]))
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
func Fn541(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, an, ao, ap, aq, y, e, z, A, B, ar, as, C, f, D, E int64
	var F, G, H, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int64
	var aG, I, J, aH, aI, aJ, aK, o, K, aL, aM, aN, aO, aP, aQ, aR int64
	var p, aS, aT, L, N, aU, aV, q, aW, O, aX, aY, aZ, a0, P, Q int64
	var a1, a2, a3, a4, a5, a6 int64
	var a7, b, a8, h, r, a9, c, R, ba, S, s, bb, bc, bd, be, bf int32
	var bg, i, t, bh, d, T, bi, U, u, bj, bk, bl, bm, bn, bo, V int32
	var bp, W, X, v, j, bq, br, bs, bt, k, bu, bv, l, Y, Z, aa int32
	var bw, bx, by, ab, ac, bz, w, ad, bA, bB, bC, bD, ae, bE, bF, bG int32
	var af, ag, bH, n, bI, x, ah, bJ, bK, bL, bM int32
	var bN, bO, bP, bQ, bR, bS, ai, aj, bT, bU, bV, ak, al, am, bW float64
	g = 0
	a7 = m.G0
	b = a7 - 480
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = g
	a8 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a8 != 0 {
		goto l
	}
	an = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = ao
l:
	ap = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aq
	h = b + 464
	r = b + 336
	a9 = m.G0
	c = a9 - 48
	m.G0 = c
	R = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if R == 6 {
		goto m
	}
	if R != 33 {
		goto n
	}
	ba = 0
	S = *(*int32)(unsafe.Add(a, _consts[4]))
	bN = *(*float64)(unsafe.Add(a, uint32(r)))
	s = S + base.I32_trunc_sat_f64_u(bN)
	bb = *(*int32)(unsafe.Add(a, uint32(s)))
	if bb == ba {
		goto o
	}
	bc = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if bc != 0 {
		goto p
	}
o:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = y
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = y
d:
	A = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = B
	*(*int64)(unsafe.Add(a, uint32(c))) = B
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = A
	Fn726(m, h, c)
	a = m.M
g:
	m.G0 = c + 48
	bP = *(*float64)(unsafe.Add(a, uint32(b)+464))
	if base.F64_eq(bP, float64(0)) != 0 {
		goto q
	}
	ar = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = as
	i = b + 464
	t = b + 320
	bh = m.G0
	d = bh - 48
	m.G0 = d
	T = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if T == 6 {
		goto r
	}
	if T != 33 {
		goto s
	}
	bi = 0
	U = *(*int32)(unsafe.Add(a, _consts[4]))
	bQ = *(*float64)(unsafe.Add(a, uint32(t)))
	u = U + base.I32_trunc_sat_f64_u(bQ)
	bj = *(*int32)(unsafe.Add(a, uint32(u)))
	if bj == bi {
		goto t
	}
	bk = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if bk != 0 {
		goto u
	}
t:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = C
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = C
e:
	E = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = F
	*(*int64)(unsafe.Add(a, uint32(d))) = F
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = E
	Fn726(m, i, d)
	a = m.M
h:
	m.G0 = d + 48
	bS = *(*float64)(unsafe.Add(a, uint32(b)+464))
	if base.F64_eq(bS, float64(0)) != 0 {
		goto v
	}
	V = b + 432
	bp = 4
	W = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	X = int32(*(*uint16)(unsafe.Add(a, uint32(W<<1)+uint32(_consts[8]))))
	v = W * 12
	j = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[9])))
	bq = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[10])))
	if uint32(bq) <= uint32(j) {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[9]))) = j + X
	br = *(*int32)(unsafe.Add(a, _consts[11]))
	bs = 7
	*(*uint8)(unsafe.Add(a, uint32(br+int32(uint32(j)>>4)))) = uint8(bs)
	k = j
x:
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(V))) = base.F64_convert_i32_u(k)
	bu = 0
	bv = *(*int32)(unsafe.Add(a, _consts[4]))
	l = bv + k
	*(*uint16)(unsafe.Add(a, uint32(l)+2)) = uint16(bp)
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(bu)
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = 65536
	Y = k + 16
	Z = 2147483647
	if uint32(Y) < uint32(Z) {
		goto y
	}
	aa = Z
z:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aa
	G = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = G
	H = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = H
	at = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = G
	Fn807(m, b+416, b+304, b+288, 132808088)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ay
	Fn816(m, b+464, b+272, b+256)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(l1)))
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aB = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = az
	aD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aG
	Fn1703(m, l0, b+240, b+224, b+208, b+192)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	ai = *(*float64)(unsafe.Add(a, uint32(l3)))
	I = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aj = *(*float64)(unsafe.Add(a, uint32(l1)))
	J = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if J != 1 {
		goto A
	}
	if I != 1 {
		goto c
	}
	if base.F64_ne(ai, aj) != 0 {
		goto c
	}
b:
	m.G0 = b + 480
	return
m:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	be = *(*int32)(unsafe.Add(a, _consts[4]))
	bO = *(*float64)(unsafe.Add(a, uint32(r)))
	bf = *(*int32)(unsafe.Add(a, uint32(be+base.I32_trunc_sat_f64_u(bO))))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+uint32(_consts[23]))))
	*(*float64)(unsafe.Add(a, uint32(h))) = base.F64_convert_i32_u(int32(uint32(bg)>>4) & 1)
	goto g
n:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	goto g
p:
	bd = *(*int32)(unsafe.Add(a, uint32(s)+4))
	e = *(*int64)(unsafe.Add(a, uint32(S+bd)))
	if e == 0 {
		z = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = z
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = z
		goto d
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
		goto d
	}
	if e&4398046511104 != 0 {
		Fn1739(m, c+32, e)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto d
i:
	Fn1758(m, 42, 5720)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn1758(m, 42, 38824)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn1758(m, 42, 38792)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	bm = *(*int32)(unsafe.Add(a, _consts[4]))
	bR = *(*float64)(unsafe.Add(a, uint32(t)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm+base.I32_trunc_sat_f64_u(bR))))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+uint32(_consts[23]))))
	*(*float64)(unsafe.Add(a, uint32(i))) = base.F64_convert_i32_u(int32(uint32(bo)>>4) & 1)
	goto h
s:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
	goto h
u:
	bl = *(*int32)(unsafe.Add(a, uint32(u)+4))
	f = *(*int64)(unsafe.Add(a, uint32(U+bl)))
	if f == 0 {
		D = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = D
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = D
		goto e
	}
	if !(18444492273895866367 < uint64(f)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = f
		goto e
	}
	if f&4398046511104 != 0 {
		Fn1739(m, d+32, f)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto e
w:
	bt = Fn1760(m, X, 7)
	a = m.M
	k = bt
	goto x
y:
	aa = Y
	goto z
a:
	return
c:
	o = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if o == 0 {
		goto i
	}
	if o != 7 {
		goto B
	}
	bT = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.I32_trunc_sat_f64_u(bT) == 0 {
		goto i
	}
B:
	w = base.I32_wrap_i64(o)
	K = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = K
	aL = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aL
	ad = base.I32_wrap_i64(K)
	if ad == 7 {
		goto j
	}
	if ad != 33 {
		goto C
	}
	aM = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aN
	Fn799(m, b+448, b+144)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+456))
	bU = *(*float64)(unsafe.Add(a, uint32(b)+448))
	p = aO
	ak = bU
D:
	if base.I32_wrap_i64(p) == 0 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = ak
E:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aT
	L = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = L
	N = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = N
	aU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = N
	Fn807(m, b+464, b+112, b+96, 132808088)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = q
	aW = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aW
	al = *(*float64)(unsafe.Add(a, uint32(b)+432))
	am = *(*float64)(unsafe.Add(a, uint32(b)+416))
	O = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if O != 1 {
		goto F
	}
	n = base.B2i32(q == 1) & base.F64_eq(al, am)
f:
	if base.B2i32(w != 33)&base.B2i32(uint32(w+-8) < 4294967294)|n != 1 {
		goto b
	}
	P = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = P
	Q = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = Q
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
	Fn807(m, b+400, b+48, b+32, 132808088)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+408))
	if x&-129 == 67 {
		goto b
	}
	if x < 6 {
		goto b
	}
	bW = *(*float64)(unsafe.Add(a, uint32(b)+400))
	ah = 0
	if base.B2i32(x != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bW) != ah) == ah {
		goto b
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b))) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a6
	Fn801(m, b+464, b+16, b)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto b
A:
	ab = base.I32_wrap_i64(I)
	ac = base.I32_wrap_i64(J)
	if ac&-129 != 67 {
		goto G
	}
	if ab&-129 == 67 {
		goto H
	}
G:
	if ac != ab {
		goto c
	}
	if base.I32_trunc_sat_f64_u(ai) != base.I32_trunc_sat_f64_u(aj) {
		goto c
	}
	goto b
H:
	aH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aK
	bz = Fn1850(m, b+176, b+160)
	a = m.M
	if bz != 0 {
		goto b
	}
	goto c
k:
	Fn714(m, b+464, w)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto E
j:
	bD = *(*int32)(unsafe.Add(a, _consts[4]))
	bV = *(*float64)(unsafe.Add(a, uint32(b)+464))
	ae = bD + base.I32_trunc_sat_f64_u(bV)
	aR = int64(*(*uint8)(unsafe.Add(a, uint32(ae)+5)))
	bE = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	p = aR
	ak = base.F64_convert_i32_s(bE)
	goto D
C:
	aP = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aQ
	Fn797(m, b+464, b+128)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+472))
	if bC != 7 {
		goto k
	}
	goto j
F:
	af = base.I32_wrap_i64(q)
	ag = base.I32_wrap_i64(O)
	if ag&-129 != 67 {
		goto I
	}
	if af&-129 == 67 {
		aX = *(*int64)(unsafe.Add(a, uint32(b)+440))
		*(*int64)(unsafe.Add(a, uint32(b)+88)) = aX
		aY = *(*int64)(unsafe.Add(a, uint32(b)+432))
		*(*int64)(unsafe.Add(a, uint32(b)+80)) = aY
		aZ = *(*int64)(unsafe.Add(a, uint32(b)+416))
		*(*int64)(unsafe.Add(a, uint32(b)+64)) = aZ
		a0 = *(*int64)(unsafe.Add(a, uint32(b)+424))
		*(*int64)(unsafe.Add(a, uint32(b)+72)) = a0
		bH = Fn1850(m, b+80, b+64)
		a = m.M
		n = base.B2i32(bH != 0)
		goto f
	}
I:
	if ag != af {
		n = 0
		goto f
	}
	n = base.B2i32(base.I32_trunc_sat_f64_u(al) == base.I32_trunc_sat_f64_u(am))
	goto f
}
func Fn574(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn1860(m, b+240, b+16, b)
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
	Fn489(m, b+240, b+160)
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
	Fn489(m, b+224, b+144)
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
	Fn489(m, b+240, b+128)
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
	Fn489(m, b+224, b+112)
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
	Fn489(m, b+240, b+96)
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
	Fn489(m, b+224, b+80)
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
	Fn477(m, b+240, b+64)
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
	Fn477(m, b+240, b+48)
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
	Fn477(m, b+240, b+32)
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
func Fn585(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, Y, H, e, aY, aZ, a0, a1, a2, Z, a3, a4, a5, aa, ab, a6 int64
	var a7, ac, a8, a9, ba, bb, I, ad, bc, bd, be, ae, bf, bg, bh, bi int64
	var af, bj, bk, bl, bm, bn, bo, ag, p, bp, bq, br, ah, bs, bt, ai int64
	var q, bu, bv, bw, aj int64
	var bx, b, by, J, bz, ak, bA, bB, bC, al, am, bD, an, w, bE, x int32
	var y, ao, r, ap, aq, s, K, bF, L, N, bG, ar, as, bH, bI, bJ int32
	var bK, at, t, bL, bM, au, bN, O, bO, z, l, bP, f, av, bQ, P int32
	var aw, ax, Q, ay, az, bR, bS, bT, g, A, bU, h, aA, bV, R, aB int32
	var aC, S, aD, aE, bW, bX, bY, i, bZ int32
	var b0, aF, B, b1, C, j, aG, b2, n, T, aH, aI, D, aJ, aK, c float64
	var aL, b3, b4, o, U, aM, aN, V, E, F, aO, G, W, X, aP, aQ float64
	var aR, aS, u, aT, b5, aU, aV, v, aW, b6, aX, d float64
	_, _, _ = bL, bQ, bV
	k = 0
	bx = m.G0
	b = bx - 352
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	by = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if by != 0 {
		goto x
	}
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = Y
	*(*int64)(unsafe.Add(a, uint32(l3))) = Y
x:
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if H == 0 {
		goto l
	}
	if H != 7 {
		goto y
	}
	b0 = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(b0) == 0 {
		goto l
	}
y:
	J = base.I32_wrap_i64(H)
	if uint32(J+-1) < 2 {
		goto m
	}
	if J == 195 {
		goto m
	}
	if J != 67 {
		goto z
	}
m:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e
	aY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aZ
	Fn896(m, b+304, b+240, b+224, b+208)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto d
	}
A:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a2
	Z = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = Z
	aF = *(*float64)(unsafe.Add(a, uint32(b)+288))
	ak = base.I32_wrap_i64(Z)
	if ak != 72 {
		goto B
	}
	bA = *(*int32)(unsafe.Add(a, _consts[4]))
	bB = *(*int32)(unsafe.Add(a, uint32(bA+base.I32_trunc_sat_f64_u(aF))))
	c = base.F64_convert_i32_u(bB)
e:
	aL = float64(0)
	if base.F64_eq(c, aL) != 0 {
		d = aL
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bJ != 1 {
		goto C
	}
	b3 = *(*float64)(unsafe.Add(a, uint32(l3)))
	o = b3
D:
	U = float64(0)
	if base.F64_gt(o, U)|base.F64_lt(o, U) != 1 {
		E = U
		goto n
	}
	if base.F64_eq(base.F64_abs(o), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		V = o
		goto E
	}
	aM = float64(0)
	aN = base.F64_trunc(o)
	if base.F64_eq(aN, aM) != 0 {
		E = aM
		goto n
	}
	V = aN
E:
	if base.F64_eq(V, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto h
	}
	E = V
n:
	if base.F64_eq(E, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto F
	}
	F = E
G:
	if base.F64_lt(F, float64(0)) == 0 {
		G = F
		goto o
	}
	aO = base.F64_add(c, F)
	if base.F64_lt(aO, float64(0)) == 0 {
		G = aO
		goto o
	}
	G = float64(0)
o:
	if base.F64_lt(G, c) == 0 {
		goto h
	}
	W = *(*float64)(unsafe.Add(a, uint32(l2)))
	at = base.I32_trunc_sat_f64_u(W)
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	t = base.I32_wrap_i64(I)
	bL = base.B2i32(t&-129 == 67)
	X = G
H:
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = X
	ad = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ad
	bc = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ad
	be = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = be
	Fn792(m, b+256, b+112, b+96)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto d
	}
	aP = *(*float64)(unsafe.Add(a, uint32(b)+256))
	ae = *(*int64)(unsafe.Add(a, uint32(b)+264))
	if ae != 1 {
		goto I
	}
	if I != 1 {
		goto f
	}
	if base.F64_ne(aP, W) != 0 {
		goto f
	}
	d = float64(1)
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = d
	m.G0 = b + 352
	return
l:
	Fn1758(m, 42, 5200)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a1
	goto A
d:
	return
B:
	if 11 < uint32(ak+-80) {
		goto J
	}
	bC = *(*int32)(unsafe.Add(a, _consts[4]))
	al = *(*int32)(unsafe.Add(a, uint32(bC+base.I32_trunc_sat_f64_u(aF))))
	if al != -1 {
		as = al
		goto K
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a4
	am = b + 144
	B = float64(0)
	bD = 0
	an = *(*int32)(unsafe.Add(a, _consts[4]))
	b1 = *(*float64)(unsafe.Add(a, uint32(am)))
	w = an + base.I32_trunc_sat_f64_u(b1)
	bE = *(*int32)(unsafe.Add(a, uint32(w)+4))
	x = *(*int32)(unsafe.Add(a, uint32(w)+8))
	y = *(*int32)(unsafe.Add(a, uint32(an+(bE-x)+-4)))
	if y < bD {
		j = B
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(w)))
	if -1 < ao {
		N = ao
		goto p
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(am)+8))
	r = base.I32_wrap_i64(a5)
	if 83 <= r {
		goto L
	}
	s = 1
i:
	K = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if -1 < K {
		goto M
	}
	if y < x {
		j = B
		goto g
	}
	C = base.F64_floor(base.F64_div(base.F64_convert_i32_s(y-x), base.F64_convert_i32_u(s)))
	if base.F64_gt(C, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(C, float64(2.147483648e+09)) == 0 {
		goto q
	}
	L = base.I32_trunc_sat_f64_s(C)
N:
	if L < 0 {
		j = B
		goto g
	}
	N = L
p:
	j = base.F64_convert_i32_u(N)
g:
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto r
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto r
	}
	ar = base.I32_trunc_sat_f64_s(j)
O:
	as = ar
K:
	c = base.F64_convert_i32_s(as)
	goto e
J:
	aa = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aa
	ab = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ab
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ab
	Fn789(m, b+336, b+192, b+176)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto d
	}
	aG = *(*float64)(unsafe.Add(a, uint32(b)+336))
	ac = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ac
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = aG
	if base.I32_wrap_i64(ac) == 1 {
		n = aG
		goto P
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a9
	Fn477(m, b+336, b+160)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto d
	}
	b2 = *(*float64)(unsafe.Add(a, uint32(b)+336))
	n = b2
P:
	T = float64(0)
	if base.F64_gt(n, T)|base.F64_lt(n, T) != 1 {
		c = T
		goto e
	}
	if base.F64_eq(base.F64_abs(n), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		D = n
		goto Q
	}
	aH = float64(0)
	aI = base.F64_trunc(n)
	if base.F64_eq(aI, aH) != 0 {
		c = aH
		goto e
	}
	D = aI
Q:
	aJ = float64(0)
	if base.F64_le(D, aJ) != 0 {
		c = aJ
		goto e
	}
	aK = float64(9.007199254740991e+15)
	if base.F64_gt(D, aK) != 0 {
		c = aK
		goto e
	}
	c = D
	goto e
L:
	if !(85 <= uint32(r)) {
		s = 2
		goto i
	}
	if !(87 <= uint32(r)) {
		s = 4
		goto i
	}
	if r == 90 {
		goto R
	}
	ap = 8
S:
	if r == 89 {
		goto T
	}
	aq = ap
U:
	s = aq
	goto i
R:
	ap = 4
	goto S
T:
	aq = 2
	goto U
q:
	bF = Fn1747(m, C)
	a = m.M
	L = bF
	goto N
M:
	if K*s+x <= y {
		N = K
		goto p
	}
	j = B
	goto g
r:
	bG = Fn1747(m, j)
	a = m.M
	ar = bG
	goto O
C:
	ba = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bb
	Fn477(m, b+336, b+128)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto d
	}
	b4 = *(*float64)(unsafe.Add(a, uint32(b)+336))
	o = b4
	goto D
h:
	d = float64(0)
	goto a
F:
	F = float64(0)
	goto G
f:
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+256))
	af = *(*int64)(unsafe.Add(a, uint32(b)+264))
	if af != 1 {
		goto V
	}
	if I != 1 {
		goto j
	}
	if base.F64_ne(aQ, W) != 0 {
		goto j
	}
	d = float64(1)
	goto a
I:
	au = base.I32_wrap_i64(ae)
	if au&-129 != 67 {
		goto W
	}
	if t&-129 == 67 {
		goto X
	}
W:
	if au != t {
		goto f
	}
	if base.I32_trunc_sat_f64_u(aP) != at {
		goto f
	}
	d = float64(1)
	goto a
X:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bi
	bN = Fn1850(m, b+80, b+64)
	a = m.M
	if bN == 0 {
		goto f
	}
	d = float64(1)
	goto a
k:
	aX = base.F64_add(X, float64(1))
	if base.F64_lt(aX, c) != 0 {
		X = aX
		goto H
	}
	goto h
j:
	bn = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bo
	z = b + 336
	l = b + 16
	bP = m.G0
	f = bP - 32
	m.G0 = f
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 2
	ag = int64(*(*uint32)(unsafe.Add(a, uint32(l)+8)))
	if ag == 1 {
		goto Y
	}
	aR = float64(0)
Z:
	*(*float64)(unsafe.Add(a, uint32(z))) = aR
	if ag != 1 {
		goto aa
	}
	aS = *(*float64)(unsafe.Add(a, uint32(l)))
	p = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = p
	bp = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(f))) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = br
	av = Fn1863(m, f+16, f)
	a = m.M
	if av != 2 {
		g = av
		goto b
	}
	bQ = base.B2i32(base.I32_wrap_i64(p) == 2)
	if base.I32_wrap_i64(p) == 2 {
		goto ab
	}
	u = aS
ac:
	if base.I32_wrap_i64(p) == 2 {
		goto ad
	}
	ah = p
ae:
	P = base.I32_wrap_i64(ah)
	aw = P & -129
	if aw != 67 {
		goto s
	}
	if P != 1 {
		goto s
	}
	if base.F64_eq(u, float64(0)) != 0 {
		goto af
	}
	g = 0
b:
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 2
	if g != 0 {
		goto ag
	}
	aT = float64(1)
ah:
	*(*float64)(unsafe.Add(a, uint32(z))) = aT
aa:
	m.G0 = f + 32
	b5 = *(*float64)(unsafe.Add(a, uint32(b)+336))
	if base.F64_eq(b5, float64(0)) != 0 {
		goto k
	}
	bs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bt
	A = b + 336
	bU = m.G0
	h = bU - 32
	m.G0 = h
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 2
	ai = int64(*(*uint32)(unsafe.Add(a, uint32(b)+8)))
	if ai == 1 {
		goto ai
	}
	aU = float64(0)
aj:
	*(*float64)(unsafe.Add(a, uint32(A))) = aU
	if ai != 1 {
		goto ak
	}
	aV = *(*float64)(unsafe.Add(a, uint32(b)))
	q = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = q
	bu = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(h))) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = bw
	aA = Fn1863(m, h+16, h)
	a = m.M
	if aA != 2 {
		i = aA
		goto c
	}
	bV = base.B2i32(base.I32_wrap_i64(q) == 2)
	if base.I32_wrap_i64(q) == 2 {
		goto al
	}
	v = aV
am:
	if base.I32_wrap_i64(q) == 2 {
		goto an
	}
	aj = q
ao:
	R = base.I32_wrap_i64(aj)
	aB = R & -129
	if aB != 67 {
		goto t
	}
	if R != 1 {
		goto t
	}
	if base.F64_eq(v, float64(0)) != 0 {
		goto ap
	}
	i = 0
c:
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 2
	if i != 0 {
		goto aq
	}
	aW = float64(1)
ar:
	*(*float64)(unsafe.Add(a, uint32(A))) = aW
ak:
	m.G0 = h + 32
	b6 = *(*float64)(unsafe.Add(a, uint32(b)+336))
	if base.F64_eq(b6, float64(0)) != 0 {
		goto k
	}
	d = float64(1)
	goto a
V:
	O = base.I32_wrap_i64(af)
	if O&-129 != 67 {
		goto as
	}
	if t&-129 == 67 {
		goto at
	}
as:
	if O != t {
		goto u
	}
	if base.I32_trunc_sat_f64_u(aQ) == at {
		d = float64(1)
		goto a
	}
u:
	if O != 1 {
		goto k
	}
	goto j
at:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bm
	bO = Fn1850(m, b+48, b+32)
	a = m.M
	if bO == 0 {
		goto u
	}
	d = float64(1)
	goto a
Y:
	aR = float64(1)
	goto Z
ab:
	u = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(aS))
	goto ac
v:
	bR = 0
	bS = *(*int32)(unsafe.Add(a, _consts[4]))
	bT = *(*int32)(unsafe.Add(a, uint32(bS+az)))
	g = base.B2i32(bT == bR)
	goto b
s:
	Q = 0
	if P != 1 {
		g = Q
		goto b
	}
	if aw != 67 {
		g = Q
		goto b
	}
	if base.F64_ne(u, float64(0)) != 0 {
		g = Q
		goto b
	}
	ay = base.I32_trunc_sat_f64_u(u)
	if ay != 0 {
		az = ay
		goto v
	}
	g = 1
	goto b
ad:
	ah = 1
	goto ae
af:
	ax = base.I32_trunc_sat_f64_u(u)
	if ax != 0 {
		az = ax
		goto v
	}
	g = 1
	goto b
ag:
	aT = float64(0)
	goto ah
ai:
	aU = float64(1)
	goto aj
al:
	v = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(aV))
	goto am
w:
	bW = 0
	bX = *(*int32)(unsafe.Add(a, _consts[4]))
	bY = *(*int32)(unsafe.Add(a, uint32(bX+aE)))
	i = base.B2i32(bY == bW)
	goto c
t:
	S = 0
	if R != 1 {
		i = S
		goto c
	}
	if aB != 67 {
		i = S
		goto c
	}
	if base.F64_ne(v, float64(0)) != 0 {
		i = S
		goto c
	}
	aD = base.I32_trunc_sat_f64_u(v)
	if aD != 0 {
		aE = aD
		goto w
	}
	i = 1
	goto c
an:
	aj = 1
	goto ao
ap:
	aC = base.I32_trunc_sat_f64_u(v)
	if aC != 0 {
		aE = aC
		goto w
	}
	i = 1
	goto c
aq:
	aW = float64(0)
	goto ar
}
func Fn588(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var i, F, w, e, an, ao, ap, aq, ar, G, as, at, au, H, I, av int64
	var aw, J, ax, ay, o, K, az, aA, aB, L, N, aC, aD, aE, O, aF int64
	var aG, aH, P, aI, aJ, aK, aL int64
	var aM, b, aN, x, aO, Q, aP, aQ, aR, R, S, aS, T, p, aT, q int32
	var r, U, l, V, W, n, y, aU, z, A, aV, X, Y, aW, aX, aY int32
	var aZ, a0, a1, a2, Z, a3, a4, aa, a5, a6 int32
	var a7, ab, s, a8, t, f, ac, a9, j, B, ad, ae, u, af, ag, c float64
	var ba, C, D, bb, bc, k, E, ah, ai, d, v, aj, g, bd, ak, al float64
	var am, h float64
	i = 0
	aM = m.G0
	b = aM - 400
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = i
	aN = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aN != 0 {
		goto n
	}
	F = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(l3))) = F
n:
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if w == 0 {
		goto h
	}
	if w != 7 {
		goto o
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(a7) == 0 {
		goto h
	}
o:
	x = base.I32_wrap_i64(w)
	if uint32(x+-1) < 2 {
		goto i
	}
	if x == 195 {
		goto i
	}
	if x != 67 {
		goto p
	}
i:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e
	an = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ao
	Fn896(m, b+352, b+240, b+224, b+208)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
q:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ar
	G = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = G
	ab = *(*float64)(unsafe.Add(a, uint32(b)+336))
	Q = base.I32_wrap_i64(G)
	if Q != 72 {
		goto r
	}
	aP = *(*int32)(unsafe.Add(a, _consts[4]))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP+base.I32_trunc_sat_f64_u(ab))))
	c = base.F64_convert_i32_u(aQ)
b:
	if base.F64_eq(c, float64(0)) != 0 {
		h = float64(-1)
		goto c
	}
	aY = *(*int32)(unsafe.Add(a, _consts[4]))
	ba = *(*float64)(unsafe.Add(a, uint32(l4)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY+base.I32_trunc_sat_f64_u(ba))))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_s(aZ)
	o = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = o
	K = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = o
	az = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = az
	C = float64(-1)
	D = base.F64_add(c, C)
	a0 = Fn1861(m, b+128, b+112)
	a = m.M
	if a0 != 1 {
		d = D
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a1 != 1 {
		goto s
	}
	bb = *(*float64)(unsafe.Add(a, uint32(l3)))
	k = bb
t:
	E = float64(0)
	if base.F64_gt(k, E)|base.F64_lt(k, E) != 1 {
		d = E
		goto e
	}
	if base.F64_ne(base.F64_abs(k), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto u
	}
	d = k
e:
	if base.F64_eq(d, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		h = C
		goto c
	}
	if base.F64_ge(d, float64(0)) == 0 {
		goto v
	}
	if base.F64_gt(d, D) == 0 {
		v = d
		goto j
	}
	v = D
j:
	if base.F64_ge(v, float64(0)) == 0 {
		h = C
		goto c
	}
	aj = *(*float64)(unsafe.Add(a, uint32(l2)))
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	Z = base.I32_wrap_i64(L)
	g = v
w:
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = g
	N = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = N
	aC = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = N
	aE = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aE
	Fn791(m, b+384, b+80, b+64)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	bd = *(*float64)(unsafe.Add(a, uint32(b)+384))
	if base.F64_eq(bd, float64(0)) != 0 {
		goto d
	}
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = g
	O = 1
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = O
	aF = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = O
	aH = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aH
	Fn792(m, b+256, b+48, b+32)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	ak = *(*float64)(unsafe.Add(a, uint32(b)+256))
	P = *(*int64)(unsafe.Add(a, uint32(b)+264))
	if P != 1 {
		goto x
	}
	if L != 1 {
		goto d
	}
	if base.F64_ne(ak, aj) != 0 {
		goto d
	}
	h = g
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = h
	m.G0 = b + 400
	return
h:
	Fn1758(m, 42, 5200)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aq
	goto q
a:
	return
r:
	if 11 < uint32(Q+-80) {
		goto y
	}
	aR = *(*int32)(unsafe.Add(a, _consts[4]))
	R = *(*int32)(unsafe.Add(a, uint32(aR+base.I32_trunc_sat_f64_u(ab))))
	if R != -1 {
		Y = R
		goto z
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = at
	S = b + 144
	s = float64(0)
	aS = 0
	T = *(*int32)(unsafe.Add(a, _consts[4]))
	a8 = *(*float64)(unsafe.Add(a, uint32(S)))
	p = T + base.I32_trunc_sat_f64_u(a8)
	aT = *(*int32)(unsafe.Add(a, uint32(p)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+8))
	r = *(*int32)(unsafe.Add(a, uint32(T+(aT-q)+-4)))
	if r < aS {
		f = s
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(p)))
	if -1 < U {
		A = U
		goto k
	}
	au = *(*int64)(unsafe.Add(a, uint32(S)+8))
	l = base.I32_wrap_i64(au)
	if 83 <= l {
		goto A
	}
	n = 1
g:
	y = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if -1 < y {
		goto B
	}
	if r < q {
		f = s
		goto f
	}
	t = base.F64_floor(base.F64_div(base.F64_convert_i32_s(r-q), base.F64_convert_i32_u(n)))
	if base.F64_gt(t, float64(-2.147483649e+09)) == 0 {
		goto l
	}
	if base.F64_lt(t, float64(2.147483648e+09)) == 0 {
		goto l
	}
	z = base.I32_trunc_sat_f64_s(t)
C:
	if z < 0 {
		f = s
		goto f
	}
	A = z
k:
	f = base.F64_convert_i32_u(A)
f:
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto m
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto m
	}
	X = base.I32_trunc_sat_f64_s(f)
D:
	Y = X
z:
	c = base.F64_convert_i32_s(Y)
	goto b
y:
	H = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = H
	I = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = I
	av = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = I
	Fn789(m, b+384, b+192, b+176)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	ac = *(*float64)(unsafe.Add(a, uint32(b)+384))
	J = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = J
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = ac
	if base.I32_wrap_i64(J) == 1 {
		j = ac
		goto E
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ay
	Fn477(m, b+384, b+160)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+384))
	j = a9
E:
	B = float64(0)
	if base.F64_gt(j, B)|base.F64_lt(j, B) != 1 {
		c = B
		goto b
	}
	if base.F64_eq(base.F64_abs(j), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		u = j
		goto F
	}
	ad = float64(0)
	ae = base.F64_trunc(j)
	if base.F64_eq(ae, ad) != 0 {
		c = ad
		goto b
	}
	u = ae
F:
	af = float64(0)
	if base.F64_le(u, af) != 0 {
		c = af
		goto b
	}
	ag = float64(9.007199254740991e+15)
	if base.F64_gt(u, ag) != 0 {
		c = ag
		goto b
	}
	c = u
	goto b
A:
	if !(85 <= uint32(l)) {
		n = 2
		goto g
	}
	if !(87 <= uint32(l)) {
		n = 4
		goto g
	}
	if l == 90 {
		goto G
	}
	V = 8
H:
	if l == 89 {
		goto I
	}
	W = V
J:
	n = W
	goto g
G:
	V = 4
	goto H
I:
	W = 2
	goto J
l:
	aU = Fn1747(m, t)
	a = m.M
	z = aU
	goto C
B:
	if y*n+q <= r {
		A = y
		goto k
	}
	f = s
	goto f
m:
	aV = Fn1747(m, f)
	a = m.M
	X = aV
	goto D
s:
	aA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aB
	Fn477(m, b+384, b+96)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	bc = *(*float64)(unsafe.Add(a, uint32(b)+384))
	k = bc
	goto t
u:
	ah = float64(0)
	ai = base.F64_trunc(k)
	if base.F64_eq(ai, ah) != 0 {
		d = ah
		goto e
	}
	d = ai
	goto e
v:
	v = base.F64_add(c, d)
	goto j
K:
	h = al
	goto c
d:
	al = float64(-1)
	am = base.F64_add(g, al)
	if base.F64_ge(am, float64(0)) != 0 {
		g = am
		goto w
	}
	goto K
x:
	aa = base.I32_wrap_i64(P)
	if aa&-129 != 67 {
		goto L
	}
	if Z&-129 == 67 {
		goto M
	}
L:
	if aa != Z {
		goto d
	}
	if base.I32_trunc_sat_f64_u(ak) != base.I32_trunc_sat_f64_u(aj) {
		goto d
	}
	h = g
	goto c
M:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aL
	a5 = Fn1850(m, b+16, b)
	a = m.M
	if a5 == 0 {
		goto d
	}
	h = g
	goto c
}
func Fn614(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = *(*int32)(unsafe.Add(a, _consts[4]))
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
	bs = *(*int32)(unsafe.Add(a, _consts[4]))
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
	c5 = *(*int32)(unsafe.Add(a, _consts[14]))
	if c5 != 0 {
		goto F
	}
	Fn1762(m)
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
	c1 = Fn1747(m, ap)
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
	c2 = Fn1747(m, f)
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
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(int32(int64(by)+int64(int32(19))))>>3))+uint32(_consts[34]))))
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(bA<<1)+uint32(_consts[8]))))
	aD = bA * 12
	k = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[9])))
	di = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[10])))
	if uint32(di) <= uint32(k) {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[9]))) = k + Z
	dj = 0
	dk = *(*int32)(unsafe.Add(a, _consts[11]))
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
	df = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(i+16))) = df
	*(*int32)(unsafe.Add(a, uint32(i))) = E
	eV = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = int64(uint64(eV) >> 20)
	dg = *(*int32)(unsafe.Add(a, _consts[37]))
	dh = Fn1732(m, dg, 33561946, i)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.G0 = i + 32
	goto X
Z:
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[9]))) = j + Y
	da = *(*int32)(unsafe.Add(a, _consts[11]))
	db = -2
	*(*uint8)(unsafe.Add(a, uint32(da+int32(uint32(j)>>4)))) = uint8(db)
	if Y == 0 {
		aC = j
		goto i
	}
	dc = 0
	dd = *(*int32)(unsafe.Add(a, _consts[4]))
	base.MemoryFill(m, dd+j, dc, Y)
	aC = j
	goto i
F:
	c6 = 0
	eR = *(*int64)(unsafe.Add(a, _consts[38]))
	eS = *(*int64)(unsafe.Add(a, _consts[39]))
	b5 = eR + eS
	a8 = int64(*(*uint32)(unsafe.Add(a, _consts[40])))
	eT = *(*int64)(unsafe.Add(a, _consts[41]))
	if eT < 51 {
		ba = a8
		goto aa
	}
	eU = *(*int64)(unsafe.Add(a, _consts[42]))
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
	ca = int64(*(*uint32)(unsafe.Add(a, _consts[35])))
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
	*(*int64)(unsafe.Add(a, _consts[38])) = 0
	Fn1781(m, b5)
	a = m.M
al:
	if uint32(E) < 8193 {
		goto am
	}
	c7 = Fn1782(m, E, 0)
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
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(E+7)>>3))+uint32(_consts[34]))))
	c8 = Fn1780(m, aA)
	a = m.M
	if c8 == 0 {
		goto Y
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(aA<<1)+uint32(_consts[8]))))
	aB = aA * 12
	j = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[9])))
	c9 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[10])))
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
	dn = *(*int32)(unsafe.Add(a, _consts[14]))
	if dn != 0 {
		goto an
	}
	Fn1762(m)
	a = m.M
	goto u
ao:
	G = aG
	goto c
ap:
	dw = 0
	dx = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(l+16))) = dx
	*(*int32)(unsafe.Add(a, uint32(l))) = F
	e0 = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = int64(uint64(e0) >> 20)
	dy = *(*int32)(unsafe.Add(a, _consts[37]))
	dz = Fn1732(m, dy, 33561946, l)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.G0 = l + 32
	goto ao
aq:
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[9]))) = n + aa
	ds = *(*int32)(unsafe.Add(a, _consts[11]))
	dt = -2
	*(*uint8)(unsafe.Add(a, uint32(ds+int32(uint32(n)>>4)))) = uint8(dt)
	if aa == 0 {
		aG = n
		goto j
	}
	du = 0
	dv = *(*int32)(unsafe.Add(a, _consts[4]))
	base.MemoryFill(m, dv+n, du, aa)
	aG = n
	goto j
an:
	do = 0
	eW = *(*int64)(unsafe.Add(a, _consts[38]))
	eX = *(*int64)(unsafe.Add(a, _consts[39]))
	ce = eW + eX
	bb = int64(*(*uint32)(unsafe.Add(a, _consts[40])))
	eY = *(*int64)(unsafe.Add(a, _consts[41]))
	if eY < 51 {
		bd = bb
		goto ar
	}
	eZ = *(*int64)(unsafe.Add(a, _consts[42]))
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
	cj = int64(*(*uint32)(unsafe.Add(a, _consts[35])))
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
	*(*int64)(unsafe.Add(a, _consts[38])) = 0
	Fn1781(m, ce)
	a = m.M
aC:
	if uint32(F) < 8193 {
		goto aD
	}
	dp = Fn1782(m, F, 0)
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
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(F+7)>>3))+uint32(_consts[34]))))
	dq = Fn1780(m, aE)
	a = m.M
	if dq == 0 {
		goto ap
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(aE<<1)+uint32(_consts[8]))))
	aF = aE * 12
	n = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[9])))
	dr = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[10])))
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
	Fn1758(m, 42, 37568)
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
	Fn577(m, b+64, b+16, b)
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
	dE = *(*int32)(unsafe.Add(a, _consts[14]))
	if dE != 0 {
		goto aM
	}
	Fn1762(m)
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
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bH+19)>>3))+uint32(_consts[34]))))
	af = int32(*(*uint16)(unsafe.Add(a, uint32(bJ<<1)+uint32(_consts[8]))))
	aO = bJ * 12
	s = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[9])))
	dR = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[10])))
	if uint32(dR) <= uint32(s) {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[9]))) = s + af
	dS = 0
	dT = *(*int32)(unsafe.Add(a, _consts[11]))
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
	dO = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(q+16))) = dO
	*(*int32)(unsafe.Add(a, uint32(q))) = I
	e8 = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = int64(uint64(e8) >> 20)
	dP = *(*int32)(unsafe.Add(a, _consts[37]))
	dQ = Fn1732(m, dP, 33561946, q)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.G0 = q + 32
	goto aT
aV:
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[9]))) = r + ae
	dJ = *(*int32)(unsafe.Add(a, _consts[11]))
	dK = -2
	*(*uint8)(unsafe.Add(a, uint32(dJ+int32(uint32(r)>>4)))) = uint8(dK)
	if ae == 0 {
		aN = r
		goto k
	}
	dL = 0
	dM = *(*int32)(unsafe.Add(a, _consts[4]))
	base.MemoryFill(m, dM+r, dL, ae)
	aN = r
	goto k
aM:
	dF = 0
	e4 = *(*int64)(unsafe.Add(a, _consts[38]))
	e5 = *(*int64)(unsafe.Add(a, _consts[39]))
	co = e4 + e5
	be = int64(*(*uint32)(unsafe.Add(a, _consts[40])))
	e6 = *(*int64)(unsafe.Add(a, _consts[41]))
	if e6 < 51 {
		bg = be
		goto aW
	}
	e7 = *(*int64)(unsafe.Add(a, _consts[42]))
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
	ct = int64(*(*uint32)(unsafe.Add(a, _consts[35])))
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
	*(*int64)(unsafe.Add(a, _consts[38])) = 0
	Fn1781(m, co)
	a = m.M
a7:
	if uint32(I) < 8193 {
		goto a8
	}
	dG = Fn1782(m, I, 0)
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
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(I+7)>>3))+uint32(_consts[34]))))
	dH = Fn1780(m, aL)
	a = m.M
	if dH == 0 {
		goto aU
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(aL<<1)+uint32(_consts[8]))))
	aM = aL * 12
	r = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[9])))
	dI = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[10])))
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
	dW = *(*int32)(unsafe.Add(a, _consts[14]))
	if dW != 0 {
		goto a9
	}
	Fn1762(m)
	a = m.M
	goto w
ba:
	K = aR
	goto d
bb:
	d5 = 0
	d6 = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(t+16))) = d6
	*(*int32)(unsafe.Add(a, uint32(t))) = J
	fd = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = int64(uint64(fd) >> 20)
	d7 = *(*int32)(unsafe.Add(a, _consts[37]))
	d8 = Fn1732(m, d7, 33561946, t)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	m.G0 = t + 32
	goto ba
bc:
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[9]))) = u + ag
	d1 = *(*int32)(unsafe.Add(a, _consts[11]))
	d2 = -2
	*(*uint8)(unsafe.Add(a, uint32(d1+int32(uint32(u)>>4)))) = uint8(d2)
	if ag == 0 {
		aR = u
		goto l
	}
	d3 = 0
	d4 = *(*int32)(unsafe.Add(a, _consts[4]))
	base.MemoryFill(m, d4+u, d3, ag)
	aR = u
	goto l
a9:
	dX = 0
	e9 = *(*int64)(unsafe.Add(a, _consts[38]))
	fa = *(*int64)(unsafe.Add(a, _consts[39]))
	cx = e9 + fa
	bh = int64(*(*uint32)(unsafe.Add(a, _consts[40])))
	fb = *(*int64)(unsafe.Add(a, _consts[41]))
	if fb < 51 {
		bj = bh
		goto bd
	}
	fc = *(*int64)(unsafe.Add(a, _consts[42]))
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
	cC = int64(*(*uint32)(unsafe.Add(a, _consts[35])))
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
	*(*int64)(unsafe.Add(a, _consts[38])) = 0
	Fn1781(m, cx)
	a = m.M
bo:
	if uint32(J) < 8193 {
		goto bp
	}
	dY = Fn1782(m, J, 0)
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
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(J+7)>>3))+uint32(_consts[34]))))
	dZ = Fn1780(m, aP)
	a = m.M
	if dZ == 0 {
		goto bb
	}
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(aP<<1)+uint32(_consts[8]))))
	aQ = aP * 12
	u = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[9])))
	d0 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[10])))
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
	ef = *(*int32)(unsafe.Add(a, _consts[14]))
	if ef != 0 {
		goto br
	}
	Fn1762(m)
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
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(int32(int64(bW)+int64(int32(19))))>>3))+uint32(_consts[34]))))
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(bY<<1)+uint32(_consts[8]))))
	a2 = bY * 12
	y = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[9])))
	es = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[10])))
	if uint32(es) <= uint32(y) {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[9]))) = y + ak
	et = 0
	eu = *(*int32)(unsafe.Add(a, _consts[11]))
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
	ep = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(w+16))) = ep
	*(*int32)(unsafe.Add(a, uint32(w))) = L
	fi = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = int64(uint64(fi) >> 20)
	eq = *(*int32)(unsafe.Add(a, _consts[37]))
	er = Fn1732(m, eq, 33561946, w)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	m.G0 = w + 32
	goto bv
bx:
	*(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[9]))) = x + aj
	ek = *(*int32)(unsafe.Add(a, _consts[11]))
	el = -2
	*(*uint8)(unsafe.Add(a, uint32(ek+int32(uint32(x)>>4)))) = uint8(el)
	if aj == 0 {
		a1 = x
		goto m
	}
	em = 0
	en = *(*int32)(unsafe.Add(a, _consts[4]))
	base.MemoryFill(m, en+x, em, aj)
	a1 = x
	goto m
br:
	eg = 0
	fe = *(*int64)(unsafe.Add(a, _consts[38]))
	ff = *(*int64)(unsafe.Add(a, _consts[39]))
	cG = fe + ff
	bk = int64(*(*uint32)(unsafe.Add(a, _consts[40])))
	fg = *(*int64)(unsafe.Add(a, _consts[41]))
	if fg < 51 {
		bm = bk
		goto by
	}
	fh = *(*int64)(unsafe.Add(a, _consts[42]))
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
	cL = int64(*(*uint32)(unsafe.Add(a, _consts[35])))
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
	*(*int64)(unsafe.Add(a, _consts[38])) = 0
	Fn1781(m, cG)
	a = m.M
bJ:
	if uint32(L) < 8193 {
		goto bK
	}
	eh = Fn1782(m, L, 0)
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
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(L+7)>>3))+uint32(_consts[34]))))
	ei = Fn1780(m, aZ)
	a = m.M
	if ei == 0 {
		goto bw
	}
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(aZ<<1)+uint32(_consts[8]))))
	a0 = aZ * 12
	x = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[9])))
	ej = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[10])))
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
	ex = *(*int32)(unsafe.Add(a, _consts[14]))
	if ex != 0 {
		goto bL
	}
	Fn1762(m)
	a = m.M
	goto y
bM:
	O = a5
	goto e
bN:
	eG = 0
	eH = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(z+16))) = eH
	*(*int32)(unsafe.Add(a, uint32(z))) = N
	fn = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = int64(uint64(fn) >> 20)
	eI = *(*int32)(unsafe.Add(a, _consts[37]))
	eJ = Fn1732(m, eI, 33561946, z)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.G0 = z + 32
	goto bM
bO:
	*(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[9]))) = A + al
	eC = *(*int32)(unsafe.Add(a, _consts[11]))
	eD = -2
	*(*uint8)(unsafe.Add(a, uint32(eC+int32(uint32(A)>>4)))) = uint8(eD)
	if al == 0 {
		a5 = A
		goto n
	}
	eE = 0
	eF = *(*int32)(unsafe.Add(a, _consts[4]))
	base.MemoryFill(m, eF+A, eE, al)
	a5 = A
	goto n
bL:
	ey = 0
	fj = *(*int64)(unsafe.Add(a, _consts[38]))
	fk = *(*int64)(unsafe.Add(a, _consts[39]))
	cP = fj + fk
	bn = int64(*(*uint32)(unsafe.Add(a, _consts[40])))
	fl = *(*int64)(unsafe.Add(a, _consts[41]))
	if fl < 51 {
		bp = bn
		goto bP
	}
	fm = *(*int64)(unsafe.Add(a, _consts[42]))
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
	cU = int64(*(*uint32)(unsafe.Add(a, _consts[35])))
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
	*(*int64)(unsafe.Add(a, _consts[38])) = 0
	Fn1781(m, cP)
	a = m.M
b0:
	if uint32(N) < 8193 {
		goto b1
	}
	ez = Fn1782(m, N, 0)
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
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(N+7)>>3))+uint32(_consts[34]))))
	eA = Fn1780(m, a3)
	a = m.M
	if eA == 0 {
		goto bN
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(a3<<1)+uint32(_consts[8]))))
	a4 = a3 * 12
	A = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[9])))
	eB = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[10])))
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
func Fn615(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var dk, d, b, ay, by, bz, dl, bA, S, dm, T, U, bB, E, bC, bD int32
	var F, az, dn, aA, aB, do, bE, i, V, k, f, bF, dp, bG, bH, bI int32
	var dq, l, G, dr, ds, dt, aC, du, W, aD, n, dv, dw, dx, dy, dz int32
	var aE, dA, dB, dC, dD, bJ, X, aF, o, dE, dF, dG, dH, dI, p, H int32
	var dJ, dK, dL, aG, dM, Y, aH, q, dN, dO, dP, dQ, dR, aI, dS, dT int32
	var dU, dV, I, bK, Z, aa, bL, bM, r, aJ, bN, bO, dW, bP, bQ, dX int32
	var bR, ab, j, bS, aK, aL, s, ac, ad, bT, bU, g, t, J, c, dY int32
	var dZ, e, d0, ae, bV, d1, aM, bW, bX, bY, d2, u, K, d3, d4, d5 int32
	var aN, d6, af, aO, v, d7, d8, d9, ea, eb, aP, ec, ed, ee, ef, bZ int32
	var ag, aQ, w, eg, eh, ei, ej, ek, x, L, el, em, en, aR, eo, ah int32
	var aS, y, ep, eq, er, es, et, aT, eu, ev, ew, ex, N, b0, ai, aj int32
	var b1, b2, aU, b3, ey, b4, b5, b6, b7, ez, z, O, eA, eB, eC, aV int32
	var eD, ak, aW, A, eE, eF, eG, eH, eI, aX, eJ, eK, eL, eM, b8, al int32
	var aY, B, eN, eO, eP, eQ, eR, C, P, eS, eT, eU, aZ, eV, am, a0 int32
	var D, eW, eX, eY, eZ, e0, a1, e1, e2, e3, e4, Q, b9, ca, R, a2 int32
	var cb, cc, a3, a4, cd, an, ce, ao, e5, cf, e6, e7, e8, cg, a5, a6 int32
	var a7, a8, ch, e9, ci, cj, a9, ba, ck, cl, cm, cn, co, bb, bc, bd int32
	var cp, be, cq, ap, bf, fa, fb int32
	var fc, aq, fd, ar, h, fe float64
	var ff, fg, fh, cr, fi, fj, cs, bg, fk, fl, ct, cu, bh, cv, bi, cw int64
	var cx, as, cy, cz, cA, fm, fn, fo, cB, bj, fp, fq, cC, cD, bk, cE int64
	var bl, cF, cG, at, cH, cI, cJ, fr, fs, ft, fu, fv, cK, bm, fw, fx int64
	var cL, cM, bn, cN, bo, cO, cP, au, cQ, cR, cS, fy, fz, fA, cT, bp int64
	var fB, fC, cU, cV, bq, cW, br, cX, cY, av, cZ, c0, c1, fD, fE, fF int64
	var c2, bs, fG, fH, c3, c4, bt, c5, bu, c6, c7, aw, c8, c9, da, fI int64
	var fJ, fK, db, bv, fL, fM, dc, dd, bw, de, bx, df, dg, ax, dh, di int64
	var dj, fN int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ds, dA, dD, dK, dS, dV, d4, ec, ef, em, eu, ex, eB, eJ, eM, eT
	_, _ = e1, e4
	dk = m.G0
	d = dk - 48
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, _consts[4]))
	fc = *(*float64)(unsafe.Add(a, uint32(l1)))
	ay = base.I32_trunc_sat_f64_u(fc)
	by = *(*int32)(unsafe.Add(a, uint32(b+ay)))
	if by != -1 {
		i = by
		goto G
	}
	ff = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = fg
	bz = d + 16
	aq = float64(0)
	dl = 0
	bA = *(*int32)(unsafe.Add(a, _consts[4]))
	fd = *(*float64)(unsafe.Add(a, uint32(bz)))
	S = bA + base.I32_trunc_sat_f64_u(fd)
	dm = *(*int32)(unsafe.Add(a, uint32(S)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+8))
	U = *(*int32)(unsafe.Add(a, uint32(bA+(dm-T)+-4)))
	if U < dl {
		h = aq
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(S)))
	if -1 < bB {
		aB = bB
		goto p
	}
	fh = *(*int64)(unsafe.Add(a, uint32(bz)+8))
	E = base.I32_wrap_i64(fh)
	if 83 <= E {
		goto H
	}
	F = 1
f:
	az = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if -1 < az {
		goto I
	}
	if U < T {
		h = aq
		goto a
	}
	ar = base.F64_floor(base.F64_div(base.F64_convert_i32_s(U-T), base.F64_convert_i32_u(F)))
	if base.F64_gt(ar, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(ar, float64(2.147483648e+09)) == 0 {
		goto q
	}
	aA = base.I32_trunc_sat_f64_s(ar)
J:
	if aA < 0 {
		h = aq
		goto a
	}
	aB = aA
p:
	h = base.F64_convert_i32_u(aB)
a:
	if base.F64_gt(h, float64(-2.147483649e+09)) == 0 {
		goto r
	}
	if base.F64_lt(h, float64(2.147483648e+09)) == 0 {
		goto r
	}
	bE = base.I32_trunc_sat_f64_s(h)
K:
	i = bE
G:
	V = b + l0
	k = *(*int32)(unsafe.Add(a, uint32(V)+8))
	cr = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	f = *(*int32)(unsafe.Add(a, uint32(V)))
	bF = i + f + 2
	dp = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if bF <= dp {
		r = l0
		goto g
	}
	bG = bF << 1
	bH = bG << (uint(k) % 32)
	bI = int32(int64(bH) + int64(int32(12)))
	if uint32(bI) < 8193 {
		goto L
	}
	dq = m.G0
	l = dq - 32
	m.G0 = l
	G = bI
s:
	dr = *(*int32)(unsafe.Add(a, _consts[14]))
	if dr != 0 {
		goto M
	}
	Fn1762(m)
	a = m.M
	goto s
H:
	if !(85 <= uint32(E)) {
		F = 2
		goto f
	}
	if !(87 <= uint32(E)) {
		F = 4
		goto f
	}
	if E == 90 {
		goto N
	}
	bC = 8
O:
	if E == 89 {
		goto P
	}
	bD = bC
Q:
	F = bD
	goto f
N:
	bC = 4
	goto O
P:
	bD = 2
	goto Q
q:
	dn = Fn1747(m, ar)
	a = m.M
	aA = dn
	goto J
I:
	if az*F+T <= U {
		aB = az
		goto p
	}
	h = aq
	goto a
r:
	do = Fn1747(m, h)
	a = m.M
	bE = do
	goto K
g:
	if uint32(ay) < 2147483647 {
		goto R
	}
	aJ = 2147483647
S:
	bN = b + r
	if k == 0 {
		goto T
	}
	bO = 1
	dW = 34
	*(*uint16)(unsafe.Add(a, uint32(bN+f<<(uint(bO)%32))+12)) = uint16(dW)
	bP = f + bO
	if bP < f {
		goto U
	}
	bQ = bP
V:
	ac = 0
	ad = bQ
t:
	if i <= ac {
		be = r
		cq = k
		ap = ad
		goto u
	}
	bT = b + 12
	bU = b + aJ
	g = r
	t = ac
	J = k
	c = ad
W:
	if cr != 67 {
		goto X
	}
	dY = int32(*(*uint16)(unsafe.Add(a, uint32(bU+t<<1)+4)))
	e = dY
Y:
	if uint32(e) < 32 {
		goto h
	}
	if e == 34 {
		goto h
	}
	if e == 92 {
		goto h
	}
	if uint32(e+-57344) <= 4294965247 {
		goto v
	}
	fs = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(d))) = ft
	Fn939(m, d+32, d, t, e)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto Z
	}
	fe = *(*float64)(unsafe.Add(a, uint32(d)+32))
	if base.F64_eq(fe, float64(0)) != 0 {
		goto v
	}
h:
	ae = b + g
	*(*int32)(unsafe.Add(a, uint32(ae))) = c
	bV = i + 6 + c - t
	d1 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if bV <= d1 {
		aU = g
		goto i
	}
	aM = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	bW = bV << 1
	bX = bW << (uint(aM) % 32)
	bY = int32(int64(bX) + int64(int32(12)))
	if uint32(bY) < 8193 {
		goto aa
	}
	d2 = m.G0
	u = d2 - 32
	m.G0 = u
	K = bY
w:
	d3 = *(*int32)(unsafe.Add(a, _consts[14]))
	if d3 != 0 {
		goto ab
	}
	Fn1762(m)
	a = m.M
	goto w
b:
	bK = 2147483647
	if uint32(I) < uint32(bK) {
		goto ac
	}
	Z = bK
ad:
	aa = b + Z
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = bG
	*(*int32)(unsafe.Add(a, uint32(aa))) = f
	bL = f << (uint(k&31) % 32)
	if bL == 0 {
		r = Z
		goto g
	}
	bM = 12
	base.MemoryCopy(m, aa+bM, V+bM, bL)
	r = Z
	goto g
L:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(int32(int64(bH)+int64(int32(19))))>>3))+uint32(_consts[34]))))
	X = int32(*(*uint16)(unsafe.Add(a, uint32(bJ<<1)+uint32(_consts[8]))))
	aF = bJ * 12
	o = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[9])))
	dE = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[10])))
	if uint32(dE) <= uint32(o) {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[9]))) = o + X
	dF = 0
	dG = *(*int32)(unsafe.Add(a, _consts[11]))
	dH = 254
	*(*uint8)(unsafe.Add(a, uint32(dG+int32(uint32(o)>>4)))) = uint8(dH)
	if X == dF {
		I = o
		goto b
	}
	base.MemoryFill(m, b+o, int32(0), X)
	I = o
	goto b
af:
	I = aE
	goto b
ag:
	dA = 0
	dB = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(l+16))) = dB
	*(*int32)(unsafe.Add(a, uint32(l))) = G
	fm = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = int64(uint64(fm) >> 20)
	dC = *(*int32)(unsafe.Add(a, _consts[37]))
	dD = Fn1732(m, dC, 33561946, l)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.G0 = l + 32
	goto af
ah:
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[9]))) = n + W
	dw = *(*int32)(unsafe.Add(a, _consts[11]))
	dx = -2
	*(*uint8)(unsafe.Add(a, uint32(dw+int32(uint32(n)>>4)))) = uint8(dx)
	if W == 0 {
		aE = n
		goto j
	}
	dy = 0
	dz = *(*int32)(unsafe.Add(a, _consts[4]))
	base.MemoryFill(m, dz+n, dy, W)
	aE = n
	goto j
M:
	ds = 0
	fi = *(*int64)(unsafe.Add(a, _consts[38]))
	fj = *(*int64)(unsafe.Add(a, _consts[39]))
	cs = fi + fj
	bg = int64(*(*uint32)(unsafe.Add(a, _consts[40])))
	fk = *(*int64)(unsafe.Add(a, _consts[41]))
	if fk < 51 {
		bi = bg
		goto ai
	}
	fl = *(*int64)(unsafe.Add(a, _consts[42]))
	ct = fl << 1
	cu = 134217728
	if ct < cu {
		goto aj
	}
	bh = cu
ak:
	if bg < bh {
		goto al
	}
	cv = bg
am:
	bi = cv
ai:
	cw = 134217728
	cx = int64(*(*uint32)(unsafe.Add(a, _consts[35])))
	if uint64(cx) < uint64(cw) {
		goto an
	}
	as = 0
ao:
	cy = 1048576
	if uint64(cy) < uint64(as) {
		goto ap
	}
	cz = cy
aq:
	if uint64(as) < uint64(bi) {
		goto ar
	}
	cA = bi
as:
	if cs < cA {
		goto at
	}
	*(*int64)(unsafe.Add(a, _consts[38])) = 0
	Fn1781(m, cs)
	a = m.M
at:
	if uint32(G) < 8193 {
		goto au
	}
	dt = Fn1782(m, G, 0)
	a = m.M
	aE = dt
	goto j
aj:
	bh = ct
	goto ak
al:
	cv = bh
	goto am
an:
	as = int64(uint64(cw-cx) >> 2)
	goto ao
ap:
	cz = as
	goto aq
ar:
	cA = cz
	goto as
au:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(G+7)>>3))+uint32(_consts[34]))))
	du = Fn1780(m, aC)
	a = m.M
	if du == 0 {
		goto ag
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint32(aC<<1)+uint32(_consts[8]))))
	aD = aC * 12
	n = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[9])))
	dv = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[10])))
	if uint32(dv) <= uint32(n) {
		G = W
		goto s
	}
	goto ah
ae:
	dI = m.G0
	p = dI - 32
	m.G0 = p
	H = X
x:
	dJ = *(*int32)(unsafe.Add(a, _consts[14]))
	if dJ != 0 {
		goto av
	}
	Fn1762(m)
	a = m.M
	goto x
aw:
	I = aI
	goto b
ax:
	dS = 0
	dT = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(p+16))) = dT
	*(*int32)(unsafe.Add(a, uint32(p))) = H
	fr = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = int64(uint64(fr) >> 20)
	dU = *(*int32)(unsafe.Add(a, _consts[37]))
	dV = Fn1732(m, dU, 33561946, p)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.G0 = p + 32
	goto aw
ay:
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[9]))) = q + Y
	dO = *(*int32)(unsafe.Add(a, _consts[11]))
	dP = -2
	*(*uint8)(unsafe.Add(a, uint32(dO+int32(uint32(q)>>4)))) = uint8(dP)
	if Y == 0 {
		aI = q
		goto k
	}
	dQ = 0
	dR = *(*int32)(unsafe.Add(a, _consts[4]))
	base.MemoryFill(m, dR+q, dQ, Y)
	aI = q
	goto k
av:
	dK = 0
	fn = *(*int64)(unsafe.Add(a, _consts[38]))
	fo = *(*int64)(unsafe.Add(a, _consts[39]))
	cB = fn + fo
	bj = int64(*(*uint32)(unsafe.Add(a, _consts[40])))
	fp = *(*int64)(unsafe.Add(a, _consts[41]))
	if fp < 51 {
		bl = bj
		goto az
	}
	fq = *(*int64)(unsafe.Add(a, _consts[42]))
	cC = fq << 1
	cD = 134217728
	if cC < cD {
		goto aA
	}
	bk = cD
aB:
	if bj < bk {
		goto aC
	}
	cE = bj
aD:
	bl = cE
az:
	cF = 134217728
	cG = int64(*(*uint32)(unsafe.Add(a, _consts[35])))
	if uint64(cG) < uint64(cF) {
		goto aE
	}
	at = 0
aF:
	cH = 1048576
	if uint64(cH) < uint64(at) {
		goto aG
	}
	cI = cH
aH:
	if uint64(at) < uint64(bl) {
		goto aI
	}
	cJ = bl
aJ:
	if cB < cJ {
		goto aK
	}
	*(*int64)(unsafe.Add(a, _consts[38])) = 0
	Fn1781(m, cB)
	a = m.M
aK:
	if uint32(H) < 8193 {
		goto aL
	}
	dL = Fn1782(m, H, 0)
	a = m.M
	aI = dL
	goto k
aA:
	bk = cC
	goto aB
aC:
	cE = bk
	goto aD
aE:
	at = int64(uint64(cF-cG) >> 2)
	goto aF
aG:
	cI = at
	goto aH
aI:
	cJ = cI
	goto aJ
aL:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(H+7)>>3))+uint32(_consts[34]))))
	dM = Fn1780(m, aG)
	a = m.M
	if dM == 0 {
		goto ax
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(aG<<1)+uint32(_consts[8]))))
	aH = aG * 12
	q = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[9])))
	dN = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[10])))
	if uint32(dN) <= uint32(q) {
		H = Y
		goto x
	}
	goto ay
ac:
	Z = I
	goto ad
R:
	aJ = ay
	goto S
T:
	dX = 34
	*(*uint8)(unsafe.Add(a, uint32(bN+f)+12)) = uint8(dX)
	bR = f + 1
	if bR < f {
		goto aM
	}
	ab = bR
aN:
	if cr == 67 {
		ac = 0
		ad = ab
		goto t
	}
	if 1 <= i {
		goto aO
	}
	s = 0
c:
	ac = s
	ad = s + ab
	goto t
U:
	bQ = 2147483647
	goto V
aM:
	ab = 2147483647
	goto aN
aO:
	j = 0
aP:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+b+4+j))))
	aK = bS & 255
	if uint32(aK) < 32 {
		s = j
		goto c
	}
	if aK == 34 {
		s = j
		goto c
	}
	if aK == 92 {
		s = j
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(ab+r+b+12+j))) = uint8(bS)
	aL = j + 1
	if aL < i {
		j = aL
		goto aP
	}
	s = aL
	goto c
u:
	bf = b + be
	if cq == 0 {
		goto aQ
	}
	fa = 34
	*(*uint16)(unsafe.Add(a, uint32(bf+ap<<1)+12)) = uint16(fa)
aR:
	*(*int32)(unsafe.Add(a, uint32(bf))) = ap + 1
	m.G0 = d + 48
	return be
aS:
	be = bb
	cq = bc
	ap = bd
	goto u
X:
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(bU+t)+4)))
	e = dZ
	goto Y
y:
	cp = t + 1
	if cp != i {
		g = bb
		t = cp
		J = bc
		c = bd
		goto W
	}
	goto aS
v:
	if J != 0 {
		goto z
	}
	if uint32(e) < 256 {
		goto z
	}
	b4 = b + g
	*(*int32)(unsafe.Add(a, uint32(b4))) = c
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	b6 = b5 << 1
	b7 = b6 + 12
	if uint32(b7) < 8193 {
		goto aT
	}
	ez = m.G0
	z = ez - 32
	m.G0 = z
	O = b7
A:
	eA = *(*int32)(unsafe.Add(a, _consts[14]))
	if eA != 0 {
		goto aU
	}
	Fn1762(m)
	a = m.M
	goto A
Z:
	return 0
i:
	b3 = Fn1048(m, aU, e)
	a = m.M
	ey = *(*int32)(unsafe.Add(a, uint32(b+b3)))
	bb = b3
	bc = J
	bd = ey
	goto y
d:
	b0 = 2147483647
	if uint32(N) < uint32(b0) {
		goto aV
	}
	ai = b0
aW:
	aj = b + ai
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = bW
	*(*int32)(unsafe.Add(a, uint32(aj))) = c
	b1 = c << (uint(aM&31) % 32)
	if b1 == 0 {
		aU = ai
		goto i
	}
	b2 = 12
	base.MemoryCopy(m, aj+b2, ae+b2, b1)
	aU = ai
	goto i
aa:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(int32(int64(bX)+int64(int32(19))))>>3))+uint32(_consts[34]))))
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(bZ<<1)+uint32(_consts[8]))))
	aQ = bZ * 12
	w = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[9])))
	eg = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[10])))
	if uint32(eg) <= uint32(w) {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[9]))) = w + ag
	eh = 0
	ei = *(*int32)(unsafe.Add(a, _consts[11]))
	ej = 254
	*(*uint8)(unsafe.Add(a, uint32(ei+int32(uint32(w)>>4)))) = uint8(ej)
	if ag == eh {
		N = w
		goto d
	}
	base.MemoryFill(m, b+w, int32(0), ag)
	N = w
	goto d
aY:
	N = aP
	goto d
aZ:
	ec = 0
	ed = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(u+16))) = ed
	*(*int32)(unsafe.Add(a, uint32(u))) = K
	fy = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = int64(uint64(fy) >> 20)
	ee = *(*int32)(unsafe.Add(a, _consts[37]))
	ef = Fn1732(m, ee, 33561946, u)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	m.G0 = u + 32
	goto aY
a0:
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[9]))) = v + af
	d8 = *(*int32)(unsafe.Add(a, _consts[11]))
	d9 = -2
	*(*uint8)(unsafe.Add(a, uint32(d8+int32(uint32(v)>>4)))) = uint8(d9)
	if af == 0 {
		aP = v
		goto l
	}
	ea = 0
	eb = *(*int32)(unsafe.Add(a, _consts[4]))
	base.MemoryFill(m, eb+v, ea, af)
	aP = v
	goto l
ab:
	d4 = 0
	fu = *(*int64)(unsafe.Add(a, _consts[38]))
	fv = *(*int64)(unsafe.Add(a, _consts[39]))
	cK = fu + fv
	bm = int64(*(*uint32)(unsafe.Add(a, _consts[40])))
	fw = *(*int64)(unsafe.Add(a, _consts[41]))
	if fw < 51 {
		bo = bm
		goto a1
	}
	fx = *(*int64)(unsafe.Add(a, _consts[42]))
	cL = fx << 1
	cM = 134217728
	if cL < cM {
		goto a2
	}
	bn = cM
a3:
	if bm < bn {
		goto a4
	}
	cN = bm
a5:
	bo = cN
a1:
	cO = 134217728
	cP = int64(*(*uint32)(unsafe.Add(a, _consts[35])))
	if uint64(cP) < uint64(cO) {
		goto a6
	}
	au = 0
a7:
	cQ = 1048576
	if uint64(cQ) < uint64(au) {
		goto a8
	}
	cR = cQ
a9:
	if uint64(au) < uint64(bo) {
		goto ba
	}
	cS = bo
bb:
	if cK < cS {
		goto bc
	}
	*(*int64)(unsafe.Add(a, _consts[38])) = 0
	Fn1781(m, cK)
	a = m.M
bc:
	if uint32(K) < 8193 {
		goto bd
	}
	d5 = Fn1782(m, K, 0)
	a = m.M
	aP = d5
	goto l
a2:
	bn = cL
	goto a3
a4:
	cN = bn
	goto a5
a6:
	au = int64(uint64(cO-cP) >> 2)
	goto a7
a8:
	cR = au
	goto a9
ba:
	cS = cR
	goto bb
bd:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(K+7)>>3))+uint32(_consts[34]))))
	d6 = Fn1780(m, aN)
	a = m.M
	if d6 == 0 {
		goto aZ
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(aN<<1)+uint32(_consts[8]))))
	aO = aN * 12
	v = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[9])))
	d7 = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[10])))
	if uint32(d7) <= uint32(v) {
		K = af
		goto w
	}
	goto a0
aX:
	ek = m.G0
	x = ek - 32
	m.G0 = x
	L = ag
B:
	el = *(*int32)(unsafe.Add(a, _consts[14]))
	if el != 0 {
		goto be
	}
	Fn1762(m)
	a = m.M
	goto B
bf:
	N = aT
	goto d
bg:
	eu = 0
	ev = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(x+16))) = ev
	*(*int32)(unsafe.Add(a, uint32(x))) = L
	fD = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = int64(uint64(fD) >> 20)
	ew = *(*int32)(unsafe.Add(a, _consts[37]))
	ex = Fn1732(m, ew, 33561946, x)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	m.G0 = x + 32
	goto bf
bh:
	*(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[9]))) = y + ah
	eq = *(*int32)(unsafe.Add(a, _consts[11]))
	er = -2
	*(*uint8)(unsafe.Add(a, uint32(eq+int32(uint32(y)>>4)))) = uint8(er)
	if ah == 0 {
		aT = y
		goto m
	}
	es = 0
	et = *(*int32)(unsafe.Add(a, _consts[4]))
	base.MemoryFill(m, et+y, es, ah)
	aT = y
	goto m
be:
	em = 0
	fz = *(*int64)(unsafe.Add(a, _consts[38]))
	fA = *(*int64)(unsafe.Add(a, _consts[39]))
	cT = fz + fA
	bp = int64(*(*uint32)(unsafe.Add(a, _consts[40])))
	fB = *(*int64)(unsafe.Add(a, _consts[41]))
	if fB < 51 {
		br = bp
		goto bi
	}
	fC = *(*int64)(unsafe.Add(a, _consts[42]))
	cU = fC << 1
	cV = 134217728
	if cU < cV {
		goto bj
	}
	bq = cV
bk:
	if bp < bq {
		goto bl
	}
	cW = bp
bm:
	br = cW
bi:
	cX = 134217728
	cY = int64(*(*uint32)(unsafe.Add(a, _consts[35])))
	if uint64(cY) < uint64(cX) {
		goto bn
	}
	av = 0
bo:
	cZ = 1048576
	if uint64(cZ) < uint64(av) {
		goto bp
	}
	c0 = cZ
bq:
	if uint64(av) < uint64(br) {
		goto br
	}
	c1 = br
bs:
	if cT < c1 {
		goto bt
	}
	*(*int64)(unsafe.Add(a, _consts[38])) = 0
	Fn1781(m, cT)
	a = m.M
bt:
	if uint32(L) < 8193 {
		goto bu
	}
	en = Fn1782(m, L, 0)
	a = m.M
	aT = en
	goto m
bj:
	bq = cU
	goto bk
bl:
	cW = bq
	goto bm
bn:
	av = int64(uint64(cX-cY) >> 2)
	goto bo
bp:
	c0 = av
	goto bq
br:
	c1 = c0
	goto bs
bu:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(L+7)>>3))+uint32(_consts[34]))))
	eo = Fn1780(m, aR)
	a = m.M
	if eo == 0 {
		goto bg
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(aR<<1)+uint32(_consts[8]))))
	aS = aR * 12
	y = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[9])))
	ep = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[10])))
	if uint32(ep) <= uint32(y) {
		L = ah
		goto B
	}
	goto bh
aV:
	ai = N
	goto aW
C:
	cn = c + 1
	if cn < c {
		goto bv
	}
	co = cn
bw:
	bb = cl
	bc = cm
	bd = co
	goto y
bx:
	*(*uint8)(unsafe.Add(a, uint32(b+g+c)+12)) = uint8(e)
	cl = g
	cm = 0
	goto C
D:
	*(*uint16)(unsafe.Add(a, uint32(b+ba+c<<1)+12)) = uint16(e)
	cl = ba
	cm = ck
	goto C
z:
	if J == 0 {
		goto bx
	}
	ba = g
	ck = J
	goto D
e:
	b9 = 1
	ca = 2147483647
	if uint32(Q) < uint32(ca) {
		goto by
	}
	R = ca
bz:
	a2 = b + R
	cb = 1
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = cb
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = b5
	*(*int32)(unsafe.Add(a, uint32(a2))) = c
	if c < cb {
		a9 = b9
		goto E
	}
	cc = c & 3
	if uint32(c) < 4 {
		a6 = 0
		goto bA
	}
	a3 = R
	a4 = g
	cd = 0
bB:
	an = b + a3
	ce = 12
	ao = b + a4
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(ao+ce))))
	*(*uint16)(unsafe.Add(a, uint32(an+ce))) = uint16(e5)
	cf = 14
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(ao+13))))
	*(*uint16)(unsafe.Add(a, uint32(an+cf))) = uint16(e6)
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(ao+cf))))
	*(*uint16)(unsafe.Add(a, uint32(an+16))) = uint16(e7)
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(ao+15))))
	*(*uint16)(unsafe.Add(a, uint32(an+18))) = uint16(e8)
	cg = 4
	a5 = cd + cg
	if c&2147483644 != a5 {
		a3 = a3 + 8
		a4 = a4 + cg
		cd = a5
		goto bB
	}
	if cc == 0 {
		a9 = b9
		goto E
	}
	a6 = a5
bA:
	a7 = bT + (g + a6)
	a8 = bT + (R + a6<<1)
	ch = cc
bC:
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	*(*uint16)(unsafe.Add(a, uint32(a8))) = uint16(e9)
	ci = 1
	cj = ch + -1
	if cj != 0 {
		a7 = a7 + ci
		a8 = a8 + 2
		ch = cj
		goto bC
	}
	a9 = ci
E:
	ba = R
	ck = a9
	goto D
aT:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b6+19)>>3))+uint32(_consts[34]))))
	al = int32(*(*uint16)(unsafe.Add(a, uint32(b8<<1)+uint32(_consts[8]))))
	aY = b8 * 12
	B = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[9])))
	eN = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[10])))
	if uint32(eN) <= uint32(B) {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[9]))) = B + al
	eO = 0
	eP = *(*int32)(unsafe.Add(a, _consts[11]))
	eQ = 254
	*(*uint8)(unsafe.Add(a, uint32(eP+int32(uint32(B)>>4)))) = uint8(eQ)
	if al == eO {
		Q = B
		goto e
	}
	base.MemoryFill(m, b+B, int32(0), al)
	Q = B
	goto e
bE:
	Q = aX
	goto e
bF:
	eJ = 0
	eK = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(z+16))) = eK
	*(*int32)(unsafe.Add(a, uint32(z))) = O
	fI = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = int64(uint64(fI) >> 20)
	eL = *(*int32)(unsafe.Add(a, _consts[37]))
	eM = Fn1732(m, eL, 33561946, z)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.G0 = z + 32
	goto bE
bG:
	*(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[9]))) = A + ak
	eF = *(*int32)(unsafe.Add(a, _consts[11]))
	eG = -2
	*(*uint8)(unsafe.Add(a, uint32(eF+int32(uint32(A)>>4)))) = uint8(eG)
	if ak == 0 {
		aX = A
		goto n
	}
	eH = 0
	eI = *(*int32)(unsafe.Add(a, _consts[4]))
	base.MemoryFill(m, eI+A, eH, ak)
	aX = A
	goto n
aU:
	eB = 0
	fE = *(*int64)(unsafe.Add(a, _consts[38]))
	fF = *(*int64)(unsafe.Add(a, _consts[39]))
	c2 = fE + fF
	bs = int64(*(*uint32)(unsafe.Add(a, _consts[40])))
	fG = *(*int64)(unsafe.Add(a, _consts[41]))
	if fG < 51 {
		bu = bs
		goto bH
	}
	fH = *(*int64)(unsafe.Add(a, _consts[42]))
	c3 = fH << 1
	c4 = 134217728
	if c3 < c4 {
		goto bI
	}
	bt = c4
bJ:
	if bs < bt {
		goto bK
	}
	c5 = bs
bL:
	bu = c5
bH:
	c6 = 134217728
	c7 = int64(*(*uint32)(unsafe.Add(a, _consts[35])))
	if uint64(c7) < uint64(c6) {
		goto bM
	}
	aw = 0
bN:
	c8 = 1048576
	if uint64(c8) < uint64(aw) {
		goto bO
	}
	c9 = c8
bP:
	if uint64(aw) < uint64(bu) {
		goto bQ
	}
	da = bu
bR:
	if c2 < da {
		goto bS
	}
	*(*int64)(unsafe.Add(a, _consts[38])) = 0
	Fn1781(m, c2)
	a = m.M
bS:
	if uint32(O) < 8193 {
		goto bT
	}
	eC = Fn1782(m, O, 0)
	a = m.M
	aX = eC
	goto n
bI:
	bt = c3
	goto bJ
bK:
	c5 = bt
	goto bL
bM:
	aw = int64(uint64(c6-c7) >> 2)
	goto bN
bO:
	c9 = aw
	goto bP
bQ:
	da = c9
	goto bR
bT:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(O+7)>>3))+uint32(_consts[34]))))
	eD = Fn1780(m, aV)
	a = m.M
	if eD == 0 {
		goto bF
	}
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(aV<<1)+uint32(_consts[8]))))
	aW = aV * 12
	A = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[9])))
	eE = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[10])))
	if uint32(eE) <= uint32(A) {
		O = ak
		goto A
	}
	goto bG
bD:
	eR = m.G0
	C = eR - 32
	m.G0 = C
	P = al
F:
	eS = *(*int32)(unsafe.Add(a, _consts[14]))
	if eS != 0 {
		goto bU
	}
	Fn1762(m)
	a = m.M
	goto F
bV:
	Q = a1
	goto e
bW:
	e1 = 0
	e2 = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(C+16))) = e2
	*(*int32)(unsafe.Add(a, uint32(C))) = P
	fN = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = int64(uint64(fN) >> 20)
	e3 = *(*int32)(unsafe.Add(a, _consts[37]))
	e4 = Fn1732(m, e3, 33561946, C)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	m.G0 = C + 32
	goto bV
bX:
	*(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[9]))) = D + am
	eX = *(*int32)(unsafe.Add(a, _consts[11]))
	eY = -2
	*(*uint8)(unsafe.Add(a, uint32(eX+int32(uint32(D)>>4)))) = uint8(eY)
	if am == 0 {
		a1 = D
		goto o
	}
	eZ = 0
	e0 = *(*int32)(unsafe.Add(a, _consts[4]))
	base.MemoryFill(m, e0+D, eZ, am)
	a1 = D
	goto o
bU:
	eT = 0
	fJ = *(*int64)(unsafe.Add(a, _consts[38]))
	fK = *(*int64)(unsafe.Add(a, _consts[39]))
	db = fJ + fK
	bv = int64(*(*uint32)(unsafe.Add(a, _consts[40])))
	fL = *(*int64)(unsafe.Add(a, _consts[41]))
	if fL < 51 {
		bx = bv
		goto bY
	}
	fM = *(*int64)(unsafe.Add(a, _consts[42]))
	dc = fM << 1
	dd = 134217728
	if dc < dd {
		goto bZ
	}
	bw = dd
b0:
	if bv < bw {
		goto b1
	}
	de = bv
b2:
	bx = de
bY:
	df = 134217728
	dg = int64(*(*uint32)(unsafe.Add(a, _consts[35])))
	if uint64(dg) < uint64(df) {
		goto b3
	}
	ax = 0
b4:
	dh = 1048576
	if uint64(dh) < uint64(ax) {
		goto b5
	}
	di = dh
b6:
	if uint64(ax) < uint64(bx) {
		goto b7
	}
	dj = bx
b8:
	if db < dj {
		goto b9
	}
	*(*int64)(unsafe.Add(a, _consts[38])) = 0
	Fn1781(m, db)
	a = m.M
b9:
	if uint32(P) < 8193 {
		goto ca
	}
	eU = Fn1782(m, P, 0)
	a = m.M
	a1 = eU
	goto o
bZ:
	bw = dc
	goto b0
b1:
	de = bw
	goto b2
b3:
	ax = int64(uint64(df-dg) >> 2)
	goto b4
b5:
	di = ax
	goto b6
b7:
	dj = di
	goto b8
ca:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(P+7)>>3))+uint32(_consts[34]))))
	eV = Fn1780(m, aZ)
	a = m.M
	if eV == 0 {
		goto bW
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(aZ<<1)+uint32(_consts[8]))))
	a0 = aZ * 12
	D = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[9])))
	eW = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[10])))
	if uint32(eW) <= uint32(D) {
		P = am
		goto F
	}
	goto bX
by:
	R = Q
	goto bz
bv:
	co = 2147483647
	goto bw
aQ:
	fb = 34
	*(*uint8)(unsafe.Add(a, uint32(bf+ap)+12)) = uint8(fb)
	goto aR
}
func Fn730(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, aa, g, p, A, e, B, ab, ac, C, D, ad, ae, q, E int64
	var af, ag, ah, ai, aj, ak, al, am, an, ao, ap, F, aq, ar, r, as int64
	var at, au, av, G, H, aw, ax, I, ay, az, J, aA, aB, K, aC, aD int64
	var s, aE, aF int64
	var aG, b, i, f, aH, aI, aJ, L, aK, aL, aM, N, aN, aO, aP, t int32
	var aQ, aR, aS, j, u, aT, aU, aV, v, O, aW, w, aX, aY, aZ, k int32
	var a0, a1, a2, a3, a4, a5, a6 int32
	var a7, a8, l, x, P, Q, R, S, T, y, U, n, a9, ba, bb, V float64
	var W, X, Y, z, bc, h, Z, o float64
	c = 0
	aG = m.G0
	b = aG - 400
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	i = *(*int32)(unsafe.Add(a, _consts[4]))
	a7 = *(*float64)(unsafe.Add(a, uint32(l1)))
	f = i + base.I32_trunc_sat_f64_u(a7)
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(aH) < 2 {
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(aI) < 2 {
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = *(*int64)(unsafe.Add(a, uint32(i+aJ)+8))
	if d == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(d) {
		goto l
	}
	x = base.F64_reinterpret_i64(d)
	p = 1
i:
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = x
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	if aK == 0 {
		goto m
	}
	aL = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aL != 0 {
		goto n
	}
m:
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = A
c:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ac
	C = 4675509369884901376
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = C
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = D
	ad = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = D
	Fn723(m, b+384, b+240, b+224)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	P = *(*float64)(unsafe.Add(a, uint32(b)+384))
	q = *(*int64)(unsafe.Add(a, uint32(b)+392))
	E = q & 4294967295
	if E != 0 {
		goto j
	}
	if base.I32_trunc_sat_f64_u(P) != 0 {
		goto j
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ai
	Fn616(m, l0, b+16, b)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
o:
	m.G0 = b + 400
	return
d:
	Fn1758(m, 42, 46744)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn1758(m, 42, 46680)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn1758(m, 42, 46608)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn1758(m, 42, 7248)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if d&4398046511104 == 0 {
		goto r
	}
	L = b + 384
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(L))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
	aa = *(*int64)(unsafe.Add(a, uint32(b)+392))
	a8 = *(*float64)(unsafe.Add(a, uint32(b)+384))
	l = a8
	g = aa
s:
	if g == 0 {
		goto b
	}
	if g != 7 {
		x = l
		p = g
		goto i
	}
	if base.I32_trunc_sat_f64_u(l) == 0 {
		goto b
	}
	x = l
	p = g
	goto i
r:
	l = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	g = int64(uint64(d)>>43) & 255
	goto s
n:
	aM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e = *(*int64)(unsafe.Add(a, uint32(i+aM)))
	if e == 0 {
		B = 0
		*(*int64)(unsafe.Add(a, uint32(b)+392)) = B
		*(*int64)(unsafe.Add(a, uint32(b)+384)) = B
		goto c
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(b)+392)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+384)) = e
		goto c
	}
	if e&4398046511104 != 0 {
		N = b + 384
		*(*int64)(unsafe.Add(a, uint32(N)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(N))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto c
a:
	return
j:
	if E != 6 {
		goto q
	}
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = q
	aj = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ap
	Fn1166(m, b+320, b+208, b+192, b+176, b+160)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if 1 < uint64(F+-1) {
		goto t
	}
	Q = *(*float64)(unsafe.Add(a, uint32(b)+320))
	R = float64(0)
	u = base.F64_gt(Q, R) | base.F64_lt(Q, R)
u:
	U = base.F64_convert_i32_s(u)
	if u != 0 {
		o = U
		goto e
	}
	n = U
v:
	as = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = av
	Fn809(m, b+288, b+128, b+112)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if aU != 0 {
		goto w
	}
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+288))
	if base.I32_trunc_sat_f64_u(a9) == 0 {
		o = n
		goto e
	}
w:
	G = 4663609355537481728
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = G
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = H
	aw = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = H
	Fn807(m, b+384, b+96, b+80, 378559351)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = I
	ay = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ay
	if base.I32_wrap_i64(I) != 2 {
		goto x
	}
	ba = *(*float64)(unsafe.Add(a, uint32(b)+320))
	if base.I32_trunc_sat_f64_u(ba) == 0 {
		goto p
	}
x:
	v = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if v&-129 == 67 {
		goto d
	}
	if v < 6 {
		goto d
	}
	bb = *(*float64)(unsafe.Add(a, uint32(b)+336))
	if base.B2i32(v == 7)&base.B2i32(base.I32_trunc_sat_f64_u(bb) == 0) != 0 {
		goto d
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = az
	J = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = J
	O = base.I32_wrap_i64(J)
	if O == 7 {
		goto k
	}
	if O != 33 {
		goto y
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aB
	Fn501(m, b+384, b+64)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if 1 < uint64(K+-1) {
		goto z
	}
	V = *(*float64)(unsafe.Add(a, uint32(b)+384))
	W = float64(0)
	h = base.F64_convert_i32_u(base.F64_gt(V, W) | base.F64_lt(V, W) ^ 1)
f:
	Z = float64(0)
	if base.F64_gt(h, Z)|base.F64_lt(h, Z) == 1 {
		goto d
	}
	o = n
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = o
	goto o
t:
	if base.B2i32(F == 0) != 0 {
		n = float64(0)
		goto v
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ar
	t = b + 144
	r = *(*int64)(unsafe.Add(a, uint32(t)+8))
	if r != 1 {
		goto A
	}
	S = *(*float64)(unsafe.Add(a, uint32(t)))
	T = float64(0)
	j = base.F64_gt(S, T) | base.F64_lt(S, T)
g:
	u = j
	goto u
A:
	y = *(*float64)(unsafe.Add(a, uint32(t)))
	if r&-129 == 67 {
		aQ = 0
		aR = *(*int32)(unsafe.Add(a, _consts[4]))
		aS = *(*int32)(unsafe.Add(a, uint32(aR+base.I32_trunc_sat_f64_u(y))))
		j = base.B2i32(aS != aQ)
		goto g
	}
	if r == 4 {
		j = base.F64_ne(y, float64(0))
		goto g
	}
	j = base.B2i32(base.I32_trunc_sat_f64_u(y) != 0)
	goto g
k:
	bc = *(*float64)(unsafe.Add(a, uint32(b)+368))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(i+base.I32_trunc_sat_f64_u(bc))+4)))
	h = base.F64_convert_i32_u(a2 & 1)
	goto f
y:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aF
	Fn797(m, b+368, b+32)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if a1 != 7 {
		o = n
		goto e
	}
	goto k
z:
	if base.B2i32(K == 0) != 0 {
		h = base.F64_convert_i32_u(int32(1))
		goto f
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aD
	w = b + 48
	s = *(*int64)(unsafe.Add(a, uint32(w)+8))
	if s != 1 {
		goto B
	}
	X = *(*float64)(unsafe.Add(a, uint32(w)))
	Y = float64(0)
	k = base.F64_gt(X, Y) | base.F64_lt(X, Y)
h:
	h = base.F64_convert_i32_u(base.B2i32(k == 0))
	goto f
B:
	z = *(*float64)(unsafe.Add(a, uint32(w)))
	if s&-129 == 67 {
		aX = 0
		aY = *(*int32)(unsafe.Add(a, _consts[4]))
		aZ = *(*int32)(unsafe.Add(a, uint32(aY+base.I32_trunc_sat_f64_u(z))))
		k = base.B2i32(aZ != aX)
		goto h
	}
	if s == 4 {
		k = base.F64_ne(z, float64(0))
		goto h
	}
	k = base.B2i32(base.I32_trunc_sat_f64_u(z) != 0)
	goto h
}
func Fn745(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var A, b, e, B, C, D, E, F, l, n, G, H, I, J, o, K int32
	var L, N, p, q, O, h, P, Q int32
	var i, R, r, s, d, t, S, T, u, U, f, v, c, V float64
	var W, X, Y, Z, aa, ab, ac, j, w, ad, ae, af, ag, ah, ai, aj int64
	var k, ak, g, x, al, am, an, ao, y, ap, aq, ar, as, at, au, av int64
	var aw, z, ax, ay, az, aA, aB, aC, aD, aE int64
	A = m.G0
	b = A - 288
	m.G0 = b
	i = *(*float64)(unsafe.Add(a, uint32(l1)))
	W = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	e = base.I32_wrap_i64(W)
	switch e {
	case 0:
		goto j
	default:
	case 7:
		goto k
	}
d:
	X = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Y
	Fn737(m, b+272, b+192)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+272))
	if base.F64_eq(R, float64(0)) != 0 {
		goto l
	}
	d = float64(32248)
b:
	Z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aa
	ab = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ab
	ac = *(*int64)(unsafe.Add(a, _consts[46]))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ac
	Fn789(m, b+272, b+176, b+160)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+272))
	j = *(*int64)(unsafe.Add(a, uint32(b)+280))
	l = base.I32_wrap_i64(j)
	if l|128 == 195 {
		goto m
	}
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = w
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ad
	n = base.I32_wrap_i64(w)
	if n == 7 {
		goto e
	}
	if n != 33 {
		goto n
	}
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = af
	Fn799(m, b+256, b+128)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+264))
	S = *(*float64)(unsafe.Add(a, uint32(b)+256))
	k = ag
	u = S
o:
	if base.I32_wrap_i64(k) != 0 {
		g = k
		f = u
		goto p
	}
q:
	Fn714(m, b+272, e)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+280))
	U = *(*float64)(unsafe.Add(a, uint32(b)+272))
	g = ak
	f = U
p:
	Fn714(m, b+224, 7)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = g
	x = *(*int64)(unsafe.Add(a, uint32(b)+232))
	v = *(*float64)(unsafe.Add(a, uint32(b)+224))
	if g != 1 {
		goto r
	}
	h = base.B2i32(x == 1) & base.F64_eq(f, v)
f:
	if base.B2i32(l|base.I32_trunc_sat_f64_u(t) == 0)&h != 1 {
		c = d
		goto a
	}
	switch e + -4 {
	case 0:
		goto s
	case 1:
		goto t
	default:
		c = d
	case 7:
		goto u
	case 8:
		goto v
	case 9:
		goto w
	case 10:
		goto x
	case 11:
		goto y
	case 24:
		goto z
	case 25:
		goto A
	case 26:
		goto B
	case 27:
		goto C
	case 28:
		goto D
	case 45:
		goto E
	case 46:
		goto F
	}
a:
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4674699029815230464
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = c
g:
	at = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aw
	Fn739(m, b+208, b+64, b+48)
	a = m.M
	V = *(*float64)(unsafe.Add(a, uint32(b)+208))
	z = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = 4664515353118769152
	if z&4294967167 == 67 {
		goto G
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ay
	Fn694(m, b+272, b+32)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aA
G:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b))) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aE
	Fn739(m, l0, b+16, b)
	a = m.M
h:
	m.G0 = b + 288
	return
k:
	if base.I32_trunc_sat_f64_u(i) != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4674582481582686208
	goto h
j:
	if base.I32_trunc_sat_f64_u(i) != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4674575884512919552
	goto h
c:
	return
l:
	if e != 6 {
		goto H
	}
	C = *(*int32)(unsafe.Add(a, _consts[4]))
	D = *(*int32)(unsafe.Add(a, uint32(C+base.I32_trunc_sat_f64_u(i))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[23]))))
	if E&7 == 1 {
		goto I
	}
	r = float64(32288)
J:
	d = r
	goto b
H:
	if 9 <= uint32(e+-40) {
		goto K
	}
	d = float64(32304)
	goto b
I:
	r = float64(32264)
	goto J
K:
	if e&-33 == 2 {
		d = float64(32320)
		goto b
	}
	s = float64(32232)
	switch e + -1 {
	case 0, 34:
		goto L
	case 1, 2, 3, 4, 5, 6, 7, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33:
		d = s
		goto b
	case 8:
		goto M
	case 9:
		goto N
	case 35:
		goto i
	default:
	}
	if e == 67 {
		goto i
	}
	if e != 195 {
		d = s
		goto b
	}
i:
	d = float64(32352)
	goto b
L:
	d = float64(32336)
	goto b
M:
	d = float64(32376)
	goto b
N:
	d = float64(32368)
	goto b
m:
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4674699029815230464
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	if j&4294967167 == 67 {
		goto g
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aq
	Fn694(m, b+272, b+144)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = as
	goto g
e:
	J = *(*int32)(unsafe.Add(a, _consts[4]))
	T = *(*float64)(unsafe.Add(a, uint32(b)+272))
	o = J + base.I32_trunc_sat_f64_u(T)
	aj = int64(*(*uint8)(unsafe.Add(a, uint32(o)+5)))
	K = *(*int32)(unsafe.Add(a, uint32(o)+8))
	k = aj
	u = base.F64_convert_i32_s(K)
	goto o
n:
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ai
	Fn797(m, b+272, b+112)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if I != 7 {
		goto q
	}
	goto e
r:
	p = base.I32_wrap_i64(x)
	q = base.I32_wrap_i64(g)
	if q&-129 != 67 {
		goto O
	}
	if p&-129 == 67 {
		al = *(*int64)(unsafe.Add(a, uint32(b)+280))
		*(*int64)(unsafe.Add(a, uint32(b)+104)) = al
		am = *(*int64)(unsafe.Add(a, uint32(b)+272))
		*(*int64)(unsafe.Add(a, uint32(b)+96)) = am
		an = *(*int64)(unsafe.Add(a, uint32(b)+224))
		*(*int64)(unsafe.Add(a, uint32(b)+80)) = an
		ao = *(*int64)(unsafe.Add(a, uint32(b)+232))
		*(*int64)(unsafe.Add(a, uint32(b)+88)) = ao
		O = Fn1850(m, b+96, b+80)
		a = m.M
		h = base.B2i32(O != 0)
		goto f
	}
O:
	if q != p {
		c = d
		goto a
	}
	h = base.B2i32(base.I32_trunc_sat_f64_u(f) == base.I32_trunc_sat_f64_u(v))
	goto f
F:
	c = float64(32608)
	goto a
E:
	c = float64(32584)
	goto a
A:
	c = float64(32560)
	goto a
y:
	c = float64(32544)
	goto a
x:
	c = float64(32520)
	goto a
w:
	c = float64(32504)
	goto a
s:
	c = float64(32488)
	goto a
t:
	c = float64(32472)
	goto a
D:
	c = float64(32456)
	goto a
z:
	c = float64(32440)
	goto a
B:
	c = float64(32424)
	goto a
C:
	c = float64(32408)
	goto a
u:
	c = float64(32400)
	goto a
v:
	c = float64(32392)
	goto a
}
func Fn773(m *base.Module, l0 int32) {
	a := m.M
	var ag, ah, b, k, r, ai, B, aj, ak, C, al, s, D, h, E, t int32
	var c, am, F, f, u, an, ao, d, v, w, ap, aq, x, y, ar, as int32
	var G, at, H, I, e, i, J, K, z, l, au, av, aw, n, o, ax int32
	var ay, az, A, L, aA, aB, aC, aD, aE, aF, aG, aH, aI int32
	var N, aJ, aK, O, P, aL, aM, aN, aO, aP, aQ, aR, Q, R, aS, aT int64
	var S, p, aU, aV, aW, T, q, aX, aY, aZ, U, V, W, X, Y, Z int64
	var aa, ab, ac, ad int64
	var a0, a1, a2, g, a3, a4, j, a5, ae, af float64
	_, _, _, _, _ = ag, ai, ak, am, ay
	ag = 0
	ah = m.G0
	b = ah - 464
	m.G0 = b
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = N
	k = *(*int32)(unsafe.Add(a, _consts[47]))
	r = *(*int32)(unsafe.Add(a, _consts[48]))
	if r <= k {
		goto d
	}
	a0 = *(*float64)(unsafe.Add(a, _consts[49]))
	if base.F64_eq(a0, float64(0)) != 0 {
		goto f
	}
	ai = 0
	B = *(*int32)(unsafe.Add(a, _consts[4]))
	a1 = *(*float64)(unsafe.Add(a, _consts[50]))
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(B+base.I32_trunc_sat_f64_u(a1)+k<<1)+4)))
	s = B
	D = aj
g:
	if D != 60 {
		goto d
	}
	h = k + 1
	*(*int32)(unsafe.Add(a, _consts[47])) = h
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = 0
	if r <= h {
		goto h
	}
	E = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	t = r
	c = h
	g = float64(0)
i:
	am = 0
	a3 = *(*float64)(unsafe.Add(a, _consts[50]))
	F = base.I32_trunc_sat_f64_u(a3)
	f = s + F
	a4 = *(*float64)(unsafe.Add(a, _consts[49]))
	u = base.F64_eq(a4, float64(0))
	if u != 0 {
		goto j
	}
	an = int32(*(*uint16)(unsafe.Add(a, uint32(f+c<<1)+4)))
	d = an
k:
	if d == 62 {
		goto l
	}
	if d&64512 != 55296 {
		goto m
	}
	v = 1
	w = c + v
	if t <= w {
		e = d
		j = g
		i = v
		goto b
	}
	if u != 0 {
		goto n
	}
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(f+w<<1)+4)))
	x = ap
o:
	if x&64512 != 56320 {
		e = d
		j = g
		i = v
		goto b
	}
	e = d<<10 + x + -56613888
	j = g
	i = 2
b:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aK
	Fn1056(m, b+448, e, b+192)
	a = m.M
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+448))
	if base.F64_eq(a5, float64(0)) != 0 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = 0
	J = 72
	K = int32(*(*uint16)(unsafe.Add(a, uint32(E<<1)+uint32(_consts[8]))))
	z = E * 12
	l = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[9])))
	au = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[10])))
	if uint32(au) <= uint32(l) {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[9]))) = l + K
	av = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*uint8)(unsafe.Add(a, uint32(av+int32(uint32(l)>>4)))) = uint8(J)
	n = l
r:
	o = s + n
	if e != 0 {
		goto s
	}
	O = -2243003720663040
t:
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = O
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = n + 16
	*(*int32)(unsafe.Add(a, uint32(o))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(n)
	P = 72
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = P
	aL = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aL
	Fn624(m, b+368, b+176)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aP
	Fn739(m, b+448, b+160, b+144)
	a = m.M
	ay = 0
	az = *(*int32)(unsafe.Add(a, _consts[47]))
	A = az + i
	*(*int32)(unsafe.Add(a, _consts[47])) = A
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aR
	L = *(*int32)(unsafe.Add(a, _consts[48]))
	if A < L {
		t = L
		c = A
		g = j
		goto i
	}
h:
	Q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = Q
	R = 4673647896699076608
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	Fn749(m, b, b+128)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ac = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ac
	ad = 4673676484001398784
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ad
	*(*int64)(unsafe.Add(a, uint32(b))) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ac
	Fn749(m, b, b)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aa = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aa
	ab = 4673658891815354368
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aa
	Fn749(m, b, b+112)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = Y
	Z = 4673658891815354368
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Y
	Fn749(m, b, b+208)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	W = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = W
	X = 4673658891815354368
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = W
	Fn749(m, b, b+224)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	U = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = U
	V = 4673639100606054400
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = U
	Fn749(m, b, b+240)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ak = 0
	C = *(*int32)(unsafe.Add(a, _consts[4]))
	a2 = *(*float64)(unsafe.Add(a, _consts[50]))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(C+base.I32_trunc_sat_f64_u(a2)+k)+4)))
	s = C
	D = al
	goto g
l:
	*(*int32)(unsafe.Add(a, _consts[47])) = c + 1
	if h == c {
		goto u
	}
	if base.F64_eq(g, float64(0)) != 0 {
		goto w
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aT
c:
	m.G0 = b + 464
	return
j:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(f+c)+4)))
	d = ao
	goto k
m:
	if d == 92 {
		goto x
	}
	e = d
	j = g
	i = 1
	goto b
n:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(f+w)+4)))
	x = aq
	goto o
x:
	y = c + 1
	if t <= y {
		goto e
	}
	if u != 0 {
		goto y
	}
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(f+y<<1)+4)))
	G = ar
z:
	if G != 117 {
		goto e
	}
	at = 0
	*(*int32)(unsafe.Add(a, _consts[47])) = c + 2
	H = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, _consts[51])) = H | 16
	I = Fn1063(m, 117)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[51])) = H
	if I <= -1 {
		goto v
	}
	e = I
	j = float64(1)
	i = at
	goto b
y:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(f+y)+4)))
	G = as
	goto z
q:
	aw = Fn1760(m, K, J)
	a = m.M
	n = aw
	goto r
s:
	O = base.I64_reinterpret_f64(base.F64_convert_i32_u(e))
	goto t
a:
	return
w:
	aB = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(F)
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 0
	ae = base.F64_convert_i32_s(c)
	af = base.F64_convert_i32_s(h)
	if aB != 195 {
		goto A
	}
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = af
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = ae
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = S
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = p
	aU = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	aV = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aW
	Fn1001(m, l0, b+48, b+32, b+16)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto c
A:
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = af
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = ae
	T = 67
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = T
	q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = q
	aX = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = q
	aY = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aZ
	Fn634(m, l0, b+96, b+80, b+64)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn774(m *base.Module) int32 {
	a := m.M
	var bN, bO, b, j, an, bP, bQ, bR, bS, bT, bU, ao, ap, q, bV, c int32
	var bW, aq, r, D, bX, ar, bY, bZ, as, d, b0, b1, E, at, b2, F int32
	var au, b3, b4, av, s, b5, b6, aw, b7, ax, b8, ay, R, b9, az, e int32
	var ca, aA, G, S, k, cb, cc, cd, ce, cf, cg, ch, t, aB, T, ci int32
	var cj, aC, aD, ck, cl, H, aE, cm, I, aF, cn, co, aG, J, cp, cq int32
	var aH, U, cr, aI, cs, ct, aJ, V, cu, aK, f, cv, aL, K, W, l int32
	var cw, cx, cy, cz, cA, cB, cC, u, aM, X, cD, cE, aN, aO, cF, cG int32
	var cH, aP, aQ, aR, aS, cI, aT, aU, aV, Y, cJ, aW, g, cK, aX, L int32
	var Z, n, cL, cM, cN, cO, cP, cQ, cR, v, aY, aa, cS, cT, aZ, a0 int32
	var cU, a1, cV, cW, a2, ab, cX, a3, h, cY, a4, N, ac, o, cZ, c0 int32
	var c1, c2, c3, c4, c5, w, a5, ad, c6, c7, a6, a7, c8, a8, c9, da int32
	var a9, ae, db, ba, i, dc, bb, O, af, p, dd, de, df, dg, dh, di int32
	var dj, x, bc, ag, dk, dl, bd, be, dm, dn, do, P, bf, dp, Q, dq int32
	var dr, bg, bh, ah, bi, bj, bk, ai, aj, bl, ds, dt, du, dv, dw, bm int32
	var bn, bo, dx, dy, dz, bp, ak, al, dA, dB, bq, br, bs, bt, dC, dD int32
	var dE, am, dF, bu, dG int32
	var dH, dI, dJ, dK, dL, dM, dN, y, bv, dO, dP, z, bw, dQ, A, bx float64
	var B, by, C, bz, dR, dS, dT, dU, dV float64
	var bA, bB, bC, bD, bE, dW, dX, bF, bG, bH, bI, bJ, bK, bL, bM int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bN, bP, bS, bV, bX, b1, b2, b7, ck, cl, cm, cs, cF, cG, cI, cU
	_, _, _, _, _, _, _ = cV, c8, c9, dm, dA, dC, dE
	bN = 0
	bO = m.G0
	b = bO - 176
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 0
	j = *(*int32)(unsafe.Add(a, _consts[47]))
	an = *(*int32)(unsafe.Add(a, _consts[48]))
	if an <= j {
		q = j
		goto j
	}
	dH = *(*float64)(unsafe.Add(a, _consts[49]))
	if base.F64_eq(dH, float64(0)) != 0 {
		goto w
	}
	bP = 0
	bQ = *(*int32)(unsafe.Add(a, _consts[4]))
	dI = *(*float64)(unsafe.Add(a, _consts[50]))
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(bQ+base.I32_trunc_sat_f64_u(dI)+j<<1)+4)))
	ao = bR
x:
	if ao != 94 {
		q = j
		goto j
	}
	ap = j + 1
	*(*int32)(unsafe.Add(a, _consts[47])) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 4607182418800017408
	q = ap
j:
	if an <= q {
		bu = q
		goto y
	}
	bV = 0
	c = *(*int32)(unsafe.Add(a, _consts[53]))
	bW = *(*int32)(unsafe.Add(a, _consts[51]))
	aq = bW & 16
	r = *(*int32)(unsafe.Add(a, _consts[4]))
	D = q
z:
	bX = 0
	dK = *(*float64)(unsafe.Add(a, _consts[50]))
	ar = r + base.I32_trunc_sat_f64_u(dK)
	dL = *(*float64)(unsafe.Add(a, _consts[49]))
	if base.F64_eq(dL, float64(0)) != 0 {
		goto A
	}
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(ar+D<<1)+4)))
	as = bY
B:
	if as == 93 {
		goto C
	}
	d = Fn775(m)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if d != -2 {
		goto D
	}
	b1 = 0
	E = *(*int32)(unsafe.Add(a, _consts[47]))
	at = *(*int32)(unsafe.Add(a, _consts[48]))
	if at <= E {
		goto b
	}
	b2 = 0
	dM = *(*float64)(unsafe.Add(a, _consts[50]))
	F = r + base.I32_trunc_sat_f64_u(dM)
	dN = *(*float64)(unsafe.Add(a, _consts[49]))
	au = base.F64_eq(dN, float64(0))
	if au != 0 {
		goto E
	}
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(F+E<<1)+4)))
	av = b3
F:
	if av != 45 {
		goto b
	}
	s = E + 1
	if at <= s {
		goto b
	}
	if au != 0 {
		goto G
	}
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(F+s<<1)+4)))
	aw = b5
H:
	if aw == 93 {
		goto b
	}
	if aq != 0 {
		goto I
	}
	b7 = 0
	*(*int32)(unsafe.Add(a, _consts[47])) = s
	ax = b + 160
	b8 = *(*int32)(unsafe.Add(a, _consts[53]))
	ay = (b8 + 1) << 3
	R = *(*int32)(unsafe.Add(a, _consts[54]))
	if ay <= R {
		goto J
	}
	if R != 0 {
		goto K
	}
	y = float64(4096)
L:
	if base.F64_gt(y, float64(-2.147483649e+09)) == 0 {
		goto k
	}
	if base.F64_lt(y, float64(2.147483648e+09)) == 0 {
		goto k
	}
	az = base.I32_trunc_sat_f64_s(y)
M:
	e = az
N:
	if e < ay {
		e = e << 1
		goto N
	}
	if uint32(e) < 8193 {
		goto O
	}
	ca = Fn1760(m, e, 0)
	a = m.M
	t = ca
d:
	aB = 2147483647
	if uint32(t) < uint32(aB) {
		goto P
	}
	T = aB
Q:
	bv = *(*float64)(unsafe.Add(a, _consts[55]))
	if base.F64_eq(bv, float64(0)) != 0 {
		goto l
	}
	ci = 0
	cj = *(*int32)(unsafe.Add(a, _consts[53]))
	aC = cj << 3
	if aC == ci {
		goto l
	}
	aD = *(*int32)(unsafe.Add(a, _consts[4]))
	base.MemoryCopy(m, aD+T, aD+base.I32_trunc_sat_f64_u(bv), aC)
l:
	*(*int64)(unsafe.Add(a, _consts[56])) = 195
	ck = 0
	*(*float64)(unsafe.Add(a, _consts[55])) = base.F64_convert_i32_u(T)
	*(*int32)(unsafe.Add(a, _consts[54])) = e
J:
	bA = 0
	*(*int64)(unsafe.Add(a, uint32(ax)+8)) = bA
	*(*int64)(unsafe.Add(a, uint32(ax))) = bA
R:
	bp = 45
	ak = bp
	al = bp
m:
	dA = 0
	dB = *(*int32)(unsafe.Add(a, _consts[53]))
	dV = *(*float64)(unsafe.Add(a, _consts[55]))
	bq = dB<<3 + base.I32_trunc_sat_f64_u(dV)
	br = 2147483647
	if uint32(bq) < uint32(br) {
		goto S
	}
	bs = br
T:
	bt = r + bs
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(bt))) = ak
	dC = 0
	dD = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, _consts[53])) = dD + 1
b:
	dE = 0
	am = *(*int32)(unsafe.Add(a, _consts[47]))
	dF = *(*int32)(unsafe.Add(a, _consts[48]))
	if am < dF {
		D = am
		goto z
	}
	bu = am
y:
	bL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bL
	bM = 4673828216606031872
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bL
	Fn749(m, bu, b+16)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	bS = 0
	bT = *(*int32)(unsafe.Add(a, _consts[4]))
	dJ = *(*float64)(unsafe.Add(a, _consts[50]))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(bT+base.I32_trunc_sat_f64_u(dJ)+j)+4)))
	ao = bU
	goto x
A:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(ar+D)+4)))
	as = bZ
	goto B
U:
	bJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bJ
	bK = 4673861201954865152
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bJ
	Fn749(m, d, b+64)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	bH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bH
	bI = 4673850206838587392
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bH
	Fn749(m, d, b+48)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	bF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bF
	bG = 4673850206838587392
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bF
	Fn749(m, s, b+32)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	dn = 0
	*(*int32)(unsafe.Add(a, _consts[47])) = D + 1
	dW = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dX
	do = *(*int32)(unsafe.Add(a, _consts[53]))
	P = Fn754(m, c, do-c)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, _consts[51]))
	if bf&2 == dn {
		Q = P
		goto n
	}
	if P < 1 {
		Q = P
		goto n
	}
	dp = Fn753(m, c, P, base.B2i32(bf&144 == 0))
	a = m.M
	Q = dp
n:
	dR = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_ne(dR, float64(0)) != 0 {
		goto W
	}
	dq = *(*int32)(unsafe.Add(a, _consts[4]))
	ai = Q
	aj = dq
X:
	if ai != 1 {
		goto e
	}
	dT = *(*float64)(unsafe.Add(a, _consts[55]))
	bl = aj + base.I32_trunc_sat_f64_u(dT) + c<<3
	ds = *(*int32)(unsafe.Add(a, uint32(bl)))
	if ds != 0 {
		goto e
	}
	dt = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	if dt < 1114111 {
		goto e
	}
	du = 0
	*(*int32)(unsafe.Add(a, _consts[53])) = c
	dv = Fn859(m, 3, du)
	a = m.M
	bo = dv
Y:
	m.G0 = b + 176
	return bo
D:
	if d < 0 {
		goto b
	}
	cl = 0
	H = *(*int32)(unsafe.Add(a, _consts[47]))
	aE = *(*int32)(unsafe.Add(a, _consts[48]))
	if aE <= H {
		goto c
	}
	cm = 0
	dO = *(*float64)(unsafe.Add(a, _consts[50]))
	I = r + base.I32_trunc_sat_f64_u(dO)
	dP = *(*float64)(unsafe.Add(a, _consts[49]))
	aF = base.F64_eq(dP, float64(0))
	if aF != 0 {
		goto Z
	}
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(I+H<<1)+4)))
	aG = cn
aa:
	if aG != 45 {
		goto c
	}
	J = H + 1
	if aE <= J {
		goto c
	}
	if aF != 0 {
		goto ab
	}
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(I+J<<1)+4)))
	aH = cp
ac:
	if aH == 93 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[47])) = J
	U = Fn775(m)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	if U != -2 {
		goto ad
	}
	if aq != 0 {
		goto V
	}
	aI = b + 160
	cs = 0
	ct = *(*int32)(unsafe.Add(a, _consts[53]))
	aJ = (ct + 1) << 3
	V = *(*int32)(unsafe.Add(a, _consts[54]))
	if aJ <= V {
		goto ae
	}
	if V != 0 {
		goto af
	}
	z = float64(4096)
ag:
	if base.F64_gt(z, float64(-2.147483649e+09)) == 0 {
		goto o
	}
	if base.F64_lt(z, float64(2.147483648e+09)) == 0 {
		goto o
	}
	aK = base.I32_trunc_sat_f64_s(z)
ah:
	f = aK
ai:
	if f < aJ {
		f = f << 1
		goto ai
	}
	if uint32(f) < 8193 {
		goto aj
	}
	cv = Fn1760(m, f, 0)
	a = m.M
	u = cv
f:
	aM = 2147483647
	if uint32(u) < uint32(aM) {
		goto ak
	}
	X = aM
al:
	bw = *(*float64)(unsafe.Add(a, _consts[55]))
	if base.F64_eq(bw, float64(0)) != 0 {
		goto p
	}
	cD = 0
	cE = *(*int32)(unsafe.Add(a, _consts[53]))
	aN = cE << 3
	if aN == cD {
		goto p
	}
	aO = *(*int32)(unsafe.Add(a, _consts[4]))
	base.MemoryCopy(m, aO+X, aO+base.I32_trunc_sat_f64_u(bw), aN)
p:
	*(*int64)(unsafe.Add(a, _consts[56])) = 195
	cF = 0
	*(*float64)(unsafe.Add(a, _consts[55])) = base.F64_convert_i32_u(X)
	*(*int32)(unsafe.Add(a, _consts[54])) = f
ae:
	bB = 0
	*(*int64)(unsafe.Add(a, uint32(aI)+8)) = bB
	*(*int64)(unsafe.Add(a, uint32(aI))) = bB
	cG = 0
	cH = *(*int32)(unsafe.Add(a, _consts[53]))
	dQ = *(*float64)(unsafe.Add(a, _consts[55]))
	aP = cH<<3 + base.I32_trunc_sat_f64_u(dQ)
	aQ = 2147483647
	if uint32(aP) < uint32(aQ) {
		goto am
	}
	aR = aQ
an:
	aS = r + aR
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(aS))) = d
	cI = 0
	aT = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, _consts[53])) = aT + 1
	aU = b + 160
	aV = (aT + 2) << 3
	Y = *(*int32)(unsafe.Add(a, _consts[54]))
	if aV <= Y {
		goto ao
	}
	if Y != 0 {
		goto ap
	}
	A = float64(4096)
aq:
	if base.F64_gt(A, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(A, float64(2.147483648e+09)) == 0 {
		goto q
	}
	aW = base.I32_trunc_sat_f64_s(A)
ar:
	g = aW
as:
	if g < aV {
		g = g << 1
		goto as
	}
	if uint32(g) < 8193 {
		goto at
	}
	cK = Fn1760(m, g, 0)
	a = m.M
	v = cK
g:
	aY = 2147483647
	if uint32(v) < uint32(aY) {
		goto au
	}
	aa = aY
av:
	bx = *(*float64)(unsafe.Add(a, _consts[55]))
	if base.F64_eq(bx, float64(0)) != 0 {
		goto r
	}
	cS = 0
	cT = *(*int32)(unsafe.Add(a, _consts[53]))
	aZ = cT << 3
	if aZ == cS {
		goto r
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[4]))
	base.MemoryCopy(m, a0+aa, a0+base.I32_trunc_sat_f64_u(bx), aZ)
r:
	*(*int64)(unsafe.Add(a, _consts[56])) = 195
	cU = 0
	*(*float64)(unsafe.Add(a, _consts[55])) = base.F64_convert_i32_u(aa)
	*(*int32)(unsafe.Add(a, _consts[54])) = g
ao:
	bC = 0
	*(*int64)(unsafe.Add(a, uint32(aU)+8)) = bC
	*(*int64)(unsafe.Add(a, uint32(aU))) = bC
	goto R
a:
	return 0
E:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(F+E)+4)))
	av = b4
	goto F
G:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(F+s)+4)))
	aw = b6
	goto H
k:
	b9 = Fn1747(m, y)
	a = m.M
	az = b9
	goto M
K:
	y = base.F64_convert_i32_s(R)
	goto L
O:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e+7)>>3))+uint32(_consts[34]))))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(aA<<1)+uint32(_consts[8]))))
	S = aA * 12
	k = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[9])))
	cb = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[10])))
	if uint32(cb) <= uint32(k) {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[9]))) = k + G
	cc = 0
	cd = *(*int32)(unsafe.Add(a, _consts[11]))
	ce = 254
	*(*uint8)(unsafe.Add(a, uint32(cd+int32(uint32(k)>>4)))) = uint8(ce)
	if G == cc {
		t = k
		goto d
	}
	cf = 0
	cg = *(*int32)(unsafe.Add(a, _consts[4]))
	base.MemoryFill(m, cg+k, cf, G)
	t = k
	goto d
aw:
	ch = Fn1760(m, G, 0)
	a = m.M
	t = ch
	goto d
P:
	T = t
	goto Q
c:
	a8 = b + 160
	c9 = 0
	da = *(*int32)(unsafe.Add(a, _consts[53]))
	a9 = (da + 1) << 3
	ae = *(*int32)(unsafe.Add(a, _consts[54]))
	if a9 <= ae {
		goto ax
	}
	if ae != 0 {
		goto ay
	}
	C = float64(4096)
az:
	if base.F64_gt(C, float64(-2.147483649e+09)) == 0 {
		goto s
	}
	if base.F64_lt(C, float64(2.147483648e+09)) == 0 {
		goto s
	}
	ba = base.I32_trunc_sat_f64_s(C)
aA:
	i = ba
aB:
	if i < a9 {
		i = i << 1
		goto aB
	}
	if uint32(i) < 8193 {
		goto aC
	}
	dc = Fn1760(m, i, 0)
	a = m.M
	x = dc
h:
	bc = 2147483647
	if uint32(x) < uint32(bc) {
		goto aD
	}
	ag = bc
aE:
	bz = *(*float64)(unsafe.Add(a, _consts[55]))
	if base.F64_eq(bz, float64(0)) != 0 {
		goto t
	}
	dk = 0
	dl = *(*int32)(unsafe.Add(a, _consts[53]))
	bd = dl << 3
	if bd == dk {
		goto t
	}
	be = *(*int32)(unsafe.Add(a, _consts[4]))
	base.MemoryCopy(m, be+ag, be+base.I32_trunc_sat_f64_u(bz), bd)
t:
	*(*int64)(unsafe.Add(a, _consts[56])) = 195
	dm = 0
	*(*float64)(unsafe.Add(a, _consts[55])) = base.F64_convert_i32_u(ag)
	*(*int32)(unsafe.Add(a, _consts[54])) = i
ax:
	bE = 0
	*(*int64)(unsafe.Add(a, uint32(a8)+8)) = bE
	*(*int64)(unsafe.Add(a, uint32(a8))) = bE
	ak = d
	al = d
	goto m
Z:
	co = int32(*(*uint8)(unsafe.Add(a, uint32(I+H)+4)))
	aG = co
	goto aa
ab:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(I+J)+4)))
	aH = cq
	goto ac
ad:
	if U < d {
		goto U
	}
	a1 = b + 160
	cV = 0
	cW = *(*int32)(unsafe.Add(a, _consts[53]))
	a2 = (cW + 1) << 3
	ab = *(*int32)(unsafe.Add(a, _consts[54]))
	if a2 <= ab {
		goto aF
	}
	if ab != 0 {
		goto aG
	}
	B = float64(4096)
aH:
	if base.F64_gt(B, float64(-2.147483649e+09)) == 0 {
		goto u
	}
	if base.F64_lt(B, float64(2.147483648e+09)) == 0 {
		goto u
	}
	a3 = base.I32_trunc_sat_f64_s(B)
aI:
	h = a3
aJ:
	if h < a2 {
		h = h << 1
		goto aJ
	}
	if uint32(h) < 8193 {
		goto aK
	}
	cY = Fn1760(m, h, 0)
	a = m.M
	w = cY
i:
	a5 = 2147483647
	if uint32(w) < uint32(a5) {
		goto aL
	}
	ad = a5
aM:
	by = *(*float64)(unsafe.Add(a, _consts[55]))
	if base.F64_eq(by, float64(0)) != 0 {
		goto v
	}
	c6 = 0
	c7 = *(*int32)(unsafe.Add(a, _consts[53]))
	a6 = c7 << 3
	if a6 == c6 {
		goto v
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[4]))
	base.MemoryCopy(m, a7+ad, a7+base.I32_trunc_sat_f64_u(by), a6)
v:
	*(*int64)(unsafe.Add(a, _consts[56])) = 195
	c8 = 0
	*(*float64)(unsafe.Add(a, _consts[55])) = base.F64_convert_i32_u(ad)
	*(*int32)(unsafe.Add(a, _consts[54])) = h
aF:
	bD = 0
	*(*int64)(unsafe.Add(a, uint32(a1)+8)) = bD
	*(*int64)(unsafe.Add(a, uint32(a1))) = bD
	ak = d
	al = U
	goto m
o:
	cu = Fn1747(m, z)
	a = m.M
	aK = cu
	goto ah
af:
	z = base.F64_convert_i32_s(V)
	goto ag
aj:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f+7)>>3))+uint32(_consts[34]))))
	K = int32(*(*uint16)(unsafe.Add(a, uint32(aL<<1)+uint32(_consts[8]))))
	W = aL * 12
	l = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[9])))
	cw = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[10])))
	if uint32(cw) <= uint32(l) {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[9]))) = l + K
	cx = 0
	cy = *(*int32)(unsafe.Add(a, _consts[11]))
	cz = 254
	*(*uint8)(unsafe.Add(a, uint32(cy+int32(uint32(l)>>4)))) = uint8(cz)
	if K == cx {
		u = l
		goto f
	}
	cA = 0
	cB = *(*int32)(unsafe.Add(a, _consts[4]))
	base.MemoryFill(m, cB+l, cA, K)
	u = l
	goto f
aN:
	cC = Fn1760(m, K, 0)
	a = m.M
	u = cC
	goto f
ak:
	X = u
	goto al
am:
	aR = aP
	goto an
q:
	cJ = Fn1747(m, A)
	a = m.M
	aW = cJ
	goto ar
ap:
	A = base.F64_convert_i32_s(Y)
	goto aq
at:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g+7)>>3))+uint32(_consts[34]))))
	L = int32(*(*uint16)(unsafe.Add(a, uint32(aX<<1)+uint32(_consts[8]))))
	Z = aX * 12
	n = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[9])))
	cL = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[10])))
	if uint32(cL) <= uint32(n) {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[9]))) = n + L
	cM = 0
	cN = *(*int32)(unsafe.Add(a, _consts[11]))
	cO = 254
	*(*uint8)(unsafe.Add(a, uint32(cN+int32(uint32(n)>>4)))) = uint8(cO)
	if L == cM {
		v = n
		goto g
	}
	cP = 0
	cQ = *(*int32)(unsafe.Add(a, _consts[4]))
	base.MemoryFill(m, cQ+n, cP, L)
	v = n
	goto g
aO:
	cR = Fn1760(m, L, 0)
	a = m.M
	v = cR
	goto g
au:
	aa = v
	goto av
u:
	cX = Fn1747(m, B)
	a = m.M
	a3 = cX
	goto aI
aG:
	B = base.F64_convert_i32_s(ab)
	goto aH
aK:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h+7)>>3))+uint32(_consts[34]))))
	N = int32(*(*uint16)(unsafe.Add(a, uint32(a4<<1)+uint32(_consts[8]))))
	ac = a4 * 12
	o = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[9])))
	cZ = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[10])))
	if uint32(cZ) <= uint32(o) {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[9]))) = o + N
	c0 = 0
	c1 = *(*int32)(unsafe.Add(a, _consts[11]))
	c2 = 254
	*(*uint8)(unsafe.Add(a, uint32(c1+int32(uint32(o)>>4)))) = uint8(c2)
	if N == c0 {
		w = o
		goto i
	}
	c3 = 0
	c4 = *(*int32)(unsafe.Add(a, _consts[4]))
	base.MemoryFill(m, c4+o, c3, N)
	w = o
	goto i
aP:
	c5 = Fn1760(m, N, 0)
	a = m.M
	w = c5
	goto i
aL:
	ad = w
	goto aM
s:
	db = Fn1747(m, C)
	a = m.M
	ba = db
	goto aA
ay:
	C = base.F64_convert_i32_s(ae)
	goto az
aC:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+7)>>3))+uint32(_consts[34]))))
	O = int32(*(*uint16)(unsafe.Add(a, uint32(bb<<1)+uint32(_consts[8]))))
	af = bb * 12
	p = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[9])))
	dd = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[10])))
	if uint32(dd) <= uint32(p) {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[9]))) = p + O
	de = 0
	df = *(*int32)(unsafe.Add(a, _consts[11]))
	dg = 254
	*(*uint8)(unsafe.Add(a, uint32(df+int32(uint32(p)>>4)))) = uint8(dg)
	if O == de {
		x = p
		goto h
	}
	dh = 0
	di = *(*int32)(unsafe.Add(a, _consts[4]))
	base.MemoryFill(m, di+p, dh, O)
	x = p
	goto h
aQ:
	dj = Fn1760(m, O, 0)
	a = m.M
	x = dj
	goto h
aD:
	ag = x
	goto aE
W:
	dr = 0
	bg = *(*int32)(unsafe.Add(a, _consts[4]))
	bh = Fn754(m, c, Q)
	a = m.M
	ah = Fn756(m, c, bh, 1114111)
	a = m.M
	bi = ah << 3
	if bi == dr {
		goto aR
	}
	dS = *(*float64)(unsafe.Add(a, _consts[55]))
	bj = bg + base.I32_trunc_sat_f64_u(dS)
	bk = 3
	base.MemoryCopy(m, bj+c<<(uint(bk)%32), bj+(bh+c)<<(uint(bk)%32), bi)
aR:
	*(*int32)(unsafe.Add(a, _consts[53])) = ah + c
	ai = ah
	aj = bg
	goto X
e:
	dw = 0
	bm = Fn859(m, 2, dw)
	a = m.M
	dU = *(*float64)(unsafe.Add(a, _consts[57]))
	bn = aj + bm*24 + base.I32_trunc_sat_f64_u(dU)
	*(*int32)(unsafe.Add(a, uint32(bn)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = c
	bo = bm
	goto Y
S:
	bs = bq
	goto T
}
func Fn775(m *base.Module) int32 {
	a := m.M
	var aA, aB, b, i, x, K, aC, L, aD, aE, N, aF, h, r, aG, O int32
	var P, y, z, Q, aH, aI, A, R, k, l, n, S, aJ, aK, aL, d int32
	var aM, aN, T, j, aO, f, e, B, U, V, aP, W, X, aQ, aR, aS int32
	var aT, aU, aV, aW, aX, aY, Y, s, aZ, a0, o, Z, a1, aa, a2, a3 int32
	var a4, a5, a6, a7, a8, a9, ab, ac, C, t, ba, bb, bc, bd, be, bf int32
	var bg, bh, ad, ae, D, bi, u, af, bj, v, bk, bl, E, p, w, bm int32
	var bn, F, ag, bo, ah, bp, ai, bq, br, bs, bt, bu, bv, g, bw, bx int32
	var G, by, bz, bA, bB, bC, bD, H, q, bE, bF, bG, c, bH int32
	var I, aj, ak, J, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, al, bS float64
	var bT, bU, bV, bW, bX, bY float64
	var am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aA, aC, aE, aG, aO, aT, aW, aZ, a4, a7, bc, bf, bj, bp, bq, bt
	_, _, _ = by, bB, bE
	aA = 0
	aB = m.G0
	b = aB - 240
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[47]))
	x = *(*int32)(unsafe.Add(a, _consts[48]))
	if i < x {
		goto m
	}
	K = 1
	*(*int32)(unsafe.Add(a, _consts[58])) = K
	k = -1
	l = K
c:
	*(*int32)(unsafe.Add(a, _consts[47])) = l + i
	c = k
a:
	m.G0 = b + 240
	return c
n:
	ay = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ay
	az = 4673738056652554240
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ay
	Fn749(m, B, b+32)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	n = i + 1
	*(*int32)(unsafe.Add(a, _consts[47])) = n
	if x <= n {
		goto p
	}
	S = r + base.I32_trunc_sat_f64_u(J)
	if base.F64_eq(I, float64(0)) != 0 {
		goto q
	}
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(S+n<<1)+4)))
	d = aJ
r:
	aM = Fn951(m, d)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	if aM <= -1 {
		goto s
	}
	c = -2
	goto a
m:
	I = *(*float64)(unsafe.Add(a, _consts[49]))
	if base.F64_eq(I, float64(0)) != 0 {
		goto t
	}
	aC = 0
	L = *(*int32)(unsafe.Add(a, _consts[4]))
	aj = *(*float64)(unsafe.Add(a, _consts[50]))
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(L+base.I32_trunc_sat_f64_u(aj)+i<<1)+4)))
	h = aD
	r = L
	J = aj
u:
	aG = 0
	O = *(*int32)(unsafe.Add(a, _consts[51]))
	P = 1
	*(*int32)(unsafe.Add(a, _consts[58])) = P
	if h&64512 != 55296 {
		goto e
	}
	if O&144 == 0 {
		goto e
	}
	y = 1
	z = i + y
	if x <= z {
		k = h
		l = y
		goto c
	}
	Q = r + base.I32_trunc_sat_f64_u(J)
	if base.F64_eq(I, float64(0)) != 0 {
		goto v
	}
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(Q+z<<1)+4)))
	A = aH
w:
	if A&64512 != 56320 {
		k = h
		l = y
		goto c
	}
	R = 2
	*(*int32)(unsafe.Add(a, _consts[58])) = R
	k = h<<10 + A + -56613888
	l = R
	goto c
t:
	aE = 0
	N = *(*int32)(unsafe.Add(a, _consts[4]))
	ak = *(*float64)(unsafe.Add(a, _consts[50]))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(N+base.I32_trunc_sat_f64_u(ak)+i)+4)))
	h = aF
	r = N
	J = ak
	goto u
e:
	if h == 92 {
		goto o
	}
	k = h
	l = P
	goto c
v:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(Q+z)+4)))
	A = aI
	goto w
q:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(S+n)+4)))
	d = aL
	goto r
p:
	am = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = am
	an = 4665509311630278656
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = am
	Fn749(m, n, b+96)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
s:
	T = 1
	j = int32(uint32(O)>>4) & T
	aO = 0
	f = *(*int32)(unsafe.Add(a, _consts[47]))
	e = f + T
	*(*int32)(unsafe.Add(a, _consts[47])) = e
	B = 8
	switch d + -98 {
	case 0:
		c = B
		goto a
	case 1:
		goto x
	default:
	case 4:
		goto y
	case 12:
		goto z
	case 16:
		goto A
	case 18:
		goto B
	case 19:
		goto C
	case 20:
		goto D
	case 22:
		goto E
	}
	if d&65528 != 48 {
		goto F
	}
	if j == 0 {
		goto G
	}
	if d != 48 {
		D = B
		goto f
	}
	aa = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[48]))
	if a2 <= e {
		c = aa
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[48]))
	if a3 <= e {
		ab = -1
		goto g
	}
	bL = *(*float64)(unsafe.Add(a, _consts[49]))
	if base.F64_eq(bL, float64(0)) != 0 {
		goto H
	}
	a4 = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[4]))
	bM = *(*float64)(unsafe.Add(a, _consts[50]))
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(a5+base.I32_trunc_sat_f64_u(bM)+e<<1)+4)))
	ac = a6
I:
	if ac < 48 {
		c = aa
		goto a
	}
	C = 0
	t = *(*int32)(unsafe.Add(a, _consts[47]))
	ba = *(*int32)(unsafe.Add(a, _consts[48]))
	if ba <= t {
		D = C
		goto f
	}
	bb = *(*int32)(unsafe.Add(a, _consts[48]))
	if bb <= t {
		ad = -1
		goto h
	}
	bO = *(*float64)(unsafe.Add(a, _consts[49]))
	if base.F64_eq(bO, float64(0)) != 0 {
		goto J
	}
	bc = 0
	bd = *(*int32)(unsafe.Add(a, _consts[4]))
	bP = *(*float64)(unsafe.Add(a, _consts[50]))
	be = int32(*(*uint16)(unsafe.Add(a, uint32(bd+base.I32_trunc_sat_f64_u(bP)+t<<1)+4)))
	ae = be
K:
	if 57 < ae {
		c = C
		goto a
	}
	D = C
f:
	au = 195
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = au
	av = 4673839211722309632
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = av
	*(*int64)(unsafe.Add(a, uint32(b))) = av
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = au
	Fn749(m, D, b)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	aR = *(*int32)(unsafe.Add(a, _consts[48]))
	if aR <= e {
		o = -1
		goto i
	}
	aS = *(*int32)(unsafe.Add(a, _consts[48]))
	if aS <= e {
		Y = -1
		goto j
	}
	bI = *(*float64)(unsafe.Add(a, _consts[49]))
	if base.F64_eq(bI, float64(0)) != 0 {
		goto L
	}
	aT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[4]))
	bJ = *(*float64)(unsafe.Add(a, _consts[50]))
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(aU+base.I32_trunc_sat_f64_u(bJ)+e<<1)+4)))
	s = aV
M:
	if uint32(s&-33+-91) < 4294967270 {
		o = s
		goto i
	}
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, _consts[47])) = a0 + 1
	c = s & 31
	goto a
C:
	W = Fn1063(m, 117)
	a = m.M
	if -1 < W {
		c = W
		goto a
	}
	X = 117
	if j == 0 {
		c = X
		goto a
	}
	aq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aq
	ar = 4673716066419998720
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aq
	Fn749(m, X, b+64)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	U = Fn1063(m, 120)
	a = m.M
	if -1 < U {
		c = U
		goto a
	}
	V = 120
	if j == 0 {
		c = V
		goto a
	}
	ao = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ao
	ap = 4673705071303720960
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
	Fn749(m, V, b+48)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	c = 12
	goto a
D:
	c = 11
	goto a
B:
	c = 9
	goto a
A:
	c = 13
	goto a
z:
	c = 10
	goto a
i:
	if j != 0 {
		goto N
	}
	Z = *(*int32)(unsafe.Add(a, _consts[47]))
	if o == 95 {
		goto O
	}
	if uint32(o+-58) < 4294967286 {
		goto P
	}
O:
	*(*int32)(unsafe.Add(a, _consts[47])) = Z + 1
	c = o & 31
	goto a
j:
	s = Y
	goto M
L:
	aW = 0
	aX = *(*int32)(unsafe.Add(a, _consts[4]))
	bK = *(*float64)(unsafe.Add(a, _consts[50]))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(aX+base.I32_trunc_sat_f64_u(bK)+e)+4)))
	Y = aY
	goto j
P:
	*(*int32)(unsafe.Add(a, _consts[47])) = Z + -1
	c = 92
	goto a
N:
	as = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = as
	at = 4673727061536276480
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = as
	Fn749(m, o, b+80)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	if d&65534 != 56 {
		goto Q
	}
	if j == 0 {
		c = d
		goto a
	}
	aw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aw
	ax = 4673839211722309632
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aw
	Fn749(m, d, b+16)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	u = d + -48
	af = *(*int32)(unsafe.Add(a, _consts[48]))
	if af <= e {
		c = u
		goto a
	}
	bj = 0
	bR = *(*float64)(unsafe.Add(a, _consts[50]))
	v = r + base.I32_trunc_sat_f64_u(bR)
	al = *(*float64)(unsafe.Add(a, _consts[49]))
	if base.F64_eq(al, float64(0)) != 0 {
		goto R
	}
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(v+e<<1)+4)))
	E = bk
S:
	if uint32(E+-56) < 4294967288 {
		c = u
		goto a
	}
	p = E + u<<3 + -48
	if 255 < uint32(p) {
		c = u
		goto a
	}
	w = f + 2
	*(*int32)(unsafe.Add(a, _consts[47])) = w
	if w < af {
		goto T
	}
	c = p
	goto a
g:
	ac = ab
	goto I
H:
	a7 = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[4]))
	bN = *(*float64)(unsafe.Add(a, _consts[50]))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(a8+base.I32_trunc_sat_f64_u(bN)+e)+4)))
	ab = a9
	goto g
h:
	ae = ad
	goto K
J:
	bf = 0
	bg = *(*int32)(unsafe.Add(a, _consts[4]))
	bQ = *(*float64)(unsafe.Add(a, _consts[50]))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(bg+base.I32_trunc_sat_f64_u(bQ)+t)+4)))
	ad = bh
	goto h
R:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(v+e)+4)))
	E = bl
	goto S
T:
	if base.F64_ne(al, float64(0)) != 0 {
		goto U
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(v+w)+4)))
	F = bm
V:
	if 4294967288 <= uint32(F+-56) {
		goto W
	}
	c = p
	goto a
U:
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(v+w<<1)+4)))
	F = bn
	goto V
W:
	ag = F + p<<3 + -48
	if 255 < uint32(ag) {
		c = p
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[47])) = f + 3
	c = ag
	goto a
Q:
	if j == 0 {
		goto k
	}
	ah = b + 128
	*(*int64)(unsafe.Add(a, uint32(ah)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(ah))) = base.F64_convert_i32_u((base.B2i32(uint32(d+-123) < 3) | (base.B2i32(d == 93) | (base.B2i32(d == 91) | (base.B2i32(d&-2 == 40) | (base.B2i32(d == 63) | (base.B2i32(d == 43) | (base.B2i32(d&-5 == 42) | (base.B2i32(d == 36) | base.B2i32(d&-3 == 92))))))))) & 1)
	if d&65533 == 45 {
		goto k
	}
	bS = *(*float64)(unsafe.Add(a, uint32(b)+128))
	if base.F64_eq(bS, float64(0)) != 0 {
		goto n
	}
k:
	bp = 0
	*(*int32)(unsafe.Add(a, _consts[47])) = f
	ai = *(*int32)(unsafe.Add(a, _consts[48]))
	if ai <= f {
		g = -1
		goto l
	}
	bT = *(*float64)(unsafe.Add(a, _consts[49]))
	if base.F64_eq(bT, float64(0)) != 0 {
		goto X
	}
	bq = 0
	br = *(*int32)(unsafe.Add(a, _consts[4]))
	bU = *(*float64)(unsafe.Add(a, _consts[50]))
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(br+base.I32_trunc_sat_f64_u(bU)+f<<1)+4)))
	g = bs
l:
	*(*int32)(unsafe.Add(a, _consts[58])) = 1
	if g&-1024 != 55296 {
		q = g
		goto d
	}
	bw = 0
	bx = *(*int32)(unsafe.Add(a, _consts[51]))
	if bx&144 == bw {
		q = g
		goto d
	}
	G = f + 1
	if ai <= G {
		q = g
		goto d
	}
	bW = *(*float64)(unsafe.Add(a, _consts[49]))
	if base.F64_eq(bW, float64(0)) != 0 {
		goto Y
	}
	by = 0
	bz = *(*int32)(unsafe.Add(a, _consts[4]))
	bX = *(*float64)(unsafe.Add(a, _consts[50]))
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(bz+base.I32_trunc_sat_f64_u(bX)+G<<1)+4)))
	H = bA
Z:
	if H&64512 != 56320 {
		q = g
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[58])) = 2
	q = g<<10 + H + -56613888
d:
	bE = 0
	bF = *(*int32)(unsafe.Add(a, _consts[58]))
	bG = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, _consts[47])) = bF + bG
	c = q
	goto a
X:
	bt = 0
	bu = *(*int32)(unsafe.Add(a, _consts[4]))
	bV = *(*float64)(unsafe.Add(a, _consts[50]))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(bu+base.I32_trunc_sat_f64_u(bV)+f)+4)))
	g = bv
	goto l
Y:
	bB = 0
	bC = *(*int32)(unsafe.Add(a, _consts[4]))
	bY = *(*float64)(unsafe.Add(a, _consts[50]))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(bC+base.I32_trunc_sat_f64_u(bY)+G)+4)))
	H = bD
	goto Z
}
func Fn811(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, c, W, i, x, d, y, X, Y, z, A, Z, aa, n, B, ab int64
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, o, am, an, p, ao, ap int64
	var aq, ar, C, D, as, at, E, au, av, F, aw, ax, q, ay, az, G int64
	var aA int64
	var aB, b, j, f, aC, aD, aE, H, aF, aG, aH, I, aI, aJ, aK, r int32
	var aL, aM, aN, k, aO, aP, aQ, aR, aS, aT, aU, g, J, aV, s, aW int32
	var aX, aY, l, aZ, K, a0, a1 int32
	var a2, a3, t, L, u, N, O, P, v, a4, a5, Q, R, S, T, U float64
	var w, a6, h, V float64
	e = 0
	aB = m.G0
	b = aB - 400
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e
	j = *(*int32)(unsafe.Add(a, _consts[4]))
	a2 = *(*float64)(unsafe.Add(a, uint32(l1)))
	f = j + base.I32_trunc_sat_f64_u(a2)
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(aC) < 2 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(aD) < 2 {
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = *(*int64)(unsafe.Add(a, uint32(j+aE)+8))
	if c == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(c) {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
p:
	aG = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aG != 0 {
		goto q
	}
r:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = x
c:
	X = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = Y
	z = 4675518165977923584
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = z
	A = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = A
	Z = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = A
	Fn723(m, b+384, b+240, b+224)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	L = *(*float64)(unsafe.Add(a, uint32(b)+384))
	n = *(*int64)(unsafe.Add(a, uint32(b)+392))
	B = n & 4294967295
	if B != 0 {
		goto i
	}
	if base.I32_trunc_sat_f64_u(L) != 0 {
		goto i
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ae
	Fn803(m, l0, b+16, b)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
j:
	m.G0 = b + 400
	return
d:
	Fn1758(m, 42, 46312)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ar
	Fn809(m, b+288, b+128, b+112)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if aR != 0 {
		goto s
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+288))
	if base.I32_trunc_sat_f64_u(a4) == 0 {
		goto e
	}
s:
	C = 4663609355537481728
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = C
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = D
	as = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = D
	Fn807(m, b+384, b+96, b+80, 378559351)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if aT != 2 {
		goto l
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+384))
	if base.I32_trunc_sat_f64_u(a5) != 0 {
		goto l
	}
	Fn1758(m, 42, 46240)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn1758(m, 42, 46168)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn1758(m, 42, 7248)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = *(*int64)(unsafe.Add(a, uint32(j+aH)))
	if d != 0 {
		goto u
	}
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = y
	goto c
o:
	if c&4398046511104 == 0 {
		goto v
	}
	H = b + 384
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(H))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
	W = *(*int64)(unsafe.Add(a, uint32(b)+392))
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+384))
	i = W
	t = a3
w:
	if i == 0 {
		goto b
	}
	if i != 7 {
		goto x
	}
	if base.I32_trunc_sat_f64_u(t) == 0 {
		goto b
	}
x:
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = t
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if aF == 0 {
		goto r
	}
	goto p
v:
	i = int64(uint64(c)>>43) & 255
	t = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto w
u:
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(b)+392)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
		goto c
	}
	if d&4398046511104 != 0 {
		I = b + 384
		*(*int64)(unsafe.Add(a, uint32(I)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(I))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto c
a:
	return
i:
	if B != 6 {
		goto t
	}
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = n
	af = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = al
	Fn1166(m, b+384, b+208, b+192, b+176, b+160)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	u = *(*float64)(unsafe.Add(a, uint32(b)+384))
	o = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = u
	if 1 < uint64(o+-1) {
		goto y
	}
	N = float64(0)
	if base.F64_gt(u, N)|base.F64_lt(u, N) == 1 {
		goto k
	}
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto j
y:
	if o == 0 {
		goto m
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = an
	r = b + 144
	p = *(*int64)(unsafe.Add(a, uint32(r)+8))
	if p != 1 {
		goto z
	}
	O = *(*float64)(unsafe.Add(a, uint32(r)))
	P = float64(0)
	k = base.F64_gt(O, P) | base.F64_lt(O, P)
f:
	if k != 0 {
		goto k
	}
	goto m
z:
	v = *(*float64)(unsafe.Add(a, uint32(r)))
	if p&-129 == 67 {
		aL = 0
		aM = *(*int32)(unsafe.Add(a, _consts[4]))
		aN = *(*int32)(unsafe.Add(a, uint32(aM+base.I32_trunc_sat_f64_u(v))))
		k = base.B2i32(aN != aL)
		goto f
	}
	if p == 4 {
		k = base.F64_ne(v, float64(0))
		goto f
	}
	k = base.B2i32(base.I32_trunc_sat_f64_u(v) != 0)
	goto f
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto j
l:
	E = *(*int64)(unsafe.Add(a, uint32(b)+328))
	g = base.I32_wrap_i64(E)
	if g&-129 == 67 {
		goto d
	}
	if g < 6 {
		goto d
	}
	Q = *(*float64)(unsafe.Add(a, uint32(b)+320))
	J = base.I32_trunc_sat_f64_u(Q)
	if base.B2i32(g == 7)&base.B2i32(J == 0) != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = Q
	if g == 7 {
		K = J
		goto n
	}
	if g != 33 {
		goto A
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = av
	Fn501(m, b+384, b+64)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if 1 < uint64(F+-1) {
		goto B
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+384))
	S = float64(0)
	h = base.F64_convert_i32_u(base.F64_gt(R, S) | base.F64_lt(R, S) ^ 1)
g:
	V = float64(0)
	if base.F64_gt(h, V)|base.F64_lt(h, V) == 1 {
		goto d
	}
	goto e
n:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(j+K)+4)))
	h = base.F64_convert_i32_u(a0 & 1)
	goto g
A:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = az
	Fn797(m, b+368, b+32)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = G
	aA = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aA
	if base.I32_wrap_i64(G) != 7 {
		goto e
	}
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+352))
	K = base.I32_trunc_sat_f64_u(a6)
	goto n
B:
	if base.B2i32(F == 0) != 0 {
		h = base.F64_convert_i32_u(int32(1))
		goto g
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ax
	s = b + 48
	q = *(*int64)(unsafe.Add(a, uint32(s)+8))
	if q != 1 {
		goto C
	}
	T = *(*float64)(unsafe.Add(a, uint32(s)))
	U = float64(0)
	l = base.F64_gt(T, U) | base.F64_lt(T, U)
h:
	h = base.F64_convert_i32_u(base.B2i32(l == 0))
	goto g
C:
	w = *(*float64)(unsafe.Add(a, uint32(s)))
	if q&-129 == 67 {
		aW = 0
		aX = *(*int32)(unsafe.Add(a, _consts[4]))
		aY = *(*int32)(unsafe.Add(a, uint32(aX+base.I32_trunc_sat_f64_u(w))))
		l = base.B2i32(aY != aW)
		goto h
	}
	if q == 4 {
		l = base.F64_ne(w, float64(0))
		goto h
	}
	l = base.B2i32(base.I32_trunc_sat_f64_u(w) != 0)
	goto h
}
func Fn831(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aU, b, W, aV, X, r, B, aW, C, aX, aY, D, aZ, Y, a0, Z int32
	var aa, E, F, G, p, H, I, J, ab, K, e, ac, ad, a1, a2, ae int32
	var af, L, a3, a4, a5, ag, N, a6, a7, O, a8, ah, ai, s, P, j int32
	var a9, ba, bb, bc, bd, be, aj, Q, ak, R, k, bf, bg, al, am, an int32
	var ao, ap, aq, ar, as, bh, at, au, av, aw, t, u, bi, v, w, ax int32
	var x, S, l, bj, bk, bl, bm, bn, bo, ay, T, az, U, aA, aB, aC int32
	var bp, aD, d, aE, aF, bq, aG, aH, aI, aJ, aK int32
	var br, bs, y, bt, aL, aM, bu, bv, aN, bw, bx, by, V, bz, bA, n int64
	var aO, aP, bB, z, h, aQ, aR, bC int64
	var i, c, aS, aT, q, f, A, o, g float64
	_, _, _ = aZ, a4, bi
	aU = m.G0
	b = aU - 192
	m.G0 = b
	br = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bs
	W = Fn1062(m, b+144)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto g
	}
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	X = 195
	bt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	r = base.B2i32(base.I32_wrap_i64(y) == X) & base.B2i32(base.I32_wrap_i64(bt) == X)
	i = *(*float64)(unsafe.Add(a, uint32(l2)))
	B = base.I32_trunc_sat_f64_u(i)
	aW = *(*int32)(unsafe.Add(a, _consts[59]))
	c = *(*float64)(unsafe.Add(a, uint32(l1)))
	C = base.I32_trunc_sat_f64_u(c)
	if aW != C {
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, _consts[60]))
	if aX != B {
		goto b
	}
	aY = 0
	D = *(*int32)(unsafe.Add(a, _consts[61]))
	if D == aY {
		goto b
	}
	aZ = 0
	Y = *(*int32)(unsafe.Add(a, _consts[62]))
	aL = *(*int64)(unsafe.Add(a, _consts[63]))
	aS = *(*float64)(unsafe.Add(a, _consts[64]))
	if r != 0 {
		t = D
		u = Y
		z = aL
		A = aS
		goto c
	}
	v = D
	w = Y
	h = aL
	o = aS
d:
	ax = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(ax<<1)+uint32(_consts[8]))))
	S = ax * 12
	l = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[9])))
	bj = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[10])))
	if uint32(bj) <= uint32(l) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[9]))) = l + x
	bk = *(*int32)(unsafe.Add(a, _consts[11]))
	bl = -2
	*(*uint8)(unsafe.Add(a, uint32(bk+int32(uint32(l)>>4)))) = uint8(bl)
	if x == 0 {
		ay = l
		goto h
	}
	bm = 0
	bn = *(*int32)(unsafe.Add(a, _consts[4]))
	base.MemoryFill(m, bn+l, bm, x)
	T = l
u:
	az = 2147483647
	if uint32(T) < uint32(az) {
		goto v
	}
	U = az
w:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto i
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto i
	}
	aC = base.I32_trunc_sat_f64_s(c)
x:
	bp = 0
	aD = *(*int32)(unsafe.Add(a, _consts[4]))
	d = aD + U
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bp
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(w)
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(W)
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	aQ = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = aQ
	aR = 1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aQ
	bC = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bC
	aE = Fn1863(m, b+16, b)
	a = m.M
	if aE != 2 {
		aG = aE
		goto j
	}
	if base.I32_wrap_i64(h) == 2 {
		goto e
	}
	if h&4294967167 != 67 {
		goto e
	}
	aF = base.I32_trunc_sat_f64_u(o)
	if aF != 0 {
		goto y
	}
	g = float64(0)
k:
	if base.F64_gt(g, float64(-2.147483649e+09)) == 0 {
		goto l
	}
	if base.F64_lt(g, float64(2.147483648e+09)) == 0 {
		goto l
	}
	aJ = base.I32_trunc_sat_f64_s(g)
z:
	aK = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+23)) = uint8(aK)
	*(*uint8)(unsafe.Add(a, uint32(d)+22)) = uint8(y)
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(aK)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aJ
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 9
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(U)
	m.G0 = b + 192
	return
g:
	return
c:
	bi = 0
	*(*int32)(unsafe.Add(a, _consts[60])) = B
	*(*int32)(unsafe.Add(a, _consts[59])) = C
	*(*int32)(unsafe.Add(a, _consts[61])) = t
	*(*int64)(unsafe.Add(a, _consts[63])) = z
	*(*float64)(unsafe.Add(a, _consts[64])) = A
	*(*int32)(unsafe.Add(a, _consts[62])) = u
	v = t
	w = u
	h = z
	o = A
	goto d
b:
	if r == 0 {
		goto a
	}
	a0 = 0
	Z = *(*int32)(unsafe.Add(a, _consts[66]))
	if Z == a0 {
		goto a
	}
	aa = 0
	E = *(*int32)(unsafe.Add(a, _consts[4]))
	G = aa
	H = Z
	J = aa
	F = G
	p = H
	I = J
A:
	ab = F + 1
	if ab < F {
		goto B
	}
	K = ab
C:
	if K != 512 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(E+p))) = 0
D:
	e = E + p
	ac = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ad != C {
		goto E
	}
	if ac == B {
		goto F
	}
E:
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_s(ad)
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = y
	aM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aM
	bu = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bv
	a1 = Fn1850(m, b+128, b+112)
	a = m.M
	if a1 == 0 {
		goto m
	}
	aN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aN
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_s(ac)
	bw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aN
	a2 = Fn1850(m, b+96, b+80)
	a = m.M
	if a2 == 0 {
		goto m
	}
F:
	ae = *(*int32)(unsafe.Add(a, uint32(e)+16))
	af = int32(*(*uint16)(unsafe.Add(a, uint32(e)+20)))
	L = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if I == 0 {
		goto G
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(E+I))) = a3
	a4 = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, uint32(e))) = a5
	*(*int32)(unsafe.Add(a, _consts[66])) = p
G:
	if L == 0 {
		goto a
	}
	if ae != 0 {
		goto H
	}
	V = 1
I:
	aT = base.F64_convert_i32_s(ae)
	if r != 0 {
		t = L
		u = af
		z = V
		A = aT
		goto c
	}
	v = L
	w = af
	h = V
	o = aT
	goto d
a:
	bz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bA
	N = Fn852(m, b+64, W)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto g
	}
	a7 = 0
	O = *(*int32)(unsafe.Add(a, _consts[67]))
	n = *(*int64)(unsafe.Add(a, _consts[68]))
	q = *(*float64)(unsafe.Add(a, _consts[69]))
	if r == a7 {
		v = N
		w = O
		h = n
		o = q
		goto d
	}
	a8 = 0
	ah = *(*int32)(unsafe.Add(a, _consts[4]))
	ai = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	s = int32(*(*uint16)(unsafe.Add(a, uint32(ai<<1)+uint32(_consts[8]))))
	P = ai * 12
	j = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[9])))
	a9 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[10])))
	if uint32(a9) <= uint32(j) {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[9]))) = j + s
	ba = *(*int32)(unsafe.Add(a, _consts[11]))
	bb = -2
	*(*uint8)(unsafe.Add(a, uint32(ba+int32(uint32(j)>>4)))) = uint8(bb)
	if s == 0 {
		aj = j
		goto n
	}
	bc = 0
	bd = *(*int32)(unsafe.Add(a, _consts[4]))
	base.MemoryFill(m, bd+j, bc, s)
	Q = j
K:
	ak = 2147483647
	if uint32(Q) < uint32(ak) {
		goto L
	}
	R = ak
M:
	k = ah + R
	bf = 0
	bg = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, uint32(k))) = bg
	if base.F64_gt(c, float64(-2.147483649e+09)) == bf {
		goto o
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto o
	}
	an = base.I32_trunc_sat_f64_s(c)
N:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = an
	if base.F64_gt(i, float64(-2.147483649e+09)) == 0 {
		goto p
	}
	if base.F64_lt(i, float64(2.147483648e+09)) == 0 {
		goto p
	}
	aq = base.I32_trunc_sat_f64_s(i)
O:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aq
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	aO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aO
	aP = 1
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aO
	bB = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bB
	ar = Fn1863(m, b+48, b+32)
	a = m.M
	if ar != 2 {
		at = ar
		goto q
	}
	if base.I32_wrap_i64(n) == 2 {
		goto f
	}
	if n&4294967167 != 67 {
		goto f
	}
	as = base.I32_trunc_sat_f64_u(q)
	if as != 0 {
		goto P
	}
	f = float64(0)
r:
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto s
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto s
	}
	aw = base.I32_trunc_sat_f64_s(f)
Q:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = aw
	*(*uint16)(unsafe.Add(a, uint32(k)+20)) = uint16(O)
	*(*int32)(unsafe.Add(a, _consts[66])) = R
	t = N
	u = O
	z = n
	A = q
	goto c
B:
	K = 2147483647
	goto C
m:
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if ag != 0 {
		G = K
		H = ag
		J = p
		F = G
		p = H
		I = J
		goto A
	}
	goto a
H:
	V = 72
	goto I
n:
	Q = aj
	goto K
J:
	be = Fn1760(m, s, a8)
	a = m.M
	aj = be
	goto n
L:
	R = Q
	goto M
o:
	if base.F64_lt(c, float64(0)) != 0 {
		goto R
	}
	al = 2147483647
S:
	if base.F64_ne(c, c) != 0 {
		goto T
	}
	am = al
U:
	an = am
	goto N
R:
	al = -2147483648
	goto S
T:
	am = 0
	goto U
p:
	if base.F64_lt(i, float64(0)) != 0 {
		goto V
	}
	ao = 2147483647
W:
	if base.F64_ne(i, i) != 0 {
		goto X
	}
	ap = ao
Y:
	aq = ap
	goto O
V:
	ao = -2147483648
	goto W
X:
	ap = 0
	goto Y
f:
	f = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(q))
	goto r
q:
	if at != 0 {
		f = float64(0)
		goto r
	}
	goto f
P:
	bh = *(*int32)(unsafe.Add(a, uint32(ah+as)))
	at = base.B2i32(bh == 0)
	goto q
s:
	if base.F64_lt(f, float64(0)) != 0 {
		goto Z
	}
	au = 2147483647
aa:
	if base.F64_ne(f, f) != 0 {
		goto ab
	}
	av = au
ac:
	aw = av
	goto Q
Z:
	au = -2147483648
	goto aa
ab:
	av = 0
	goto ac
h:
	T = ay
	goto u
t:
	bo = Fn1760(m, x, 0)
	a = m.M
	ay = bo
	goto h
v:
	U = T
	goto w
i:
	if base.F64_lt(c, float64(0)) != 0 {
		goto ad
	}
	aA = 2147483647
ae:
	if base.F64_ne(c, c) != 0 {
		goto af
	}
	aB = aA
ag:
	aC = aB
	goto x
ad:
	aA = -2147483648
	goto ae
af:
	aB = 0
	goto ag
e:
	g = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(o))
	goto k
j:
	if aG != 0 {
		g = float64(0)
		goto k
	}
	goto e
y:
	bq = *(*int32)(unsafe.Add(a, uint32(aD+aF)))
	aG = base.B2i32(bq == 0)
	goto j
l:
	if base.F64_lt(g, float64(0)) != 0 {
		goto ah
	}
	aH = 2147483647
ai:
	if base.F64_ne(g, g) != 0 {
		goto aj
	}
	aI = aH
ak:
	aJ = aI
	goto z
ah:
	aH = -2147483648
	goto ai
aj:
	aI = 0
	goto ak
}
func Fn839(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, f, ai, o, aj, ak, t, G, H, u, g, p, al, v, q, am int64
	var an, I, h, ao, d, J, K, ap, L, N, aq, ar, O, w, as, at int64
	var au, av, x, y, e, aw, i, P, Q, ax, R int64
	var ay, b, j, S, c, az, aA, aB, T, z, aC, aD, aE, r, aF, aG int32
	var aH, U, aI, aJ, aK, aL, aM, V, W, X, aN, Y, aO, aP, aQ, aR int32
	var aS, Z, aT, aU, aa, aV, aW int32
	var aX, aY, A, B, ab, ac, ad, C, D, s, aZ, ae, E, a0, k, af float64
	var ag, F, a1, ah, l float64
	_ = aI
	n = 0
	ay = m.G0
	b = ay - 304
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = n
	j = *(*int32)(unsafe.Add(a, _consts[4]))
	aX = *(*float64)(unsafe.Add(a, uint32(l1)))
	S = base.I32_trunc_sat_f64_u(aX)
	c = j + S
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(az) < 3 {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(aA) < 3 {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = *(*int64)(unsafe.Add(a, uint32(j+aB)+16))
	if f == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(f) {
		goto j
	}
	B = base.F64_reinterpret_i64(f)
k:
	ab = float64(0)
	if base.F64_gt(B, ab)|base.F64_lt(B, ab) != 1 {
		goto b
	}
a:
	R = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
	m.G0 = b + 304
	return
f:
	Fn1758(m, 42, 4616)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn1758(m, 42, 4504)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	G = 2
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = G
	H = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = G
	Fn1834(m, S, 2, b+160)
	a = m.M
	D = float64(0)
	u = 0
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if aF == 0 {
		p = u
		s = D
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aG == 0 {
		p = u
		s = D
		goto g
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = *(*int64)(unsafe.Add(a, uint32(j+aH)))
	if g == 0 {
		p = u
		s = D
		goto g
	}
	if 18444492273895866367 < uint64(g) {
		goto m
	}
	p = 1
	s = base.F64_reinterpret_i64(g)
g:
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = s
n:
	E = float64(0)
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 4 <= uint32(aK) {
		goto o
	}
	d = 0
	k = E
d:
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = J
	K = 1
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = J
	ap = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ap
	W = Fn1863(m, b+112, b+96)
	a = m.M
	if W != 2 {
		Y = W
		goto p
	}
	if base.I32_wrap_i64(d) == 2 {
		goto i
	}
	if d&4294967167 != 67 {
		goto i
	}
	X = base.I32_trunc_sat_f64_u(k)
	if X == 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(j+X)))
	Y = base.B2i32(aN == 0)
p:
	if Y != 0 {
		goto a
	}
i:
	L = 4661656622886551552
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = L
	N = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = N
	aq = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = N
	Fn807(m, b+288, b+80, b+64, 1607383141)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto c
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = O
	af = *(*float64)(unsafe.Add(a, uint32(b)+288))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = af
	w = O & 4294967295
	if base.B2i32(w != 7)&base.B2i32(w != 0) != 0 {
		goto q
	}
	if base.I32_trunc_sat_f64_u(af) == 0 {
		goto a
	}
q:
	if w != 6 {
		goto l
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = av
	Fn1170(m, b+288, b+48, b+32)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto c
	}
	x = int64(*(*uint32)(unsafe.Add(a, uint32(b)+296)))
	ag = *(*float64)(unsafe.Add(a, uint32(b)+288))
	F = float64(0)
	y = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(aQ) < 4 {
		i = y
		l = F
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(aR) < 4 {
		i = y
		l = F
		goto e
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = *(*int64)(unsafe.Add(a, uint32(j+aS)+24))
	if e == 0 {
		i = y
		l = F
		goto e
	}
	if 18444492273895866367 < uint64(e) {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e
	i = 1
	l = base.F64_reinterpret_i64(e)
e:
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	P = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b))) = P
	Q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = P
	ax = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ax
	aT = Fn1863(m, b+16, b)
	a = m.M
	switch aT {
	case 0, 2:
		goto s
	default:
	}
	if x != 32 {
		goto a
	}
	aU = 1
	*(*uint8)(unsafe.Add(a, uint32(j+base.I32_trunc_sat_f64_u(ag))+34)) = uint8(aU)
	goto a
t:
	if o == 0 {
		goto b
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ak
	z = b + 176
	t = *(*int64)(unsafe.Add(a, uint32(z)+8))
	if t != 1 {
		goto u
	}
	ac = *(*float64)(unsafe.Add(a, uint32(z)))
	ad = float64(0)
	r = base.F64_gt(ac, ad) | base.F64_lt(ac, ad)
h:
	if r != 0 {
		goto a
	}
	goto b
j:
	if f&4398046511104 == 0 {
		goto v
	}
	T = b + 288
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(T))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
	ai = *(*int64)(unsafe.Add(a, uint32(b)+296))
	aY = *(*float64)(unsafe.Add(a, uint32(b)+288))
	A = aY
	o = ai
w:
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = o
	if 1 < uint64(o+-1) {
		goto t
	}
	B = A
	goto k
v:
	A = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	o = int64(uint64(f)>>43) & 255
	goto w
u:
	C = *(*float64)(unsafe.Add(a, uint32(z)))
	if t&-129 == 67 {
		aC = 0
		aD = *(*int32)(unsafe.Add(a, _consts[4]))
		aE = *(*int32)(unsafe.Add(a, uint32(aD+base.I32_trunc_sat_f64_u(C))))
		r = base.B2i32(aE != aC)
		goto h
	}
	if t == 4 {
		r = base.F64_ne(C, float64(0))
		goto h
	}
	r = base.B2i32(base.I32_trunc_sat_f64_u(C) != 0)
	goto h
m:
	if g&4398046511104 == 0 {
		goto x
	}
	U = b + 288
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(U))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
	al = *(*int64)(unsafe.Add(a, uint32(b)+296))
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+288))
	v = al
	ae = aZ
y:
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = v
	if v&4294967294 != 38 {
		goto n
	}
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = q
	am = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = q
	aI = Fn1699(m, b+144, b+128, 2)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto c
	}
	goto a
x:
	v = int64(uint64(g)>>43) & 255
	ae = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto y
c:
	return
o:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if !(4 <= uint32(aL)) {
		d = 0
		k = E
		goto d
	}
	I = 0
	aM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int64)(unsafe.Add(a, uint32(j+aM)+24))
	if h == I {
		d = I
		k = E
		goto d
	}
	if !(18444492273895866367 < uint64(h)) {
		d = 1
		k = base.F64_reinterpret_i64(h)
		goto d
	}
	if h&4398046511104 != 0 {
		V = b + 288
		*(*int64)(unsafe.Add(a, uint32(V)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(V))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		ao = *(*int64)(unsafe.Add(a, uint32(b)+296))
		a0 = *(*float64)(unsafe.Add(a, uint32(b)+288))
		d = ao
		k = a0
		goto d
	}
	d = int64(uint64(h)>>43) & 255
	k = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto d
r:
	if e&4398046511104 != 0 {
		Z = b + 288
		*(*int64)(unsafe.Add(a, uint32(Z)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(Z))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		aw = *(*int64)(unsafe.Add(a, uint32(b)+296))
		a1 = *(*float64)(unsafe.Add(a, uint32(b)+288))
		i = aw
		l = a1
		goto e
	}
	ah = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = ah
	i = int64(uint64(e)>>43) & 255
	l = ah
	goto e
s:
	aa = base.I32_wrap_i64(x)
	if aa&-129 == 67 {
		goto f
	}
	if aa < 6 {
		goto f
	}
	if base.B2i32(x == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ag) == 0) != 0 {
		goto f
	}
	goto a
	goto a
}
func Fn857(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aw, b, C, ax, v, k, D, ay, d, h, E, F, G, w, l, az int32
	var aA, aB, aC, e, aD, H, n, I, J, aE, K, aF, aG, aH, L, x int32
	var N, aI, aJ, y, O, aK, aL, P, Q, R, S, aM, T, U, i, aN int32
	var aO, aP, aQ, aR, aS, V, W, o, aT, j, X, Y, Z, aU, aa, aV int32
	var aW, ab, ac, aX, aY, ad, ae, af, ag, ah, ai, aj, aZ, a0 int32
	var z, ak, A, al, am, a1, a2, a3, f, p, an, a4, ao, ap, q, g float64
	var a5, a6, r, aq, ar, s, a7, c float64
	var B, as, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, at, t int64
	var bk, bl, bm, au, u, bn, bo, bp, av, bq, br, bs, bt, bu, bv, bw int64
	var bx, by, bz, bA, bB, bC int64
	aw = m.G0
	b = aw - 352
	m.G0 = b
	z = *(*float64)(unsafe.Add(a, uint32(l1)))
	B = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	if B != 9 {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, _consts[4]))
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(C+base.I32_trunc_sat_f64_u(z))+4)))
	d = C
	A = base.F64_convert_i32_u(ax & 1)
j:
	al = float64(0)
	if base.F64_gt(A, al)|base.F64_lt(A, al) != 1 {
		L = d
		goto f
	}
	h = d + base.I32_trunc_sat_f64_u(z)
	E = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = E
	F = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(F<<1)+uint32(_consts[8]))))
	w = F * 12
	l = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[9])))
	az = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[10])))
	if uint32(az) <= uint32(l) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[9]))) = l + G
	aA = *(*int32)(unsafe.Add(a, _consts[11]))
	aB = 72
	*(*uint8)(unsafe.Add(a, uint32(aA+int32(uint32(l)>>4)))) = uint8(aB)
	e = l
l:
	aD = 0
	H = *(*int32)(unsafe.Add(a, _consts[4]))
	n = H + e
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 4
	I = e + 16
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(n))) = E
	base.MemoryFill(m, H+I, int32(0), int32(32))
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	am = *(*float64)(unsafe.Add(a, uint32(l2)))
	J = base.I32_trunc_sat_f64_u(am)
	aE = *(*int32)(unsafe.Add(a, uint32(d+J)))
c:
	a3 = *(*float64)(unsafe.Add(a, uint32(l1)))
	y = d + base.I32_trunc_sat_f64_u(a3)
	O = int32(*(*uint16)(unsafe.Add(a, uint32(y)+4)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(y)+20)))
	if aK == 0 {
		goto m
	}
	bc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bf
	Fn767(m, b+336, b+272, b+256, 2, O)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
n:
	f = *(*float64)(unsafe.Add(a, uint32(b)+336))
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto g
	}
	i = base.I32_trunc_sat_f64_s(f)
o:
	if i == -1 {
		goto p
	}
	aN = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(J)
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 0
	p = base.F64_convert_i32_s(i)
	an = base.F64_convert_i32_s(aN)
	if as&4294967295 != 195 {
		goto q
	}
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = an
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = p
	at = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = at
	t = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = t
	bk = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = t
	bl = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bm
	Fn1001(m, b+288, b+160, b+144, b+128)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
r:
	av = *(*int64)(unsafe.Add(a, uint32(b)+296))
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+288))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = av
	bq = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bq
	Fn1842(m, b+336, e, b+112)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, _consts[70]))
	if i != aQ {
		goto c
	}
	if i < aE {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
p:
	aR = *(*int32)(unsafe.Add(a, uint32(d+e)))
	if aR != 0 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
d:
	m.G0 = b + 352
	return
b:
	Fn1758(m, 42, 38144)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	af = 0
	if N&33 == af {
		aj = af
		goto v
	}
	ag = *(*int32)(unsafe.Add(a, uint32(x)+8))
	ah = 0
	if ah < ag {
		goto w
	}
	ai = ah
x:
	aj = ai
v:
	bz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bC
	Fn855(m, l0, b+16, b, 0, aj)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto d
f:
	a2 = *(*float64)(unsafe.Add(a, uint32(l1)))
	x = L + base.I32_trunc_sat_f64_u(a2)
	N = int32(*(*uint16)(unsafe.Add(a, uint32(x)+4)))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(x)+20)))
	if aI == 0 {
		goto u
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bb
	Fn767(m, l0, b+48, b+32, 0, N)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto d
y:
	if k&-129 == 67 {
		goto b
	}
	if k < 6 {
		goto b
	}
	K = 0
	if base.B2i32(B != 7)|base.B2i32(v != K) == K {
		goto b
	}
	Fn714(m, b+336, 9)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if k != aG {
		goto b
	}
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+336))
	if v != base.I32_trunc_sat_f64_u(a1) {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, _consts[4]))
	L = aH
	goto f
i:
	v = base.I32_trunc_sat_f64_u(z)
	k = base.I32_wrap_i64(B)
	if k != 9 {
		goto y
	}
	D = *(*int32)(unsafe.Add(a, _consts[4]))
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(D+v)+4)))
	if ay&1 != 0 {
		goto z
	}
	ak = float64(0)
A:
	d = D
	A = ak
	goto j
z:
	ak = float64(1)
	goto A
k:
	aC = Fn1760(m, G, 72)
	a = m.M
	e = aC
	goto l
a:
	return
t:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(e)
	goto d
m:
	if O&33 != 0 {
		goto B
	}
	S = 0
C:
	bg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bj
	Fn855(m, b+336, b+240, b+224, 2, S)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto n
B:
	P = *(*int32)(unsafe.Add(a, uint32(y)+8))
	Q = 0
	if Q < P {
		goto D
	}
	R = Q
E:
	S = R
	goto C
D:
	R = P
	goto E
g:
	if base.F64_lt(f, float64(0)) != 0 {
		goto F
	}
	T = 2147483647
G:
	if base.F64_ne(f, f) != 0 {
		goto H
	}
	U = T
I:
	i = U
	goto o
F:
	T = -2147483648
	goto G
H:
	U = 0
	goto I
s:
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = as
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 2
	V = aS & 144
	if V != 0 {
		goto J
	}
	ao = float64(0)
K:
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = ao
	if V != 0 {
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 1
	ap = base.F64_add(p, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = ap
	c = ap
M:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto N
	}
	if base.F64_lt(c, float64(2.147483648e+09)) != 0 {
		goto O
	}
N:
	if base.F64_lt(c, float64(0)) != 0 {
		goto P
	}
	ad = 2147483647
Q:
	if base.F64_ne(c, c) != 0 {
		goto R
	}
	ae = ad
S:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ae
	goto c
q:
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = an
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = p
	au = 67
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = au
	u = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = u
	bn = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = u
	bo = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bp
	Fn634(m, b+288, b+208, b+192, b+176)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto r
J:
	ao = float64(1)
	goto K
L:
	br = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bw
	W = b + 288
	o = b + 96
	aT = m.G0
	j = aT - 16
	m.G0 = j
	q = *(*float64)(unsafe.Add(a, uint32(b+80)))
	g = base.F64_add(q, float64(1))
	a5 = *(*float64)(unsafe.Add(a, uint32(b+64)))
	if base.F64_eq(a5, float64(0)) != 0 {
		s = g
		goto e
	}
	X = *(*int32)(unsafe.Add(a, _consts[4]))
	a6 = *(*float64)(unsafe.Add(a, uint32(o)))
	Y = base.I32_trunc_sat_f64_u(a6)
	Z = *(*int32)(unsafe.Add(a, uint32(X+Y)))
	if Z != -1 {
		aa = Z
		goto T
	}
	bx = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(j))) = by
	aU = Fn580(m, j)
	a = m.M
	aa = aU
T:
	if base.F64_ge(g, base.F64_convert_i32_s(aa)) != 0 {
		s = g
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if aV != 67 {
		s = g
		goto e
	}
	r = base.F64_add(base.F64_add(q, q), base.F64_convert_i32_u(Y))
	if base.F64_gt(r, float64(-2.147483649e+09)) == 0 {
		goto h
	}
	if base.F64_lt(r, float64(2.147483648e+09)) == 0 {
		goto h
	}
	ab = base.I32_trunc_sat_f64_s(r)
U:
	ac = X + ab
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(ac)+6)))
	if uint32((aX+8192)&65535) < 64512 {
		goto V
	}
	aq = base.F64_add(q, float64(2))
W:
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(ac)+4)))
	if aY&64512 != 55296 {
		goto X
	}
	ar = aq
Y:
	s = ar
e:
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(W))) = s
	m.G0 = j + 16
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+288))
	c = a7
	goto M
h:
	aW = Fn1747(m, r)
	a = m.M
	ab = aW
	goto U
V:
	aq = g
	goto W
X:
	ar = g
	goto Y
O:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = base.I32_trunc_sat_f64_s(c)
	goto c
P:
	ad = -2147483648
	goto Q
R:
	ae = 0
	goto S
w:
	ai = ag
	goto x
}
func Fn879(m *base.Module, l0 int32, l1 int32) {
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
	c = *(*int32)(unsafe.Add(a, _consts[4]))
	aD = 1
	j = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	L = 195
	N = int32(*(*uint16)(unsafe.Add(a, uint32(j<<(uint(aD)%32))+uint32(_consts[8]))))
	x = j * 12
	k = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[9])))
	aE = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[10])))
	if uint32(aE) <= uint32(k) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[9]))) = k + N
	aF = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*uint8)(unsafe.Add(a, uint32(aF+int32(uint32(k)>>4)))) = uint8(L)
	l = k
d:
	h = c + l
	*(*int32)(unsafe.Add(a, uint32(h))) = 3
	ap = base.F64_add(base.F64_floor(base.F64_div(v, float64(8.64e+07))), float64(4))
	aq = float64(7)
	ar = base.F64_add(base.F64_mul(base.F64_sub(ap, base.F64_mul(base.F64_floor(base.F64_div(ap, aq)), aq)), float64(3)), float64(30448))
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
	Fn1104(m, b+208, b+112)
	a = m.M
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+208))
	O = 195
	P = int32(*(*uint16)(unsafe.Add(a, uint32(j<<1)+uint32(_consts[8]))))
	y = j * 12
	n = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[9])))
	aK = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[10])))
	if uint32(aK) <= uint32(n) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[9]))) = n + P
	aL = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*uint8)(unsafe.Add(a, uint32(aL+int32(uint32(n)>>4)))) = uint8(O)
	o = n
f:
	i = c + o
	*(*int32)(unsafe.Add(a, uint32(i))) = 3
	au = base.F64_add(base.F64_mul(a9, float64(3)), float64(30480))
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
	Fn1102(m, b+208, b+96)
	a = m.M
	d = base.F64_add(base.F64_floor(base.F64_div(v, float64(3.1556952e+10))), float64(1970))
	ax = base.F64_mul(base.F64_add(base.F64_floor(base.F64_div(base.F64_add(d, float64(-1601)), float64(400))), base.F64_sub(base.F64_add(base.F64_mul(base.F64_add(d, float64(-1970)), float64(365)), base.F64_floor(base.F64_mul(base.F64_add(d, float64(-1969)), float64(0.25)))), base.F64_floor(base.F64_div(base.F64_add(d, float64(-1901)), float64(100))))), float64(8.64e+07))
	if base.F64_gt(ax, v) == 0 {
		goto g
	}
	w = base.F64_add(d, float64(-1))
a:
	ba = *(*float64)(unsafe.Add(a, uint32(b)+208))
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	R = 195
	S = int32(*(*uint16)(unsafe.Add(a, uint32(Q<<1)+uint32(_consts[8]))))
	z = Q * 12
	p = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[9])))
	aQ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[10])))
	if uint32(aQ) <= uint32(p) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[9]))) = p + S
	aR = *(*int32)(unsafe.Add(a, _consts[11]))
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
	aW = Fn612(m, b+80, b+64, b+48)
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
	aY = Fn612(m, b+32, b+16, b)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = aB
	m.G0 = b + 224
	return
c:
	aG = Fn1760(m, N, L)
	a = m.M
	l = aG
	goto d
e:
	aM = Fn1760(m, P, O)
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
	aS = Fn1760(m, S, R)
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
func Fn1041(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, h, G, at, H, au, av, I, aw, ax, p, J, ay, az, K, aA int64
	var aB, aC, L, aD, aE, aF, aG, aH, N, O, aI, aJ, P, e, Q, R int64
	var aK, aL, aM, aN int64
	var aO, b, u, aP, c, i, v, w, f, S, T, U, V, q, W, aQ int32
	var aR, X, Y, j, x, aS, Z, aT, aa, y, z, r, ab, ac, ad, s int32
	var A, t, aU, ae, k, af, ag, aV, ah, ai, aW, aj, B, aX, aY, ak int32
	var C, al, am, l, an, aZ, a0, D, E, F, a1, ao, a2, g, ap, aq int32
	var ar, a3, a4, a5, a6, a7, a8, a9, ba, bb int32
	var n, d, as, bc float64
	o = 0
	aO = m.G0
	b = aO - 448
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = o
	u = Fn690(m)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if u == 0 {
		goto b
	}
	h = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	n = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(u)
	G = 7
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = G
	at = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = at
	Fn503(m, b+432, b+256)
	a = m.M
	c = *(*int32)(unsafe.Add(a, _consts[4]))
	i = c + u
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	w = v * 20
	f = *(*int32)(unsafe.Add(a, uint32(i)+12))
	S = w + f
	if base.I32_wrap_i64(h) != 5 {
		goto h
	}
	if w < 1 {
		goto b
	}
	T = base.I32_trunc_sat_f64_u(n)
	U = 2147483647
	if uint32(T) < uint32(U) {
		goto i
	}
	V = U
j:
	q = f
k:
	W = c + q
	aQ = *(*int32)(unsafe.Add(a, uint32(W+4)))
	if aQ != V {
		goto l
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(W+18))))
	if aR&255 == 5 {
		g = q
		goto c
	}
l:
	X = q + 20
	if X < S {
		q = X
		goto k
	}
b:
	a3 = Fn690(m)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(a3)
	K = 7
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = K
	aA = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aC
	Fn616(m, b+432, b+160, b+144)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	bc = *(*float64)(unsafe.Add(a, uint32(b)+432))
	if base.F64_eq(bc, float64(0)) != 0 {
		goto m
	}
	a6 = Fn690(m)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(a6)
	L = 7
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = L
	aD = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aF
	Fn789(m, b+368, b+128, b+112)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aH
d:
	m.G0 = b + 448
	return
m:
	N = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = N
	O = 4674487923582697472
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = O
	aI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = N
	Fn740(m, b+368, b+96, b+80)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	P = 6
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = P
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e
	Q = 7
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	R = 4678108615372963840
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	aK = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aL
	Fn479(m, b+320, b+64, b+48, b+32, b+16)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b))) = aN
	Fn1756(m, b)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	if g == 0 {
		goto b
	}
	ap = c + g
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(ap)+16)))
	if aq&1 != 0 {
		goto b
	}
	ar = int32(uint32(aq) >> 8)
	p = base.I64_extend_i32_u(ar)
	as = *(*float64)(unsafe.Add(a, uint32(ap)+8))
	if ar != 58 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = p
	J = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = J
	Fn1847(m, b+432, b+176)
	a = m.M
	ay = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = az
	goto d
h:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if Y&8 != 0 {
		goto o
	}
	if w < 1 {
		goto b
	}
	j = f
p:
	x = c + j
	aS = *(*int32)(unsafe.Add(a, uint32(x)))
	if aS != l2 {
		goto q
	}
	Z = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if Z == base.I32_trunc_sat_f64_u(n) {
		g = j
		goto c
	}
	H = int64(*(*uint8)(unsafe.Add(a, uint32(x+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_s(Z)
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = H
	au = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = av
	aT = Fn1850(m, b+208, b+192)
	a = m.M
	if aT != 0 {
		g = j
		goto c
	}
q:
	aa = j + 20
	if aa < S {
		j = aa
		goto p
	}
	goto b
i:
	V = T
	goto j
o:
	if Y&32 == 0 {
		goto r
	}
	y = c + f
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y)+19)))
	r = z & 31
	ab = int32(1) << (uint(z) % 32)
	if ab < 16 {
		s = 0
		goto e
	}
	if 15 < uint32(r) {
		goto s
	}
	d = base.F64_convert_i32_u(int32(5) << (uint(r) % 32))
t:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto f
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto f
	}
	s = base.I32_trunc_sat_f64_s(d)
e:
	A = int32(int64(y) + int64(int32(20)<<(uint(z)%32)))
	if s == 0 {
		goto u
	}
	base.MemoryFill(m, A, int32(0), s)
u:
	if v < 1 {
		goto v
	}
	t = 0
w:
	aU = *(*int32)(unsafe.Add(a, uint32(y+t*20)))
	ae = aU
x:
	k = ae & int32(int64(int32(2)<<(uint(r)%32))+int64(int32(-1)))
	if ab < 32769 {
		goto y
	}
	af = 2
	ag = A + int32(uint32(k)>>(uint(af)%32))*20 + k<<(uint(af)%32)&12
	aV = *(*int32)(unsafe.Add(a, uint32(ag)))
	if aV != 0 {
		goto g
	}
	ah = t + 1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ah
	B = ah
z:
	if B != v {
		t = B
		goto w
	}
v:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	aY = aX & 223
	*(*uint8)(unsafe.Add(a, uint32(i)+4)) = uint8(aY)
r:
	ak = c + f
	C = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+19)))
	al = int32(int64(ak) + int64(int32(20)<<(uint(C)%32)))
	am = l2
A:
	l = am & int32(int64(int32(2)<<(uint(C)%32))+int64(int32(-1)))
	if int32(1)<<(uint(C)%32) < 32769 {
		goto B
	}
	an = 2
	aZ = *(*int32)(unsafe.Add(a, uint32(al+int32(uint32(l)>>(uint(an)%32))*20+l<<(uint(an)%32)&12)))
	D = aZ
C:
	if D == 0 {
		goto b
	}
	E = f + -20 + D*20
	F = c + E
	a1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if a1 != l2 {
		goto D
	}
	ao = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if ao == base.I32_trunc_sat_f64_u(n) {
		g = E
		goto c
	}
	I = int64(*(*uint8)(unsafe.Add(a, uint32(F)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_s(ao)
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = I
	aw = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ax
	a2 = Fn1850(m, b+240, b+224)
	a = m.M
	if a2 != 0 {
		g = E
		goto c
	}
D:
	am = l + 1
	goto A
f:
	if base.F64_lt(d, float64(0)) != 0 {
		goto E
	}
	ac = 2147483647
F:
	if base.F64_ne(d, d) != 0 {
		goto G
	}
	ad = ac
H:
	s = ad
	goto e
s:
	d = base.F64_convert_i32_s(int32(10) << (uint(r) % 32))
	goto t
E:
	ac = -2147483648
	goto F
G:
	ad = 0
	goto H
I:
	aj = t + 1
	*(*uint16)(unsafe.Add(a, uint32(ai))) = uint16(aj)
	B = aj
	goto z
g:
	ae = k + 1
	goto x
y:
	ai = A + k>>3*20 + k<<1&14
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(ai))))
	if aW == 0 {
		goto I
	}
	goto g
B:
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(al+l>>3*20+l<<1&14))))
	D = a0
	goto C
n:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*float64)(unsafe.Add(a, uint32(l0))) = as
	goto d
}
func Fn1048(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, bW, b, f, J, an, aX, bX, ao, aY, aZ, a0, bY, a1, K, ap int32
	var o, bZ, b0, b1, b2, b3, u, a2, L, N, a3, a4, v, w, aq, b4 int32
	var b5, b6, a5, ar, O, as, a6, b7, at, a7, a8, a9, b8, ba, P, au int32
	var p, b9, ca, cb, cc, cd, x, bb, Q, R, bc, bd, e, c, h, d int32
	var ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, av, be, bf, aw int32
	var ax, S, ay, bg, cq, az, bh, bi, bj, cr, bk, T, aA, q, cs, ct int32
	var cu, cv, cw, y, bl, U, V, bm, bn, z, A, aB, cx, aC, bo, bp int32
	var aD, aE, W, aF, bq, cy, aG, br, bs, bt, cz, bu, X, aH, r, cA int32
	var cB, cC, cD, cE, B, bv, Y, Z, bw, bx, C, D, aI, cF, aJ, by int32
	var bz, aK, aL, aa, aM, bA, cG, aN, bB, bC, bD, cH, bE, ab, aO, s int32
	var cI, cJ, cK, cL, cM, E, bF, ac, ad, bG, bH, F, G, aP, cN, aQ int32
	var bI, bJ, aR, aS, ae, aT, bK, cO, aU, bL, bM, bN, cP, bO, af, aV int32
	var t, cQ, cR, cS, cT, cU, H, bP, ag, ah, bQ, bR, ai, I, aW, cV int32
	var i int32
	var aj, bS, cW, ak, bT, cX, al, bU, cY, am, bV, cZ int64
	var c0, j, c1, k, c2, l, c3, n float64
	g = l1
	bW = m.G0
	b = bW - 176
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, _consts[4]))
	J = f + l0
	an = *(*int32)(unsafe.Add(a, uint32(J)))
	aX = an + 1
	bX = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if aX <= bX {
		v = l0
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(J)+8))
	aY = aX << 1
	aZ = aY << (uint(ao) % 32)
	a0 = int32(int64(aZ) + int64(int32(12)))
	if uint32(a0) < 8193 {
		goto s
	}
	bY = Fn1760(m, a0, 0)
	a = m.M
	u = bY
b:
	a2 = 2147483647
	if uint32(u) < uint32(a2) {
		goto t
	}
	L = a2
u:
	N = f + L
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(N))) = an
	a3 = an << (uint(ao&31) % 32)
	if a3 == 0 {
		v = L
		goto h
	}
	a4 = 12
	base.MemoryCopy(m, N+a4, J+a4, a3)
	v = L
h:
	w = f + v
	aq = *(*int32)(unsafe.Add(a, uint32(w)))
	b4 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if b4 == 0 {
		goto v
	}
	b5 = 92
	*(*uint16)(unsafe.Add(a, uint32(w+aq<<1)+12)) = uint16(b5)
w:
	a5 = 1
	*(*int32)(unsafe.Add(a, uint32(w))) = aq + a5
	ar = *(*int32)(unsafe.Add(a, _consts[4]))
	O = ar + v
	as = *(*int32)(unsafe.Add(a, uint32(O)))
	a6 = as + a5
	b7 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if a6 <= b7 {
		e = v
		goto i
	}
	at = *(*int32)(unsafe.Add(a, uint32(O)+8))
	a7 = a6 << 1
	a8 = a7 << (uint(at) % 32)
	a9 = int32(int64(a8) + int64(int32(12)))
	if uint32(a9) < 8193 {
		goto x
	}
	b8 = Fn1760(m, a9, 0)
	a = m.M
	x = b8
c:
	bb = 2147483647
	if uint32(x) < uint32(bb) {
		goto y
	}
	Q = bb
z:
	R = ar + Q
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(R))) = as
	bc = as << (uint(at&31) % 32)
	if bc == 0 {
		e = Q
		goto i
	}
	bd = 12
	base.MemoryCopy(m, R+bd, O+bd, bc)
	e = Q
i:
	c = f + e
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	switch g + -8 {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
		goto C
	case 3, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25:
		goto j
	case 4:
		goto D
	case 5:
		goto E
	case 26:
		goto F
	default:
	}
	if g != 92 {
		goto j
	}
F:
	if h == 0 {
		goto G
	}
	*(*uint16)(unsafe.Add(a, uint32(c+d<<1)+12)) = uint16(g)
H:
	*(*int32)(unsafe.Add(a, uint32(c))) = d + 1
	i = e
a:
	m.G0 = b + 176
	return i
s:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(int32(int64(aZ)+int64(int32(19))))>>3))+uint32(_consts[34]))))
	K = int32(*(*uint16)(unsafe.Add(a, uint32(a1<<1)+uint32(_consts[8]))))
	ap = a1 * 12
	o = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[9])))
	bZ = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[10])))
	if uint32(bZ) <= uint32(o) {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[9]))) = o + K
	b0 = 0
	b1 = *(*int32)(unsafe.Add(a, _consts[11]))
	b2 = 254
	*(*uint8)(unsafe.Add(a, uint32(b1+int32(uint32(o)>>4)))) = uint8(b2)
	if K == b0 {
		u = o
		goto b
	}
	base.MemoryFill(m, f+o, int32(0), K)
	u = o
	goto b
I:
	b3 = Fn1760(m, K, 0)
	a = m.M
	u = b3
	goto b
t:
	L = u
	goto u
v:
	b6 = 92
	*(*uint8)(unsafe.Add(a, uint32(w+aq)+12)) = uint8(b6)
	goto w
x:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(int32(int64(a8)+int64(int32(19))))>>3))+uint32(_consts[34]))))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(ba<<1)+uint32(_consts[8]))))
	au = ba * 12
	p = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[9])))
	b9 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[10])))
	if uint32(b9) <= uint32(p) {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[9]))) = p + P
	ca = 0
	cb = *(*int32)(unsafe.Add(a, _consts[11]))
	cc = 254
	*(*uint8)(unsafe.Add(a, uint32(cb+int32(uint32(p)>>4)))) = uint8(cc)
	if P == ca {
		x = p
		goto c
	}
	base.MemoryFill(m, ar+p, int32(0), P)
	x = p
	goto c
J:
	cd = Fn1760(m, P, 0)
	a = m.M
	x = cd
	goto c
y:
	Q = x
	goto z
j:
	if h == 0 {
		goto K
	}
	co = 117
	*(*uint16)(unsafe.Add(a, uint32(c+d<<1)+12)) = uint16(co)
L:
	*(*int32)(unsafe.Add(a, uint32(c))) = d + 1
	av = g >> 12
	if 9 < av {
		goto M
	}
	j = base.F64_convert_i32_s(av + 48)
N:
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto k
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto k
	}
	aw = base.I32_trunc_sat_f64_s(j)
O:
	ax = *(*int32)(unsafe.Add(a, _consts[4]))
	S = ax + e
	ay = *(*int32)(unsafe.Add(a, uint32(S)))
	bg = ay + 1
	cq = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if bg <= cq {
		z = e
		goto l
	}
	az = *(*int32)(unsafe.Add(a, uint32(S)+8))
	bh = bg << 1
	bi = bh << (uint(az) % 32)
	bj = int32(int64(bi) + int64(int32(12)))
	if uint32(bj) < 8193 {
		goto P
	}
	cr = Fn1760(m, bj, 0)
	a = m.M
	y = cr
d:
	bl = 2147483647
	if uint32(y) < uint32(bl) {
		goto Q
	}
	U = bl
R:
	V = ax + U
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(V))) = ay
	bm = ay << (uint(az&31) % 32)
	if bm == 0 {
		z = U
		goto l
	}
	bn = 12
	base.MemoryCopy(m, V+bn, S+bn, bm)
	z = U
l:
	A = f + z
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	cx = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if cx == 0 {
		goto S
	}
	*(*uint16)(unsafe.Add(a, uint32(A+aB<<1)+12)) = uint16(aw)
T:
	*(*int32)(unsafe.Add(a, uint32(A))) = aB + 1
	aC = int32(uint32(g)>>8) & 15
	if 9 < uint32(aC) {
		goto U
	}
	k = base.F64_convert_i32_u(aC | 48)
V:
	if base.F64_gt(k, float64(-2.147483649e+09)) == 0 {
		goto m
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto m
	}
	aD = base.I32_trunc_sat_f64_s(k)
W:
	aE = *(*int32)(unsafe.Add(a, _consts[4]))
	W = aE + z
	aF = *(*int32)(unsafe.Add(a, uint32(W)))
	bq = aF + 1
	cy = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if bq <= cy {
		C = z
		goto n
	}
	aG = *(*int32)(unsafe.Add(a, uint32(W)+8))
	br = bq << 1
	bs = br << (uint(aG) % 32)
	bt = int32(int64(bs) + int64(int32(12)))
	if uint32(bt) < 8193 {
		goto X
	}
	cz = Fn1760(m, bt, 0)
	a = m.M
	B = cz
e:
	bv = 2147483647
	if uint32(B) < uint32(bv) {
		goto Y
	}
	Y = bv
Z:
	Z = aE + Y
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = br
	*(*int32)(unsafe.Add(a, uint32(Z))) = aF
	bw = aF << (uint(aG&31) % 32)
	if bw == 0 {
		C = Y
		goto n
	}
	bx = 12
	base.MemoryCopy(m, Z+bx, W+bx, bw)
	C = Y
n:
	D = f + C
	aI = *(*int32)(unsafe.Add(a, uint32(D)))
	cF = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if cF == 0 {
		goto aa
	}
	*(*uint16)(unsafe.Add(a, uint32(D+aI<<1)+12)) = uint16(aD)
ab:
	*(*int32)(unsafe.Add(a, uint32(D))) = aI + 1
	aJ = int32(uint32(g)>>4) & 15
	if 9 < uint32(aJ) {
		goto ac
	}
	l = base.F64_convert_i32_u(aJ | 48)
ad:
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto o
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto o
	}
	aK = base.I32_trunc_sat_f64_s(l)
ae:
	aL = *(*int32)(unsafe.Add(a, _consts[4]))
	aa = aL + C
	aM = *(*int32)(unsafe.Add(a, uint32(aa)))
	bA = aM + 1
	cG = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if bA <= cG {
		F = C
		goto p
	}
	aN = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	bB = bA << 1
	bC = bB << (uint(aN) % 32)
	bD = int32(int64(bC) + int64(int32(12)))
	if uint32(bD) < 8193 {
		goto af
	}
	cH = Fn1760(m, bD, 0)
	a = m.M
	E = cH
f:
	bF = 2147483647
	if uint32(E) < uint32(bF) {
		goto ag
	}
	ac = bF
ah:
	ad = aL + ac
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = bB
	*(*int32)(unsafe.Add(a, uint32(ad))) = aM
	bG = aM << (uint(aN&31) % 32)
	if bG == 0 {
		F = ac
		goto p
	}
	bH = 12
	base.MemoryCopy(m, ad+bH, aa+bH, bG)
	F = ac
p:
	G = f + F
	aP = *(*int32)(unsafe.Add(a, uint32(G)))
	cN = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if cN == 0 {
		goto ai
	}
	*(*uint16)(unsafe.Add(a, uint32(G+aP<<1)+12)) = uint16(aK)
aj:
	*(*int32)(unsafe.Add(a, uint32(G))) = aP + 1
	aQ = g & 15
	if 9 < uint32(aQ) {
		goto ak
	}
	n = base.F64_convert_i32_u(aQ | 48)
al:
	if base.F64_gt(n, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(n, float64(2.147483648e+09)) == 0 {
		goto q
	}
	aR = base.I32_trunc_sat_f64_s(n)
am:
	aS = *(*int32)(unsafe.Add(a, _consts[4]))
	ae = aS + F
	aT = *(*int32)(unsafe.Add(a, uint32(ae)))
	bK = aT + 1
	cO = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if bK <= cO {
		ai = F
		goto r
	}
	aU = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	bL = bK << 1
	bM = bL << (uint(aU) % 32)
	bN = int32(int64(bM) + int64(int32(12)))
	if uint32(bN) < 8193 {
		goto an
	}
	cP = Fn1760(m, bN, 0)
	a = m.M
	H = cP
g:
	bP = 2147483647
	if uint32(H) < uint32(bP) {
		goto ao
	}
	ag = bP
ap:
	ah = aS + ag
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = aU
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = bL
	*(*int32)(unsafe.Add(a, uint32(ah))) = aT
	bQ = aT << (uint(aU&31) % 32)
	if bQ == 0 {
		ai = ag
		goto r
	}
	bR = 12
	base.MemoryCopy(m, ah+bR, ae+bR, bQ)
	ai = ag
r:
	I = f + ai
	aW = *(*int32)(unsafe.Add(a, uint32(I)))
	cV = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if cV == 0 {
		goto aq
	}
	*(*uint16)(unsafe.Add(a, uint32(I+aW<<1)+12)) = uint16(aR)
ar:
	*(*int32)(unsafe.Add(a, uint32(I))) = aW + 1
	i = ai
	goto a
E:
	if h == 0 {
		goto as
	}
	cm = 114
	*(*uint16)(unsafe.Add(a, uint32(c+d<<1)+12)) = uint16(cm)
at:
	*(*int32)(unsafe.Add(a, uint32(c))) = d + 1
	i = e
	goto a
D:
	if h == 0 {
		goto au
	}
	ck = 102
	*(*uint16)(unsafe.Add(a, uint32(c+d<<1)+12)) = uint16(ck)
av:
	*(*int32)(unsafe.Add(a, uint32(c))) = d + 1
	i = e
	goto a
C:
	if h == 0 {
		goto aw
	}
	ci = 110
	*(*uint16)(unsafe.Add(a, uint32(c+d<<1)+12)) = uint16(ci)
ax:
	*(*int32)(unsafe.Add(a, uint32(c))) = d + 1
	i = e
	goto a
B:
	if h == 0 {
		goto ay
	}
	cg = 116
	*(*uint16)(unsafe.Add(a, uint32(c+d<<1)+12)) = uint16(cg)
az:
	*(*int32)(unsafe.Add(a, uint32(c))) = d + 1
	i = e
	goto a
A:
	if h == 0 {
		goto aA
	}
	ce = 98
	*(*uint16)(unsafe.Add(a, uint32(c+d<<1)+12)) = uint16(ce)
aB:
	*(*int32)(unsafe.Add(a, uint32(c))) = d + 1
	i = e
	goto a
G:
	*(*uint8)(unsafe.Add(a, uint32(c+d)+12)) = uint8(g)
	goto H
aA:
	cf = 98
	*(*uint8)(unsafe.Add(a, uint32(c+d)+12)) = uint8(cf)
	goto aB
ay:
	ch = 116
	*(*uint8)(unsafe.Add(a, uint32(c+d)+12)) = uint8(ch)
	goto az
aw:
	cj = 110
	*(*uint8)(unsafe.Add(a, uint32(c+d)+12)) = uint8(cj)
	goto ax
au:
	cl = 102
	*(*uint8)(unsafe.Add(a, uint32(c+d)+12)) = uint8(cl)
	goto av
as:
	cn = 114
	*(*uint8)(unsafe.Add(a, uint32(c+d)+12)) = uint8(cn)
	goto at
K:
	cp = 117
	*(*uint8)(unsafe.Add(a, uint32(c+d)+12)) = uint8(cp)
	goto L
M:
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(av)
	aj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aj
	bS = 4635822497680326656
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aj
	cW = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cW
	Fn1860(m, b+128, b+112, b+96)
	a = m.M
	c0 = *(*float64)(unsafe.Add(a, uint32(b)+128))
	j = c0
	goto N
k:
	if base.F64_lt(j, float64(0)) != 0 {
		goto aC
	}
	be = 2147483647
aD:
	if base.F64_ne(j, j) != 0 {
		goto aE
	}
	bf = be
aF:
	aw = bf
	goto O
aC:
	be = -2147483648
	goto aD
aE:
	bf = 0
	goto aF
P:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(int32(int64(bi)+int64(int32(19))))>>3))+uint32(_consts[34]))))
	T = int32(*(*uint16)(unsafe.Add(a, uint32(bk<<1)+uint32(_consts[8]))))
	aA = bk * 12
	q = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[9])))
	cs = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[10])))
	if uint32(cs) <= uint32(q) {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[9]))) = q + T
	ct = 0
	cu = *(*int32)(unsafe.Add(a, _consts[11]))
	cv = 254
	*(*uint8)(unsafe.Add(a, uint32(cu+int32(uint32(q)>>4)))) = uint8(cv)
	if T == ct {
		y = q
		goto d
	}
	base.MemoryFill(m, ax+q, int32(0), T)
	y = q
	goto d
aG:
	cw = Fn1760(m, T, 0)
	a = m.M
	y = cw
	goto d
Q:
	U = y
	goto R
S:
	*(*uint8)(unsafe.Add(a, uint32(A+aB)+12)) = uint8(aw)
	goto T
U:
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(aC)
	ak = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ak
	bT = 4635822497680326656
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ak
	cX = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cX
	Fn1860(m, b+128, b+80, b+64)
	a = m.M
	c1 = *(*float64)(unsafe.Add(a, uint32(b)+128))
	k = c1
	goto V
m:
	if base.F64_lt(k, float64(0)) != 0 {
		goto aH
	}
	bo = 2147483647
aI:
	if base.F64_ne(k, k) != 0 {
		goto aJ
	}
	bp = bo
aK:
	aD = bp
	goto W
aH:
	bo = -2147483648
	goto aI
aJ:
	bp = 0
	goto aK
X:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(int32(int64(bs)+int64(int32(19))))>>3))+uint32(_consts[34]))))
	X = int32(*(*uint16)(unsafe.Add(a, uint32(bu<<1)+uint32(_consts[8]))))
	aH = bu * 12
	r = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[9])))
	cA = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[10])))
	if uint32(cA) <= uint32(r) {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[9]))) = r + X
	cB = 0
	cC = *(*int32)(unsafe.Add(a, _consts[11]))
	cD = 254
	*(*uint8)(unsafe.Add(a, uint32(cC+int32(uint32(r)>>4)))) = uint8(cD)
	if X == cB {
		B = r
		goto e
	}
	base.MemoryFill(m, aE+r, int32(0), X)
	B = r
	goto e
aL:
	cE = Fn1760(m, X, 0)
	a = m.M
	B = cE
	goto e
Y:
	Y = B
	goto Z
aa:
	*(*uint8)(unsafe.Add(a, uint32(D+aI)+12)) = uint8(aD)
	goto ab
ac:
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(aJ)
	al = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = al
	bU = 4635822497680326656
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = al
	cY = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cY
	Fn1860(m, b+128, b+48, b+32)
	a = m.M
	c2 = *(*float64)(unsafe.Add(a, uint32(b)+128))
	l = c2
	goto ad
o:
	if base.F64_lt(l, float64(0)) != 0 {
		goto aM
	}
	by = 2147483647
aN:
	if base.F64_ne(l, l) != 0 {
		goto aO
	}
	bz = by
aP:
	aK = bz
	goto ae
aM:
	by = -2147483648
	goto aN
aO:
	bz = 0
	goto aP
af:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(int32(int64(bC)+int64(int32(19))))>>3))+uint32(_consts[34]))))
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(bE<<1)+uint32(_consts[8]))))
	aO = bE * 12
	s = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[9])))
	cI = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[10])))
	if uint32(cI) <= uint32(s) {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[9]))) = s + ab
	cJ = 0
	cK = *(*int32)(unsafe.Add(a, _consts[11]))
	cL = 254
	*(*uint8)(unsafe.Add(a, uint32(cK+int32(uint32(s)>>4)))) = uint8(cL)
	if ab == cJ {
		E = s
		goto f
	}
	base.MemoryFill(m, aL+s, int32(0), ab)
	E = s
	goto f
aQ:
	cM = Fn1760(m, ab, 0)
	a = m.M
	E = cM
	goto f
ag:
	ac = E
	goto ah
ai:
	*(*uint8)(unsafe.Add(a, uint32(G+aP)+12)) = uint8(aK)
	goto aj
ak:
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(aQ)
	am = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = am
	bV = 4635822497680326656
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = am
	*(*int64)(unsafe.Add(a, uint32(b))) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = am
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cZ
	Fn1860(m, b+128, b+16, b)
	a = m.M
	c3 = *(*float64)(unsafe.Add(a, uint32(b)+128))
	n = c3
	goto al
q:
	if base.F64_lt(n, float64(0)) != 0 {
		goto aR
	}
	bI = 2147483647
aS:
	if base.F64_ne(n, n) != 0 {
		goto aT
	}
	bJ = bI
aU:
	aR = bJ
	goto am
aR:
	bI = -2147483648
	goto aS
aT:
	bJ = 0
	goto aU
an:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(int32(int64(bM)+int64(int32(19))))>>3))+uint32(_consts[34]))))
	af = int32(*(*uint16)(unsafe.Add(a, uint32(bO<<1)+uint32(_consts[8]))))
	aV = bO * 12
	t = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[9])))
	cQ = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[10])))
	if uint32(cQ) <= uint32(t) {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[9]))) = t + af
	cR = 0
	cS = *(*int32)(unsafe.Add(a, _consts[11]))
	cT = 254
	*(*uint8)(unsafe.Add(a, uint32(cS+int32(uint32(t)>>4)))) = uint8(cT)
	if af == cR {
		H = t
		goto g
	}
	base.MemoryFill(m, aS+t, int32(0), af)
	H = t
	goto g
aV:
	cU = Fn1760(m, af, 0)
	a = m.M
	H = cU
	goto g
ao:
	ag = H
	goto ap
aq:
	*(*uint8)(unsafe.Add(a, uint32(I+aW)+12)) = uint8(aR)
	goto ar
}
func Fn1058(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	if base.I32_trunc_sat_f64_u(ah) != 57312 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, _consts[72]))
	switch U {
	case 0:
		goto d
	default:
	case 2:
		goto e
	}
	W = 0
	p = *(*int32)(unsafe.Add(a, _consts[4]))
	ai = *(*float64)(unsafe.Add(a, _consts[73]))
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
	d = *(*int32)(unsafe.Add(a, _consts[74]))
	e = *(*float64)(unsafe.Add(a, _consts[75]))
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
	Fn1758(m, 42, 44288)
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
	Fn1758(m, 42, 44360)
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
	Fn1001(m, l0, b+320, b+304, b+288)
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
	Fn1001(m, l0, b+224, b+208, b+192)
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
	Fn1001(m, l0, b+128, b+112, b+96)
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
	Fn634(m, l0, b+176, b+160, b+144)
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
	Fn634(m, l0, b+272, b+256, b+240)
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
	Fn634(m, l0, b+368, b+352, b+336)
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
	Fn1001(m, l0, b+32, b+16, b)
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
	Fn634(m, l0, b+80, b+64, b+48)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn1137(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int64 {
	a := m.M
	var dy, l, P, dz, dA, bh, bi, Q, dB, dC, R, bj, n, S, T, bk int32
	var bl, o, U, V, dD, dE, bm, bn, W, dF, dG, X, bo, p, Y, Z int32
	var bp, bq, q, g, aa, dH, dI, br, bs, ab, dJ, dK, ac, bt, r, ad int32
	var ae, bu, bv, F, af, dL, dM, bw, bx, ag, dN, dO, ah, by, s, ai int32
	var aj, bz, bA, ak, bB, dP, bC, dQ, dR, dS, al, dT, dU, dV, dW, dX int32
	var am, an, ao, bD, bE, ap, dY, dZ, bF, bG, aq, d0, d1, ar, bH, t int32
	var as, at, bI, bJ, bK, au, av, aw, ax, d2, d3, bL, bM, ay, d4, d5 int32
	var az, bN, u, aA, aB, bO, bP, G, aC, b, h, bQ, bR, bS, bT, bU int32
	var aD, d6, d7, bV, bW, aE, d8, d9, aF, bX, v, aG, aH, bY, bZ, H int32
	var b0, b1, w, ea, b2, aI, eb, ec, b3, b4, aJ, ed, ee, aK, b5, x int32
	var aL, aM, b6, b7, I, b8, b9, ca, aN, ef, eg, cb, cc, aO, eh, ei int32
	var aP, cd, y, aQ, aR, ce, cf, J, aS, z, ej, cg, ch, aT, ek, el int32
	var ci, cj, aU, em, en, aV, ck, A, aW, aX, cl, cm, B, cn, c, d int32
	var eo, aY, ep, eq, co, cp, aZ, er, es, a0, cq, C, a1, a2, cr, cs int32
	var ct, et, eu, cu, D, ev int32
	var ew, a3, cv, cw, cx, cy, ex, a4, cz, cA, cB, cC, ey, a5, cD, cE int64
	var cF, cG, ez, a6, cH, cI, cJ, cK, a7, eA, cL, cM, eB, eC, a8, cN int64
	var cO, cP, cQ, a9, cR, cS, eD, ba, cT, cU, cV, cW, E, cX, cY, eE int64
	var bb, cZ, c0, c1, c2, K, c3, c4, c5, eF, bc, c6, c7, c8, c9, L int64
	var eG, bd, da, db, dc, dd, de, N, be, df, dg, eH, bf, dh, di, dj int64
	var dk, i, dl, j, dm, dn, O, do, dp, dq, dr, ds, eI, e, eJ, bg int64
	var dt, du, dv, dw, k, eK, dx, f int64
	_, _ = ea, ej
	dy = m.G0
	l = dy - 16
	m.G0 = l
	if 36 < uint32(l1) {
		goto e
	}
	if l1 == 1 {
		goto e
	}
f:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if P == dz {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = P + 1
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	o = dA
y:
	if uint32(o+-9) < 5 {
		goto f
	}
	switch o + -32 {
	case 0:
		goto f
	default:
	case 11, 13:
		goto z
	}
	q = o
	g = 0
g:
	if base.B2i32(l1 != 0)&base.B2i32(l1 != 16) != 0 {
		goto h
	}
	if q != 48 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if aa == dH {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aa + 1
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	F = dI
B:
	if F&-33 != 88 {
		goto C
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if af == dL {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = af + 1
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	ak = dM
E:
	bB = 16
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+uint32(_consts[76]))))
	if uint32(dP) < uint32(bB) {
		b = bB
		h = ak
		goto d
	}
	a7 = 0
	eA = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if eA < a7 {
		goto F
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bC + -1
	if l2 == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bC + -2
	f = a7
b:
	m.G0 = l + 16
	return f
c:
	eK = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if eK < 0 {
		goto G
	}
	ev = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ev + -1
G:
	if uint64(k) < uint64(l3) {
		goto j
	}
	if base.I32_wrap_i64(l3)&1 != 0 {
		goto k
	}
	if D != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[77])) = 68
	f = l3 + -1
	goto b
a:
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[76]))))
	if uint32(c) <= uint32(eo) {
		D = g
		k = e
		goto c
	}
H:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if aY == ep {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aY + 1
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	ct = eq
J:
	et = int32(*(*uint8)(unsafe.Add(a, uint32(ct)+uint32(_consts[76]))))
	if uint32(et) < uint32(c) {
		goto H
	}
	eu = 0
	*(*int32)(unsafe.Add(a, _consts[77])) = 68
	if l3&1 == 0 {
		goto K
	}
	cu = eu
L:
	D = cu
	k = l3
	goto c
d:
	if b&(b+-1) == 0 {
		goto M
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[76]))))
	if uint32(bQ) < uint32(b) {
		goto N
	}
	c = b
	d = h
	e = 0
	goto a
e:
	*(*int32)(unsafe.Add(a, _consts[77])) = 28
	f = 0
	goto b
z:
	if o == 45 {
		goto O
	}
	U = 0
P:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if V == dD {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = V + 1
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	q = dE
	g = U
	goto g
x:
	ew = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	a3 = ew + base.I64_extend_i32_s(bh-bi)
	cv = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if cv == 0 {
		goto R
	}
	if cv <= a3 {
		R = bh
		bj = bi
		goto S
	}
R:
	Q = Fn1133(m, l0)
	a = m.M
	if -1 < Q {
		goto T
	}
	dB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	R = dB
	bj = dC
S:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = R
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = a3 + base.I64_extend_i32_s(bj-R)
	bl = -1
U:
	o = bl
	goto y
T:
	cw = a3 + 1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cx = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if cx == 0 {
		T = S
		goto l
	}
	cy = cx - cw
	if base.I64_extend_i32_s(S-n) <= cy {
		T = S
		goto l
	}
	T = n + base.I32_wrap_i64(cy)
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = T
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = cw + base.I64_extend_i32_s(bk-n)
	if uint32(bk) < uint32(n) {
		goto V
	}
	*(*uint8)(unsafe.Add(a, uint32(n+-1))) = uint8(Q)
V:
	bl = Q
	goto U
O:
	U = -1
	goto P
Q:
	ex = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	a4 = ex + base.I64_extend_i32_s(bm-bn)
	cz = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if cz == 0 {
		goto W
	}
	if cz <= a4 {
		X = bm
		bo = bn
		goto X
	}
W:
	W = Fn1133(m, l0)
	a = m.M
	if -1 < W {
		goto Y
	}
	dF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	X = dF
	bo = dG
X:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = X
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = a4 + base.I64_extend_i32_s(bo-X)
	bq = -1
Z:
	q = bq
	g = U
	goto g
Y:
	cA = a4 + 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cB = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if cB == 0 {
		Z = Y
		goto m
	}
	cC = cB - cA
	if base.I64_extend_i32_s(Y-p) <= cC {
		Z = Y
		goto m
	}
	Z = p + base.I32_wrap_i64(cC)
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = Z
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = cA + base.I64_extend_i32_s(bp-p)
	if uint32(bp) < uint32(p) {
		goto aa
	}
	*(*uint8)(unsafe.Add(a, uint32(p+-1))) = uint8(W)
aa:
	bq = W
	goto Z
n:
	if am != 10 {
		b = am
		h = an
		goto d
	}
	ao = an + -48
	if 9 < uint32(ao) {
		aw = ao
		a9 = 0
		goto ab
	}
	bD = ao
	bE = 0
ac:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if ap == dY {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ap + 1
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	bK = dZ
ae:
	au = bE*10 + bD
	av = bK + -48
	if 9 < uint32(av) {
		goto af
	}
	if uint32(au) < 429496729 {
		bD = av
		bE = au
		goto ac
	}
af:
	aw = av
	a9 = base.I64_extend_i32_u(au)
ab:
	if 9 < uint32(aw) {
		D = g
		k = a9
		goto c
	}
	cR = a9 * 10
	cS = base.I64_extend_i32_u(aw)
ag:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if ax == d2 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ax + 1
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	G = d3
ai:
	E = cR + cS
	aC = G + -48
	if 9 < uint32(aC) {
		goto aj
	}
	if uint64(E) < 1844674407370955162 {
		goto ak
	}
aj:
	if 9 < uint32(aC) {
		D = g
		k = E
		goto c
	}
	c = 10
	d = G
	e = E
	goto a
h:
	if l1 != 0 {
		goto al
	}
	al = 10
am:
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[76]))))
	if uint32(dT) < uint32(al) {
		am = al
		an = q
		goto n
	}
	cM = 0
	eB = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if eB < cM {
		goto an
	}
	dU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dU + -1
an:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = 0
	dV = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	dW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = base.I64_extend_i32_s(dV - dW)
	dX = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = dX
	*(*int32)(unsafe.Add(a, _consts[77])) = 28
	f = cM
	goto b
A:
	ey = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	br = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	a5 = ey + base.I64_extend_i32_s(br-bs)
	cD = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if cD == 0 {
		goto ao
	}
	if cD <= a5 {
		ac = br
		bt = bs
		goto ap
	}
ao:
	ab = Fn1133(m, l0)
	a = m.M
	if -1 < ab {
		goto aq
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ac = dJ
	bt = dK
ap:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = ac
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = a5 + base.I64_extend_i32_s(bt-ac)
	bv = -1
ar:
	F = bv
	goto B
aq:
	cE = a5 + 1
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cF = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if cF == 0 {
		ae = ad
		goto o
	}
	cG = cF - cE
	if base.I64_extend_i32_s(ad-r) <= cG {
		ae = ad
		goto o
	}
	ae = r + base.I32_wrap_i64(cG)
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = ae
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = cE + base.I64_extend_i32_s(bu-r)
	if uint32(bu) < uint32(r) {
		goto as
	}
	*(*uint8)(unsafe.Add(a, uint32(r+-1))) = uint8(ab)
as:
	bv = ab
	goto ar
C:
	if l1 != 0 {
		am = l1
		an = F
		goto n
	}
	b = 8
	h = F
	goto d
D:
	ez = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	a6 = ez + base.I64_extend_i32_s(bw-bx)
	cH = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if cH == 0 {
		goto at
	}
	if cH <= a6 {
		ah = bw
		by = bx
		goto au
	}
at:
	ag = Fn1133(m, l0)
	a = m.M
	if -1 < ag {
		goto av
	}
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ah = dN
	by = dO
au:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = ah
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = a6 + base.I64_extend_i32_s(by-ah)
	bA = -1
aw:
	ak = bA
	goto E
av:
	cI = a6 + 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cJ = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if cJ == 0 {
		aj = ai
		goto p
	}
	cK = cJ - cI
	if base.I64_extend_i32_s(ai-s) <= cK {
		aj = ai
		goto p
	}
	aj = s + base.I32_wrap_i64(cK)
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aj
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = cI + base.I64_extend_i32_s(bz-s)
	if uint32(bz) < uint32(s) {
		goto ax
	}
	*(*uint8)(unsafe.Add(a, uint32(s+-1))) = uint8(ag)
ax:
	bA = ag
	goto aw
i:
	cL = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = cL
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	dR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = base.I64_extend_i32_s(dQ - dR)
	dS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = dS
	f = cL
	goto b
F:
	if l2 != 0 {
		f = a7
		goto b
	}
	goto i
al:
	al = l1
	goto am
ad:
	eC = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	a8 = eC + base.I64_extend_i32_s(bF-bG)
	cN = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if cN == 0 {
		goto ay
	}
	if cN <= a8 {
		ar = bF
		bH = bG
		goto az
	}
ay:
	aq = Fn1133(m, l0)
	a = m.M
	if -1 < aq {
		goto aA
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ar = d0
	bH = d1
az:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = ar
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = a8 + base.I64_extend_i32_s(bH-ar)
	bJ = -1
aB:
	bK = bJ
	goto ae
aA:
	cO = a8 + 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cP = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if cP == 0 {
		at = as
		goto q
	}
	cQ = cP - cO
	if base.I64_extend_i32_s(as-t) <= cQ {
		at = as
		goto q
	}
	at = t + base.I32_wrap_i64(cQ)
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = at
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = cO + base.I64_extend_i32_s(bI-t)
	if uint32(bI) < uint32(t) {
		goto aC
	}
	*(*uint8)(unsafe.Add(a, uint32(t+-1))) = uint8(aq)
aC:
	bJ = aq
	goto aB
aD:
	c = 10
	d = G
	e = E
	goto a
ah:
	eD = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ba = eD + base.I64_extend_i32_s(bL-bM)
	cT = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if cT == 0 {
		goto aE
	}
	if cT <= ba {
		az = bL
		bN = bM
		goto aF
	}
aE:
	ay = Fn1133(m, l0)
	a = m.M
	if -1 < ay {
		goto aG
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	az = d4
	bN = d5
aF:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = az
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = ba + base.I64_extend_i32_s(bN-az)
	bP = -1
aH:
	G = bP
	goto ai
aG:
	cU = ba + 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cV = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if cV == 0 {
		aB = aA
		goto r
	}
	cW = cV - cU
	if base.I64_extend_i32_s(aA-u) <= cW {
		aB = aA
		goto r
	}
	aB = u + base.I32_wrap_i64(cW)
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aB
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = cU + base.I64_extend_i32_s(bO-u)
	if uint32(bO) < uint32(u) {
		goto aI
	}
	*(*uint8)(unsafe.Add(a, uint32(u+-1))) = uint8(ay)
aI:
	bP = ay
	goto aH
ak:
	cX = E * 10
	cY = base.I64_extend_i32_u(aC)
	if uint64(cX) <= uint64(cY^-1) {
		cR = cX
		cS = cY
		goto ag
	}
	goto aD
N:
	b9 = 0
	ca = bQ
aJ:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if aN == ef {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aN + 1
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	J = eg
aL:
	aS = ca + b9*b
	z = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[76]))))
	ej = base.B2i32(uint32(b) <= uint32(z))
	if uint32(b) <= uint32(z) {
		goto aM
	}
	if uint32(aS) < 119304647 {
		b9 = aS
		ca = z
		goto aJ
	}
aM:
	de = base.I64_extend_i32_u(aS)
	if uint32(b) <= uint32(z) {
		c = b
		d = J
		e = de
		goto a
	}
	N = base.I64_extend_i32_u(b)
	cg = J
	be = de
	ch = z
aN:
	df = be * N
	dg = base.I64_extend_i32_u(ch) & 255
	if uint64(dg^-1) < uint64(df) {
		c = b
		d = cg
		e = be
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if aT == ek {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aT + 1
	el = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	B = el
aP:
	i = df + dg
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[76]))))
	if uint32(b) <= uint32(cn) {
		c = b
		d = B
		e = i
		goto a
	}
	dl = 0
	j = 32
	dm = int64(uint64(i) >> (uint(j) % 64))
	dn = int64(uint64(N) >> (uint(j) % 64))
	O = 4294967295
	do = i & O
	dp = N & O
	dq = do * dp
	dr = int64(uint64(dq)>>(uint(j)%64)) + do*dn
	ds = dr&O + dm*dp
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = dl*N + dl*i + dm*dn + int64(uint64(dr)>>(uint(j)%64)) + int64(uint64(ds)>>(uint(j)%64))
	*(*int64)(unsafe.Add(a, uint32(l))) = ds<<(uint(j)%64) | dq&O
	eI = *(*int64)(unsafe.Add(a, uint32(l)+8))
	if eI == 0 {
		cg = B
		be = i
		ch = cn
		goto aN
	}
	c = b
	d = B
	e = i
	goto a
M:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[76]))))
	if !(uint32(bR) < uint32(b)) {
		c = b
		d = h
		e = 0
		goto a
	}
	bS = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(b*23)>>5)&7)+uint32(_consts[78]))))
	bT = bR
	bU = 0
aQ:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if aD == d6 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aD + 1
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	H = d7
aS:
	b0 = bU << (uint(bS) % 32)
	b1 = int32(int64(bT) | int64(b0))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[76]))))
	ea = base.B2i32(uint32(b) <= uint32(w))
	if uint32(b) <= uint32(w) {
		goto aT
	}
	if uint32(b0) < 134217728 {
		bT = w
		bU = b1
		goto aQ
	}
aT:
	K = base.I64_extend_i32_u(b1)
	if uint32(b) <= uint32(w) {
		c = b
		d = H
		e = K
		goto a
	}
	c3 = base.I64_extend_i32_u(bS)
	c4 = int64(base.Ui64(int64(-1)) >> (uint(c3) % 64))
	if uint64(c4) < uint64(K) {
		c = b
		d = H
		e = K
		goto a
	}
	b2 = w
	c5 = K
aU:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if aI == eb {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aI + 1
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	I = ec
aW:
	L = c5<<(uint(c3)%64) | base.I64_extend_i32_u(b2)&255
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[76]))))
	if uint32(b) <= uint32(b8) {
		c = b
		d = I
		e = L
		goto a
	}
	if uint64(L) <= uint64(c4) {
		b2 = b8
		c5 = L
		goto aU
	}
	c = b
	d = I
	e = L
	goto a
aR:
	eE = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bb = eE + base.I64_extend_i32_s(bV-bW)
	cZ = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if cZ == 0 {
		goto aX
	}
	if cZ <= bb {
		aF = bV
		bX = bW
		goto aY
	}
aX:
	aE = Fn1133(m, l0)
	a = m.M
	if -1 < aE {
		goto aZ
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aF = d8
	bX = d9
aY:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aF
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = bb + base.I64_extend_i32_s(bX-aF)
	bZ = -1
a0:
	H = bZ
	goto aS
aZ:
	c0 = bb + 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c1 = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if c1 == 0 {
		aH = aG
		goto s
	}
	c2 = c1 - c0
	if base.I64_extend_i32_s(aG-v) <= c2 {
		aH = aG
		goto s
	}
	aH = v + base.I32_wrap_i64(c2)
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aH
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = c0 + base.I64_extend_i32_s(bY-v)
	if uint32(bY) < uint32(v) {
		goto a1
	}
	*(*uint8)(unsafe.Add(a, uint32(v+-1))) = uint8(aE)
a1:
	bZ = aE
	goto a0
aV:
	eF = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bc = eF + base.I64_extend_i32_s(b3-b4)
	c6 = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if c6 == 0 {
		goto a2
	}
	if c6 <= bc {
		aK = b3
		b5 = b4
		goto a3
	}
a2:
	aJ = Fn1133(m, l0)
	a = m.M
	if -1 < aJ {
		goto a4
	}
	ed = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aK = ed
	b5 = ee
a3:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aK
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = bc + base.I64_extend_i32_s(b5-aK)
	b7 = -1
a5:
	I = b7
	goto aW
a4:
	c7 = bc + 1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c8 = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if c8 == 0 {
		aM = aL
		goto t
	}
	c9 = c8 - c7
	if base.I64_extend_i32_s(aL-x) <= c9 {
		aM = aL
		goto t
	}
	aM = x + base.I32_wrap_i64(c9)
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aM
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = c7 + base.I64_extend_i32_s(b6-x)
	if uint32(b6) < uint32(x) {
		goto a6
	}
	*(*uint8)(unsafe.Add(a, uint32(x+-1))) = uint8(aJ)
a6:
	b7 = aJ
	goto a5
aK:
	eG = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bd = eG + base.I64_extend_i32_s(cb-cc)
	da = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if da == 0 {
		goto a7
	}
	if da <= bd {
		aP = cb
		cd = cc
		goto a8
	}
a7:
	aO = Fn1133(m, l0)
	a = m.M
	if -1 < aO {
		goto a9
	}
	eh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aP = eh
	cd = ei
a8:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aP
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = bd + base.I64_extend_i32_s(cd-aP)
	cf = -1
ba:
	J = cf
	goto aL
a9:
	db = bd + 1
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dc = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if dc == 0 {
		aR = aQ
		goto u
	}
	dd = dc - db
	if base.I64_extend_i32_s(aQ-y) <= dd {
		aR = aQ
		goto u
	}
	aR = y + base.I32_wrap_i64(dd)
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aR
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = db + base.I64_extend_i32_s(ce-y)
	if uint32(ce) < uint32(y) {
		goto bb
	}
	*(*uint8)(unsafe.Add(a, uint32(y+-1))) = uint8(aO)
bb:
	cf = aO
	goto ba
aO:
	eH = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bf = eH + base.I64_extend_i32_s(ci-cj)
	dh = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if dh == 0 {
		goto bc
	}
	if dh <= bf {
		aV = ci
		ck = cj
		goto bd
	}
bc:
	aU = Fn1133(m, l0)
	a = m.M
	if -1 < aU {
		goto be
	}
	em = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	en = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aV = em
	ck = en
bd:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aV
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = bf + base.I64_extend_i32_s(ck-aV)
	cm = -1
bf:
	B = cm
	goto aP
be:
	di = bf + 1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dj = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if dj == 0 {
		aX = aW
		goto v
	}
	dk = dj - di
	if base.I64_extend_i32_s(aW-A) <= dk {
		aX = aW
		goto v
	}
	aX = A + base.I32_wrap_i64(dk)
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aX
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = di + base.I64_extend_i32_s(cl-A)
	if uint32(cl) < uint32(A) {
		goto bg
	}
	*(*uint8)(unsafe.Add(a, uint32(A+-1))) = uint8(aU)
bg:
	cm = aU
	goto bf
I:
	eJ = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	co = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bg = eJ + base.I64_extend_i32_s(co-cp)
	dt = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if dt == 0 {
		goto bh
	}
	if dt <= bg {
		a0 = co
		cq = cp
		goto bi
	}
bh:
	aZ = Fn1133(m, l0)
	a = m.M
	if -1 < aZ {
		goto bj
	}
	er = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	es = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	a0 = er
	cq = es
bi:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = a0
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = bg + base.I64_extend_i32_s(cq-a0)
	cs = -1
bk:
	ct = cs
	goto J
bj:
	du = bg + 1
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dv = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if dv == 0 {
		a2 = a1
		goto w
	}
	dw = dv - du
	if base.I64_extend_i32_s(a1-C) <= dw {
		a2 = a1
		goto w
	}
	a2 = C + base.I32_wrap_i64(dw)
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = a2
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = du + base.I64_extend_i32_s(cr-C)
	if uint32(cr) < uint32(C) {
		goto bl
	}
	*(*uint8)(unsafe.Add(a, uint32(C+-1))) = uint8(aZ)
bl:
	cs = aZ
	goto bk
K:
	cu = g
	goto L
j:
	dx = base.I64_extend_i32_s(D)
	f = k ^ dx - dx
	goto b
k:
	if uint64(k) <= uint64(l3) {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[77])) = 68
	f = l3
	goto b
}
func Fn1818(m *base.Module) {
	a := m.M
	var aX, b, V, B, C, aY, e, D, W, q, n, r, E, F, o, G int32
	var H, X, Y, i, c, s, aZ, a0, f, g, I, Z, aa, J, p, t int32
	var a1, a2, ab, K, h, L, ac, ad, ae, a3, a4, a5, N, d, af, ag int32
	var O, ah, u, ai, aj, ak, al, am, an, a6, a7, ao, ap, aq, ar, as int32
	var at, a8, a9, au, ba, av, P, aw, bb, ax, ay, Q, R, S, az, aA int32
	var v, aB, aC, aD, aE, w, aF, aG, bc, bd, be, bf, aH, aI, aJ, aK int32
	var bg, x, aL int32
	var bh, bi, y, bj, aM, bk, z, bl, aN, j, bm, bn, k, bo, aO, aP int64
	var bp, aQ, bq, l, br, aR, aS, bs, aT, bt int64
	var A, aU, bu, T, aV, U, aW float64
	_, _, _ = a3, bb, bc
	aX = m.G0
	b = aX - 64
	m.G0 = b
	V = *(*int32)(unsafe.Add(a, _consts[79]))
	if V < 1 {
		goto k
	}
	B = V
	C = 0
l:
	aY = *(*int32)(unsafe.Add(a, _consts[80]))
	e = *(*int32)(unsafe.Add(a, uint32(aY+C<<2)))
	if e < 1 {
		x = B
		goto f
	}
	D = *(*int32)(unsafe.Add(a, _consts[15]))
	W = int32(uint32(e) >> 5)
	bh = *(*int64)(unsafe.Add(a, uint32(D+W&67108608+W&224)))
	if int64(uint64(bh)>>(uint(base.I64_extend_i32_u(int32(uint32(e)>>4)))%64))&1 == 0 {
		x = B
		goto f
	}
	q = 0
	n = *(*int32)(unsafe.Add(a, _consts[4]))
	r = n + e
	E = *(*int32)(unsafe.Add(a, uint32(r)+12))
	F = *(*int32)(unsafe.Add(a, uint32(r)+8))
	o = *(*int32)(unsafe.Add(a, uint32(r)+4))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if G == q {
		f = q
		g = q
		goto b
	}
	H = n + G
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	Y = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if uint32(X) < uint32(Y) {
		goto m
	}
	i = Y
n:
	c = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if c == G+16 {
		f = i
		g = c
		goto b
	}
	if c < 1 {
		f = i
		g = c
		goto b
	}
	s = D + int32(uint32(c)>>5)&67108832
	bi = *(*int64)(unsafe.Add(a, uint32(s)))
	y = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(c)>>4))) % 64)
	if bi&y == 0 {
		f = i
		g = c
		goto b
	}
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[81]))
	if a0 == aZ {
		goto o
	}
	bj = *(*int64)(unsafe.Add(a, uint32(s)+16))
	if bj&y == 0 {
		f = i
		g = c
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[82])) = 1
o:
	aM = *(*int64)(unsafe.Add(a, uint32(s)+8))
	if aM&y != 0 {
		f = i
		g = c
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = aM | y
	f = i
	g = c
b:
	if o == 0 {
		K = q
		h = f
		goto p
	}
	I = n + o
	Z = *(*int32)(unsafe.Add(a, uint32(I)))
	aa = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if uint32(Z) < uint32(aa) {
		goto q
	}
	J = aa
r:
	p = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if p == o+16 {
		goto d
	}
	if p < 1 {
		goto d
	}
	t = D + int32(uint32(p)>>5)&67108832
	bk = *(*int64)(unsafe.Add(a, uint32(t)))
	z = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(p)>>4))) % 64)
	if bk&z == 0 {
		goto d
	}
	a1 = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[81]))
	if a2 == a1 {
		goto s
	}
	bl = *(*int64)(unsafe.Add(a, uint32(t)+16))
	if bl&z == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[82])) = 1
s:
	aN = *(*int64)(unsafe.Add(a, uint32(t)+8))
	if aN&z != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = aN | z
d:
	if uint32(f) < uint32(J) {
		goto t
	}
	ab = J
u:
	K = p
	h = ab
p:
	L = 0
	ac = *(*int32)(unsafe.Add(a, _consts[81]))
	ad = base.B2i32(F != L) & base.B2i32(E != L) & base.B2i32(ac == L)
	if ad != 1 {
		N = ac
		d = n
		goto v
	}
	ae = E << 2
	if ae == 0 {
		goto w
	}
	base.MemoryFill(m, n+F, int32(0), ae)
w:
	a3 = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[4]))
	a5 = *(*int32)(unsafe.Add(a, _consts[81]))
	N = a5
	d = a4
v:
	if N != 0 {
		goto x
	}
	O = 0
y:
	if uint32(h) <= uint32(O) {
		av = N
		goto z
	}
	ah = d + e
	u = O
A:
	ai = u << 3
	aj = d + g + ai
	j = *(*int64)(unsafe.Add(a, uint32(aj)))
	if j == -1 {
		goto e
	}
	if 18444492273895866367 < uint64(j) {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
g:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = bn
	A = *(*float64)(unsafe.Add(a, uint32(b)))
	al = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if al != 4 {
		aU = A
		goto C
	}
	if base.F64_lt(A, float64(2.251799813685248e+15)) != 0 {
		goto h
	}
	aU = base.F64_add(A, float64(-2.251799813685248e+15))
C:
	am = 1
	an = base.I32_trunc_sat_f64_s(aU)
	if an < am {
		goto h
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[14]))
	if uint32(an) < uint32(a6) {
		ao = am
		goto D
	}
h:
	a7 = Fn1796(m, A, al)
	a = m.M
	ao = a7
D:
	if ao == 0 {
		goto E
	}
	if ad == 0 {
		goto e
	}
	bu = *(*float64)(unsafe.Add(a, uint32(b)+48))
	ap = base.I32_trunc_sat_f64_u(bu)
	aq = (int32(uint32(ap)>>3) ^ int32(uint32(ap)>>19)) * 2146121005
	ar = int32(uint32(aq)>>15) ^ aq
F:
	as = ar & (E + -1)
	at = d + F + as<<2
	a8 = *(*int32)(unsafe.Add(a, uint32(at)))
	if a8 != 0 {
		ar = as + 1
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = u + 1
e:
	au = u + 1
	if au != h {
		u = au
		goto A
	}
	ba = *(*int32)(unsafe.Add(a, _consts[81]))
	av = ba
z:
	if av == 0 {
		goto i
	}
	P = *(*int32)(unsafe.Add(a, uint32(d+e)+20))
	if uint32(h) <= uint32(P) {
		goto i
	}
	aw = P << 3
	bb = 0
	ax = *(*int32)(unsafe.Add(a, _consts[15]))
	ay = *(*int32)(unsafe.Add(a, _consts[14]))
	Q = d + (g + aw)
	R = d + (K + aw)
	S = P
G:
	k = *(*int64)(unsafe.Add(a, uint32(Q)))
	if k == -1 {
		goto a
	}
	if 18444492273895866367 < uint64(k) {
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
c:
	if o == 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(R)))
	if 18444492273895866367 < uint64(l) {
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
a:
	aH = 8
	aI = S + 1
	if h != aI {
		Q = Q + aH
		R = R + aH
		S = aI
		goto G
	}
i:
	aJ = d
	aK = h
J:
	*(*int32)(unsafe.Add(a, uint32(aJ+e)+20)) = aK
	bg = *(*int32)(unsafe.Add(a, _consts[79]))
	x = bg
f:
	aL = C + 1
	if aL < x {
		B = x
		C = aL
		goto l
	}
k:
	m.G0 = b + 64
	return
m:
	i = X
	goto n
q:
	J = Z
	goto r
t:
	ab = f
	goto u
x:
	af = *(*int32)(unsafe.Add(a, uint32(d+e)+20))
	if uint32(af) < uint32(h) {
		goto K
	}
	ag = h
L:
	O = ag
	goto y
K:
	ag = af
	goto L
B:
	if j&4398046511104 != 0 {
		ak = b + 48
		*(*int64)(unsafe.Add(a, uint32(ak)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ak))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto g
E:
	*(*int64)(unsafe.Add(a, uint32(aj))) = -1
	if o == 0 {
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(d+K+ai))) = -2251799813685248
M:
	a9 = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = a9 + 1
	goto e
j:
	bc = 0
	bd = *(*int32)(unsafe.Add(a, _consts[16]))
	be = 1
	*(*uint8)(unsafe.Add(a, uint32(bd+int32(uint32(e)>>9)))) = uint8(be)
	bf = *(*int32)(unsafe.Add(a, _consts[4]))
	aJ = bf
	aK = S
	goto J
H:
	if k&4398046511104 == 0 {
		goto N
	}
	az = b + 32
	*(*int64)(unsafe.Add(a, uint32(az)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(az))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
	bo = *(*int64)(unsafe.Add(a, uint32(b)+40))
	aP = bo
O:
	aA = base.I32_wrap_i64(aP)
	if uint32(aA) < 3 {
		goto c
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+32))
	if aA != 4 {
		aV = T
		goto P
	}
	if base.F64_lt(T, float64(2.251799813685248e+15)) != 0 {
		goto c
	}
	aV = base.F64_add(T, float64(-2.251799813685248e+15))
P:
	v = base.I32_trunc_sat_f64_s(aV)
	if uint32(v) < uint32(ay) {
		goto c
	}
	if v < 1 {
		goto c
	}
	aB = int32(uint32(v) >> 5)
	aC = ax + aB&67108608 + aB&224
	bp = *(*int64)(unsafe.Add(a, uint32(aC)))
	aQ = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(v)>>4))) % 64)
	if bp&aQ == 0 {
		goto c
	}
	bq = *(*int64)(unsafe.Add(a, uint32(aC)+16))
	if bq&aQ != 0 {
		goto j
	}
	goto c
N:
	aO = int64(uint64(k)>>43) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aO
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	aP = aO
	goto O
I:
	if l&4398046511104 == 0 {
		goto Q
	}
	aD = b + 16
	*(*int64)(unsafe.Add(a, uint32(aD)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(aD))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
	br = *(*int64)(unsafe.Add(a, uint32(b)+24))
	aS = br
R:
	aE = base.I32_wrap_i64(aS)
	if uint32(aE) < 3 {
		goto a
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+16))
	if aE != 4 {
		aW = U
		goto S
	}
	if base.F64_lt(U, float64(2.251799813685248e+15)) != 0 {
		goto a
	}
	aW = base.F64_add(U, float64(-2.251799813685248e+15))
S:
	w = base.I32_trunc_sat_f64_s(aW)
	if uint32(w) < uint32(ay) {
		goto a
	}
	if w < 1 {
		goto a
	}
	aF = int32(uint32(w) >> 5)
	aG = ax + aF&67108608 + aF&224
	bs = *(*int64)(unsafe.Add(a, uint32(aG)))
	aT = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(w)>>4))) % 64)
	if bs&aT == 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(aG)+16))
	if bt&aT == 0 {
		goto a
	}
	goto j
Q:
	aR = int64(uint64(l)>>43) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aR
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	aS = aR
	goto R
}
func Fn1843(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	av = *(*int32)(unsafe.Add(a, _consts[4]))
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
	bz = *(*int32)(unsafe.Add(a, _consts[83]))
	if bz == aw {
		ay = bx
		R = aw
		goto r
	}
	bA = 0
	ax = 8
	bB = *(*int32)(unsafe.Add(a, _consts[84]))
	if bB == c {
		g = ax
		f = bA
		goto a
	}
	ay = 1
	R = ax
r:
	bC = 0
	bD = *(*int32)(unsafe.Add(a, _consts[85]))
	if bD == bC {
		r = ay
		goto s
	}
	bE = *(*int32)(unsafe.Add(a, _consts[86]))
	if bE == c {
		goto t
	}
	r = R
s:
	bF = 0
	bG = *(*int32)(unsafe.Add(a, _consts[87]))
	if bG == bF {
		goto u
	}
	bH = *(*int32)(unsafe.Add(a, _consts[88]))
	if bH == c {
		goto v
	}
	s = r
w:
	bI = 0
	bJ = *(*int32)(unsafe.Add(a, _consts[89]))
	if bJ == bI {
		goto x
	}
	bK = *(*int32)(unsafe.Add(a, _consts[90]))
	if bK != c {
		t = s
		goto h
	}
	g = s
	f = 3
a:
	aG = 0
	S = e + d
	bX = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[83])))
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
	k = *(*int32)(unsafe.Add(a, _consts[4]))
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
	cE = *(*int32)(unsafe.Add(a, _consts[4]))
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
	bZ = *(*int32)(unsafe.Add(a, _consts[14]))
	if bZ != 0 {
		goto F
	}
	Fn1762(m)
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
	bM = *(*int32)(unsafe.Add(a, _consts[91]))
	if bM == bL {
		goto I
	}
	bN = *(*int32)(unsafe.Add(a, _consts[92]))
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
	bP = *(*int32)(unsafe.Add(a, _consts[93]))
	if bP == bO {
		goto L
	}
	bQ = *(*int32)(unsafe.Add(a, _consts[94]))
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
	bS = *(*int32)(unsafe.Add(a, _consts[95]))
	if bS == bR {
		goto O
	}
	bT = *(*int32)(unsafe.Add(a, _consts[96]))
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
	bV = *(*int32)(unsafe.Add(a, _consts[97]))
	if bV == bU {
		goto R
	}
	bW = *(*int32)(unsafe.Add(a, _consts[98]))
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
	p = *(*int32)(unsafe.Add(a, _consts[4]))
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
	cy = *(*int32)(unsafe.Add(a, _consts[99]))
	if B == 8 {
		goto aa
	}
	ah = B
ab:
	*(*int32)(unsafe.Add(a, _consts[99])) = ah
	a1 = ah
Z:
	a2 = a1 << 2
	*(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[83]))) = aH
	*(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[84]))) = j
	q = j
	goto y
E:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(int32(int64(aI)+int64(int32(11))))>>3))+uint32(_consts[34]))))
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(aN<<1)+uint32(_consts[8]))))
	Y = aN * 12
	E = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[9])))
	cc = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[10])))
	if uint32(cc) <= uint32(E) {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[9]))) = E + aO
	cd = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*uint8)(unsafe.Add(a, uint32(cd+int32(uint32(E)>>4)))) = uint8(b)
	j = E
	goto g
ad:
	j = D
	goto g
ae:
	b8 = 0
	b9 = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(n+16))) = b9
	*(*int32)(unsafe.Add(a, uint32(n))) = x
	cN = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = int64(uint64(cN) >> 20)
	ca = *(*int32)(unsafe.Add(a, _consts[37]))
	cb = Fn1732(m, ca, 33561946, n)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = n + 32
	goto ad
af:
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[9]))) = h + C
	b4 = 0
	b5 = *(*int32)(unsafe.Add(a, _consts[11]))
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
	b7 = *(*int32)(unsafe.Add(a, _consts[4]))
	base.MemoryFill(m, b7+h, b6, C)
	D = h
	goto c
F:
	b0 = 0
	cJ = *(*int64)(unsafe.Add(a, _consts[38]))
	cK = *(*int64)(unsafe.Add(a, _consts[39]))
	be = cJ + cK
	ap = int64(*(*uint32)(unsafe.Add(a, _consts[40])))
	cL = *(*int64)(unsafe.Add(a, _consts[41]))
	if cL < 51 {
		ar = ap
		goto am
	}
	cM = *(*int64)(unsafe.Add(a, _consts[42]))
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
	bj = int64(*(*uint32)(unsafe.Add(a, _consts[35])))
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
	*(*int64)(unsafe.Add(a, _consts[38])) = 0
	Fn1781(m, be)
	a = m.M
ax:
	if uint32(x) < 8193 {
		goto ay
	}
	b1 = Fn1782(m, x, b)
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
	W = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(x+7)>>3))+uint32(_consts[34]))))
	b2 = Fn1780(m, W)
	a = m.M
	if b2 == 0 {
		goto ae
	}
	C = int32(*(*uint16)(unsafe.Add(a, uint32(W<<1)+uint32(_consts[8]))))
	X = W * 12
	h = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[9])))
	b3 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[10])))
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
	cf = *(*int32)(unsafe.Add(a, _consts[14]))
	if cf != 0 {
		goto az
	}
	Fn1762(m)
	a = m.M
	goto o
aA:
	j = G
	goto g
aB:
	co = 0
	cp = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(o+16))) = cp
	*(*int32)(unsafe.Add(a, uint32(o))) = y
	cS = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = int64(uint64(cS) >> 20)
	cq = *(*int32)(unsafe.Add(a, _consts[37]))
	cr = Fn1732(m, cq, 33561946, o)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = o + 32
	goto aA
aC:
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[9]))) = i + F
	ck = 0
	cl = *(*int32)(unsafe.Add(a, _consts[11]))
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
	cn = *(*int32)(unsafe.Add(a, _consts[4]))
	base.MemoryFill(m, cn+i, cm, F)
	G = i
	goto d
az:
	cg = 0
	cO = *(*int64)(unsafe.Add(a, _consts[38]))
	cP = *(*int64)(unsafe.Add(a, _consts[39]))
	bn = cO + cP
	as = int64(*(*uint32)(unsafe.Add(a, _consts[40])))
	cQ = *(*int64)(unsafe.Add(a, _consts[41]))
	if cQ < 51 {
		au = as
		goto aJ
	}
	cR = *(*int64)(unsafe.Add(a, _consts[42]))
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
	bs = int64(*(*uint32)(unsafe.Add(a, _consts[35])))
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
	*(*int64)(unsafe.Add(a, _consts[38])) = 0
	Fn1781(m, bn)
	a = m.M
aU:
	if uint32(y) < 8193 {
		goto aV
	}
	ch = Fn1782(m, y, b)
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
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(y+7)>>3))+uint32(_consts[34]))))
	ci = Fn1780(m, Z)
	a = m.M
	if ci == 0 {
		goto aB
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(Z<<1)+uint32(_consts[8]))))
	aa = Z * 12
	i = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[9])))
	cj = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[10])))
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
func Fn1852(m *base.Module, l0 float64, l1 int32, l2 int32) int32 {
	a := m.M
	var ay, eE, b, o, az, bs, f, bt, bu, bv, bw, c, bx, by, bz, bA int32
	var bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, u, aA, aB, bN int32
	var bO, bP, bQ, d, bR, bS, bT, bU, bV, bW, bX, bY, p, q, r, S int32
	var P, aC, bZ, b0, aD, b1, aE, b2, aF, b3, aG, T, aH, aI, aJ, v int32
	var aK, aL, aM, b4, b5, b6, aN, b7, b8, b9, w, U, V, W, ca, cb int32
	var cc, cd, aO, ce, cf, cg, ch, ci, cj, ck, X int32
	var aP, cl, Y, Q, e, h, cm, x, cn, co, Z, cp, cq, cr, cs, ct int64
	var i, cu, y, cv, cw, aa, cx, cy, cz, cA, cB, cC, eF, aQ, eG, ab int64
	var cD, aR, aS, cE, s, z, cF, cG, ac, cH, cI, cJ, cK, cL, cM, A int64
	var cN, cO, ad, cP, cQ, cR, cS, cT, cU, eH, aT, eI, ae, cV, aU, aV int64
	var cW, t, B, cX, cY, af, cZ, c0, c1, c2, c3, c4, C, c5, c6, ag int64
	var c7, c8, c9, da, db, dc, eJ, aW, eK, ah, dd, aX, aY, ai, aj, ak int64
	var eL, de, df, dg, eM, eN, dh, di, dj, eO, eP, dk, dl, dm, eQ, j int64
	var dn, D, do, dp, al, dq, dr, ds, dt, du, k, dv, E, dw, dx, am int64
	var dy, dz, dA, dB, dC, dD, eR, aZ, eS, an, dE, a0, a1, dF, F, G int64
	var dG, dH, ao, dI, dJ, dK, dL, dM, dN, H, dO, dP, ap, dQ, dR, dS int64
	var dT, dU, dV, eT, a2, eU, aq, dW, a3, a4, dX, I, J, dY, dZ, ar int64
	var d0, d1, d2, d3, d4, d5, K, d6, d7, as, d8, d9, ea, eb, ec, ed int64
	var eV, a5, eW, at, ee, a6, a7, a8, a9, ba, ef, l, g, n, L, R int64
	var bb, eg, eh, ei, ej, bc, bd, be, ek, bf, N, bg, bh, au, el, em int64
	var av, bi, en, bj, aw, eo, bk, ep, eq, ax, O, er, es, et, eu, bl int64
	var ev, bm, ew, ex, ey, bn, ez, bo, bp, bq, eA, eB, br, eC, eD int64
	ay = 0
	eE = m.G0
	b = eE - 288
	m.G0 = b
	aP = base.I64_reinterpret_f64(l0)
	o = base.I32_wrap_i64(int64(uint64(aP)>>52)) & 2047
	if 2045 < uint32(o+-1) {
		X = ay
		goto b
	}
	cl = aP & 4503599627370495
	az = base.B2i32(cl != 0) | base.B2i32(uint32(o) < 2)
	Y = aP & 1
	bs = o + -1077
	Q = cl << 2
	e = Q | 18014398509481984
	if uint32(o) < 1077 {
		goto k
	}
	f = int32(uint32(bs*78913)>>18) - base.B2i32(1080 < uint32(o))
	if 31 < uint32(f) {
		X = ay
		goto b
	}
	bt = b + 128
	bu = f << 4
	h = *(*int64)(unsafe.Add(a, uint32(bu)+uint32(_consts[102])))
	cm = 0
	x = 32
	cn = int64(uint64(e) >> (uint(x) % 64))
	co = int64(uint64(h) >> (uint(x) % 64))
	Z = 4294967295
	cp = e & Z
	cq = h & Z
	cr = cp * cq
	cs = int64(uint64(cr)>>(uint(x)%64)) + cp*co
	ct = cs&Z + cn*cq
	*(*int64)(unsafe.Add(a, uint32(bt)+8)) = cm*h + cm*e + cn*co + int64(uint64(cs)>>(uint(x)%64)) + int64(uint64(ct)>>(uint(x)%64))
	*(*int64)(unsafe.Add(a, uint32(bt))) = ct<<(uint(x)%64) | cr&Z
	bv = b + 112
	i = *(*int64)(unsafe.Add(a, uint32(bu)+uint32(_consts[103])))
	cu = 0
	y = 32
	cv = int64(uint64(e) >> (uint(y) % 64))
	cw = int64(uint64(i) >> (uint(y) % 64))
	aa = 4294967295
	cx = e & aa
	cy = i & aa
	cz = cx * cy
	cA = int64(uint64(cz)>>(uint(y)%64)) + cx*cw
	cB = cA&aa + cv*cy
	*(*int64)(unsafe.Add(a, uint32(bv)+8)) = cu*i + cu*e + cv*cw + int64(uint64(cA)>>(uint(y)%64)) + int64(uint64(cB)>>(uint(y)%64))
	*(*int64)(unsafe.Add(a, uint32(bv))) = cB<<(uint(y)%64) | cz&aa
	bw = b + 96
	cC = *(*int64)(unsafe.Add(a, uint32(b)+136))
	eF = *(*int64)(unsafe.Add(a, uint32(b)+112))
	aQ = cC + eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+120))
	ab = eG + base.I64_extend_i32_u(base.B2i32(uint64(aQ) < uint64(cC)))
	c = f - o + int32(uint32(f*1217359)>>19) + 1138
	if c <= 63 {
		goto l
	}
	aR = int64(uint64(ab) >> (uint(base.I64_extend_i32_u(c)) % 64))
	aS = 0
d:
	*(*int64)(unsafe.Add(a, uint32(bw))) = aR
	*(*int64)(unsafe.Add(a, uint32(bw)+8)) = aS
	bx = b + 80
	cE = 0
	s = Q | 18014398509481986
	z = 32
	cF = int64(uint64(s) >> (uint(z) % 64))
	cG = int64(uint64(h) >> (uint(z) % 64))
	ac = 4294967295
	cH = s & ac
	cI = h & ac
	cJ = cH * cI
	cK = int64(uint64(cJ)>>(uint(z)%64)) + cH*cG
	cL = cK&ac + cF*cI
	*(*int64)(unsafe.Add(a, uint32(bx)+8)) = cE*h + cE*s + cF*cG + int64(uint64(cK)>>(uint(z)%64)) + int64(uint64(cL)>>(uint(z)%64))
	*(*int64)(unsafe.Add(a, uint32(bx))) = cL<<(uint(z)%64) | cJ&ac
	by = b + 64
	cM = 0
	A = 32
	cN = int64(uint64(s) >> (uint(A) % 64))
	cO = int64(uint64(i) >> (uint(A) % 64))
	ad = 4294967295
	cP = s & ad
	cQ = i & ad
	cR = cP * cQ
	cS = int64(uint64(cR)>>(uint(A)%64)) + cP*cO
	cT = cS&ad + cN*cQ
	*(*int64)(unsafe.Add(a, uint32(by)+8)) = cM*i + cM*s + cN*cO + int64(uint64(cS)>>(uint(A)%64)) + int64(uint64(cT)>>(uint(A)%64))
	*(*int64)(unsafe.Add(a, uint32(by))) = cT<<(uint(A)%64) | cR&ad
	bz = b + 48
	cU = *(*int64)(unsafe.Add(a, uint32(b)+88))
	eH = *(*int64)(unsafe.Add(a, uint32(b)+64))
	aT = cU + eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+72))
	ae = eI + base.I64_extend_i32_u(base.B2i32(uint64(aT) < uint64(cU)))
	if c <= 63 {
		goto m
	}
	aU = int64(uint64(ae) >> (uint(base.I64_extend_i32_u(c)) % 64))
	aV = 0
e:
	*(*int64)(unsafe.Add(a, uint32(bz))) = aU
	*(*int64)(unsafe.Add(a, uint32(bz)+8)) = aV
	bA = b + 32
	cW = 0
	t = Q - base.I64_extend_i32_u(az) + 18014398509481983
	B = 32
	cX = int64(uint64(t) >> (uint(B) % 64))
	cY = int64(uint64(h) >> (uint(B) % 64))
	af = 4294967295
	cZ = t & af
	c0 = h & af
	c1 = cZ * c0
	c2 = int64(uint64(c1)>>(uint(B)%64)) + cZ*cY
	c3 = c2&af + cX*c0
	*(*int64)(unsafe.Add(a, uint32(bA)+8)) = cW*h + cW*t + cX*cY + int64(uint64(c2)>>(uint(B)%64)) + int64(uint64(c3)>>(uint(B)%64))
	*(*int64)(unsafe.Add(a, uint32(bA))) = c3<<(uint(B)%64) | c1&af
	bB = b + 16
	c4 = 0
	C = 32
	c5 = int64(uint64(t) >> (uint(C) % 64))
	c6 = int64(uint64(i) >> (uint(C) % 64))
	ag = 4294967295
	c7 = t & ag
	c8 = i & ag
	c9 = c7 * c8
	da = int64(uint64(c9)>>(uint(C)%64)) + c7*c6
	db = da&ag + c5*c8
	*(*int64)(unsafe.Add(a, uint32(bB)+8)) = c4*i + c4*t + c5*c6 + int64(uint64(da)>>(uint(C)%64)) + int64(uint64(db)>>(uint(C)%64))
	*(*int64)(unsafe.Add(a, uint32(bB))) = db<<(uint(C)%64) | c9&ag
	dc = *(*int64)(unsafe.Add(a, uint32(b)+40))
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+16))
	aW = dc + eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+24))
	ah = eK + base.I64_extend_i32_u(base.B2i32(uint64(aW) < uint64(dc)))
	if c <= 63 {
		goto n
	}
	aX = int64(uint64(ah) >> (uint(base.I64_extend_i32_u(c)) % 64))
	aY = 0
f:
	*(*int64)(unsafe.Add(a, uint32(b))) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aY
	ai = *(*int64)(unsafe.Add(a, uint32(b)+48))
	aj = *(*int64)(unsafe.Add(a, uint32(b)+96))
	ak = *(*int64)(unsafe.Add(a, uint32(b)))
	if uint32(f) <= 21 {
		goto o
	}
	l = ak
	g = aj
	p = 0
	q = 0
	r = f
	n = ai
a:
	if p != 0 {
		L = l
		R = g
		S = p
		P = q
		aC = r
		bb = n
		goto g
	}
	if q == 0 {
		goto p
	}
	L = l
	R = g
	S = p
	P = q
	aC = r
	bb = n
g:
	eg = 10
	eh = base.I64_div_u_s(bb, eg)
	ei = base.I64_div_u_s(L, eg)
	if uint64(eh) <= uint64(ei) {
		goto q
	}
	bZ = 0
	aD = bZ
	bc = L
	aE = bZ
	be = R
	aF = S
	aG = P
	bf = eh
	bg = ei
	b0 = aD
	ej = bc
	b1 = aE
	bd = be
	b2 = aF
	b3 = aG
	ek = bf
	N = bg
r:
	if b0 != 0 {
		goto s
	}
	T = b3
t:
	if base.I32_wrap_i64(ej+N*4294967286) != 0 {
		goto u
	}
	aH = b2
v:
	aI = b1 + 1
	bh = 10
	au = base.I64_div_u_s(bd, bh)
	aJ = base.I32_wrap_i64(bd + au*4294967286)
	el = base.I64_div_u_s(ek, bh)
	em = base.I64_div_u_s(N, bh)
	if uint64(em) < uint64(el) {
		aD = aJ
		bc = N
		aE = aI
		be = au
		aF = aH
		aG = T
		bf = el
		bg = em
		b0 = aD
		ej = bc
		b1 = aE
		bd = be
		b2 = aF
		b3 = aG
		ek = bf
		N = bg
		goto r
	}
	if aH == 0 {
		goto w
	}
	av = N
	aK = aI
	bi = au
	aL = T
	aM = aJ
x:
	en = base.I64_div_u_s(av, int64(10))
	if base.I32_wrap_i64(en*4294967286+av) == 0 {
		goto y
	}
	w = aM
	ax = av
	U = aK
	O = bi
	V = aL
	W = 1
c:
	if O&1 == 0 {
		goto z
	}
	ca = 5
A:
	if w == 5 {
		goto B
	}
	cb = w
C:
	if V != 0 {
		goto D
	}
	cc = w
E:
	ci = (base.I32_wrap_i64(Y)|(W^-1))&base.B2i32(O == ax) | base.B2i32(4 < uint32(cc))
	cj = U
	eD = O
	ck = aC
F:
	*(*int32)(unsafe.Add(a, uint32(l2))) = cj + ck
	*(*int64)(unsafe.Add(a, uint32(l1))) = eD + base.I64_extend_i32_u(ci)&1
	X = 1
b:
	m.G0 = b + 288
	return X
p:
	er = 100
	es = base.I64_div_u_s(n, er)
	et = base.I64_div_u_s(l, er)
	if uint64(et) < uint64(es) {
		goto G
	}
	cd = 0
	bl = g
	aO = 0
	ev = n
	bm = l
H:
	ew = 10
	ex = base.I64_div_u_s(ev, ew)
	ey = base.I64_div_u_s(bm, ew)
	if uint64(ex) <= uint64(ey) {
		cg = cd
		br = bl
		ch = aO
		eC = bm
		goto I
	}
	bn = bl
	ce = aO
	ez = ex
	bo = ey
J:
	cf = ce + 1
	bp = 10
	bq = base.I64_div_u_s(bn, bp)
	eA = base.I64_div_u_s(ez, bp)
	eB = base.I64_div_u_s(bo, bp)
	if uint64(eB) < uint64(eA) {
		bn = bq
		ce = cf
		ez = eA
		bo = eB
		goto J
	}
	cg = base.B2i32(4 < uint64(bq*-10+bn))
	br = bq
	ch = cf
	eC = bo
I:
	ci = base.B2i32(br == eC) | cg
	cj = ch
	eD = br
	ck = r
	goto F
k:
	bM = 1077 - o
	u = int32(uint32(bM*732923)>>20) - base.B2i32(o != 1076)
	aA = bM - u
	if 63 < aA {
		X = ay
		goto b
	}
	aB = u + bs
	bN = b + 272
	bO = aA << 4
	j = *(*int64)(unsafe.Add(a, uint32(bO)+uint32(_consts[100])))
	dn = 0
	D = 32
	do = int64(uint64(e) >> (uint(D) % 64))
	dp = int64(uint64(j) >> (uint(D) % 64))
	al = 4294967295
	dq = e & al
	dr = j & al
	ds = dq * dr
	dt = int64(uint64(ds)>>(uint(D)%64)) + dq*dp
	du = dt&al + do*dr
	*(*int64)(unsafe.Add(a, uint32(bN)+8)) = dn*j + dn*e + do*dp + int64(uint64(dt)>>(uint(D)%64)) + int64(uint64(du)>>(uint(D)%64))
	*(*int64)(unsafe.Add(a, uint32(bN))) = du<<(uint(D)%64) | ds&al
	bP = b + 256
	k = *(*int64)(unsafe.Add(a, uint32(bO)+uint32(_consts[101])))
	dv = 0
	E = 32
	dw = int64(uint64(e) >> (uint(E) % 64))
	dx = int64(uint64(k) >> (uint(E) % 64))
	am = 4294967295
	dy = e & am
	dz = k & am
	dA = dy * dz
	dB = int64(uint64(dA)>>(uint(E)%64)) + dy*dx
	dC = dB&am + dw*dz
	*(*int64)(unsafe.Add(a, uint32(bP)+8)) = dv*k + dv*e + dw*dx + int64(uint64(dB)>>(uint(E)%64)) + int64(uint64(dC)>>(uint(E)%64))
	*(*int64)(unsafe.Add(a, uint32(bP))) = dC<<(uint(E)%64) | dA&am
	bQ = b + 240
	dD = *(*int64)(unsafe.Add(a, uint32(b)+280))
	eR = *(*int64)(unsafe.Add(a, uint32(b)+256))
	aZ = dD + eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+264))
	an = eS + base.I64_extend_i32_u(base.B2i32(uint64(aZ) < uint64(dD)))
	d = u - aA*1217359>>19 + 60
	if d <= 63 {
		goto K
	}
	a0 = int64(uint64(an) >> (uint(base.I64_extend_i32_u(d)) % 64))
	a1 = 0
h:
	*(*int64)(unsafe.Add(a, uint32(bQ))) = a0
	*(*int64)(unsafe.Add(a, uint32(bQ)+8)) = a1
	bR = b + 224
	dF = 0
	F = Q | 18014398509481986
	G = 32
	dG = int64(uint64(F) >> (uint(G) % 64))
	dH = int64(uint64(j) >> (uint(G) % 64))
	ao = 4294967295
	dI = F & ao
	dJ = j & ao
	dK = dI * dJ
	dL = int64(uint64(dK)>>(uint(G)%64)) + dI*dH
	dM = dL&ao + dG*dJ
	*(*int64)(unsafe.Add(a, uint32(bR)+8)) = dF*j + dF*F + dG*dH + int64(uint64(dL)>>(uint(G)%64)) + int64(uint64(dM)>>(uint(G)%64))
	*(*int64)(unsafe.Add(a, uint32(bR))) = dM<<(uint(G)%64) | dK&ao
	bS = b + 208
	dN = 0
	H = 32
	dO = int64(uint64(F) >> (uint(H) % 64))
	dP = int64(uint64(k) >> (uint(H) % 64))
	ap = 4294967295
	dQ = F & ap
	dR = k & ap
	dS = dQ * dR
	dT = int64(uint64(dS)>>(uint(H)%64)) + dQ*dP
	dU = dT&ap + dO*dR
	*(*int64)(unsafe.Add(a, uint32(bS)+8)) = dN*k + dN*F + dO*dP + int64(uint64(dT)>>(uint(H)%64)) + int64(uint64(dU)>>(uint(H)%64))
	*(*int64)(unsafe.Add(a, uint32(bS))) = dU<<(uint(H)%64) | dS&ap
	bT = b + 192
	dV = *(*int64)(unsafe.Add(a, uint32(b)+232))
	eT = *(*int64)(unsafe.Add(a, uint32(b)+208))
	a2 = dV + eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+216))
	aq = eU + base.I64_extend_i32_u(base.B2i32(uint64(a2) < uint64(dV)))
	if d <= 63 {
		goto L
	}
	a3 = int64(uint64(aq) >> (uint(base.I64_extend_i32_u(d)) % 64))
	a4 = 0
i:
	*(*int64)(unsafe.Add(a, uint32(bT))) = a3
	*(*int64)(unsafe.Add(a, uint32(bT)+8)) = a4
	bU = b + 176
	dX = 0
	I = Q - base.I64_extend_i32_u(az) + 18014398509481983
	J = 32
	dY = int64(uint64(I) >> (uint(J) % 64))
	dZ = int64(uint64(j) >> (uint(J) % 64))
	ar = 4294967295
	d0 = I & ar
	d1 = j & ar
	d2 = d0 * d1
	d3 = int64(uint64(d2)>>(uint(J)%64)) + d0*dZ
	d4 = d3&ar + dY*d1
	*(*int64)(unsafe.Add(a, uint32(bU)+8)) = dX*j + dX*I + dY*dZ + int64(uint64(d3)>>(uint(J)%64)) + int64(uint64(d4)>>(uint(J)%64))
	*(*int64)(unsafe.Add(a, uint32(bU))) = d4<<(uint(J)%64) | d2&ar
	bV = b + 160
	d5 = 0
	K = 32
	d6 = int64(uint64(I) >> (uint(K) % 64))
	d7 = int64(uint64(k) >> (uint(K) % 64))
	as = 4294967295
	d8 = I & as
	d9 = k & as
	ea = d8 * d9
	eb = int64(uint64(ea)>>(uint(K)%64)) + d8*d7
	ec = eb&as + d6*d9
	*(*int64)(unsafe.Add(a, uint32(bV)+8)) = d5*k + d5*I + d6*d7 + int64(uint64(eb)>>(uint(K)%64)) + int64(uint64(ec)>>(uint(K)%64))
	*(*int64)(unsafe.Add(a, uint32(bV))) = ec<<(uint(K)%64) | ea&as
	bW = b + 144
	ed = *(*int64)(unsafe.Add(a, uint32(b)+184))
	eV = *(*int64)(unsafe.Add(a, uint32(b)+160))
	a5 = ed + eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+168))
	at = eW + base.I64_extend_i32_u(base.B2i32(uint64(a5) < uint64(ed)))
	if d <= 63 {
		goto M
	}
	a6 = int64(uint64(at) >> (uint(base.I64_extend_i32_u(d)) % 64))
	a7 = 0
j:
	*(*int64)(unsafe.Add(a, uint32(bW))) = a6
	*(*int64)(unsafe.Add(a, uint32(bW)+8)) = a7
	bX = 1
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	ba = *(*int64)(unsafe.Add(a, uint32(b)+240))
	if uint32(bX) < uint32(u) {
		goto N
	}
	L = a8
	R = ba
	S = base.B2i32(Y == 0) & az
	P = bX
	aC = aB
	bb = a9 - Y
	goto g
l:
	if c == 0 {
		aR = aQ
		aS = ab
		goto d
	}
	cD = base.I64_extend_i32_u(c)
	aR = ab<<(uint(base.I64_extend_i32_u(0-c))%64) | int64(uint64(aQ)>>(uint(cD)%64))
	aS = int64(uint64(ab) >> (uint(cD) % 64))
	goto d
m:
	if c == 0 {
		aU = aT
		aV = ae
		goto e
	}
	cV = base.I64_extend_i32_u(c)
	aU = ae<<(uint(base.I64_extend_i32_u(0-c))%64) | int64(uint64(aT)>>(uint(cV)%64))
	aV = int64(uint64(ae) >> (uint(cV) % 64))
	goto e
n:
	if c == 0 {
		aX = aW
		aY = ah
		goto f
	}
	dd = base.I64_extend_i32_u(c)
	aX = ah<<(uint(base.I64_extend_i32_u(0-c))%64) | int64(uint64(aW)>>(uint(dd)%64))
	aY = int64(uint64(ah) >> (uint(dd) % 64))
	goto f
o:
	eL = base.I64_rem_u_s(e, int64(5))
	if eL != 0 {
		goto O
	}
	bC = 0
	de = e
P:
	bD = bC + 1
	df = 5
	dg = base.I64_div_u_s(de, df)
	eM = base.I64_rem_u_s(dg, df)
	if eM == 0 {
		bC = bD
		de = dg
		goto P
	}
	l = ak
	g = aj
	p = 0
	q = base.B2i32(uint32(f) <= uint32(bD))
	r = f
	n = ai
	goto a
O:
	if base.I32_wrap_i64(Y) != 0 {
		goto Q
	}
	bE = 0
	eN = base.I64_rem_u_s(t, int64(5))
	if eN != 0 {
		bH = bE
		goto R
	}
	bF = 0
	dh = t
S:
	bG = bF + 1
	di = 5
	dj = base.I64_div_u_s(dh, di)
	eO = base.I64_rem_u_s(dj, di)
	if eO == 0 {
		bF = bG
		dh = dj
		goto S
	}
	bH = bG
R:
	l = ak
	g = aj
	p = base.B2i32(uint32(f) <= uint32(bH))
	q = bE
	r = f
	n = ai
	goto a
Q:
	bI = 0
	eP = base.I64_rem_u_s(s, int64(5))
	if eP != 0 {
		bL = bI
		goto T
	}
	bJ = 0
	dk = s
U:
	bK = bJ + 1
	dl = 5
	dm = base.I64_div_u_s(dk, dl)
	eQ = base.I64_rem_u_s(dm, dl)
	if eQ == 0 {
		bJ = bK
		dk = dm
		goto U
	}
	bL = bK
T:
	l = ak
	g = aj
	p = 0
	q = bI
	r = f
	n = ai - base.I64_extend_i32_u(base.B2i32(uint32(f) <= uint32(bL)))
	goto a
K:
	if d == 0 {
		a0 = aZ
		a1 = an
		goto h
	}
	dE = base.I64_extend_i32_u(d)
	a0 = an<<(uint(base.I64_extend_i32_u(0-d))%64) | int64(uint64(aZ)>>(uint(dE)%64))
	a1 = int64(uint64(an) >> (uint(dE) % 64))
	goto h
L:
	if d == 0 {
		a3 = a2
		a4 = aq
		goto i
	}
	dW = base.I64_extend_i32_u(d)
	a3 = aq<<(uint(base.I64_extend_i32_u(0-d))%64) | int64(uint64(a2)>>(uint(dW)%64))
	a4 = int64(uint64(aq) >> (uint(dW) % 64))
	goto i
M:
	if d == 0 {
		a6 = a5
		a7 = at
		goto j
	}
	ee = base.I64_extend_i32_u(d)
	a6 = at<<(uint(base.I64_extend_i32_u(0-d))%64) | int64(uint64(a5)>>(uint(ee)%64))
	a7 = int64(uint64(at) >> (uint(ee) % 64))
	goto j
N:
	bY = 0
	if !(uint32(u) <= 62) {
		l = a8
		g = ba
		p = bY
		q = 0
		r = aB
		n = a9
		goto a
	}
	ef = -1
	l = a8
	g = ba
	p = bY
	q = base.B2i32(e&(ef<<(uint(base.I64_extend_i32_u(u))%64)^ef) == 0)
	r = aB
	n = a9
	goto a
q:
	v = 0
	if S == v {
		w = v
		ax = L
		U = v
		O = R
		V = P
		W = v
		goto c
	}
	av = L
	aK = v
	bi = R
	aL = P
	aM = v
	goto x
s:
	T = 0
	goto t
u:
	aH = 0
	goto v
w:
	w = aJ
	ax = N
	U = aI
	O = au
	V = T
	W = 0
	goto c
y:
	b4 = aM
	b5 = aK
	bj = bi
	b6 = aL
	aw = en
V:
	if b4 != 0 {
		goto W
	}
	aN = b6
X:
	b7 = 1
	b8 = b5 + b7
	eo = 10
	bk = base.I64_div_u_s(bj, eo)
	ep = 4294967286
	b9 = base.I32_wrap_i64(bj + bk*ep)
	eq = base.I64_div_u_s(aw, eo)
	if base.I32_wrap_i64(aw+eq*ep) == 0 {
		b4 = b9
		b5 = b8
		bj = bk
		b6 = aN
		aw = eq
		goto V
	}
	w = b9
	ax = aw
	U = b8
	O = bk
	V = aN
	W = b7
	goto c
W:
	aN = 0
	goto X
z:
	ca = 4
	goto A
B:
	cb = ca
	goto C
D:
	cc = cb
	goto E
G:
	eu = base.I64_div_u_s(g, int64(100))
	cd = base.B2i32(49 < uint64(eu*-100+g))
	bl = eu
	aO = 2
	ev = es
	bm = et
	goto H
}
func Fn1860(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bW, b, P, Q, g, aC, h, aD, e, c, n, aE, aF, bX, i, o int32
	var bY, bZ, b0, R, b1, aG, S, x, b2, b3, aH, b4, b5, b6, b7, aI int32
	var aJ, T, y, b8, b9, ca, aK, cb, j, p, cc, cd, ce, U, cf, aL int32
	var V, z, cg, ch, aM, ci, cj, ck, cl, q, cm, aN, aO, aP, aQ, aR int32
	var aS, aT, aU, cn, k, r, co, cp, cq, W, cr, aV, X, A, cs, ct int32
	var aW, cu, cv, cw, cx, aX, aY, Y, B, cy, cz, cA, aZ, cB, l, s int32
	var cC, cD, cE, Z, cF, a0, aa, C, cG, cH, a1, cI, cJ, cK, cL, d int32
	var f, a2, a3, a4, a5, ab, ac, D, E, F, cM, a6, cN, a7, cO, cP int32
	var ad, ae, a8, af, ag, a9, cQ, ba, bb, bc, cR, bd, ah, ai, G, aj int32
	var H, cS, be, cT, bf, cU, cV, ak, al, bg, bh, am, an, bi, cW, bj int32
	var bk, cX, t int32
	var u, v, cY, cZ, ao, c0, c1, bl, c2, c3, bm, ap, c4, c5, bn, bo int64
	var aq, bp, ar, bq, br, I, bs, bt, bu, c6, c7, c8, bv, as, c9, da int64
	var bw, bx, at, by, au, bz, bA, J, bB, bC, bD, db, dc, dd, bE, av int64
	var de, df, bF, bG, aw, bH, ax, bI, bJ, K, bK, bL, bM, dg, dh, di int64
	var bN, ay, dj, dk, bO, bP, az, bQ, aA, bR, bS, L, bT, bU, bV, dl int64
	var aB, w int64
	var dm, dn, do, dp, dq, dr, ds, N, dt, du, dv, O, dw, dx float64
	_, _, _, _, _, _, _, _, _, _, _, _ = bZ, b4, b7, cd, ci, cl, cp, cu, cx, cD, cI, cL
	bW = m.G0
	b = bW - 80
	m.G0 = b
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if v != 1 {
		goto i
	}
	if u != 1 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	dm = *(*float64)(unsafe.Add(a, uint32(l1)))
	dn = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(dm, dn)
j:
	m.G0 = b + 80
	return
i:
	if v == 1 {
		goto d
	}
	P = base.I32_wrap_i64(v)
	if P&-129 == 67 {
		goto a
	}
	switch P + -6 {
	case 0:
		goto a
	case 1:
		goto u
	default:
	}
	if P != 72 {
		goto d
	}
a:
	cY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cZ
	Fn1858(m, b+56, b+16)
	a = m.M
	dw = *(*float64)(unsafe.Add(a, uint32(b)+56))
	g = base.I32_trunc_sat_f64_u(dw)
	ao = *(*int64)(unsafe.Add(a, uint32(b)+64))
	if uint32(base.I32_wrap_i64(ao)) < 3 {
		goto v
	}
	aC = g
w:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aC
	c0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c1
	Fn1858(m, b+32, b)
	a = m.M
	bl = *(*int64)(unsafe.Add(a, uint32(b)+40))
	dx = *(*float64)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	h = base.I32_trunc_sat_f64_u(dx)
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	aD = *(*int32)(unsafe.Add(a, _consts[4]))
	e = *(*int32)(unsafe.Add(a, uint32(aD+h)))
	c = *(*int32)(unsafe.Add(a, uint32(aD+g)))
	n = e + c
	if ao != 195 {
		goto k
	}
	if bl != 195 {
		goto k
	}
	aE = n + 4
	if uint32(aE) < 8193 {
		goto x
	}
	aF = 195
	bX = m.G0
	i = bX - 32
	m.G0 = i
	o = aE
l:
	bY = *(*int32)(unsafe.Add(a, _consts[14]))
	if bY != 0 {
		goto y
	}
	Fn1762(m)
	a = m.M
	goto l
d:
	if u == 1 {
		goto m
	}
	Q = base.I32_wrap_i64(u)
	if Q&-129 == 67 {
		goto a
	}
	switch Q + -6 {
	case 0:
		goto a
	case 1:
		goto z
	default:
	}
	if Q == 72 {
		goto a
	}
m:
	if v != 1 {
		goto A
	}
	dq = *(*float64)(unsafe.Add(a, uint32(l1)))
	N = dq
e:
	if u != 1 {
		goto B
	}
	dt = *(*float64)(unsafe.Add(a, uint32(l2)))
	O = dt
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(N, O)
	goto j
u:
	do = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(do) != 0 {
		goto a
	}
	goto d
z:
	dp = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(dp) == 0 {
		goto m
	}
	goto a
A:
	switch base.I32_wrap_i64(v) + -2 {
	case 0:
		goto C
	default:
	case 5:
		goto D
	}
E:
	N = math.Float64frombits(uint64(0x7ff8000000000000))
	goto e
D:
	ds = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(ds) != 0 {
		goto E
	}
	N = float64(0)
	goto e
C:
	dr = *(*float64)(unsafe.Add(a, uint32(l1)))
	N = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(dr))
	goto e
B:
	switch base.I32_wrap_i64(u) + -2 {
	case 0:
		goto F
	default:
	case 5:
		goto G
	}
H:
	O = math.Float64frombits(uint64(0x7ff8000000000000))
	goto f
G:
	dv = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(dv) != 0 {
		goto H
	}
	O = float64(0)
	goto f
F:
	du = *(*float64)(unsafe.Add(a, uint32(l2)))
	O = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(du))
	goto f
v:
	aC = 0
	goto w
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(t)
	goto j
k:
	aS = n << 1
	aT = aS + 4
	if uint32(aT) < 8193 {
		goto I
	}
	aU = 67
	cn = m.G0
	k = cn - 32
	m.G0 = k
	r = aT
n:
	co = *(*int32)(unsafe.Add(a, _consts[14]))
	if co != 0 {
		goto J
	}
	Fn1762(m)
	a = m.M
	goto n
g:
	cm = 0
	aN = *(*int32)(unsafe.Add(a, _consts[4]))
	aO = aN + q
	*(*int32)(unsafe.Add(a, uint32(aO))) = n
	if c == cm {
		goto K
	}
	aP = 4
	base.MemoryCopy(m, aO+aP, aN+g+aP, c)
K:
	if e == 0 {
		goto L
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[4]))
	aR = 4
	base.MemoryCopy(m, aQ+q+c+aR, aQ+h+aR, e)
L:
	w = 195
	t = q
	goto b
x:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n+11)>>3))+uint32(_consts[34]))))
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(aI<<1)+uint32(_consts[8]))))
	T = aI * 12
	y = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[9])))
	b8 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[10])))
	if uint32(b8) <= uint32(y) {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[9]))) = y + aJ
	b9 = *(*int32)(unsafe.Add(a, _consts[11]))
	ca = 195
	*(*uint8)(unsafe.Add(a, uint32(b9+int32(uint32(y)>>4)))) = uint8(ca)
	q = y
	goto g
N:
	q = aH
	goto g
O:
	b4 = 0
	b5 = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(i+16))) = b5
	*(*int32)(unsafe.Add(a, uint32(i))) = o
	c6 = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = int64(uint64(c6) >> 20)
	b6 = *(*int32)(unsafe.Add(a, _consts[37]))
	b7 = Fn1732(m, b6, 33561946, i)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	m.G0 = i + 32
	goto N
P:
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[9]))) = x + aG
	b3 = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*uint8)(unsafe.Add(a, uint32(b3+int32(uint32(x)>>4)))) = uint8(aF)
	aH = x
	goto o
y:
	bZ = 0
	c2 = *(*int64)(unsafe.Add(a, _consts[38]))
	c3 = *(*int64)(unsafe.Add(a, _consts[39]))
	bm = c2 + c3
	ap = int64(*(*uint32)(unsafe.Add(a, _consts[40])))
	c4 = *(*int64)(unsafe.Add(a, _consts[41]))
	if c4 < 51 {
		ar = ap
		goto Q
	}
	c5 = *(*int64)(unsafe.Add(a, _consts[42]))
	bn = c5 << 1
	bo = 134217728
	if bn < bo {
		goto R
	}
	aq = bo
S:
	if ap < aq {
		goto T
	}
	bp = ap
U:
	ar = bp
Q:
	bq = 134217728
	br = int64(*(*uint32)(unsafe.Add(a, _consts[35])))
	if uint64(br) < uint64(bq) {
		goto V
	}
	I = 0
W:
	bs = 1048576
	if uint64(bs) < uint64(I) {
		goto X
	}
	bt = bs
Y:
	if uint64(I) < uint64(ar) {
		goto Z
	}
	bu = ar
aa:
	if bm < bu {
		goto ab
	}
	*(*int64)(unsafe.Add(a, _consts[38])) = 0
	Fn1781(m, bm)
	a = m.M
ab:
	if uint32(o) < 8193 {
		goto ac
	}
	b0 = Fn1782(m, o, aF)
	a = m.M
	aH = b0
	goto o
R:
	aq = bn
	goto S
T:
	bp = aq
	goto U
V:
	I = int64(uint64(bq-br) >> 2)
	goto W
X:
	bt = I
	goto Y
Z:
	bu = bt
	goto aa
ac:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o+7)>>3))+uint32(_consts[34]))))
	b1 = Fn1780(m, R)
	a = m.M
	if b1 == 0 {
		goto O
	}
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(R<<1)+uint32(_consts[8]))))
	S = R * 12
	x = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[9])))
	b2 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[10])))
	if uint32(b2) <= uint32(x) {
		o = aG
		goto l
	}
	goto P
M:
	aK = 195
	cb = m.G0
	j = cb - 32
	m.G0 = j
	p = aJ
p:
	cc = *(*int32)(unsafe.Add(a, _consts[14]))
	if cc != 0 {
		goto ad
	}
	Fn1762(m)
	a = m.M
	goto p
ae:
	q = aM
	goto g
af:
	ci = 0
	cj = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(j+16))) = cj
	*(*int32)(unsafe.Add(a, uint32(j))) = p
	db = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = int64(uint64(db) >> 20)
	ck = *(*int32)(unsafe.Add(a, _consts[37]))
	cl = Fn1732(m, ck, 33561946, j)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	m.G0 = j + 32
	goto ae
ag:
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[9]))) = z + aL
	ch = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*uint8)(unsafe.Add(a, uint32(ch+int32(uint32(z)>>4)))) = uint8(aK)
	aM = z
	goto q
ad:
	cd = 0
	c7 = *(*int64)(unsafe.Add(a, _consts[38]))
	c8 = *(*int64)(unsafe.Add(a, _consts[39]))
	bv = c7 + c8
	as = int64(*(*uint32)(unsafe.Add(a, _consts[40])))
	c9 = *(*int64)(unsafe.Add(a, _consts[41]))
	if c9 < 51 {
		au = as
		goto ah
	}
	da = *(*int64)(unsafe.Add(a, _consts[42]))
	bw = da << 1
	bx = 134217728
	if bw < bx {
		goto ai
	}
	at = bx
aj:
	if as < at {
		goto ak
	}
	by = as
al:
	au = by
ah:
	bz = 134217728
	bA = int64(*(*uint32)(unsafe.Add(a, _consts[35])))
	if uint64(bA) < uint64(bz) {
		goto am
	}
	J = 0
an:
	bB = 1048576
	if uint64(bB) < uint64(J) {
		goto ao
	}
	bC = bB
ap:
	if uint64(J) < uint64(au) {
		goto aq
	}
	bD = au
ar:
	if bv < bD {
		goto as
	}
	*(*int64)(unsafe.Add(a, _consts[38])) = 0
	Fn1781(m, bv)
	a = m.M
as:
	if uint32(p) < 8193 {
		goto at
	}
	ce = Fn1782(m, p, aK)
	a = m.M
	aM = ce
	goto q
ai:
	at = bw
	goto aj
ak:
	by = at
	goto al
am:
	J = int64(uint64(bz-bA) >> 2)
	goto an
ao:
	bC = J
	goto ap
aq:
	bD = bC
	goto ar
at:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(p+7)>>3))+uint32(_consts[34]))))
	cf = Fn1780(m, U)
	a = m.M
	if cf == 0 {
		goto af
	}
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(U<<1)+uint32(_consts[8]))))
	V = U * 12
	z = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[9])))
	cg = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[10])))
	if uint32(cg) <= uint32(z) {
		p = aL
		goto p
	}
	goto ag
h:
	f = *(*int32)(unsafe.Add(a, _consts[4]))
	a2 = f + d
	*(*int32)(unsafe.Add(a, uint32(a2))) = n
	a3 = a2 + 4
	if ao != 195 {
		goto au
	}
	if c == 0 {
		goto c
	}
	a4 = c & 3
	if uint32(c) < 4 {
		ae = 0
		goto av
	}
	a5 = 0
	ab = d
	ac = g
aw:
	D = f + ab
	E = 4
	F = f + ac
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(F+E))))
	*(*uint16)(unsafe.Add(a, uint32(D+E))) = uint16(cM)
	a6 = 6
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(F+5))))
	*(*uint16)(unsafe.Add(a, uint32(D+a6))) = uint16(cN)
	a7 = 8
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(F+a6))))
	*(*uint16)(unsafe.Add(a, uint32(D+a7))) = uint16(cO)
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(F+7))))
	*(*uint16)(unsafe.Add(a, uint32(D+10))) = uint16(cP)
	ad = a5 + E
	if c&-4 != ad {
		a5 = ad
		ab = ab + a7
		ac = ac + E
		goto aw
	}
	if a4 == 0 {
		goto c
	}
	ae = ad
av:
	a8 = 4
	af = ae + g + f + a8
	ag = d + ae<<1 + f + a8
	a9 = a4
ax:
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	*(*uint16)(unsafe.Add(a, uint32(ag))) = uint16(cQ)
	ba = a9 + -1
	if ba != 0 {
		af = af + 1
		ag = ag + 2
		a9 = ba
		goto ax
	}
c:
	if bl != 195 {
		goto ay
	}
	aB = 67
	if e == 0 {
		w = aB
		t = d
		goto b
	}
	bc = e & 3
	cR = 0
	bd = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(e) < 4 {
		al = cR
		goto az
	}
	ah = 0
	ai = f + c<<1
aA:
	G = ai + d
	aj = 4
	H = bd + h + ah
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(H+aj))))
	*(*uint16)(unsafe.Add(a, uint32(G+aj))) = uint16(cS)
	be = 6
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(H+5))))
	*(*uint16)(unsafe.Add(a, uint32(G+be))) = uint16(cT)
	bf = 8
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(H+be))))
	*(*uint16)(unsafe.Add(a, uint32(G+bf))) = uint16(cU)
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(H+7))))
	*(*uint16)(unsafe.Add(a, uint32(G+10))) = uint16(cV)
	ak = ah + aj
	if e&-4 != ak {
		ah = ak
		ai = ai + bf
		goto aA
	}
	if bc == 0 {
		w = aB
		t = d
		goto b
	}
	al = ak
az:
	bg = 1
	bh = 4
	am = d + al<<(uint(bg)%32) + c<<(uint(bg)%32) + f + bh
	an = al + h + bd + bh
	bi = bc
aB:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	*(*uint16)(unsafe.Add(a, uint32(am))) = uint16(cW)
	bj = bi + -1
	if bj != 0 {
		am = am + 2
		an = an + 1
		bi = bj
		goto aB
	}
	w = aB
	t = d
	goto b
I:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aS+11)>>3))+uint32(_consts[34]))))
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(aX<<1)+uint32(_consts[8]))))
	Y = aX * 12
	B = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[9])))
	cy = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[10])))
	if uint32(cy) <= uint32(B) {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[9]))) = B + aY
	cz = *(*int32)(unsafe.Add(a, _consts[11]))
	cA = 67
	*(*uint8)(unsafe.Add(a, uint32(cz+int32(uint32(B)>>4)))) = uint8(cA)
	d = B
	goto h
aD:
	d = aW
	goto h
aE:
	cu = 0
	cv = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(k+16))) = cv
	*(*int32)(unsafe.Add(a, uint32(k))) = r
	dg = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = int64(uint64(dg) >> 20)
	cw = *(*int32)(unsafe.Add(a, _consts[37]))
	cx = Fn1732(m, cw, 33561946, k)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	m.G0 = k + 32
	goto aD
aF:
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[9]))) = A + aV
	ct = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*uint8)(unsafe.Add(a, uint32(ct+int32(uint32(A)>>4)))) = uint8(aU)
	aW = A
	goto r
J:
	cp = 0
	dc = *(*int64)(unsafe.Add(a, _consts[38]))
	dd = *(*int64)(unsafe.Add(a, _consts[39]))
	bE = dc + dd
	av = int64(*(*uint32)(unsafe.Add(a, _consts[40])))
	de = *(*int64)(unsafe.Add(a, _consts[41]))
	if de < 51 {
		ax = av
		goto aG
	}
	df = *(*int64)(unsafe.Add(a, _consts[42]))
	bF = df << 1
	bG = 134217728
	if bF < bG {
		goto aH
	}
	aw = bG
aI:
	if av < aw {
		goto aJ
	}
	bH = av
aK:
	ax = bH
aG:
	bI = 134217728
	bJ = int64(*(*uint32)(unsafe.Add(a, _consts[35])))
	if uint64(bJ) < uint64(bI) {
		goto aL
	}
	K = 0
aM:
	bK = 1048576
	if uint64(bK) < uint64(K) {
		goto aN
	}
	bL = bK
aO:
	if uint64(K) < uint64(ax) {
		goto aP
	}
	bM = ax
aQ:
	if bE < bM {
		goto aR
	}
	*(*int64)(unsafe.Add(a, _consts[38])) = 0
	Fn1781(m, bE)
	a = m.M
aR:
	if uint32(r) < 8193 {
		goto aS
	}
	cq = Fn1782(m, r, aU)
	a = m.M
	aW = cq
	goto r
aH:
	aw = bF
	goto aI
aJ:
	bH = aw
	goto aK
aL:
	K = int64(uint64(bI-bJ) >> 2)
	goto aM
aN:
	bL = K
	goto aO
aP:
	bM = bL
	goto aQ
aS:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(r+7)>>3))+uint32(_consts[34]))))
	cr = Fn1780(m, W)
	a = m.M
	if cr == 0 {
		goto aE
	}
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(W<<1)+uint32(_consts[8]))))
	X = W * 12
	A = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[9])))
	cs = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[10])))
	if uint32(cs) <= uint32(A) {
		r = aV
		goto n
	}
	goto aF
aC:
	aZ = 67
	cB = m.G0
	l = cB - 32
	m.G0 = l
	s = aY
s:
	cC = *(*int32)(unsafe.Add(a, _consts[14]))
	if cC != 0 {
		goto aT
	}
	Fn1762(m)
	a = m.M
	goto s
aU:
	d = a1
	goto h
aV:
	cI = 0
	cJ = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(l+16))) = cJ
	*(*int32)(unsafe.Add(a, uint32(l))) = s
	dl = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = int64(uint64(dl) >> 20)
	cK = *(*int32)(unsafe.Add(a, _consts[37]))
	cL = Fn1732(m, cK, 33561946, l)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	m.G0 = l + 32
	goto aU
aW:
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[9]))) = C + a0
	cH = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*uint8)(unsafe.Add(a, uint32(cH+int32(uint32(C)>>4)))) = uint8(aZ)
	a1 = C
	goto t
aT:
	cD = 0
	dh = *(*int64)(unsafe.Add(a, _consts[38]))
	di = *(*int64)(unsafe.Add(a, _consts[39]))
	bN = dh + di
	ay = int64(*(*uint32)(unsafe.Add(a, _consts[40])))
	dj = *(*int64)(unsafe.Add(a, _consts[41]))
	if dj < 51 {
		aA = ay
		goto aX
	}
	dk = *(*int64)(unsafe.Add(a, _consts[42]))
	bO = dk << 1
	bP = 134217728
	if bO < bP {
		goto aY
	}
	az = bP
aZ:
	if ay < az {
		goto a0
	}
	bQ = ay
a1:
	aA = bQ
aX:
	bR = 134217728
	bS = int64(*(*uint32)(unsafe.Add(a, _consts[35])))
	if uint64(bS) < uint64(bR) {
		goto a2
	}
	L = 0
a3:
	bT = 1048576
	if uint64(bT) < uint64(L) {
		goto a4
	}
	bU = bT
a5:
	if uint64(L) < uint64(aA) {
		goto a6
	}
	bV = aA
a7:
	if bN < bV {
		goto a8
	}
	*(*int64)(unsafe.Add(a, _consts[38])) = 0
	Fn1781(m, bN)
	a = m.M
a8:
	if uint32(s) < 8193 {
		goto a9
	}
	cE = Fn1782(m, s, aZ)
	a = m.M
	a1 = cE
	goto t
aY:
	az = bO
	goto aZ
a0:
	bQ = az
	goto a1
a2:
	L = int64(uint64(bR-bS) >> 2)
	goto a3
a4:
	bU = L
	goto a5
a6:
	bV = bU
	goto a7
a9:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(s+7)>>3))+uint32(_consts[34]))))
	cF = Fn1780(m, Z)
	a = m.M
	if cF == 0 {
		goto aV
	}
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(Z<<1)+uint32(_consts[8]))))
	aa = Z * 12
	C = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[9])))
	cG = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[10])))
	if uint32(cG) <= uint32(C) {
		s = a0
		goto s
	}
	goto aW
au:
	bb = c << 1
	if bb == 0 {
		goto c
	}
	base.MemoryCopy(m, a3, f+g+4, bb)
	goto c
ay:
	bk = e << 1
	if bk == 0 {
		goto ba
	}
	cX = *(*int32)(unsafe.Add(a, _consts[4]))
	base.MemoryCopy(m, a3+c<<1, cX+h+4, bk)
ba:
	w = 67
	t = d
	goto b
}
