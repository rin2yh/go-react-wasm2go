package p123

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p122"
	"unsafe"
)

func Fn2151(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var ag, a, ah, ai, aj, A, g, ak, al, am, an, ao, ap, B, h, aq int32
	var ar, as, at, C, i, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE int32
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS int32
	var c, aT, aU, aV, aW, aX, aY, aZ, j, a0, a1, k, a2, a3, a4, a5 int64
	var l, n, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj int64
	var D, E, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, F, bu, bv, bw int64
	var bx, G, by, bz, bA, bB, bC, bD, bE, H, bF, bG, bH, bI, bJ, I int64
	var J, o, bK, K, bL, bM, L, bN, bO, bP, bQ, bR, bS, bT, N, bU int64
	var bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca int64
	var cb, cc, cd, ce, cf, O, P, d, Q, cg, ch, ci, cj, ck, cl, p int64
	var cm, cn, e, co, cp, cq, f, cr, R, cs, ct, cu, cv, S, cw, cx int64
	var cy, cz, cA, cB, cC, T, cD, cE, cF, cG, U, V, q, cH, r int64
	var s, W, cI, X, Y, t, u, Z, aa, v, ab, cJ, cK, cL, ac, ad float64
	var cM, cN, cO, ae, w, cP, x, y, af, cQ, cR, cS, cT, z float64
	ag = m.G0
	a = ag - 3168
	m.G0 = a
	if 33030144 <= uint32(a+1088) {
		goto f
	}
	ah = *(*int32)(unsafe.Add(b, _consts[3]))
	if uint32(ah-(a+1088)) < 131073 {
		goto f
	}
	Fn8678(m, a+1088)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
f:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = c
	aj = *(*int32)(unsafe.Add(b, _consts[0]))
	A = aj + l1
	g = int32(*(*uint8)(unsafe.Add(b, uint32(A)+uint32(_consts[1]))))
	s = *(*float64)(unsafe.Add(b, uint32(A)+uint32(_consts[2])))
	*(*float64)(unsafe.Add(b, uint32(a)+3152)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = base.I64_extend_i32_u(g) & 255
	if 1 < uint32((g+-1)&255) {
		goto q
	}
	W = float64(0)
	if base.F64_gt(s, W)|base.F64_lt(s, W) == 1 {
		goto g
	}
h:
	ck = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = ck
	cl = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = cl
	Fn10157(m, a+3152, a+128, 268120, 4653744)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = p
	ae = *(*float64)(unsafe.Add(b, uint32(a)+3152))
	*(*float64)(unsafe.Add(b, uint32(a)+1056)) = ae
	if p == 0 {
		goto e
	}
	if p != 7 {
		goto r
	}
	if base.I32_trunc_sat_f64_u(ae) == 0 {
		goto e
	}
r:
	cm = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = cm
	cn = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = cn
	Fn10157(m, a+3152, a+112, 244576, 4653816)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	if e == 0 {
		goto e
	}
	w = *(*float64)(unsafe.Add(b, uint32(a)+3152))
	if e != 7 {
		x = w
		f = e
		goto i
	}
	if base.I32_trunc_sat_f64_u(w) != 0 {
		x = w
		f = e
		goto i
	}
e:
	co = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = co
	cp = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = cp
	Fn10157(m, a+3152, a+96, 621704, 4653888)
	b = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	cP = *(*float64)(unsafe.Add(b, uint32(a)+3152))
	x = cP
	f = cq
i:
	*(*float64)(unsafe.Add(b, uint32(a)+928)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = f
	cr = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = cr
	Fn2150(m, a+3152, a+80)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	if 1 < uint64(R+-1) {
		goto s
	}
	y = float64(0)
	af = *(*float64)(unsafe.Add(b, uint32(a)+3152))
	if base.F64_gt(af, y)|base.F64_lt(af, y) == 1 {
		goto j
	}
	z = y
	r = 195
k:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = r
	*(*float64)(unsafe.Add(b, uint32(l0))) = z
l:
	m.G0 = a + 3168
	return
a:
	return
g:
	aV = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = aW
	Fn10157(m, a+3152, a+592, 621704, 4652664)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = aX
	cI = *(*float64)(unsafe.Add(b, uint32(a)+3152))
	*(*float64)(unsafe.Add(b, uint32(a)+1040)) = cI
	aY = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = aZ
	Fn10157(m, a+3152, a+576, 268120, 4652736)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = j
	X = *(*float64)(unsafe.Add(b, uint32(a)+3152))
	*(*float64)(unsafe.Add(b, uint32(a)+1072)) = X
	if j == 0 {
		goto c
	}
	if j != 7 {
		goto t
	}
	if base.I32_trunc_sat_f64_u(X) == 0 {
		goto c
	}
t:
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = a1
	Fn10157(m, a+3152, a+560, 244576, 4652808)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = k
	Y = *(*float64)(unsafe.Add(b, uint32(a)+3152))
	*(*float64)(unsafe.Add(b, uint32(a)+1024)) = Y
	if k == 0 {
		goto c
	}
	if k != 7 {
		goto u
	}
	if base.I32_trunc_sat_f64_u(Y) == 0 {
		goto c
	}
u:
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = a3
	Fn10157(m, a+3152, a+544, 128016, 4652880)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = a5
	t = *(*float64)(unsafe.Add(b, uint32(a)+3152))
	l = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	Fn10157(m, a+3152, a+528, 128016, 4652952)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	u = *(*float64)(unsafe.Add(b, uint32(a)+3152))
	n = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = l
	*(*float64)(unsafe.Add(b, uint32(a)+3136)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = n
	*(*float64)(unsafe.Add(b, uint32(a)+3152)) = u
	if l != 1 {
		goto v
	}
	if n != 1 {
		goto b
	}
	if base.F64_eq(t, u) != 0 {
		goto d
	}
b:
	bL = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = bL
	bM = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = bM
	Fn10157(m, a+3152, a+352, 128016, 4653168)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	cM = *(*float64)(unsafe.Add(b, uint32(a)+3152))
	L = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = L
	*(*float64)(unsafe.Add(b, uint32(a)+3152)) = cM
	if L&4294967167 != 67 {
		goto w
	}
	bN = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = bN
	bO = *(*int64)(unsafe.Add(b, uint32(a)+3152))
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = bO
x:
	bR = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = bR
	bS = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = bS
	cN = *(*float64)(unsafe.Add(b, uint32(a)+3136))
	bT = *(*int64)(unsafe.Add(b, uint32(a)+3144))
	Fn10157(m, a+3152, a+320, 128040, 4653240)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	cO = *(*float64)(unsafe.Add(b, uint32(a)+3152))
	N = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = N
	*(*float64)(unsafe.Add(b, uint32(a)+3152)) = cO
	if N&4294967167 != 67 {
		goto y
	}
	bU = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = bU
	bV = *(*int64)(unsafe.Add(b, uint32(a)+3152))
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = bV
z:
	bY = *(*int64)(unsafe.Add(b, uint32(a)+3136))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = bY
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+3144))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = bZ
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = b0
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = b1
	Fn10157(m, a+992, a+288, 128016, 4653312)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	if b2&4294967167 != 67 {
		goto A
	}
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = b3
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = b4
B:
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = b7
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+3152))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = b8
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = b9
	ca = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = ca
	Fn10157(m, a+960, a+256, 128040, 4653384)
	b = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(b, uint32(a)+968))
	if cb&4294967167 != 67 {
		goto C
	}
	cc = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = cc
	cd = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = cd
D:
	O = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+3152))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = P
	d = 195
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = d
	Q = 4687607021447413760
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = bT
	*(*float64)(unsafe.Add(b, uint32(a)+800)) = cN
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = 4672772685443366912
	cg = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = cg
	ch = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = ch
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = 4693597573112397824
	ci = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = ci
	cj = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = cj
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = 4672774884466622464
	Fn10143(m, l0, 9, a+784)
	b = m.M
	goto l
q:
	if g&255 == 0 {
		goto h
	}
	aT = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+3152))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = aU
	ak = Fn10003(m, a+608)
	b = m.M
	if ak == 0 {
		goto h
	}
	goto g
c:
	bs = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = bs
	bt = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = bt
	Fn2150(m, a+3152, a+224)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	if 1 < uint64(F+-1) {
		goto E
	}
	v = float64(0)
	ab = *(*float64)(unsafe.Add(b, uint32(a)+3152))
	if base.F64_gt(ab, v)|base.F64_lt(ab, v) == 1 {
		goto m
	}
	ac = v
F:
	ad = ac
	K = 195
G:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = K
	*(*float64)(unsafe.Add(b, uint32(l0))) = ad
	goto l
d:
	be = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = bf
	Fn10157(m, a+1008, a+448, 128040, 4653024)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = bg
	bh = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = bi
	bj = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = bj
	Fn10157(m, a+976, a+432, 128040, 4653096)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	Z = *(*float64)(unsafe.Add(b, uint32(a)+1008))
	D = *(*int64)(unsafe.Add(b, uint32(a)+984))
	aa = *(*float64)(unsafe.Add(b, uint32(a)+976))
	E = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	if E != 1 {
		goto H
	}
	if D != 1 {
		goto b
	}
	if base.F64_ne(Z, aa) != 0 {
		goto b
	}
	goto c
v:
	B = base.I32_wrap_i64(n)
	h = base.I32_wrap_i64(l)
	if h&-129 != 67 {
		goto I
	}
	if B&-129 == 67 {
		goto J
	}
I:
	if h != B {
		goto b
	}
	if h != 4 {
		goto K
	}
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+3144))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+3136))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+3152))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = a9
	aq = Fn10146(m, a+512, a+496)
	b = m.M
	if aq == 0 {
		goto d
	}
	goto b
J:
	ba = *(*int64)(unsafe.Add(b, uint32(a)+3144))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+3136))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+3152))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = bd
	ar = Fn10130(m, a+480, a+464)
	b = m.M
	if ar == 0 {
		goto b
	}
	goto d
K:
	if base.I32_trunc_sat_f64_u(t) == base.I32_trunc_sat_f64_u(u) {
		goto d
	}
	goto b
H:
	C = base.I32_wrap_i64(D)
	i = base.I32_wrap_i64(E)
	if i&-129 != 67 {
		goto L
	}
	if C&-129 == 67 {
		goto M
	}
L:
	if i != C {
		goto b
	}
	if i != 4 {
		goto N
	}
	bk = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = bn
	au = Fn10146(m, a+416, a+400)
	b = m.M
	if au != 0 {
		goto b
	}
	goto c
N:
	if base.I32_trunc_sat_f64_u(Z) != base.I32_trunc_sat_f64_u(aa) {
		goto b
	}
	goto c
M:
	bo = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = br
	av = Fn10130(m, a+384, a+368)
	b = m.M
	if av != 0 {
		goto c
	}
	goto b
n:
	ac = float64(0)
	goto F
m:
	bw = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = bw
	bx = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = bx
	Fn10157(m, a+3152, a+192, 128016, 4653600)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	cJ = *(*float64)(unsafe.Add(b, uint32(a)+3152))
	G = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = G
	*(*float64)(unsafe.Add(b, uint32(a)+3152)) = cJ
	if G&4294967167 != 67 {
		goto O
	}
	by = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = by
	bz = *(*int64)(unsafe.Add(b, uint32(a)+3152))
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = bz
P:
	bC = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = bC
	bD = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = bD
	cK = *(*float64)(unsafe.Add(b, uint32(a)+3136))
	bE = *(*int64)(unsafe.Add(b, uint32(a)+3144))
	Fn10157(m, a+3152, a+160, 128040, 4653672)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = H
	bF = *(*int64)(unsafe.Add(b, uint32(a)+3152))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = bF
	if H&4294967167 != 67 {
		goto Q
	}
	bG = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = bG
	bH = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = bH
R:
	I = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+3152))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = J
	o = 195
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = 4687607021447413760
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = bE
	*(*float64)(unsafe.Add(b, uint32(a)+720)) = cK
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = 4672772685443366912
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = 4672774884466622464
	Fn10143(m, a+3152, 5, a+704)
	b = m.M
	bK = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	cL = *(*float64)(unsafe.Add(b, uint32(a)+3152))
	ad = cL
	K = bK
	goto G
E:
	if F == 0 {
		goto n
	}
	bu = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = bu
	bv = *(*int64)(unsafe.Add(b, uint32(a)+3152))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = bv
	ax = Fn10003(m, a+208)
	b = m.M
	if ax == 0 {
		goto n
	}
	goto m
O:
	bA = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+3152))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = bB
	Fn9072(m, a+3136, a+176)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto P
Q:
	bI = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = bJ
	Fn9072(m, a+3152, a+144)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto R
w:
	bP = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = bP
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+3152))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = bQ
	Fn9072(m, a+3136, a+336)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto x
y:
	bW = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = bW
	bX = *(*int64)(unsafe.Add(b, uint32(a)+3152))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = bX
	Fn9072(m, a+3136, a+304)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto z
A:
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = b5
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = b6
	Fn9072(m, a+3152, a+272)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto B
C:
	ce = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = ce
	cf = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = cf
	Fn9072(m, a+3152, a+240)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto D
o:
	z = float64(0)
	r = 195
	goto k
j:
	cu = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = cv
	Fn10157(m, a+3152, a+48, 128016, 4653960)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	cQ = *(*float64)(unsafe.Add(b, uint32(a)+3152))
	S = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = S
	*(*float64)(unsafe.Add(b, uint32(a)+3152)) = cQ
	if S&4294967167 != 67 {
		goto S
	}
	cw = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = cw
	cx = *(*int64)(unsafe.Add(b, uint32(a)+3152))
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = cx
T:
	cA = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = cA
	cB = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = cB
	cR = *(*float64)(unsafe.Add(b, uint32(a)+3136))
	cC = *(*int64)(unsafe.Add(b, uint32(a)+3144))
	Fn10157(m, a+3152, a+16, 128040, 4654032)
	b = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	cS = *(*float64)(unsafe.Add(b, uint32(a)+3152))
	T = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = T
	*(*float64)(unsafe.Add(b, uint32(a)+3152)) = cS
	if T&4294967167 != 67 {
		goto U
	}
	cD = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = cD
	cE = *(*int64)(unsafe.Add(b, uint32(a)+3152))
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = cE
p:
	U = *(*int64)(unsafe.Add(b, uint32(a)+3136))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+3144))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = V
	q = 195
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = 4687607021447413760
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = cC
	*(*float64)(unsafe.Add(b, uint32(a)+640)) = cR
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = 4672772685443366912
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = 4672774884466622464
	Fn10143(m, a+3152, 5, a+624)
	b = m.M
	cH = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	cT = *(*float64)(unsafe.Add(b, uint32(a)+3152))
	z = cT
	r = cH
	goto k
s:
	if R == 0 {
		goto o
	}
	cs = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = cs
	ct = *(*int64)(unsafe.Add(b, uint32(a)+3152))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = ct
	aO = Fn10003(m, a+64)
	b = m.M
	if aO == 0 {
		goto o
	}
	goto j
S:
	cy = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = cy
	cz = *(*int64)(unsafe.Add(b, uint32(a)+3152))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = cz
	Fn9072(m, a+3136, a+32)
	b = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto T
U:
	cF = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = cF
	cG = *(*int64)(unsafe.Add(b, uint32(a)+3152))
	*(*int64)(unsafe.Add(b, uint32(a))) = cG
	Fn9072(m, a+3136, a)
	b = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto p
	goto p
}
func Fn2165(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var c7, b, c8, c9, c, f, d, af, h, da, i, I, db, ag, ah, ai int32
	var dc, dd, de, df, dg, aj, j, dh, k, J, di, ak, al, am, dj, dk int32
	var dl, an, l, dm, n, K, dn, ao, ap, aq, do, dp, dq, dr, ar, o int32
	var ds, p, L, dt, as, at, au, du, dv, dw, dx, dy, dz, dA, av, q int32
	var dB, r, N, dC, aw, ax, ay, dD, dE, dF, dG, dH, dI, dJ, dK, dL int32
	var dM, dN, dO, dP, dQ, O, dR, az, dS, dT, s, dU, t, P, dV, aA int32
	var aB, aC, dW, dX, dY, dZ, d0, Q, d1, aD, u, d2, v, R, d3, aE int32
	var aF, aG, d4, d5, aH, w, d6, x, S, d7, aI, aJ, aK, d8, d9, ea int32
	var eb, ec, ed, ee, ef, eg, eh, ei, aL, g, ej, y, T, ek, aM, aN int32
	var aO, aP, el, U, em, aQ, z, en, A, V, eo, aR, aS, aT, ep, eq int32
	var er, es, et, eu, ev, ew, ex, aU, B, ey, C, W, ez, aV, aW, aX int32
	var eA, eB, aY, D, eC, E, X, eD, aZ, a0, a1, eE, a2, a3, a4, eF int32
	var a5, F, eG, G, Y, eH, a6, a7, a8, eI, eJ, eK, eL, eM, eN, eO int32
	var a9, ba, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, bb, bc, eZ, e0 int32
	var e1, e2 int32
	var e, bd, be, bf, bg, Z, e3, e4, e5, e6, bh, bi, e7, e8, bj, e9 int64
	var fa, bk, bl, fb, fc, bm, fd, fe, ff, fg, fh, fi, bn, fj, bo, fk int64
	var fl, bp, fm, fn, fo, fp, fq, fr, fs, ft, bq, br, fu, fv, fw, fx int64
	var fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, bs, bt, bu, bv, fI, fJ int64
	var fK, fL, bw, bx, fM, fN, by, fO, fP, fQ, fR, fS, fT, bz, bA, fU int64
	var fV, bB, bC, fW, fX, bD, bE, fY, fZ, f0, f1, f2, f3, bF, bG, f4 int64
	var f5, f6, f7, bH, bI, f8, f9, bJ, ga, gb, bK, bL, gc, gd, bM, ge int64
	var gf, gg, gh, gi, gj, gk, gl, bN, bO, bP, gm, gn, gp, gq, gr, gs int64
	var gt, bQ, gu, gv, gw, gx, gy, gz, gA, gB, gC, gD, bR, bS, gE, gF int64
	var gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV int64
	var gW, gX, gY, gZ, g0, g1, g2, g3, g4, g5, bT, g6, g7, g8, g9, H int64
	var bU, ha, hb, hc, hd, aa, he, hf, hg, hh, hi, hj, hk, hl, hm, hn int64
	var bV, ho, hp, hq, hr, hs, ht, hu, hv, hw, hx, hy, hz, hA, hB, ab int64
	var ac, bW, bX, bY, hC, hD, hE, bZ, hF, hG, hH, hI, b0, b1, b2, b3 int64
	var hJ, hK, b4, hL, hM, b5, b6, hN, hO, b7, hP, hQ, hR, hS, hT, hU int64
	var b8, b9, hV, hW, ca, hX, hY, hZ, h0, h1, h2, cb, cc, cd, ce, h3 int64
	var h4, h5, h6, h7, cf, cg, ch, ci, h8, h9, ia, ib, ic, id, cj, ck int64
	var ie, ig, cl, ih, ii, cm, cn, ij, ik, co, il, im, in, io, cp, ip int64
	var cq, cr, cs, ct, iq, ir, is, it, iu, iv, iw, ix, iy, iz, iA, iB int64
	var iC, iD, iE, iF, iG, iH, iI, iJ, cu, cv, cw, iK, iL, iM, cx, cy int64
	var iN, iO, iP, iQ, iR, iS, iT, iU, iV, iW, iX, iY, iZ, i0, i1, i2 int64
	var i3, i4, i5, i6, i7, i8, i9, cz, cA, cB, cC, ja, jb, jc, jd, je float64
	var jf, cD, cE, jg, jh, cF, cG, cH, cI, cJ, cK, cL, ji, jj, cM, cN float64
	var ad, cO, jk, jl, jm, jn, cP, cQ, cR, cS, cT, cU, jo, jp, ae, cV float64
	var jq, jr, js, cW, cX, cY, cZ, c0, c1, jt, ju, c2, jv, jw, jx, jy float64
	var jz, c3, c4, c5, c6, jA, jB float64
	c7 = m.G0
	b = c7 - 4688
	m.G0 = b
	if 33030144 <= uint32(b+2624) {
		goto r
	}
	c8 = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(c8-(b+2624)) < 131073 {
		goto r
	}
	Fn8678(m, b+2624)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
r:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = e
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	f = Fn10114(m, l1, 9)
	a = m.M
	d = c + f
	i3 = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(d)+136)) = i3
	bd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+144)) = uint8(bd)
	if uint32(base.I32_wrap_i64(bd)) < 3 {
		goto Q
	}
	Fn10056(m, f)
	a = m.M
Q:
	i4 = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = i4
	be = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(be)
	if uint32(base.I32_wrap_i64(be)) < 3 {
		goto R
	}
	Fn10056(m, f)
	a = m.M
R:
	i5 = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = i5
	bf = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(bf)
	if uint32(base.I32_wrap_i64(bf)) < 3 {
		goto S
	}
	Fn10056(m, f)
	a = m.M
S:
	i6 = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = i6
	bg = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(bg)
	if uint32(base.I32_wrap_i64(bg)) < 3 {
		goto T
	}
	Fn10056(m, f)
	a = m.M
T:
	i7 = *(*float64)(unsafe.Add(a, uint32(l6)))
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = i7
	Z = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(Z)
	if uint32(base.I32_wrap_i64(Z)) < 3 {
		goto U
	}
	Fn10056(m, f)
	a = m.M
U:
	af = 0
	i8 = *(*float64)(unsafe.Add(a, uint32(l2)))
	e3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if e3 == 7 {
		goto V
	}
	h = af
W:
	if h == 0 {
		i = af
		goto X
	}
	da = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = da
X:
	if i == 0 {
		goto s
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[6])))
	if int32(uint32(I)>>16) != i {
		goto s
	}
	db = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	ag = c + db
	ah = I & 65535
	ai = ah << 3
	e4 = int64(*(*uint8)(unsafe.Add(a, uint32(ag+ah+ai&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e4
	i9 = *(*float64)(unsafe.Add(a, uint32(ag+ai+I&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i9
Y:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = bh
	e7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = e8
	Fn9881(m, b+2400, b+1920, b+1904)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	if 1 < uint64(bj+-1) {
		goto Z
	}
	cz = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	cA = float64(0)
	if base.F64_gt(cz, cA)|base.F64_lt(cz, cA) != 1 {
		goto k
	}
h:
	dy = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+96)) = uint8(dy)
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = 0
	bw = 4625759767262920704
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = bw
	bx = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = bx
	fM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = fN
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = fM
	Fn9906(m, b+2320, b+1584, b+1568)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	if 1 < uint64(by+-1) {
		goto aa
	}
	cD = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	cE = float64(0)
	if base.F64_gt(cD, cE)|base.F64_lt(cD, cE) == 1 {
		goto t
	}
c:
	bH = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = bH
	bI = 4631811479262199808
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = bI
	f8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = f9
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = bH
	Fn9906(m, b+2240, b+1392, b+1376)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	if 1 < uint64(bJ+-1) {
		goto ab
	}
	cI = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	cJ = float64(0)
	if base.F64_gt(cI, cJ)|base.F64_lt(cI, cJ) != 1 {
		goto l
	}
m:
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+112)) = uint8(O)
	*(*int64)(unsafe.Add(a, uint32(d)+104)) = 0
	dR = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+80)) = uint8(dR)
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = 4607182418800017408
	az = *(*int32)(unsafe.Add(a, _consts[7]))
	dS = Fn10113(m, az+2351, f)
	a = m.M
	dT = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+128)) = uint8(dT)
	*(*float64)(unsafe.Add(a, uint32(d)+120)) = base.F64_convert_i32_u(dS)
	Fn10056(m, f)
	a = m.M
	gg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = gh
	ji = *(*float64)(unsafe.Add(a, uint32(l2)))
	gi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gi == 7 {
		goto ac
	}
	s = O
ad:
	if s == 0 {
		t = O
		goto ae
	}
	dU = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = dU
ae:
	if t == 0 {
		goto u
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[8])))
	if int32(uint32(P)>>16) != t {
		goto u
	}
	dV = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	aA = c + dV
	aB = P & 65535
	aC = aB << 3
	gj = int64(*(*uint8)(unsafe.Add(a, uint32(aA+aB+aC&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = gj
	jj = *(*float64)(unsafe.Add(a, uint32(aA+aC+P&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = jj
af:
	bN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = bN
	dX = Fn10113(m, az+2352, f)
	a = m.M
	bP = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = bP
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = gm
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = base.F64_convert_i32_u(dX)
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	gq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = bP
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = gr
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = gq
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = gp
	Fn9870(m, b+2528, b+1280, b+1264, b+1248)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	gs = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = gt
	Fn10157(m, b+2608, b+1232, 268392, 3563664)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	if 1 < uint64(bQ+-1) {
		goto ag
	}
	cM = *(*float64)(unsafe.Add(a, uint32(b)+2608))
	cN = float64(0)
	if base.F64_gt(cM, cN)|base.F64_lt(cM, cN) == 1 {
		goto v
	}
b:
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = g9
	Fn10157(m, b+4672, b+960, 214592, 3564096)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = H
	bU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = H
	if 1 < uint64(H+-1) {
		goto ah
	}
	cR = *(*float64)(unsafe.Add(a, uint32(b)+2608))
	cS = float64(0)
	if base.F64_gt(cR, cS)|base.F64_lt(cR, cS) == 1 {
		goto w
	}
d:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d)+112)))
	ae = *(*float64)(unsafe.Add(a, uint32(d)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = base.I64_extend_i32_u(U) & 255
	if 1 < uint32((U+-1)&255) {
		goto ai
	}
	cV = float64(0)
	if base.F64_gt(ae, cV)|base.F64_lt(ae, cV) == 1 {
		goto x
	}
n:
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	if 1 < uint64(bZ+-1) {
		goto aj
	}
	cW = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	cX = float64(0)
	if base.F64_gt(cW, cX)|base.F64_lt(cW, cX) != 1 {
		goto e
	}
ak:
	hH = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = hI
	Fn10157(m, b+4672, b+736, 97528, 3564456)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = b0
	et = Fn10129(m, b+720, 102592, 25)
	a = m.M
	if et == 0 {
		goto f
	}
	b2 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = b2
	b3 = 4625196817309499392
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = b3
	hJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = hK
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = b2
	Fn9906(m, b+2144, b+704, b+688)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	if 1 < uint64(b4+-1) {
		goto al
	}
	cY = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	cZ = float64(0)
	if base.F64_gt(cY, cZ)|base.F64_lt(cY, cZ) != 1 {
		goto o
	}
i:
	hX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = hY
	aY = 0
	jv = *(*float64)(unsafe.Add(a, uint32(l2)))
	hZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hZ == 7 {
		goto am
	}
	D = aY
an:
	if D == 0 {
		E = aY
		goto ao
	}
	eC = int32(*(*uint16)(unsafe.Add(a, uint32(c+D)+6)))
	E = eC
ao:
	if E == 0 {
		goto y
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+E<<2&28)+uint32(_consts[9])))
	if int32(uint32(X)>>16) != E {
		goto y
	}
	eD = *(*int32)(unsafe.Add(a, uint32(c+D)+12))
	aZ = c + eD
	a0 = X & 65535
	a1 = a0 << 3
	h0 = int64(*(*uint8)(unsafe.Add(a, uint32(aZ+a0+a1&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = h0
	jw = *(*float64)(unsafe.Add(a, uint32(aZ+a1+X&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = jw
ap:
	cb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = cb
	cd = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = cd
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = base.F64_convert_i32_u(a2)
	a3 = *(*int32)(unsafe.Add(a, uint32(c+a2)))
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = base.F64_convert_i32_u(a3)
	a4 = c + a3
	ce = int64(*(*uint8)(unsafe.Add(a, uint32(a4)+1232)))
	jx = *(*float64)(unsafe.Add(a, uint32(a4)+1224))
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = jx
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = ce
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = h3
	Fn10157(m, b+2464, b+544, 302312, 3564672)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	a5 = 0
	jy = *(*float64)(unsafe.Add(a, uint32(l2)))
	h4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if h4 == 7 {
		goto aq
	}
	F = a5
ar:
	if F == 0 {
		G = a5
		goto as
	}
	eG = int32(*(*uint16)(unsafe.Add(a, uint32(c+F)+6)))
	G = eG
as:
	if G == 0 {
		goto z
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c+G<<2&28)+uint32(_consts[10])))
	if int32(uint32(Y)>>16) != G {
		goto z
	}
	eH = *(*int32)(unsafe.Add(a, uint32(c+F)+12))
	a6 = c + eH
	a7 = Y & 65535
	a8 = a7 << 3
	h5 = int64(*(*uint8)(unsafe.Add(a, uint32(a6+a7+a8&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = h5
	jz = *(*float64)(unsafe.Add(a, uint32(a6+a8+Y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = jz
at:
	cf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cf
	Fn10157(m, b+4672, b+512, 262944, 3564816)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = ci
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ib = *(*int64)(unsafe.Add(a, uint32(l2)))
	ic = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = id
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ib
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ia
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ch
	Fn9876(m, b+4672, b+496, b+480, b+464, b+448)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
g:
	cj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = cj
	ck = 4625196817309499392
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = ck
	ie = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ig
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cj
	Fn9906(m, b+2064, b+432, b+416)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	if 1 < uint64(cl+-1) {
		goto au
	}
	c3 = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	c4 = float64(0)
	if base.F64_gt(c3, c4)|base.F64_lt(c3, c4) != 1 {
		goto p
	}
f:
	iG = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(l0))) = iH
q:
	m.G0 = b + 4688
	return
a:
	return
V:
	h = base.I32_trunc_sat_f64_u(i8)
	goto W
s:
	e5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = e6
	Fn9162(m, b+4672, b+1936, 267976, 3560856)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	goto Y
k:
	bk = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = bk
	bl = 4630122629401935872
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = bl
	fb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = fc
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = bk
	Fn9906(m, b+2384, b+1872, b+1856)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	if 1 < uint64(bm+-1) {
		goto av
	}
	cB = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	cC = float64(0)
	if base.F64_gt(cB, cC)|base.F64_lt(cB, cC) != 1 {
		goto h
	}
aw:
	aj = 0
	ja = *(*float64)(unsafe.Add(a, uint32(l2)))
	ff = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ff == 7 {
		goto ax
	}
	j = aj
ay:
	if j == 0 {
		k = aj
		goto az
	}
	dh = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = dh
az:
	if k == 0 {
		goto A
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[11])))
	if int32(uint32(J)>>16) != k {
		goto A
	}
	di = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	ak = c + di
	al = J & 65535
	am = al << 3
	fg = int64(*(*uint8)(unsafe.Add(a, uint32(ak+al+am&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = fg
	jb = *(*float64)(unsafe.Add(a, uint32(ak+am+J&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = jb
aA:
	bn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = bn
	fj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = fj
	if base.I32_wrap_i64(bn) == 0 {
		goto aB
	}
	bo = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = bo
	fk = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = fl
	bp = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = bo
	Fn9166(m, b+2576, b+1808, 263568, b+1792, 3561000, 1)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	fm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = fn
	Fn9907(m, b+4672, b+1776)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	fo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = fp
	an = 0
	jc = *(*float64)(unsafe.Add(a, uint32(l2)))
	fq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fq == 7 {
		goto aC
	}
	l = an
aD:
	if l == 0 {
		n = an
		goto aE
	}
	dm = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = dm
aE:
	if n == 0 {
		goto B
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[12])))
	if int32(uint32(K)>>16) != n {
		goto B
	}
	dn = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	ao = c + dn
	ap = K & 65535
	aq = ap << 3
	fr = int64(*(*uint8)(unsafe.Add(a, uint32(ao+ap+aq&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = fr
	jd = *(*float64)(unsafe.Add(a, uint32(ao+aq+K&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = jd
aF:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = bq
	fu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = fx
	Fn9870(m, b+2560, b+1744, b+1728, b+1712)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	dq = *(*int32)(unsafe.Add(a, uint32(b)+2568))
	if dq == 0 {
		goto aG
	}
	fy = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = fB
	Fn9166(m, b+2592, b+1696, 133880, b+1680, 3561144, 1)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	fC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = fD
	ar = 0
	je = *(*float64)(unsafe.Add(a, uint32(l2)))
	fE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fE == 7 {
		goto aH
	}
	o = ar
aI:
	if o == 0 {
		p = ar
		goto aJ
	}
	ds = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = ds
aJ:
	if p == 0 {
		goto C
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[13])))
	if int32(uint32(L)>>16) != p {
		goto C
	}
	dt = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	as = c + dt
	at = L & 65535
	au = at << 3
	fF = int64(*(*uint8)(unsafe.Add(a, uint32(as+at+au&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = fF
	jf = *(*float64)(unsafe.Add(a, uint32(as+au+L&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = jf
aK:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = bt
	bu = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = bu
	bv = 4681788680791130112
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = bs
	fI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = fL
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = fJ
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = fI
	Fn9876(m, l0, b+1648, b+1632, b+1616, b+1600)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	goto q
Z:
	if bj == 0 {
		goto k
	}
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = fa
	de = Fn10003(m, b+1888)
	a = m.M
	if de != 0 {
		goto h
	}
	goto k
av:
	if bm == 0 {
		goto h
	}
	fd = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = fe
	dg = Fn10003(m, b+1840)
	a = m.M
	if dg == 0 {
		goto h
	}
	goto aw
ax:
	j = base.I32_trunc_sat_f64_u(ja)
	goto ay
A:
	fh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = fi
	Fn9162(m, b+4672, b+1824, 245536, 3560928)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	goto aA
aG:
	Fn10017(m, 42, 96824)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	Fn10017(m, 42, 96824)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	l = base.I32_trunc_sat_f64_u(jc)
	goto aD
B:
	fs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = ft
	Fn9162(m, b+4672, b+1760, 269176, 3561072)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	goto aF
aH:
	o = base.I32_trunc_sat_f64_u(je)
	goto aI
C:
	fG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = fH
	Fn9162(m, b+4672, b+1664, 245008, 3561216)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	goto aK
t:
	av = 0
	jg = *(*float64)(unsafe.Add(a, uint32(l2)))
	fQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fQ == 7 {
		goto aL
	}
	q = av
aM:
	if q == 0 {
		r = av
		goto aN
	}
	dB = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = dB
aN:
	if r == 0 {
		goto D
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[14])))
	if int32(uint32(N)>>16) != r {
		goto D
	}
	dC = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	aw = c + dC
	ax = N & 65535
	ay = ax << 3
	fR = int64(*(*uint8)(unsafe.Add(a, uint32(aw+ax+ay&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = fR
	jh = *(*float64)(unsafe.Add(a, uint32(aw+ay+N&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = jh
aO:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = bz
	fU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = fV
	Fn9881(m, b+2288, b+1520, b+1504)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	cF = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	bB = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	if bB != 1 {
		goto aP
	}
	if base.F64_ne(cF, float64(60)) != 0 {
		goto c
	}
aQ:
	bC = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(bC+-1) {
		goto aR
	}
	cG = *(*float64)(unsafe.Add(a, uint32(l5)))
	cH = float64(0)
	if base.F64_gt(cG, cH)|base.F64_lt(cG, cH) == 1 {
		goto E
	}
F:
	f2 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = f3
	dI = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+96)) = uint8(dI)
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = 4607182418800017408
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+2616))
	if dJ == 0 {
		goto aS
	}
	bF = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = bF
	bG = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = bG
	f4 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = f5
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = bF
	Fn9166(m, b+2592, b+1440, 245624, b+1424, 3561432, 1)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	f6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = f7
	Fn9907(m, b+4672, b+1408)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	goto c
aa:
	if by == 0 {
		goto c
	}
	fO = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = fP
	dA = Fn10003(m, b+1552)
	a = m.M
	if dA == 0 {
		goto c
	}
	goto t
aL:
	q = base.I32_trunc_sat_f64_u(jg)
	goto aM
D:
	fS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = fT
	Fn9162(m, b+4672, b+1536, 264792, 3561288)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	goto aO
aP:
	if base.I32_wrap_i64(bB) != 1 {
		goto c
	}
	if base.I32_trunc_sat_f64_u(cF) != 60 {
		goto c
	}
	goto aQ
E:
	if Z&4294967295 == 0 {
		goto aT
	}
	bD = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = bD
	bE = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = bE
	fY = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = fZ
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = bD
	Fn9166(m, b+2608, b+1472, 211112, b+1456, 3561360, 1)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	f0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = f1
	goto q
aR:
	if bC == 0 {
		goto F
	}
	fW = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = fX
	dF = Fn10003(m, b+1488)
	a = m.M
	if dF == 0 {
		goto F
	}
	goto E
aT:
	Fn10017(m, 42, 96824)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	Fn10017(m, 42, 96824)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = 37
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = base.F64_convert_i32_u(bb)
	bc = c + bb
	cw = int64(*(*uint8)(unsafe.Add(a, uint32(bc)+16)))
	jB = *(*float64)(unsafe.Add(a, uint32(bc)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = jB
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cw
	iK = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = iK
	Fn10157(m, b+2576, b+160, 376, 3565032)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	iL = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = iM
	Fn8763(m, b+1968, b+144)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	cx = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = cx
	cy = 4688574866557763584
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cx
	iN = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = iQ
	Fn9218(m, b+2544, b+128, b+112, b+96)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	iR = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i2
	Fn9924(m, l0, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	goto q
l:
	bK = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = bK
	bL = 4632374429215621120
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = bL
	gc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = gd
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = bK
	Fn9906(m, b+2208, b+1344, b+1328)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	if 1 < uint64(bM+-1) {
		goto aU
	}
	cK = *(*float64)(unsafe.Add(a, uint32(b)+2208))
	cL = float64(0)
	if base.F64_gt(cK, cL)|base.F64_lt(cK, cL) == 1 {
		goto m
	}
	goto e
ab:
	if bJ == 0 {
		goto l
	}
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = gb
	dO = Fn10003(m, b+1360)
	a = m.M
	if dO != 0 {
		goto m
	}
	goto l
aU:
	if bM == 0 {
		goto e
	}
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = gf
	dQ = Fn10003(m, b+1312)
	a = m.M
	if dQ == 0 {
		goto e
	}
	goto m
ac:
	s = base.I32_trunc_sat_f64_u(ji)
	goto ad
u:
	gk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = gl
	Fn9162(m, b+4672, b+1296, 268336, 3563592)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	goto af
G:
	iI = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = iJ
	Fn10157(m, b+4672, b+992, 268376, 3564024)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cu
	Fn10015(m, b+976)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	ad = *(*float64)(unsafe.Add(a, uint32(d)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = base.I64_extend_i32_u(Q) & 255
	if 1 < uint32((Q+-1)&255) {
		goto aV
	}
	cO = float64(0)
	if base.F64_gt(ad, cO)|base.F64_lt(ad, cO) == 1 {
		goto H
	}
	goto b
ag:
	if bQ == 0 {
		goto b
	}
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = gv
	d0 = Fn10003(m, b+1216)
	a = m.M
	if d0 == 0 {
		goto b
	}
	goto v
H:
	gy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = gz
	aD = 0
	jk = *(*float64)(unsafe.Add(a, uint32(l2)))
	gA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gA == 7 {
		goto aW
	}
	u = aD
aX:
	if u == 0 {
		v = aD
		goto aY
	}
	d2 = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = d2
aY:
	if v == 0 {
		goto I
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[15])))
	if int32(uint32(R)>>16) != v {
		goto I
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	aE = c + d3
	aF = R & 65535
	aG = aF << 3
	gB = int64(*(*uint8)(unsafe.Add(a, uint32(aE+aF+aG&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = gB
	jl = *(*float64)(unsafe.Add(a, uint32(aE+aG+R&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = jl
aZ:
	bR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = bR
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = gF
	Fn10157(m, b+2512, b+1168, 268376, 3563808)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = gJ
	aH = 0
	jm = *(*float64)(unsafe.Add(a, uint32(l2)))
	gK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gK == 7 {
		goto a0
	}
	w = aH
a1:
	if w == 0 {
		x = aH
		goto a2
	}
	d6 = int32(*(*uint16)(unsafe.Add(a, uint32(c+w)+6)))
	x = d6
a2:
	if x == 0 {
		goto J
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+x<<2&28)+uint32(_consts[16])))
	if int32(uint32(S)>>16) != x {
		goto J
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(c+w)+12))
	aI = c + d7
	aJ = S & 65535
	aK = aJ << 3
	gL = int64(*(*uint8)(unsafe.Add(a, uint32(aI+aJ+aK&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = gL
	jn = *(*float64)(unsafe.Add(a, uint32(aI+aK+S&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = jn
a3:
	gO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = gR
	Fn10157(m, b+2448, b+1136, 45288, 3563952)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	gV = *(*int64)(unsafe.Add(a, uint32(l2)))
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = gX
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = gV
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = gU
	Fn9870(m, b+2432, b+1120, b+1104, b+1088)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	g1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = g5
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = g1
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = g0
	Fn9876(m, b+2176, b+1072, b+1056, b+1040, b+1024)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	if 1 < uint64(bT+-1) {
		goto a4
	}
	cP = *(*float64)(unsafe.Add(a, uint32(b)+2176))
	cQ = float64(0)
	if base.F64_gt(cP, cQ)|base.F64_lt(cP, cQ) != 1 {
		goto b
	}
	goto G
aV:
	if Q&255 == 0 {
		goto b
	}
	gw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = gx
	d1 = Fn10003(m, b+1200)
	a = m.M
	if d1 == 0 {
		goto b
	}
	goto H
aW:
	u = base.I32_trunc_sat_f64_u(jk)
	goto aX
I:
	gC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = gD
	Fn9162(m, b+4672, b+1184, 308912, 3563736)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	goto aZ
a0:
	w = base.I32_trunc_sat_f64_u(jm)
	goto a1
J:
	gM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = gN
	Fn9162(m, b+4672, b+1152, 262328, 3563880)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	goto a3
a4:
	if bT == 0 {
		goto b
	}
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = g7
	ec = Fn10003(m, b+1008)
	a = m.M
	if ec != 0 {
		goto G
	}
	goto b
a5:
	Fn10017(m, 42, 96824)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	Fn10017(m, 42, 96824)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	hc = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = hd
	Fn10157(m, b+4672, b+928, 268376, 3564168)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = aa
	he = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = he
	if 1 < uint64(aa+-1) {
		goto a7
	}
	cT = *(*float64)(unsafe.Add(a, uint32(b)+2608))
	cU = float64(0)
	if base.F64_gt(cT, cU)|base.F64_lt(cT, cU) == 1 {
		goto K
	}
	goto d
ah:
	if H == 0 {
		goto d
	}
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = hb
	ee = Fn10003(m, b+944)
	a = m.M
	if ee == 0 {
		goto d
	}
	goto w
K:
	hh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = hk
	Fn10157(m, b+4672, b+896, 268424, 3564240)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	hl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = hm
	ei = *(*int32)(unsafe.Add(a, uint32(b)+2616))
	if ei == 0 {
		goto a6
	}
	aL = 0
	jo = *(*float64)(unsafe.Add(a, uint32(l2)))
	hn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hn == 7 {
		goto a8
	}
	g = aL
a9:
	if g == 0 {
		y = aL
		goto ba
	}
	ej = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	y = ej
ba:
	if y == 0 {
		goto L
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+y<<2&28)+uint32(_consts[17])))
	if int32(uint32(T)>>16) != y {
		goto L
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	ek = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	aM = c + ek
	aN = T & 65535
	aO = 3
	aP = aN << (uint(aO) % 32)
	jp = *(*float64)(unsafe.Add(a, uint32(b)+2592))
	*(*float64)(unsafe.Add(a, uint32(aM+aP+T&65528)+8)) = jp
	*(*uint8)(unsafe.Add(a, uint32(aM+aN+aP&524224))) = uint8(bV)
	if uint32(base.I32_wrap_i64(bV)) < uint32(aO) {
		goto M
	}
	Fn10056(m, g)
	a = m.M
M:
	hs = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = ht
	goto d
a7:
	if aa == 0 {
		goto d
	}
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = hg
	eg = Fn10003(m, b+912)
	a = m.M
	if eg == 0 {
		goto d
	}
	goto K
a8:
	g = base.I32_trunc_sat_f64_u(jo)
	goto a9
L:
	ho = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = hr
	Fn9166(m, b+4672, b+880, 245536, b+864, 3564312, 1)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	goto M
x:
	hw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = hx
	aQ = 0
	jq = *(*float64)(unsafe.Add(a, uint32(l2)))
	hy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hy == 7 {
		goto bb
	}
	z = aQ
bc:
	if z == 0 {
		A = aQ
		goto bd
	}
	en = int32(*(*uint16)(unsafe.Add(a, uint32(c+z)+6)))
	A = en
bd:
	if A == 0 {
		goto N
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+A<<2&28)+uint32(_consts[18])))
	if int32(uint32(V)>>16) != A {
		goto N
	}
	eo = *(*int32)(unsafe.Add(a, uint32(c+z)+12))
	aR = c + eo
	aS = V & 65535
	aT = aS << 3
	hz = int64(*(*uint8)(unsafe.Add(a, uint32(aR+aS+aT&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = hz
	jr = *(*float64)(unsafe.Add(a, uint32(aR+aT+V&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = jr
be:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = ab
	bW = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = bW
	bX = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = bX
	bY = int64(*(*uint8)(unsafe.Add(a, uint32(d)+112)))
	js = *(*float64)(unsafe.Add(a, uint32(d)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = js
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ab
	hC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = hE
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bX
	Fn9876(m, b+4672, b+816, b+800, b+784, b+768)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	goto n
ai:
	if U&255 == 0 {
		goto n
	}
	hu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = hv
	em = Fn10003(m, b+848)
	a = m.M
	if em == 0 {
		goto n
	}
	goto x
bb:
	z = base.I32_trunc_sat_f64_u(jq)
	goto bc
N:
	hA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = hB
	Fn9162(m, b+4672, b+832, 227976, 3564384)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	goto be
aj:
	if bZ == 0 {
		goto e
	}
	hF = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = hG
	er = Fn10003(m, b+752)
	a = m.M
	if er == 0 {
		goto e
	}
	goto ak
o:
	b5 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = b5
	b6 = 4625759767262920704
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = b6
	hN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = hO
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = b5
	Fn9906(m, b+2112, b+656, b+640)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	if 1 < uint64(b7+-1) {
		goto bf
	}
	c0 = *(*float64)(unsafe.Add(a, uint32(b)+2112))
	c1 = float64(0)
	if base.F64_gt(c0, c1)|base.F64_lt(c0, c1) == 1 {
		goto O
	}
	goto g
al:
	if b4 == 0 {
		goto o
	}
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = hM
	ev = Fn10003(m, b+672)
	a = m.M
	if ev != 0 {
		goto i
	}
	goto o
O:
	aU = 0
	jt = *(*float64)(unsafe.Add(a, uint32(l2)))
	hR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hR == 7 {
		goto bg
	}
	B = aU
bh:
	if B == 0 {
		C = aU
		goto bi
	}
	ey = int32(*(*uint16)(unsafe.Add(a, uint32(c+B)+6)))
	C = ey
bi:
	if C == 0 {
		goto P
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+C<<2&28)+uint32(_consts[19])))
	if int32(uint32(W)>>16) != C {
		goto P
	}
	ez = *(*int32)(unsafe.Add(a, uint32(c+B)+12))
	aV = c + ez
	aW = W & 65535
	aX = aW << 3
	hS = int64(*(*uint8)(unsafe.Add(a, uint32(aV+aW+aX&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = hS
	ju = *(*float64)(unsafe.Add(a, uint32(aV+aX+W&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = ju
bj:
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = b8
	hV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = hW
	Fn9881(m, b+2080, b+592, b+576)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	c2 = *(*float64)(unsafe.Add(a, uint32(b)+2080))
	ca = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	if ca != 1 {
		goto bk
	}
	if base.F64_ne(c2, float64(40)) != 0 {
		goto i
	}
	goto g
bf:
	if b7 == 0 {
		goto g
	}
	hP = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = hQ
	ex = Fn10003(m, b+624)
	a = m.M
	if ex == 0 {
		goto g
	}
	goto O
bg:
	B = base.I32_trunc_sat_f64_u(jt)
	goto bh
P:
	hT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = hU
	Fn9162(m, b+4672, b+608, 264792, 3564528)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	goto bj
bk:
	if base.I32_wrap_i64(ca) != 1 {
		goto i
	}
	if base.I32_trunc_sat_f64_u(c2) == 40 {
		goto g
	}
	goto i
am:
	D = base.I32_trunc_sat_f64_u(jv)
	goto an
y:
	h1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = h2
	Fn9162(m, b+4672, b+560, 245448, 3564600)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	goto ap
aq:
	F = base.I32_trunc_sat_f64_u(jy)
	goto ar
z:
	h6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = h7
	Fn9162(m, b+4672, b+528, 245536, 3564744)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	goto at
p:
	cm = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = cm
	cn = 4625759767262920704
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = cn
	ij = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ik
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cm
	Fn9906(m, b+2032, b+384, b+368)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	if 1 < uint64(co+-1) {
		goto bl
	}
	c5 = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	c6 = float64(0)
	if base.F64_gt(c5, c6)|base.F64_lt(c5, c6) != 1 {
		goto j
	}
	goto f
au:
	if cl == 0 {
		goto p
	}
	ih = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ii
	eM = Fn10003(m, b+400)
	a = m.M
	if eM != 0 {
		goto f
	}
	goto p
j:
	in = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = io
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = 37
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = base.F64_convert_i32_u(a9)
	ba = c + a9
	cp = int64(*(*uint8)(unsafe.Add(a, uint32(ba)+16)))
	jA = *(*float64)(unsafe.Add(a, uint32(ba)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = jA
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cp
	ip = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ip
	Fn10157(m, b+4672, b+336, 376, 3564888)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cq
	Fn8763(m, b+2000, b+320)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	cs = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = cs
	ct = 4687678764581126144
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cs
	iq = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = is
	it = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = it
	Fn9218(m, b+2496, b+304, b+288, b+272)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	iu = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = iB
	Fn9876(m, b+2480, b+256, b+240, b+224, b+208)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	eT = *(*int32)(unsafe.Add(a, uint32(b)+2600))
	if eT == 0 {
		goto a5
	}
	iC = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = iF
	Fn9166(m, b+4672, b+192, 133880, b+176, 3564960, 1)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	goto f
bl:
	if co == 0 {
		goto j
	}
	il = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = im
	eO = Fn10003(m, b+352)
	a = m.M
	if eO != 0 {
		goto f
	}
	goto j
	goto j
}
func Fn2548(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var cv, b, cw, cx, e, j, d, cy, cz, cA, cB, cC, cD, cE, T, U int32
	var V, cF, cG, cH, cI, cJ, cK, cL, cM, cN, W, cO, cP, cQ, cR, cS int32
	var X, Y, cT, cU, Z, aa, cV, cW, cX, ab, ac, cY, cZ, c0, G, c1 int32
	var c2, c3, ad, ae, c4, c5, c6, c7, c8, c9, af, da, db, dc, ag, dd int32
	var de, k, df, H, dg, I, dh, di, dj, dk, J, dl, dm, dn, ah, ai int32
	var do, dp, aj, ak, l, dq, dr, al, ds, dt, du, dv, am, an, dw, dx int32
	var dy, dz, ao, ap, dA, dB, dC, aq, ar, dD, dE, dF, as, at, dG, dH int32
	var au, av, dI, dJ, dK, aw, ax, dL, dM, ay, az, dN, dO, dP, dQ, dR int32
	var dS, aA, dT, dU, dV, aB, f, dW, aC, dX, dY, dZ, d0, d1, d2, n int32
	var o, aD, d3, d4, d5, d6, d7, d8, d9, ea int32
	var c, aE, aF, eb, ec, ed, ee, ef, eg, aG, eh, ei, ej, ek, el, aH int64
	var p, em, en, eo, aI, ep, eq, er, es, aJ, et, aK, h, aL, aM, aN int64
	var aO, eu, ev, ew, ex, aP, aQ, ey, ez, eA, eB, K, eC, eD, eE, L int64
	var eF, aR, i, aS, aT, aU, aV, eG, eH, eI, eJ, N, eK, eL, eM, eN int64
	var eO, aW, aX, q, eP, eQ, eR, aY, eS, eT, aZ, r, eU, eV, eW, a0 int64
	var eX, eY, eZ, e0, a1, s, e1, e2, e3, a2, e4, e5, e6, e7, e8, e9 int64
	var fa, fb, a3, fc, fd, fe, t, a4, ff, fg, fh, a5, a6, fi, fj, a7 int64
	var fk, fl, a8, a9, O, P, fm, fn, fo, fp, fq, fr, ba, bb, bc, bd int64
	var fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, be, fG int64
	var fH, fI, fJ, Q, fK, fL, fM, fN, fO, bf, fP, fQ, fR, fS, bg, bh int64
	var fT, fU, fV, bi, fW, fX, R, fY, bj, bk, fZ, f0, f1, f2, f3, f4 int64
	var f5, f6, f7, f8, bl, f9, ga, bm, bn, gb, gc, bo, u, gd, ge, gf int64
	var gg, gh, bp, gi, gj, gk, gl, gm, gn, gp, bq, gq, gr, gs, gt, v int64
	var gu, gv, gw, gx, gy, br, gz, gA, bs, w, gB, gC, gD, bt, gE, gF int64
	var gG, gH, bu, x, gI, gJ, gK, bv, gL, gM, gN, gO, bw, y, gP, gQ int64
	var gR, bx, gS, gT, gU, gV, by, z, gW, gX, gY, bz, gZ, g0, bA, A int64
	var g1, g2, g3, bB, g4, g5, bC, bD, B, bE, g6, bF, bG, C, g7, g8 int64
	var g9, bH, ha, hb, bI, D, hc, hd, he, bJ, hf, hg, hh, hi, hj, hk int64
	var hl, hm, hn, ho, S, hp, hq, hr, hs, ht, hu, hv, bK, bL, E, hw int64
	var hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI, bM, hJ, hK, hL int64
	var bN, bO, hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV, bP, hW, hX, hY int64
	var hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9, ia, ib, ic, id, ie int64
	var ig, ih, ii, ij, bQ, ik, il, bR int64
	var im, in, io, ip, bS, bT, iq, ir, is, bU, bV, it, bW, bX, iu, bY float64
	var bZ, iv, b0, b1, iw, b2, b3, ix, b4, b5, b6, b7, iy, b8, b9, iz float64
	var ca, iA, F, iB, iC, iD, cb, cc, iE, iF, cd, ce, iG, cf, cg, iH float64
	var ch, ci, iI, cj, ck, iJ, cl, cm, iK, cn, co, iL, iM, cp, iN, cq float64
	var cr, iO, cs, ct, g, iP, iQ, cu, iR, iS, iT float64
	cv = m.G0
	b = cv - 5184
	m.G0 = b
	if 33030144 <= uint32(b+3120) {
		goto u
	}
	cw = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(cw-(b+3120)) < 131073 {
		goto u
	}
	Fn8678(m, b+3120)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
u:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	j = Fn10114(m, l1, 1)
	a = m.M
	d = e + j
	im = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = im
	aE = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(aE)
	if uint32(base.I32_wrap_i64(aE)) < 3 {
		goto R
	}
	Fn10056(m, j)
	a = m.M
R:
	aF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = aF
	eb = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = ec
	Fn10157(m, b+3088, b+2144, 316800, 3661440)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	ed = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = ee
	Fn10157(m, b+3072, b+2128, 310128, 3661512)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	cA = *(*int32)(unsafe.Add(a, uint32(b)+3080))
	if cA != 72 {
		goto S
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = 1
	in = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	cB = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(in))))
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = base.F64_convert_i32_u(cB)
T:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = 0
	aG = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = aG
	eh = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	if eh != aG {
		goto U
	}
	io = *(*float64)(unsafe.Add(a, uint32(b)+3056))
	T = base.F64_gt(io, float64(0))
V:
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = 37
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = base.F64_convert_i32_u(U)
	V = e + U
	aH = int64(*(*uint8)(unsafe.Add(a, uint32(V)+64)))
	ip = *(*float64)(unsafe.Add(a, uint32(V)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = ip
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = p
	em = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = em
	en = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = eo
	Fn9870(m, b+2848, b+2064, b+2048, b+2032)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	if 1 < uint64(aI+-1) {
		goto W
	}
	bS = *(*float64)(unsafe.Add(a, uint32(b)+2848))
	bT = float64(0)
	if base.F64_gt(bS, bT)|base.F64_lt(bS, bT) == 1 {
		goto v
	}
w:
	if T != 0 {
		goto j
	}
	eI = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = eJ
	Fn10157(m, b+5168, b+1760, 221392, 3661800)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = N
	eK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = eK
	if 1 < uint64(N+-1) {
		goto X
	}
	bU = *(*float64)(unsafe.Add(a, uint32(b)+3056))
	bV = float64(0)
	if base.F64_gt(bU, bV)|base.F64_lt(bU, bV) == 1 {
		goto j
	}
x:
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = 37
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = base.F64_convert_i32_u(X)
	Y = e + X
	aX = int64(*(*uint8)(unsafe.Add(a, uint32(Y)+80)))
	it = *(*float64)(unsafe.Add(a, uint32(Y)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = it
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = q
	eP = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = eR
	Fn9870(m, b+2736, b+1728, b+1712, b+1696)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	if 1 < uint64(aY+-1) {
		goto Y
	}
	bW = *(*float64)(unsafe.Add(a, uint32(b)+2736))
	bX = float64(0)
	if base.F64_gt(bW, bX)|base.F64_lt(bW, bX) != 1 {
		goto k
	}
l:
	eZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = e0
	Fn10157(m, b+3024, b+1600, 368, 3661872)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	G = b + 3024
Z:
	e8 = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = fb
	Fn10157(m, b+5168, b+1504, 221368, 3662160)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = a3
	fc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = fc
	if base.I32_wrap_i64(a3) != 2 {
		goto aa
	}
	iw = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	if base.I32_trunc_sat_f64_u(iw) == 0 {
		goto e
	}
aa:
	fd = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = fe
	Fn10157(m, b+5168, b+1488, 221368, 3662232)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = t
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = t
	if 1 < uint64(t+-1) {
		goto ab
	}
	b2 = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	b3 = float64(0)
	if base.F64_gt(b2, b3)|base.F64_lt(b2, b3) == 1 {
		goto y
	}
z:
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = 37
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = base.F64_convert_i32_u(ad)
	ae = e + ad
	a5 = int64(*(*uint8)(unsafe.Add(a, uint32(ae)+128)))
	ix = *(*float64)(unsafe.Add(a, uint32(ae)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = ix
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = a5
	a6 = a5
ac:
	if base.I32_wrap_i64(a6) != 9 {
		goto ad
	}
	fi = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = fj
	Fn8778(m, b+2560, b+1392)
	a = m.M
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	if 1 < uint64(a7+-1) {
		goto ae
	}
	b4 = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	b5 = float64(0)
	if base.F64_gt(b4, b5)|base.F64_lt(b4, b5) == 1 {
		goto A
	}
B:
	fy = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = fB
	Fn8800(m, b+5168, b+1296, b+1280)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	fC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = fD
af:
	fE = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = fF
ag:
	be = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	if 1 < uint64(be+-1) {
		goto ah
	}
	af = 1
	b6 = *(*float64)(unsafe.Add(a, uint32(b)+3040))
	b7 = float64(0)
	if base.F64_gt(b6, b7)|base.F64_lt(b6, b7) != af {
		goto e
	}
	k = af
f:
	bh = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	iz = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = iz
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bh
	fT = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = fT
	Fn9880(m, b+5168, b+1184)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	fU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = fV
	ca = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = ca
	H = *(*int32)(unsafe.Add(a, uint32(b)+3080))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(H)
	if uint32(H) < 3 {
		I = H
		F = ca
		goto ai
	}
	Fn10056(m, j)
	a = m.M
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	iA = *(*float64)(unsafe.Add(a, uint32(d)+8))
	I = dg
	F = iA
ai:
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = F
	bi = base.I64_extend_i32_u(I) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = bi
	if I&255 != 72 {
		goto aj
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = 1
	dh = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(F))))
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = base.F64_convert_i32_u(dh)
	J = b + 3056
C:
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = 1
	iB = *(*float64)(unsafe.Add(a, uint32(J)))
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = base.F64_add(iB, float64(-1))
ak:
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = f8
	Fn9878(m, b+2960, b+1104, b+1088)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	if bl == 0 {
		goto D
	}
	if bl != 7 {
		goto al
	}
	iC = *(*float64)(unsafe.Add(a, uint32(b)+2960))
	if base.I32_trunc_sat_f64_u(iC) == 0 {
		goto D
	}
al:
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ga
	Fn10157(m, b+5168, b+1072, 214592, 3662448)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = bm
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = gc
	Fn10157(m, b+3008, b+1056, 130592, 3662520)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = 37
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = base.F64_convert_i32_u(ah)
	ai = e + ah
	bo = int64(*(*uint8)(unsafe.Add(a, uint32(ai)+112)))
	iD = *(*float64)(unsafe.Add(a, uint32(ai)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = iD
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = u
	gd = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = ge
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = bo
	gf = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = gf
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = u
	gg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = gh
	Fn9870(m, b+2512, b+1040, b+1024, b+1008)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	if 1 < uint64(bp+-1) {
		goto am
	}
	cb = *(*float64)(unsafe.Add(a, uint32(b)+2512))
	cc = float64(0)
	if base.F64_gt(cb, cc)|base.F64_lt(cb, cc) != 1 {
		goto m
	}
n:
	g = float64(2856)
c:
	if k == 0 {
		goto an
	}
	hh = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = hi
	Fn10157(m, b+5168, b+304, 316816, 3662592)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	hj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = hk
ao:
	S = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = S
	hp = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = hp
	if S == 0 {
		goto E
	}
	if S != 7 {
		goto ap
	}
	iP = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	if base.I32_trunc_sat_f64_u(iP) == 0 {
		goto E
	}
ap:
	hq = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = hr
	Fn10157(m, b+5168, b+288, 310128, 3662736)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	hs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = hv
	Fn10157(m, b+5168, b+272, 316712, 3662808)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = bK
	E = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = E
	hw = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = hw
	if E == 0 {
		goto F
	}
	iQ = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	aA = base.I32_trunc_sat_f64_u(iQ)
	if E != 7 {
		goto aq
	}
	if aA == 0 {
		goto F
	}
aq:
	hx = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = hy
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = 195
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = g
	dT = *(*int32)(unsafe.Add(a, _consts[7]))
	dU = Fn10113(m, dT+2526, j)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = 6
	cu = base.F64_convert_i32_u(dU)
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = cu
	hz = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = hC
	Fn9886(m, b+5168, b+256, b+240)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	hD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = hE
	aB = 4
	Fn9120(m, b+5168, aB)
	a = m.M
	hF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = hG
	iR = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	f = e + base.I32_trunc_sat_f64_u(iR)
	iS = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = iS
	hH = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = g
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(hH)
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = cu
	dW = 1731
	*(*uint16)(unsafe.Add(a, uint32(f)+17)) = uint16(dW)
	iT = *(*float64)(unsafe.Add(a, uint32(b)+3024))
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = iT
	hI = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(hI)
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(aB)
	aC = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[22])))
	if aC != 0 {
		goto ar
	}
	dX = Fn10115(m, 317104)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = base.F64_convert_i32_u(dX)
	bM = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bM
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = hL
	Fn9394(m, b+5168, b+224, 2227776, b+208)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
as:
	if base.I32_wrap_i64(E) != 72 {
		goto at
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(e+aA)+12))
	if dZ == 0 {
		goto au
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bN
	Fn10157(m, b+2896, b+128, 111680, 3663168)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	hM = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = hR
	Fn9870(m, b+5168, b+112, b+96, b+80)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	hS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = hT
av:
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = h2
aw:
	id = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b))) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ih
	Fn9887(m, b+5168, b+16, b)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if d7 == 0 {
		goto ax
	}
	ii = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ij
b:
	m.G0 = b + 5184
	return
a:
	return
S:
	ef = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = eg
	Fn9872(m, b+3056, b+2112)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	goto T
U:
	ei = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = el
	cD = Fn10149(m, b+2096, b+2080)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	T = base.B2i32(cD == 1)
	goto V
o:
	ea = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ea == 0 {
		goto ay
	}
	ik = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = il
	goto b
v:
	er = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = er
	es = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = es
	Fn10157(m, b+5168, b+2000, 221392, 3661584)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = aJ
	et = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = et
	if base.I32_wrap_i64(aJ) != 2 {
		goto G
	}
	iq = *(*float64)(unsafe.Add(a, uint32(b)+3056))
	if base.I32_trunc_sat_f64_u(iq) != 0 {
		goto G
	}
	aK = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = aK
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = h
	aL = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = aL
	aM = 4689187706851295232
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = aM
	aN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = h
	aO = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = h
	Fn9118(m, b+2816, b+1840, b+1824, b+1808, b+1792)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	eu = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = ev
	Fn10015(m, b+1776)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	if aI == 0 {
		goto w
	}
	ep = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = eq
	cG = Fn10003(m, b+2016)
	a = m.M
	if cG == 0 {
		goto w
	}
	goto v
G:
	ew = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = ex
	Fn10157(m, b+5168, b+1984, 368, 3661656)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = aP
	Fn10157(m, b+3040, b+1968, 368, 3661728)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	ey = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = eB
	Fn10157(m, b+5168, b+1952, 221368, 3662016)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = K
	eC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = eC
	if K == 0 {
		goto az
	}
	if K != 7 {
		goto p
	}
	ir = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	if base.I32_trunc_sat_f64_u(ir) != 0 {
		goto p
	}
az:
	eD = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = eE
	Fn10157(m, b+5168, b+1936, 221344, 3662088)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = L
	eF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = eF
	W = 0
	if L == 0 {
		k = W
		goto f
	}
	if L != 7 {
		goto p
	}
	is = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	if base.I32_trunc_sat_f64_u(is) == 0 {
		k = W
		goto f
	}
p:
	aR = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = aR
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = i
	aS = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = aS
	aT = 4686865125976571904
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = aT
	aU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = i
	aV = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = i
	Fn9118(m, b+2640, b+1920, b+1904, b+1888, b+1872)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	eG = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = eH
	Fn10015(m, b+1856)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cS = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cS == 0 {
		goto aA
	}
	eN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eO
	goto b
X:
	if N == 0 {
		goto x
	}
	eL = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = eM
	cR = Fn10003(m, b+1744)
	a = m.M
	if cR == 0 {
		goto x
	}
	goto j
aA:
	aW = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aW
	*(*int64)(unsafe.Add(a, uint32(l0))) = aW
	goto b
q:
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = 37
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = base.F64_convert_i32_u(ab)
	ac = e + ab
	a1 = int64(*(*uint8)(unsafe.Add(a, uint32(ac)+112)))
	iv = *(*float64)(unsafe.Add(a, uint32(ac)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = iv
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = s
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = e3
	Fn9870(m, b+2672, b+1584, b+1568, b+1552)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	if 1 < uint64(a2+-1) {
		goto aB
	}
	b0 = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	b1 = float64(0)
	if base.F64_gt(b0, b1)|base.F64_lt(b0, b1) == 1 {
		goto H
	}
	goto o
k:
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = 37
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = base.F64_convert_i32_u(Z)
	aa = e + Z
	aZ = int64(*(*uint8)(unsafe.Add(a, uint32(aa)+96)))
	iu = *(*float64)(unsafe.Add(a, uint32(aa)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = iu
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = r
	eU = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = eW
	Fn9870(m, b+2704, b+1664, b+1648, b+1632)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	if 1 < uint64(a0+-1) {
		goto aC
	}
	bY = *(*float64)(unsafe.Add(a, uint32(b)+2704))
	bZ = float64(0)
	if base.F64_gt(bY, bZ)|base.F64_lt(bY, bZ) == 1 {
		goto l
	}
	goto q
Y:
	if aY == 0 {
		goto k
	}
	eS = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = eT
	cU = Fn10003(m, b+1680)
	a = m.M
	if cU != 0 {
		goto l
	}
	goto k
aC:
	if a0 == 0 {
		goto q
	}
	eX = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = eY
	cW = Fn10003(m, b+1616)
	a = m.M
	if cW == 0 {
		goto q
	}
	goto l
H:
	e6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = e7
	Fn10157(m, b+2992, b+1520, 3152, 3661944)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	G = b + 2992
	goto Z
aB:
	if a2 == 0 {
		goto o
	}
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = e5
	cZ = Fn10003(m, b+1536)
	a = m.M
	if cZ == 0 {
		goto o
	}
	goto H
I:
	k = 1
	goto f
e:
	fI = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = fJ
	Fn10157(m, b+5168, b+1248, 221344, 3662376)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = Q
	fK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = fK
	if Q == 0 {
		goto g
	}
	if Q != 7 {
		goto aD
	}
	iy = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	if base.I32_trunc_sat_f64_u(iy) == 0 {
		goto g
	}
aD:
	fL = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = fO
	Fn9886(m, b+2544, b+1232, b+1216)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	if 1 < uint64(bf+-1) {
		goto aE
	}
	ag = 1
	b8 = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	b9 = float64(0)
	if base.F64_gt(b8, b9)|base.F64_lt(b8, b9) == ag {
		k = ag
		goto f
	}
g:
	de = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if de == 0 {
		goto aF
	}
	fR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fS
	goto b
y:
	fh = int64(*(*uint32)(unsafe.Add(a, uint32(b)+3064)))
	a6 = fh
	goto ac
ab:
	if t == 0 {
		goto z
	}
	ff = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = fg
	c3 = Fn10003(m, b+1472)
	a = m.M
	if c3 == 0 {
		goto z
	}
	goto y
ad:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ba
	Fn10157(m, b+2912, b+1456, 97168, 6211176)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = bc
	fs = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = fv
	Fn9870(m, b+5168, b+1440, b+1424, b+1408)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	fw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = fx
	goto ag
A:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = a8
	Fn10157(m, b+5168, b+1360, 97168, 3662304)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = O
	fm = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = fp
	Fn9870(m, b+5168, b+1344, b+1328, b+1312)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	fq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = fr
	goto af
ae:
	if a7 == 0 {
		goto B
	}
	fk = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = fl
	c4 = Fn10003(m, b+1376)
	a = m.M
	if c4 == 0 {
		goto B
	}
	goto A
ah:
	if be == 0 {
		goto e
	}
	fG = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = fH
	da = Fn10003(m, b+1264)
	a = m.M
	if da != 0 {
		goto I
	}
	goto e
aE:
	if bf == 0 {
		goto g
	}
	fP = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = fQ
	dd = Fn10003(m, b+1200)
	a = m.M
	if dd != 0 {
		goto I
	}
	goto g
aF:
	bg = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bg
	*(*int64)(unsafe.Add(a, uint32(l0))) = bg
	goto b
aj:
	fW = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = fX
	Fn9872(m, b+5168, b+1168)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = R
	fY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = fY
	if base.I32_wrap_i64(R) != 4 {
		goto aG
	}
	bj = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = bj
	bk = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = bk
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = f0
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bk
	Fn9070(m, b+5168, 1, b+1136, b+1120)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = f2
	goto ak
aG:
	if R == 1 {
		J = b + 3056
		goto C
	}
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = f4
	Fn9067(m, b+5168, b+1152)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	J = b + 5168
	goto C
r:
	g = float64(132904)
	goto c
h:
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = 37
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = base.F64_convert_i32_u(ao)
	ap = e + ao
	bu = int64(*(*uint8)(unsafe.Add(a, uint32(ap)+160)))
	iH = *(*float64)(unsafe.Add(a, uint32(ap)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = iH
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = x
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = gK
	Fn9870(m, b+2400, b+784, b+768, b+752)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	if 1 < uint64(bv+-1) {
		goto aH
	}
	ch = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	ci = float64(0)
	if base.F64_gt(ch, ci)|base.F64_lt(ch, ci) == 1 {
		goto J
	}
s:
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = 37
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = base.F64_convert_i32_u(aq)
	ar = e + aq
	bw = int64(*(*uint8)(unsafe.Add(a, uint32(ar)+176)))
	iI = *(*float64)(unsafe.Add(a, uint32(ar)+168))
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = iI
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = y
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = gR
	Fn9870(m, b+2368, b+704, b+688, b+672)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	if 1 < uint64(bx+-1) {
		goto aI
	}
	cj = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	ck = float64(0)
	if base.F64_gt(cj, ck)|base.F64_lt(cj, ck) == 1 {
		goto K
	}
t:
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = 37
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = base.F64_convert_i32_u(as)
	at = e + as
	by = int64(*(*uint8)(unsafe.Add(a, uint32(at)+192)))
	iJ = *(*float64)(unsafe.Add(a, uint32(at)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = iJ
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = z
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = gY
	Fn9870(m, b+2336, b+624, b+608, b+592)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	if 1 < uint64(bz+-1) {
		goto aJ
	}
	cl = *(*float64)(unsafe.Add(a, uint32(b)+2336))
	cm = float64(0)
	if base.F64_gt(cl, cm)|base.F64_lt(cl, cm) == 1 {
		goto L
	}
i:
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = 37
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+2992)) = base.F64_convert_i32_u(aw)
	ax = e + aw
	bG = int64(*(*uint8)(unsafe.Add(a, uint32(ax)+208)))
	iN = *(*float64)(unsafe.Add(a, uint32(ax)+200))
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = iN
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = C
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = g9
	Fn9870(m, b+2240, b+448, b+432, b+416)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	if 1 < uint64(bH+-1) {
		goto aK
	}
	cq = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	cr = float64(0)
	if base.F64_gt(cq, cr)|base.F64_lt(cq, cr) == 1 {
		goto M
	}
d:
	g = float64(317000)
	goto c
D:
	Fn10017(m, 42, 96968)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = 37
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = base.F64_convert_i32_u(aj)
	ak = e + aj
	gk = int64(*(*uint8)(unsafe.Add(a, uint32(ak)+64)))
	iE = *(*float64)(unsafe.Add(a, uint32(ak)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = iE
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = gm
	Fn9120(m, b+5168, 2)
	a = m.M
	gn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = gp
	iF = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	l = e + base.I32_trunc_sat_f64_u(iF)
	dq = 195
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(dq)
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = 4681762292512063488
	dr = 1
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(dr)
	al = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[23])))
	if al != 0 {
		goto aL
	}
	ds = Fn10115(m, 316976)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = base.F64_convert_i32_u(ds)
	bq = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bq
	gq = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = gs
	Fn9394(m, b+5168, b+976, 2227632, b+960)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
aM:
	gt = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = gt
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = v
	gu = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = gu
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = v
	gv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	gw = *(*int64)(unsafe.Add(a, uint32(l4)))
	gx = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = gy
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = gw
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = gv
	Fn9876(m, b+2464, b+944, b+928, b+912, b+896)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	if 1 < uint64(br+-1) {
		goto aN
	}
	cd = *(*float64)(unsafe.Add(a, uint32(b)+2464))
	ce = float64(0)
	if base.F64_gt(cd, ce)|base.F64_lt(cd, ce) == 1 {
		goto n
	}
N:
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = 37
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = base.F64_convert_i32_u(am)
	an = e + am
	bs = int64(*(*uint8)(unsafe.Add(a, uint32(an)+144)))
	iG = *(*float64)(unsafe.Add(a, uint32(an)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = iG
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = w
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = gD
	Fn9870(m, b+2432, b+864, b+848, b+832)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	if 1 < uint64(bt+-1) {
		goto aO
	}
	cf = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	cg = float64(0)
	if base.F64_gt(cf, cg)|base.F64_lt(cf, cg) == 1 {
		goto O
	}
	goto h
am:
	if bp == 0 {
		goto m
	}
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = gj
	dp = Fn10003(m, b+992)
	a = m.M
	if dp != 0 {
		goto n
	}
	goto m
aL:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(al)
	goto aM
aN:
	if br == 0 {
		goto N
	}
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = gA
	dv = Fn10003(m, b+880)
	a = m.M
	if dv != 0 {
		goto n
	}
	goto N
O:
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = gH
	dy = Fn10129(m, b+800, 124488, 9)
	a = m.M
	if dy == 0 {
		goto h
	}
	goto r
aO:
	if bt == 0 {
		goto h
	}
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = gF
	dx = Fn10003(m, b+816)
	a = m.M
	if dx == 0 {
		goto h
	}
	goto O
J:
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = gO
	dC = Fn10129(m, b+720, 124488, 9)
	a = m.M
	if dC != 0 {
		goto r
	}
	goto s
aH:
	if bv == 0 {
		goto s
	}
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = gM
	dB = Fn10003(m, b+736)
	a = m.M
	if dB == 0 {
		goto s
	}
	goto J
K:
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = gV
	dF = Fn10129(m, b+640, 135176, 6)
	a = m.M
	if dF != 0 {
		goto r
	}
	goto t
aI:
	if bx == 0 {
		goto t
	}
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = gT
	dE = Fn10003(m, b+656)
	a = m.M
	if dE == 0 {
		goto t
	}
	goto K
L:
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = 37
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+2992)) = base.F64_convert_i32_u(au)
	av = e + au
	bA = int64(*(*uint8)(unsafe.Add(a, uint32(av)+64)))
	iK = *(*float64)(unsafe.Add(a, uint32(av)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = iK
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = A
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = g3
	Fn9870(m, b+2304, b+560, b+544, b+528)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	if 1 < uint64(bB+-1) {
		goto aP
	}
	cn = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	co = float64(0)
	if base.F64_gt(cn, co)|base.F64_lt(cn, co) == 1 {
		goto i
	}
P:
	bC = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	iL = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2992)) = iL
	bD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = bD
	B = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = B
	bE = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = B
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = g6
	Fn9874(m, b+2976, b+496, b+480, b+464)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	iM = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = iM
	bF = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(bF)
	cp = float64(220888)
	if uint32(base.I32_wrap_i64(bF)) < 3 {
		g = cp
		goto c
	}
	Fn10056(m, j)
	a = m.M
	g = cp
	goto c
aJ:
	if bz == 0 {
		goto i
	}
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = g0
	dH = Fn10003(m, b+576)
	a = m.M
	if dH == 0 {
		goto i
	}
	goto L
aP:
	if bB == 0 {
		goto P
	}
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = g5
	dJ = Fn10003(m, b+512)
	a = m.M
	if dJ != 0 {
		goto i
	}
	goto P
Q:
	g = float64(220888)
	goto c
M:
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = 37
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = base.F64_convert_i32_u(ay)
	az = e + ay
	bI = int64(*(*uint8)(unsafe.Add(a, uint32(az)+64)))
	iO = *(*float64)(unsafe.Add(a, uint32(az)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+2896)) = iO
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = D
	hc = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = he
	Fn9870(m, b+2208, b+384, b+368, b+352)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	if 1 < uint64(bJ+-1) {
		goto aQ
	}
	cs = *(*float64)(unsafe.Add(a, uint32(b)+2208))
	ct = float64(0)
	if base.F64_gt(cs, ct)|base.F64_lt(cs, ct) != 1 {
		goto d
	}
	goto Q
aK:
	if bH == 0 {
		goto d
	}
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = hb
	dM = Fn10003(m, b+400)
	a = m.M
	if dM == 0 {
		goto d
	}
	goto M
aQ:
	if bJ == 0 {
		goto d
	}
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = hg
	dO = Fn10003(m, b+336)
	a = m.M
	if dO != 0 {
		goto Q
	}
	goto d
an:
	hl = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = hm
	Fn10157(m, b+5168, b+320, 316800, 3662664)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	hn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = ho
	goto ao
F:
	Fn10017(m, 42, 97192)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn10017(m, 42, 96968)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(aC)
	goto as
at:
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h4
	Fn10157(m, b+2864, b+192, 111680, 6211248)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ia
	Fn9870(m, b+5168, b+176, b+160, b+144)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	ib = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = ic
	goto aw
au:
	d2 = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	n = Fn10049(m, d2, 72)
	a = m.M
	o = e + n
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = n + 16
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = aD
	hU = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hV
	Fn10109(m, n, aD, b+64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = base.F64_convert_i32_u(n)
	bP = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bP
	hW = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = hY
	Fn9301(m, b+5168, b+48, b+32)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = h0
	goto av
ax:
	bQ = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bQ
	*(*int64)(unsafe.Add(a, uint32(l0))) = bQ
	goto b
ay:
	bR = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bR
	*(*int64)(unsafe.Add(a, uint32(l0))) = bR
	goto b
}
func Fn5738(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var cx, a, cy, cz, cA, cB, A, d, U, cC, V, B, e, W, cD, cE int32
	var X, cF, C, cG, cH, cI, Y, cJ, cK, cL, cM, cN, cO, cP, cQ, cR int32
	var Z, D, cS, g, aa, cT, cU, ab, cV, E, cW, cX, cY, ac, cZ, c0 int32
	var c1, F, r, c2, ad, c3, c4, ae, G, c5, c6, c7, af, c8, c9, da int32
	var H, db, dc, dd, ag, I, f, ah, de, df, ai, dg, J, dh, di, dj int32
	var aj, dk, dl, dm, s, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx int32
	var dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN int32
	var dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3 int32
	var d4, d5, d6, d7, d8, d9, ea, v, w, ak, eb, ec, ed, ee, ef, t int32
	var eg, eh, ei, ej, ek, el, em, en int32
	var c, al, am, an, ao, p, ap, aq, ar, as, eo, at, au, ep, eq, er int64
	var es, h, et, eu, ev, ew, i, av, aw, ex, ey, ez, eA, eB, eC, eD int64
	var eE, eF, ax, ay, eG, eH, az, aA, eI, aB, eJ, eK, aC, aD, j, eL int64
	var eM, eN, k, aE, aF, eO, eP, eQ, eR, eS, aG, aH, eT, aI, eU, eV int64
	var eW, eX, eY, eZ, K, aJ, aK, e0, e1, aL, aM, L, aN, e2, e3, e4 int64
	var e5, e6, x, l, aO, aP, aQ, e7, e8, aR, aS, e9, fa, fb, aT, N int64
	var fc, aU, fd, fe, aV, O, P, ff, fg, fh, fi, aW, aX, aY, fj, fk int64
	var fl, fm, n, fn, fo, fp, fq, o, aZ, a0, fr, fs, ft, fu, fv, a1 int64
	var a2, fw, a3, fx, Q, R, a4, a5, fy, fz, fA, fB, a6, fC, fD, a7 int64
	var a8, a9, ba, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ int64
	var fR, fS, fT, fU, fV, bb, bc, bd, be, bf, bg, fW, fX, fY, fZ, bh int64
	var f0, f1, f2, f3, bi, f4, f5, bj, bk, bl, bm, f6, f7, f8, f9, bn int64
	var bo, bp, bq, br, bs, ga, gb, gc, gd, ge, gf, gg, gh, bt, bu, bv int64
	var bw, bx, by, gi, gj, gk, gl, q, bz, bA, bB, bC, gm, S, gn, gp int64
	var gq, gr, gs, gt, bD, bE, bF, bG, y, gu, gv, gw, gx, gy, gz, gA int64
	var gB, gC, gD, gE, gF, gG, gH, gI, gJ, bH, gK, gL, bI, bJ, bK, bL int64
	var gM, gN, gO, gP, bM, bN, bO, bP, gQ, gR, gS, gT, gU, gV, gW, gX int64
	var bQ, bR, bS, bT, gY, gZ, g0, g1, bU, g2, g3, g4, g5, bV, bW, g6 int64
	var g7, g8, g9, ha, hb, bX, bY, hc, hd, he, hf, hg, hh, hi, hj, hk int64
	var hl, bZ, b0, hm, hn, ho, hp, b1, hq, hr, hs, ht, hu, z, hv, hw int64
	var hx, hy, hz, b2, b3, hA, b4, hB, b5, b6, hC, hD, b7, hE, hF, b8 int64
	var b9, ca, cb, hG, hH, hI, hJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS int64
	var hT, hU, hV, hW, hX, cc, cd, hY, hZ, h0, h1, h2, h3 int64
	var h4, h5, ce, cf, h6, h7, h8, h9, cg, ch, ia, ib, ic, id, ie, ig float64
	var T, ci, ih, cj, ck, ii, cl, cm, cn, co, cp, cq, u, ij, cr, cs float64
	var ct, cu, ik, cv, cw float64
	cx = m.G0
	a = cx - 5024
	m.G0 = a
	if 33030144 <= uint32(a+2976) {
		goto A
	}
	cy = *(*int32)(unsafe.Add(b, _consts[3]))
	if uint32(cy-(a+2976)) < 131073 {
		goto A
	}
	Fn8678(m, a+2976)
	b = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
A:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2880)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = c
	al = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = al
	am = 4680770533023809536
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = am
	an = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = c
	Fn9121(m, a+2960, a+2056, a+2040, a+2024)
	b = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	ao = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = ao
	p = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = p
	ap = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = p
	aq = 4680774931070320640
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = p
	Fn8869(m, a+2944, a+2008, a+1992, a+1976)
	b = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	A = 0
	d = *(*int32)(unsafe.Add(b, _consts[0]))
	U = Fn10106(m, A, 2)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(d+U))) = A
	ar = 72
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = ar
	*(*float64)(unsafe.Add(b, uint32(l0))) = base.F64_convert_i32_u(U)
	as = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = as
	eo = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = eo
	at = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = at
	au = as & 4294967295
	if au == ar {
		goto Q
	}
	ep = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = ep
	eq = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = eq
	Fn9115(m, a+2912, a+1960)
	b = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	er = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = er
	es = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = es
	Fn10116(m, a+1944)
	b = m.M
Q:
	h4 = *(*float64)(unsafe.Add(b, uint32(a)+2928))
	V = base.I32_trunc_sat_f64_u(h4)
	B = d + V
	e = A
B:
	if au != 72 {
		goto R
	}
	W = *(*int32)(unsafe.Add(b, uint32(B)))
	if W <= e {
		goto e
	}
	if uint32(W) <= uint32(e) {
		goto f
	}
	cD = *(*int32)(unsafe.Add(b, uint32(B)+8))
	if uint32(cD) <= uint32(e) {
		goto f
	}
	cE = *(*int32)(unsafe.Add(b, uint32(B)+4))
	h = *(*int64)(unsafe.Add(b, uint32(d+cE+e<<3)))
	if h == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(h) {
		goto S
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = h
g:
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = b3
	hA = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = hA
	if base.I32_wrap_i64(b3) != 0 {
		goto T
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2432)) = base.F64_convert_i32_u(V)
	b4 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = b4
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = b4
	hB = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = hB
	Fn9424(m, a+2864, a+248, e)
	b = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
T:
	t = e + 1
h:
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = b5
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+2880)) = b6
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = b6
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = b5
	hC = *(*int64)(unsafe.Add(b, uint32(a)+2960))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = hC
	hD = *(*int64)(unsafe.Add(b, uint32(a)+2968))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = hD
	Fn8778(m, a+2400, a+232)
	b = m.M
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	if 1 < uint64(b7+-1) {
		goto U
	}
	cv = *(*float64)(unsafe.Add(b, uint32(a)+2400))
	cw = float64(0)
	if base.F64_gt(cv, cw)|base.F64_lt(cv, cw) == 1 {
		goto i
	}
C:
	hU = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = hU
	hV = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = hV
	Fn10157(m, a+2848, a+72, 183536, 5238744)
	b = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	hW = *(*int64)(unsafe.Add(b, uint32(a)+2848))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = hW
	hX = *(*int64)(unsafe.Add(b, uint32(a)+2856))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = hX
	Fn10157(m, a+2448, a+56, 111736, 5238816)
	b = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	cc = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = cc
	cd = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = cd
	hY = *(*int64)(unsafe.Add(b, uint32(a)+2960))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = hY
	hZ = *(*int64)(unsafe.Add(b, uint32(a)+2968))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = hZ
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = cd
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = cc
	h0 = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = h0
	h1 = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = h1
	Fn8759(m, a+2448, a+40, a+24, a+8)
	b = m.M
	en = m.ExcPending
	if en == 0 {
		h2 = *(*int64)(unsafe.Add(b, uint32(a)+2456))
		*(*int64)(unsafe.Add(b, uint32(a)+2872)) = h2
		h3 = *(*int64)(unsafe.Add(b, uint32(a)+2448))
		*(*int64)(unsafe.Add(b, uint32(a)+2864)) = h3
		e = t
		goto B
	}
a:
	return
f:
	b2 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = b2
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = b2
	goto g
e:
	ez = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	if ez != 0 {
		goto V
	}
	h6 = *(*float64)(unsafe.Add(b, uint32(a)+2912))
	if base.I32_trunc_sat_f64_u(h6) == 0 {
		goto W
	}
V:
	Fn10117(m)
	b = m.M
	eA = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = eA
	eB = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = eB
	Fn9116(m, a+2448, a+1896)
	b = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
W:
	eC = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = eC
	eD = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = eD
	Fn10157(m, a+2928, a+1880, 597000, 5238888)
	b = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	eE = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = eE
	eF = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = eF
	Fn10157(m, a+2448, a+1864, 596928, 5238960)
	b = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = ax
	Fn10157(m, a+2896, a+1848, 127048, 5239032)
	b = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	eG = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = eG
	eH = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = eH
	Fn10157(m, a+2880, a+1832, 622128, 5239104)
	b = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	az = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = aA
	eI = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = eI
	aB = aA & 4294967295
	if aB == 72 {
		goto X
	}
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = eJ
	eK = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = eK
	Fn9115(m, a+2448, a+1816)
	b = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = aC
	Fn10116(m, a+1800)
	b = m.M
X:
	cQ = 0
	cR = *(*int32)(unsafe.Add(b, _consts[7]))
	h7 = *(*float64)(unsafe.Add(b, uint32(a)+2864))
	Z = base.I32_trunc_sat_f64_u(h7)
	D = d + Z
	cS = int32(*(*uint8)(unsafe.Add(b, _consts[24])))
	g = cQ
D:
	if aB != 72 {
		goto Y
	}
	aa = *(*int32)(unsafe.Add(b, uint32(D)))
	if aa <= g {
		goto j
	}
	if uint32(aa) <= uint32(g) {
		goto k
	}
	cT = *(*int32)(unsafe.Add(b, uint32(D)+8))
	if uint32(cT) <= uint32(g) {
		goto k
	}
	cU = *(*int32)(unsafe.Add(b, uint32(D)+4))
	j = *(*int64)(unsafe.Add(b, uint32(d+cU+g<<3)))
	if j == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(j) {
		goto Z
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = j
l:
	aH = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = aH
	eT = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = eT
	if base.I32_wrap_i64(aH) != 0 {
		goto aa
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2368)) = base.F64_convert_i32_u(Z)
	aI = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = aI
	eU = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = eU
	Fn9424(m, a+2448, a+1736, g)
	b = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	eV = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = eV
	eW = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = eW
aa:
	eX = *(*int64)(unsafe.Add(b, uint32(a)+2808))
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = eX
	eY = *(*int64)(unsafe.Add(b, uint32(a)+2800))
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = eY
	F = g + 1
ab:
	eZ = *(*int64)(unsafe.Add(b, uint32(a)+2816))
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = eZ
	K = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = K
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = aJ
	r = base.I32_wrap_i64(aJ)
	if uint32(r+-80) < 12 {
		aO = K
		goto E
	}
	ib = *(*float64)(unsafe.Add(b, uint32(a)+2816))
	aK = 0
	if r == 72 {
		x = aK
		goto m
	}
	if r == 195 {
		x = aK
		goto m
	}
	e0 = *(*int64)(unsafe.Add(b, uint32(a)+2816))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = e0
	e1 = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = e1
	Fn9115(m, a+2448, a+1720)
	b = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = aL
	Fn10116(m, a+1704)
	b = m.M
	ic = *(*float64)(unsafe.Add(b, uint32(a)+2800))
	ad = base.I32_trunc_sat_f64_u(ic)
	L = *(*int64)(unsafe.Add(b, uint32(a)+2808))
	aN = L & 4294967295
	if aN != 0 {
		goto ac
	}
	if ad == 0 {
		x = L
		goto m
	}
ac:
	e2 = *(*int64)(unsafe.Add(b, uint32(a)+2800))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = e2
	e3 = *(*int64)(unsafe.Add(b, uint32(a)+2808))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = e3
	Fn8912(m, a+2448, a+1672)
	b = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	e4 = *(*int64)(unsafe.Add(b, uint32(a)+2800))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = e4
	e5 = *(*int64)(unsafe.Add(b, uint32(a)+2808))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = e5
	Fn9207(m, a+2448, a+1656)
	b = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	e6 = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	id = *(*float64)(unsafe.Add(b, uint32(a)+2448))
	H = base.B2i32(aN == 0) | base.B2i32(ad != 0)
	O = L
	T = id
	P = e6
F:
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = P
	*(*float64)(unsafe.Add(b, uint32(a)+2784)) = T
	if O != 0 {
		goto ad
	}
	if H == 0 {
		goto ae
	}
ad:
	Fn10117(m)
	b = m.M
	ff = *(*int64)(unsafe.Add(b, uint32(a)+2800))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = ff
	fg = *(*int64)(unsafe.Add(b, uint32(a)+2808))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = fg
	Fn9116(m, a+2448, a+1576)
	b = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
ae:
	fh = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = fh
	fi = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = fi
	Fn10157(m, a+2448, a+1560, 622176, 5239176)
	b = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	aW = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = aX
	ci = *(*float64)(unsafe.Add(b, uint32(a)+2448))
	*(*float64)(unsafe.Add(b, uint32(a)+2768)) = ci
	aY = aX & 4294967295
	if aY == 72 {
		goto af
	}
	fj = *(*int64)(unsafe.Add(b, uint32(a)+2776))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = fj
	fk = *(*int64)(unsafe.Add(b, uint32(a)+2768))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = fk
	Fn9115(m, a+2752, a+1544)
	b = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	fl = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = fl
	fm = *(*int64)(unsafe.Add(b, uint32(a)+2752))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = fm
	Fn10116(m, a+1528)
	b = m.M
af:
	ag = base.I32_trunc_sat_f64_u(ci)
	I = d + ag
	f = 0
G:
	if aY != 72 {
		goto ag
	}
	ah = *(*int32)(unsafe.Add(b, uint32(I)))
	if ah <= f {
		goto n
	}
	if uint32(ah) <= uint32(f) {
		goto o
	}
	de = *(*int32)(unsafe.Add(b, uint32(I)+8))
	if uint32(de) <= uint32(f) {
		goto o
	}
	df = *(*int32)(unsafe.Add(b, uint32(I)+4))
	n = *(*int64)(unsafe.Add(b, uint32(d+df+f<<3)))
	if n == 0 {
		goto o
	}
	if 18444492273895866367 < uint64(n) {
		goto ah
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = n
p:
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = a2
	fw = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = fw
	if base.I32_wrap_i64(a2) != 0 {
		goto ai
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2288)) = base.F64_convert_i32_u(ag)
	a3 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = a3
	fx = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = fx
	Fn9424(m, a+2720, a+1464, f)
	b = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
ai:
	s = f + 1
q:
	Q = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = Q
	Fn10157(m, a+2448, a+1448, 3152, 5239248)
	b = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = a4
	Fn10157(m, a+2688, a+1432, 139696, 5239320)
	b = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	fy = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = fy
	fz = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = fz
	dp = Fn10129(m, a+1416, 594400, 9)
	b = m.M
	if dp == 0 {
		goto b
	}
	fA = *(*int64)(unsafe.Add(b, uint32(a)+2968))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = fA
	fB = *(*int64)(unsafe.Add(b, uint32(a)+2960))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = fB
	Fn8778(m, a+2256, a+1400)
	b = m.M
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	if 1 < uint64(a6+-1) {
		goto aj
	}
	cl = *(*float64)(unsafe.Add(b, uint32(a)+2256))
	cm = float64(0)
	if base.F64_gt(cl, cm)|base.F64_lt(cl, cm) == 1 {
		goto H
	}
I:
	fS = *(*int64)(unsafe.Add(b, uint32(a)+2744))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = fS
	fT = *(*int64)(unsafe.Add(b, uint32(a)+2736))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = fT
	Fn10157(m, a+2656, a+1224, 3152, 5239680)
	b = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	fU = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = fU
	fV = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = fV
	Fn10157(m, a+2448, a+1208, 594416, 5239752)
	b = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = bc
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = bc
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = bb
	Fn10157(m, a+2448, a+1192, 183536, 5239824)
	b = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = bd
	be = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = be
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = be
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = bd
	Fn10157(m, a+2448, a+1176, 111736, 5239896)
	b = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = bg
	fW = *(*int64)(unsafe.Add(b, uint32(a)+2960))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = fW
	fX = *(*int64)(unsafe.Add(b, uint32(a)+2968))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = fX
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = bg
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = bf
	Fn8758(m, a+2448, a+1160, a+1144)
	b = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	fY = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = fY
	fZ = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = fZ
ak:
	bh = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	if 1 < uint64(bh+-1) {
		goto al
	}
	cn = *(*float64)(unsafe.Add(b, uint32(a)+2672))
	co = float64(0)
	if base.F64_gt(cn, co)|base.F64_lt(cn, co) == 1 {
		goto J
	}
b:
	q = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = q
	u = *(*float64)(unsafe.Add(b, uint32(a)+2704))
	bz = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	bA = bz + -1
	if 3 < uint64(bA) {
		goto r
	}
	switch base.I32_wrap_i64(bA) {
	default:
	case 1, 2:
		goto r
	case 3:
		goto am
	}
	bB = base.I64_reinterpret_f64(u)
	if 18444492273895866367 < uint64(bB) {
		goto an
	}
	bC = bB
ao:
	S = bC
K:
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = S
	gn = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = gn
	gp = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = gp
	gq = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = gq
	gr = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = gr
	gs = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = gs
	gt = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = gt
	Fn9927(m, a+2448, 2, cR+7351, a+872, l1, a+856, a+840, 1, a+2152)
	b = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = bD
	bE = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = bE
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = bE
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = bD
	Fn9115(m, a+2448, a+824)
	b = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = bF
	bG = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = bG
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = bG
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = bF
	Fn10116(m, a+808)
	b = m.M
	y = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = y
	gu = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = gu
	gv = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = gv
	dP = Fn9956(m, a+792, a+776, 0)
	b = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	if dP != 0 {
		goto ap
	}
	ij = *(*float64)(unsafe.Add(b, uint32(l0)))
aq:
	gw = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = gw
	gx = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = gx
	Fn9957(m, a+2448, a+760)
	b = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	gy = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = gy
	gz = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = gz
	gA = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = gA
	gB = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = gB
	dS = Fn9958(m, a+744)
	b = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	if dS == 0 {
		goto ar
	}
	gC = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = gC
	gD = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = gD
	Fn9477(m, a+2448, a+728)
	b = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	gE = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = gE
	gF = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = gF
ar:
	gG = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = gG
	gH = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = gH
	gI = *(*int64)(unsafe.Add(b, uint32(a)+2944))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = gI
	gJ = *(*int64)(unsafe.Add(b, uint32(a)+2952))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = gJ
	Fn8778(m, a+2120, a+712)
	b = m.M
	bH = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	if 1 < uint64(bH+-1) {
		goto as
	}
	cr = *(*float64)(unsafe.Add(b, uint32(a)+2120))
	cs = float64(0)
	if base.F64_gt(cr, cs)|base.F64_lt(cr, cs) == 1 {
		goto L
	}
M:
	gW = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = gW
	gX = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = gX
	Fn10157(m, a+2448, a+568, 183536, 5240544)
	b = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = bQ
	bR = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = bR
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = bR
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = bQ
	Fn10157(m, a+2448, a+552, 111736, 5240616)
	b = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = bS
	bT = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = bT
	gY = *(*int64)(unsafe.Add(b, uint32(a)+2944))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = gY
	gZ = *(*int64)(unsafe.Add(b, uint32(a)+2952))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = gZ
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = bT
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = bS
	Fn8803(m, a+2448, a+536, a+520)
	b = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	g0 = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = g0
	g1 = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = g1
at:
	bU = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	if 1 < uint64(bU+-1) {
		goto au
	}
	ct = *(*float64)(unsafe.Add(b, uint32(a)+2640))
	cu = float64(0)
	if base.F64_gt(ct, cu)|base.F64_lt(ct, cu) == 1 {
		goto N
	}
c:
	z = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = z
	hv = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = hv
	hw = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = hw
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = z
	ec = Fn9956(m, a+296, a+280, 0)
	b = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	if ec == 0 {
		goto aq
	}
ap:
	hx = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	if hx != 0 {
		goto av
	}
	ik = *(*float64)(unsafe.Add(b, uint32(a)+2688))
	if base.I32_trunc_sat_f64_u(ik) == 0 {
		f = s
		goto G
	}
av:
	Fn10117(m)
	b = m.M
	hy = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = hy
	hz = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = hz
	Fn9116(m, a+2448, a+264)
	b = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	f = s
	goto G
R:
	et = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = et
	eu = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = eu
	Fn9207(m, a+2448, a+1928)
	b = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	ev = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = ev
	ew = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = ew
	h5 = *(*float64)(unsafe.Add(b, uint32(a)+2912))
	C = d + base.I32_trunc_sat_f64_u(h5)
	cG = *(*int32)(unsafe.Add(b, uint32(C)))
	if uint32(cG) < 3 {
		goto s
	}
	cH = *(*int32)(unsafe.Add(b, uint32(C)+8))
	if uint32(cH) <= 2 {
		goto s
	}
	cI = *(*int32)(unsafe.Add(b, uint32(C)+4))
	i = *(*int64)(unsafe.Add(b, uint32(d+cI)+16))
	if i == 0 {
		goto s
	}
	if 18444492273895866367 < uint64(i) {
		goto aw
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = i
t:
	aw = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	if 1 < uint64(aw+-1) {
		goto ax
	}
	ce = *(*float64)(unsafe.Add(b, uint32(a)+2416))
	cf = float64(0)
	if base.F64_gt(ce, cf)|base.F64_lt(ce, cf) != 1 {
		t = e
		goto h
	}
	goto e
S:
	if h&4398046511104 != 0 {
		X = a + 2448
		*(*int64)(unsafe.Add(b, uint32(X)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(X))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2448)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto g
s:
	av = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = av
	goto t
aw:
	if i&4398046511104 != 0 {
		Y = a + 2416
		*(*int64)(unsafe.Add(b, uint32(Y)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(Y))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto t
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2416)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto t
ax:
	if aw == 0 {
		t = e
		goto h
	}
	ex = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = ex
	ey = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = ey
	cJ = Fn10003(m, a+1912)
	b = m.M
	if cJ == 0 {
		t = e
		goto h
	}
	goto e
k:
	aG = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = aG
	goto l
j:
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+2856))
	if eQ != 0 {
		goto ay
	}
	ia = *(*float64)(unsafe.Add(b, uint32(a)+2848))
	if base.I32_trunc_sat_f64_u(ia) == 0 {
		goto az
	}
ay:
	Fn10117(m)
	b = m.M
	eR = *(*int64)(unsafe.Add(b, uint32(a)+2848))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = eR
	eS = *(*int64)(unsafe.Add(b, uint32(a)+2856))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = eS
	Fn9116(m, a+2448, a+1752)
	b = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
az:
	m.G0 = a + 5024
	return
Y:
	eL = *(*int64)(unsafe.Add(b, uint32(a)+2848))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = eL
	eM = *(*int64)(unsafe.Add(b, uint32(a)+2856))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = eM
	Fn9207(m, a+2448, a+1784)
	b = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	eN = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	h8 = *(*float64)(unsafe.Add(b, uint32(a)+2448))
	h9 = *(*float64)(unsafe.Add(b, uint32(a)+2848))
	E = d + base.I32_trunc_sat_f64_u(h9)
	cW = *(*int32)(unsafe.Add(b, uint32(E)))
	if uint32(cW) < 3 {
		goto u
	}
	cX = *(*int32)(unsafe.Add(b, uint32(E)+8))
	if uint32(cX) <= 2 {
		goto u
	}
	cY = *(*int32)(unsafe.Add(b, uint32(E)+4))
	k = *(*int64)(unsafe.Add(b, uint32(d+cY)+16))
	if k == 0 {
		goto u
	}
	if 18444492273895866367 < uint64(k) {
		goto aA
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = k
v:
	aF = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	if 1 < uint64(aF+-1) {
		goto aB
	}
	cg = *(*float64)(unsafe.Add(b, uint32(a)+2352))
	ch = float64(0)
	if base.F64_gt(cg, ch)|base.F64_lt(cg, ch) != 1 {
		goto w
	}
	goto j
Z:
	if j&4398046511104 != 0 {
		ab = a + 2448
		*(*int64)(unsafe.Add(b, uint32(ab)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(ab))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2448)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto l
u:
	aE = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = aE
	goto v
aA:
	if k&4398046511104 != 0 {
		ac = a + 2352
		*(*int64)(unsafe.Add(b, uint32(ac)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(ac))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto v
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2352)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto v
w:
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = eN
	*(*float64)(unsafe.Add(b, uint32(a)+2816)) = h8
	F = g
	goto ab
aB:
	if aF == 0 {
		goto w
	}
	eO = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = eO
	eP = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = eP
	cZ = Fn10003(m, a+1768)
	b = m.M
	if cZ != 0 {
		goto j
	}
	goto w
d:
	N = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = N
	fc = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = fc
	if base.I32_wrap_i64(N) != 0 {
		aV = N
		goto aC
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2336)) = base.F64_convert_i32_u(ae)
	aU = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = aU
	fd = *(*int64)(unsafe.Add(b, uint32(a)+2336))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = fd
	Fn9424(m, a+2768, a+1688, 1)
	b = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	fe = *(*int64)(unsafe.Add(b, uint32(a)+2776))
	aV = fe
aC:
	ig = *(*float64)(unsafe.Add(b, uint32(a)+2768))
	H = 0
	O = x
	T = ig
	P = aV
	goto F
x:
	aT = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = aT
	goto d
E:
	if r&-129 != 67 {
		goto aD
	}
	aP = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = aP
	aQ = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = aQ
	e7 = *(*int64)(unsafe.Add(b, uint32(a)+2816))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = e7
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = e8
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = aQ
	Fn9060(m, a+2448, a+1608, a+1592)
	b = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
aE:
	fb = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	ie = *(*float64)(unsafe.Add(b, uint32(a)+2448))
	H = 0
	O = aO
	T = ie
	P = fb
	goto F
m:
	if r != 72 {
		aO = x
		goto E
	}
	ae = base.I32_trunc_sat_f64_u(ib)
	G = d + ae
	c5 = *(*int32)(unsafe.Add(b, uint32(G)))
	if uint32(c5) < 2 {
		goto x
	}
	c6 = *(*int32)(unsafe.Add(b, uint32(G)+8))
	if uint32(c6) <= 1 {
		goto x
	}
	c7 = *(*int32)(unsafe.Add(b, uint32(G)+4))
	l = *(*int64)(unsafe.Add(b, uint32(d+c7)+8))
	if l == 0 {
		goto x
	}
	if !(18444492273895866367 < uint64(l)) {
		*(*int64)(unsafe.Add(b, uint32(a)+2456)) = 1
		*(*int64)(unsafe.Add(b, uint32(a)+2448)) = l
		goto d
	}
	if l&4398046511104 != 0 {
		af = a + 2448
		*(*int64)(unsafe.Add(b, uint32(af)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(af))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2448)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto d
aD:
	aR = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = aR
	aS = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = aS
	e9 = *(*int64)(unsafe.Add(b, uint32(a)+2816))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = e9
	fa = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = fa
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = aS
	Fn9878(m, a+2448, a+1640, a+1624)
	b = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	goto aE
o:
	a1 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = a1
	goto p
n:
	ft = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	if ft != 0 {
		goto aF
	}
	ii = *(*float64)(unsafe.Add(b, uint32(a)+2752))
	if base.I32_trunc_sat_f64_u(ii) == 0 {
		g = F
		goto D
	}
aF:
	Fn10117(m)
	b = m.M
	fu = *(*int64)(unsafe.Add(b, uint32(a)+2752))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = fu
	fv = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = fv
	Fn9116(m, a+2448, a+1480)
	b = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	g = F
	goto D
ag:
	fn = *(*int64)(unsafe.Add(b, uint32(a)+2752))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = fn
	fo = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = fo
	Fn9207(m, a+2448, a+1512)
	b = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	fp = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = fp
	fq = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = fq
	ih = *(*float64)(unsafe.Add(b, uint32(a)+2752))
	J = d + base.I32_trunc_sat_f64_u(ih)
	dh = *(*int32)(unsafe.Add(b, uint32(J)))
	if uint32(dh) < 3 {
		goto y
	}
	di = *(*int32)(unsafe.Add(b, uint32(J)+8))
	if uint32(di) <= 2 {
		goto y
	}
	dj = *(*int32)(unsafe.Add(b, uint32(J)+4))
	o = *(*int64)(unsafe.Add(b, uint32(d+dj)+16))
	if o == 0 {
		goto y
	}
	if 18444492273895866367 < uint64(o) {
		goto aG
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = o
z:
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	if 1 < uint64(a0+-1) {
		goto aH
	}
	cj = *(*float64)(unsafe.Add(b, uint32(a)+2272))
	ck = float64(0)
	if base.F64_gt(cj, ck)|base.F64_lt(cj, ck) != 1 {
		s = f
		goto q
	}
	goto n
ah:
	if n&4398046511104 != 0 {
		ai = a + 2448
		*(*int64)(unsafe.Add(b, uint32(ai)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(ai))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto p
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2448)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto p
y:
	aZ = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = aZ
	goto z
aG:
	if o&4398046511104 != 0 {
		aj = a + 2272
		*(*int64)(unsafe.Add(b, uint32(aj)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(aj))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto z
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2272)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto z
aH:
	if a0 == 0 {
		s = f
		goto q
	}
	fr = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = fr
	fs = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = fs
	dk = Fn10003(m, a+1496)
	b = m.M
	if dk == 0 {
		s = f
		goto q
	}
	goto n
H:
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+2968))
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+2960))
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = a8
	a9 = 4686342583075471360
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = a9
	ba = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = ba
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = a9
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = ba
	Fn9303(m, a+2640, a+1368, a+1352, -1535856657)
	b = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	fE = *(*int64)(unsafe.Add(b, uint32(a)+2744))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = fE
	fF = *(*int64)(unsafe.Add(b, uint32(a)+2736))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = fF
	Fn10157(m, a+2624, a+1336, 3152, 5239392)
	b = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	fG = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = fG
	fH = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = fH
	Fn10157(m, a+2608, a+1320, 594416, 5239464)
	b = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	fI = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = fI
	fJ = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = fJ
	Fn10157(m, a+2592, a+1304, 183536, 5239536)
	b = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	fK = *(*int64)(unsafe.Add(b, uint32(a)+2600))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = fK
	fL = *(*int64)(unsafe.Add(b, uint32(a)+2592))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = fL
	Fn10157(m, a+2576, a+1288, 111736, 5239608)
	b = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	fM = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = fM
	fN = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = fN
	fO = *(*int64)(unsafe.Add(b, uint32(a)+2960))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = fO
	fP = *(*int64)(unsafe.Add(b, uint32(a)+2968))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = fP
	fQ = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = fQ
	fR = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = fR
	Fn9870(m, a+2672, a+1272, a+1256, a+1240)
	b = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	goto ak
aj:
	if a6 == 0 {
		goto I
	}
	fC = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = fC
	fD = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = fD
	dq = Fn10003(m, a+1384)
	b = m.M
	if dq == 0 {
		goto I
	}
	goto H
J:
	f2 = *(*int64)(unsafe.Add(b, uint32(a)+2952))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = f2
	f3 = *(*int64)(unsafe.Add(b, uint32(a)+2944))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = f3
	Fn8778(m, a+2224, a+1112)
	b = m.M
	bi = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	if 1 < uint64(bi+-1) {
		goto aI
	}
	cp = *(*float64)(unsafe.Add(b, uint32(a)+2224))
	cq = float64(0)
	if base.F64_gt(cp, cq)|base.F64_lt(cp, cq) == 1 {
		goto O
	}
P:
	gg = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = gg
	gh = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = gh
	Fn10157(m, a+2448, a+952, 594632, 5240184)
	b = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = bu
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = bu
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = bt
	Fn10157(m, a+2448, a+936, 183536, 5240256)
	b = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = bw
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = bw
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = bv
	Fn10157(m, a+2448, a+920, 111736, 5240328)
	b = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = by
	gi = *(*int64)(unsafe.Add(b, uint32(a)+2944))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = gi
	gj = *(*int64)(unsafe.Add(b, uint32(a)+2952))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = gj
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = by
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = bx
	Fn8871(m, a+2448, a+904, a+888)
	b = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	gk = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = gk
	gl = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = gl
	goto b
al:
	if bh == 0 {
		goto b
	}
	f0 = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = f0
	f1 = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = f1
	dC = Fn10003(m, a+1128)
	b = m.M
	if dC == 0 {
		goto b
	}
	goto J
O:
	bj = *(*int64)(unsafe.Add(b, uint32(a)+2952))
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+2944))
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = bk
	bl = 4676515423024316416
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = bl
	bm = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = bm
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = bk
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = bm
	Fn9303(m, a+2448, a+1080, a+1064, -130334799)
	b = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	f6 = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = f6
	f7 = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = f7
	f8 = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = f8
	f9 = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = f9
	Fn10157(m, a+2448, a+1048, 594632, 5239968)
	b = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = bo
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = bo
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = bn
	Fn10157(m, a+2448, a+1032, 183536, 5240040)
	b = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = bq
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = bq
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = bp
	Fn10157(m, a+2448, a+1016, 111736, 5240112)
	b = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = bs
	ga = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = ga
	gb = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = gb
	gc = *(*int64)(unsafe.Add(b, uint32(a)+2944))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = gc
	gd = *(*int64)(unsafe.Add(b, uint32(a)+2952))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = gd
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = bs
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = br
	Fn9870(m, a+2448, a+1000, a+984, a+968)
	b = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	ge = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = ge
	gf = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = gf
	goto b
aI:
	if bi == 0 {
		goto P
	}
	f4 = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = f4
	f5 = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = f5
	dD = Fn10003(m, a+1096)
	b = m.M
	if dD == 0 {
		goto P
	}
	goto O
r:
	S = bz<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(u)) | -2251799813685248
	goto K
am:
	if base.F64_ge(u, float64(0)) == 0 {
		goto aJ
	}
	if base.F64_lt(u, float64(4.294967296e+09)) != 0 {
		goto r
	}
aJ:
	gm = Fn9997(m, u)
	b = m.M
	S = gm
	goto K
an:
	bC = 9221120237041090560
	goto ao
L:
	bI = *(*int64)(unsafe.Add(b, uint32(a)+2952))
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+2944))
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = bJ
	bK = 4686342583075471360
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = bK
	bL = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = bL
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = bJ
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = bI
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = bK
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = bL
	Fn9303(m, a+2448, a+680, a+664, -1535856657)
	b = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	gM = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = gM
	gN = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = gN
	gO = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = gO
	gP = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = gP
	Fn10157(m, a+2448, a+648, 183536, 5240400)
	b = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = bN
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = bN
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = bM
	Fn10157(m, a+2448, a+632, 111736, 5240472)
	b = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = bP
	gQ = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = gQ
	gR = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = gR
	gS = *(*int64)(unsafe.Add(b, uint32(a)+2944))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = gS
	gT = *(*int64)(unsafe.Add(b, uint32(a)+2952))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = gT
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = bP
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = bO
	Fn9870(m, a+2448, a+616, a+600, a+584)
	b = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	gU = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = gU
	gV = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = gV
	goto at
as:
	if bH == 0 {
		goto M
	}
	gK = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = gK
	gL = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = gL
	dV = Fn10003(m, a+696)
	b = m.M
	if dV == 0 {
		goto M
	}
	goto L
N:
	d4 = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(ij))+12))
	if d4 == 0 {
		goto aK
	}
	g4 = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = g4
	g5 = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = g5
	bV = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = bV
	bW = 4682411004372451328
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = bW
	g6 = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	g7 = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = bW
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = bV
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = g7
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = g6
	Fn9303(m, a+2448, a+488, a+472, -378767545)
	b = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	g8 = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = g8
	g9 = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = g9
	ha = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = ha
	hb = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = hb
	Fn10157(m, a+2448, a+456, 183536, 5240688)
	b = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = bX
	bY = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = bY
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = bY
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = bX
	Fn10157(m, a+2560, a+440, 128032, 5240760)
	b = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	hc = *(*int64)(unsafe.Add(b, uint32(a)+2592))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = hc
	hd = *(*int64)(unsafe.Add(b, uint32(a)+2600))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = hd
	he = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	hf = *(*int64)(unsafe.Add(b, uint32(l0)))
	hg = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = hg
	hh = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = hh
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = hf
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = he
	Fn9870(m, a+2448, a+424, a+408, a+392)
	b = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	hi = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = hi
	hj = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = hj
	goto c
au:
	if bU == 0 {
		goto c
	}
	g2 = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = g2
	g3 = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = g3
	d3 = Fn10003(m, a+504)
	b = m.M
	if d3 == 0 {
		goto c
	}
	goto N
aK:
	hk = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = hk
	hl = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = hl
	Fn10157(m, a+2448, a+376, 183536, 5240832)
	b = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = bZ
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = b0
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = b0
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = bZ
	Fn10157(m, a+2448, a+360, 128032, 5240904)
	b = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	hm = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = hm
	hn = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = hn
	v = Fn10049(m, cS, 72)
	b = m.M
	w = d + v
	*(*int64)(unsafe.Add(b, uint32(w)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(w)+4)) = v + 16
	ak = 0
	*(*int32)(unsafe.Add(b, uint32(w))) = ak
	ho = *(*int64)(unsafe.Add(b, uint32(a)+2600))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = ho
	hp = *(*int64)(unsafe.Add(b, uint32(a)+2592))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = hp
	Fn10109(m, v, ak, a+344)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(w))) = 1
	b1 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = b1
	*(*float64)(unsafe.Add(b, uint32(a)+2072)) = base.F64_convert_i32_u(v)
	hq = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	hr = *(*int64)(unsafe.Add(b, uint32(l0)))
	hs = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = hs
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = b1
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = hr
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = hq
	Fn9301(m, a+2448, a+328, a+312)
	b = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	ht = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = ht
	hu = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = hu
	goto c
i:
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+2968))
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = b8
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+2960))
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = b9
	ca = 4659096959817089024
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = ca
	cb = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = cb
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = b9
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = b8
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = ca
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = cb
	Fn9303(m, a+2832, a+200, a+184, 1512546099)
	b = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	hG = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = hG
	hH = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = hH
	Fn10157(m, a+2816, a+168, 183536, 5238600)
	b = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	hI = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = hI
	hJ = *(*int64)(unsafe.Add(b, uint32(a)+2816))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = hJ
	Fn10157(m, a+2800, a+152, 111736, 5238672)
	b = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	hK = *(*int64)(unsafe.Add(b, uint32(a)+2832))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = hK
	hL = *(*int64)(unsafe.Add(b, uint32(a)+2840))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = hL
	hM = *(*int64)(unsafe.Add(b, uint32(a)+2960))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = hM
	hN = *(*int64)(unsafe.Add(b, uint32(a)+2968))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = hN
	hO = *(*int64)(unsafe.Add(b, uint32(a)+2800))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = hO
	hP = *(*int64)(unsafe.Add(b, uint32(a)+2808))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = hP
	hQ = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = hQ
	hR = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = hR
	Fn9876(m, a+2448, a+136, a+120, a+104, a+88)
	b = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	hS = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = hS
	hT = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = hT
	e = t
	goto B
U:
	if b7 == 0 {
		goto C
	}
	hE = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = hE
	hF = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = hF
	eg = Fn10003(m, a+216)
	b = m.M
	if eg == 0 {
		goto C
	}
	goto i
	goto i
}
func Fn6028(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var cG, a, cH, cI, cJ, cK, k, cL, d, i, cM, cN, cO, cP, cQ, cR int32
	var aa, f, cS, ab, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, ac int32
	var F, e, ad, c4, c5, ae, c6, G, c7, c8, c9, af, da, db, dc, ag int32
	var ah, ai, dd, de, df, aj, t, ak, dg, dh, di, dj, dk, dl, dm, al int32
	var H, g, am, dn, do, an, dp, I, dq, dr, ds, ao, dt, du, dv, B int32
	var dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, z, l, dG, ap, aq, J int32
	var dH, dI, dJ, ar, dK, dL, dM, dN, dO, as, K, dP, dQ, dR, at, dS int32
	var dT, dU, au, dV, dW, dX, dY, dZ, d0, d1, av, h, d2, aw, d3, d4 int32
	var d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek int32
	var el, em, en int32
	var c, L, ax, ay, az, eo, ep, eq, er, aA, aB, aC, aD, u, aE, es int64
	var et, aF, aG, v, aH, eu, ev, ew, aI, ex, ey, ez, eA, eB, eC, eD int64
	var aJ, eE, eF, aK, aL, aM, aN, aO, aP, eG, eH, eI, eJ, eK, eL, eM int64
	var eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, aQ, aR, N, aS, aT int64
	var aU, eY, eZ, aV, aW, n, e0, e1, e2, e3, o, aX, aY, e4, e5, e6 int64
	var e7, e8, aZ, a0, w, a1, a2, j, e9, fa, fb, fc, fd, fe, a3, a4 int64
	var x, a5, ff, fg, fh, fi, fj, fk, a6, fl, fm, fn, fo, fp, a7, a8 int64
	var fq, fr, a9, ba, fs, ft, fu, fv, fw, fx, fy, fz, bb, fA, bc, bd int64
	var fB, fC, be, bf, p, fD, fE, O, q, bg, bh, fF, fG, fH, fI, fJ int64
	var bi, P, fK, bj, fL, fM, bk, C, fN, fO, bl, fP, fQ, bm, bn, bo int64
	var bp, bq, br, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3 int64
	var f4, f5, f6, f7, f8, f9, ga, gb, gc, bs, bt, gd, ge, gf, gg, bu int64
	var bv, gh, bw, gi, gj, Q, R, bx, gk, gl, by, bz, S, bA, D, r int64
	var T, bB, gm, gn, bC, bD, bE, gp, gq, gr, gs, gt, gu, gv, gw, gx int64
	var gy, gz, gA, bF, bG, gB, bH, gC, gD, gE, U, bI, bJ, s, bK, bL int64
	var gF, gG, gH, gI, bM, bN, gJ, gK, gL, gM, bO, bP, gN, bQ, gO, gP int64
	var gQ, gR, gS, bR, gT, gU, gV, gW, gX, gY, gZ, g0, V, g1, y, bS int64
	var bT, bU, g2, W, g3, g4, g5, g6, g7, g8, bV, bW, bX, bY, g9, ha int64
	var hb, hc, bZ, b0, b1, b2, hd, he, hf, hg, hh, b3, hi, hj, hk, hl int64
	var hm, hn, ho, b4, b5, b6, b7, hp, hq, b8, b9, hr, hs, ht, hu, ca int64
	var cb, hv, hw, hx, hy, cc, cd, ce, cf, cg, hz, hA, hB, hC, ch, ci int64
	var hD, hE, hF, hG, cj, ck, hH, hI, hJ, hK, cl, hL, hM, cm, cn, co int64
	var cp, cq, cr, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY, hZ int64
	var h0, h1, h2 int64
	var cs, h3, h4, h5, h6, h7, ct, cu, h8, h9, cv, cw, ia, ib, cx, ic float64
	var id, ie, ig, X, Y, ih, cy, cz, ii, ij, E, cA, cB, Z, ik, A float64
	var il, im, in, io, cC, cD, cE, cF float64
	_ = cJ
	cG = m.G0
	a = cG - 5216
	m.G0 = a
	if 33030144 <= uint32(a+3168) {
		goto u
	}
	cH = *(*int32)(unsafe.Add(b, _consts[3]))
	if uint32(cH-(a+3168)) < 131073 {
		goto u
	}
	Fn8678(m, a+3168)
	b = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
u:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2880)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = c
	*(*int64)(unsafe.Add(b, uint32(l0))) = c
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = c
	cJ = 0
	cK = *(*int32)(unsafe.Add(b, _consts[7]))
	k = Fn10114(m, l1, 4)
	b = m.M
	cL = Fn10113(m, cK+7552, k)
	b = m.M
	d = *(*int32)(unsafe.Add(b, _consts[0]))
	i = k + d
	cM = 6
	*(*uint8)(unsafe.Add(b, uint32(i)+48)) = uint8(cM)
	cs = base.F64_convert_i32_u(cL)
	*(*float64)(unsafe.Add(b, uint32(i)+40)) = cs
	L = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = L
	*(*float64)(unsafe.Add(b, uint32(a)+3152)) = cs
	Fn10056(m, k)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = c
	ax = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = c
	ay = 4680770533023809536
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = c
	Fn9121(m, a+3136, a+2040, a+2024, a+2008)
	b = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	h3 = *(*float64)(unsafe.Add(b, uint32(a)+3136))
	*(*float64)(unsafe.Add(b, uint32(i)+24)) = h3
	az = *(*int64)(unsafe.Add(b, uint32(a)+3144))
	*(*uint8)(unsafe.Add(b, uint32(i)+32)) = uint8(az)
	if uint32(base.I32_wrap_i64(az)) < 3 {
		goto H
	}
	Fn10056(m, k)
	b = m.M
H:
	eo = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = eo
	ep = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = ep
	Fn10157(m, a+3104, a+1992, 316048, 4810200)
	b = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	eq = *(*int64)(unsafe.Add(b, uint32(a)+3112))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = eq
	er = *(*int64)(unsafe.Add(b, uint32(a)+3104))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = er
	Fn10157(m, a+3088, a+1976, 633880, 4810272)
	b = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(b, uint32(a)+3096))
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+3088))
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = aA
	aC = 4680774931070320640
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = aC
	aD = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = aD
	u = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = u
	aE = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = u
	Fn8869(m, a+2720, a+1960, a+1944, a+1928)
	b = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	es = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = es
	et = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = et
	aF = 4680774931070320640
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = aF
	aG = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = aG
	v = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = v
	aH = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = v
	Fn8869(m, a+3056, a+1912, a+1896, a+1880)
	b = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	aa = 4
	Fn9120(m, a+3040, aa)
	b = m.M
	h4 = *(*float64)(unsafe.Add(b, uint32(a)+3040))
	f = d + base.I32_trunc_sat_f64_u(h4)
	h5 = *(*float64)(unsafe.Add(b, uint32(a)+3104))
	*(*float64)(unsafe.Add(b, uint32(f)+24)) = h5
	eu = *(*int64)(unsafe.Add(b, uint32(a)+3112))
	*(*int64)(unsafe.Add(b, uint32(f)+32)) = 0
	*(*uint8)(unsafe.Add(b, uint32(f)+16)) = uint8(eu)
	cS = 1
	*(*uint8)(unsafe.Add(b, uint32(f)+17)) = uint8(cS)
	h6 = *(*float64)(unsafe.Add(b, uint32(a)+3088))
	*(*float64)(unsafe.Add(b, uint32(f)+40)) = h6
	ev = *(*int64)(unsafe.Add(b, uint32(a)+3096))
	*(*uint8)(unsafe.Add(b, uint32(f)+18)) = uint8(ev)
	h7 = *(*float64)(unsafe.Add(b, uint32(a)+3056))
	*(*float64)(unsafe.Add(b, uint32(f)+48)) = h7
	ew = *(*int64)(unsafe.Add(b, uint32(a)+3064))
	*(*uint8)(unsafe.Add(b, uint32(f)+19)) = uint8(ew)
	*(*uint16)(unsafe.Add(b, uint32(f))) = uint16(aa)
	ab = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[25])))
	if ab != 0 {
		goto I
	}
	cT = Fn10115(m, 639016)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2608)) = base.F64_convert_i32_u(cT)
	aI = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = aI
	ex = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = ex
	ey = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = ey
	ez = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = ez
	Fn9394(m, a+2720, a+1864, 2393448, a+1848)
	b = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
J:
	eA = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = eA
	eB = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = eB
	eC = *(*int64)(unsafe.Add(b, uint32(a)+3136))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = eC
	eD = *(*int64)(unsafe.Add(b, uint32(a)+3144))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = eD
	Fn8778(m, a+2592, a+1832)
	b = m.M
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+2600))
	if 1 < uint64(aJ+-1) {
		goto K
	}
	ct = *(*float64)(unsafe.Add(b, uint32(a)+2592))
	cu = float64(0)
	if base.F64_gt(ct, cu)|base.F64_lt(ct, cu) == 1 {
		goto v
	}
w:
	eO = *(*int64)(unsafe.Add(b, uint32(a)+3136))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = eO
	eP = *(*int64)(unsafe.Add(b, uint32(a)+3144))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = eP
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = eQ
	eR = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = eR
	eS = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = eS
	eT = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = eT
	Fn8759(m, a+2720, a+1704, a+1688, a+1672)
	b = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	eU = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = eU
	eV = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = eV
L:
	eW = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = eW
	eX = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = eX
	Fn10157(m, a+2720, a+1656, 127048, 4810344)
	b = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = aQ
	Fn10157(m, a+2720, a+1640, 622128, 4810416)
	b = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = N
	aS = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = aS
	aT = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = aS
	aU = N & 4294967295
	if aU == 72 {
		goto M
	}
	eY = *(*int64)(unsafe.Add(b, uint32(a)+3088))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = eY
	eZ = *(*int64)(unsafe.Add(b, uint32(a)+3096))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = eZ
	Fn9115(m, a+2720, a+1624)
	b = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = aV
	Fn10116(m, a+1608)
	b = m.M
M:
	c2 = 0
	c3 = *(*int32)(unsafe.Add(b, _consts[7]))
	h8 = *(*float64)(unsafe.Add(b, uint32(a)+3056))
	ac = base.I32_trunc_sat_f64_u(h8)
	F = d + ac
	e = c2
x:
	if aU != 72 {
		goto N
	}
	ad = *(*int32)(unsafe.Add(b, uint32(F)))
	if ad <= e {
		goto c
	}
	if uint32(ad) <= uint32(e) {
		goto d
	}
	c4 = *(*int32)(unsafe.Add(b, uint32(F)+8))
	if uint32(c4) <= uint32(e) {
		goto d
	}
	c5 = *(*int32)(unsafe.Add(b, uint32(F)+4))
	n = *(*int64)(unsafe.Add(b, uint32(d+c5+e<<3)))
	if n == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(n) {
		goto O
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = n
e:
	bv = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = bv
	gh = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = gh
	if base.I32_wrap_i64(bv) != 0 {
		goto P
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2560)) = base.F64_convert_i32_u(ac)
	bw = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = bw
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = bw
	gi = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = gi
	Fn9424(m, a+3008, a+936, e)
	b = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
P:
	z = e + 1
f:
	gj = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = gj
	Q = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = R
	Z = *(*float64)(unsafe.Add(b, uint32(a)+3024))
	*(*float64)(unsafe.Add(b, uint32(a)+2992)) = Z
	l = base.I32_wrap_i64(R)
	if uint32(l+-80) < 12 {
		T = Q
		goto y
	}
	bx = 0
	if l == 72 {
		D = bx
		goto z
	}
	if l == 195 {
		D = bx
		goto z
	}
	gk = *(*int64)(unsafe.Add(b, uint32(a)+2992))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = gk
	gl = *(*int64)(unsafe.Add(b, uint32(a)+3000))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = gl
	Fn9115(m, a+2720, a+920)
	b = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = by
	bz = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = bz
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = bz
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = by
	Fn10116(m, a+904)
	b = m.M
	ik = *(*float64)(unsafe.Add(b, uint32(a)+3008))
	ap = base.I32_trunc_sat_f64_u(ik)
	S = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	bA = S & 4294967295
	if bA != 0 {
		goto A
	}
	if ap != 0 {
		goto A
	}
	D = S
z:
	if l != 72 {
		T = D
		goto y
	}
	aq = base.I32_trunc_sat_f64_u(Z)
	J = d + aq
	dH = *(*int32)(unsafe.Add(b, uint32(J)))
	if dH == 0 {
		goto g
	}
	dI = *(*int32)(unsafe.Add(b, uint32(J)+8))
	if dI == 0 {
		goto g
	}
	dJ = *(*int32)(unsafe.Add(b, uint32(J)+4))
	r = *(*int64)(unsafe.Add(b, uint32(d+dJ)))
	if r == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(r) {
		goto Q
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = r
h:
	bG = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = bG
	gB = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = gB
	if base.I32_wrap_i64(bG) != 0 {
		goto R
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2528)) = base.F64_convert_i32_u(aq)
	bH = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = bH
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = bH
	gC = *(*int64)(unsafe.Add(b, uint32(a)+2528))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = gC
	Fn9424(m, a+2928, a+888, 0)
	b = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
R:
	gD = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = gD
	gE = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = gE
	U = D
B:
	bI = *(*int64)(unsafe.Add(b, uint32(a)+2952))
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+2944))
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = bJ
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = bJ
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = bI
	if l != 72 {
		goto S
	}
	as = base.I32_trunc_sat_f64_u(Z)
	K = d + as
	dP = *(*int32)(unsafe.Add(b, uint32(K)))
	if uint32(dP) < 2 {
		goto i
	}
	dQ = *(*int32)(unsafe.Add(b, uint32(K)+8))
	if uint32(dQ) <= 1 {
		goto i
	}
	dR = *(*int32)(unsafe.Add(b, uint32(K)+4))
	s = *(*int64)(unsafe.Add(b, uint32(d+dR)+8))
	if s == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(s) {
		goto T
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = s
j:
	bP = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = bP
	gN = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = gN
	if base.I32_wrap_i64(bP) != 0 {
		goto U
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2480)) = base.F64_convert_i32_u(as)
	bQ = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = bQ
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = bQ
	gO = *(*int64)(unsafe.Add(b, uint32(a)+2480))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = gO
	Fn9424(m, a+2896, a+712, 1)
	b = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
U:
	gP = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = gP
	gQ = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = gQ
C:
	gR = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = gR
	gS = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = gS
	au = 0
	bR = U
V:
	gT = *(*int64)(unsafe.Add(b, uint32(a)+2952))
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = gT
	gU = *(*int64)(unsafe.Add(b, uint32(a)+2944))
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = gU
	if bR != 0 {
		goto W
	}
	if au == 0 {
		goto X
	}
W:
	Fn10117(m)
	b = m.M
	gV = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = gV
	gW = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = gW
	Fn9116(m, a+2720, a+696)
	b = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
X:
	gX = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = gX
	gY = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = gY
	gZ = *(*int64)(unsafe.Add(b, uint32(a)+2944))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = gZ
	g0 = *(*int64)(unsafe.Add(b, uint32(a)+2952))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = g0
	Fn10157(m, a+2720, a+680, 622144, 4810488)
	b = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = V
	g1 = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = g1
	y = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = y
	dX = *(*int32)(unsafe.Add(b, uint32(i)))
	A = *(*float64)(unsafe.Add(b, uint32(a)+2896))
	bS = V + -1
	if 3 < uint64(bS) {
		goto k
	}
	switch base.I32_wrap_i64(bS) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto Y
	}
	bT = base.I64_reinterpret_f64(A)
	if 18444492273895866367 < uint64(bT) {
		goto Z
	}
	bU = bT
aa:
	W = bU
D:
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = W
	g3 = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = g3
	g4 = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = g4
	g5 = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = g5
	g6 = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = g6
	g7 = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = g7
	g8 = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = g8
	Fn9927(m, a+2864, 2, c3+7372, a+664, dX, a+648, a+632, 1, a+2392)
	b = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	bV = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = bV
	bW = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = bW
	bX = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = bX
	bY = 4680774931070320640
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = bY
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = bY
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = bV
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = bW
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = bX
	g9 = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = g9
	ha = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = ha
	Fn8869(m, a+2848, a+616, a+600, a+584)
	b = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	hb = *(*int64)(unsafe.Add(b, uint32(a)+2952))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = hb
	hc = *(*int64)(unsafe.Add(b, uint32(a)+2944))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = hc
	Fn10157(m, a+2832, a+568, 622760, 4810560)
	b = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	bZ = 4680774931070320640
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = bZ
	b0 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = b0
	b1 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = b1
	b2 = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = b2
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = bZ
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = b0
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = b1
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = b2
	hd = *(*int64)(unsafe.Add(b, uint32(a)+2832))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = hd
	he = *(*int64)(unsafe.Add(b, uint32(a)+2840))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = he
	Fn8869(m, a+2720, a+552, a+536, a+520)
	b = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	il = *(*float64)(unsafe.Add(b, uint32(a)+2720))
	hf = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	av = 4
	Fn9120(m, a+2816, av)
	b = m.M
	im = *(*float64)(unsafe.Add(b, uint32(a)+2816))
	h = d + base.I32_trunc_sat_f64_u(im)
	in = *(*float64)(unsafe.Add(b, uint32(a)+2928))
	*(*float64)(unsafe.Add(b, uint32(h)+24)) = in
	hg = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(h)+32)) = 0
	*(*uint8)(unsafe.Add(b, uint32(h)+16)) = uint8(hg)
	d2 = 1
	*(*uint8)(unsafe.Add(b, uint32(h)+17)) = uint8(d2)
	io = *(*float64)(unsafe.Add(b, uint32(a)+2848))
	*(*float64)(unsafe.Add(b, uint32(h)+40)) = io
	hh = *(*int64)(unsafe.Add(b, uint32(a)+2856))
	*(*uint8)(unsafe.Add(b, uint32(h)+18)) = uint8(hh)
	*(*uint8)(unsafe.Add(b, uint32(h)+19)) = uint8(hf)
	*(*float64)(unsafe.Add(b, uint32(h)+48)) = il
	*(*uint16)(unsafe.Add(b, uint32(h))) = uint16(av)
	aw = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[26])))
	if aw != 0 {
		goto ab
	}
	d3 = Fn10115(m, 639064)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2312)) = base.F64_convert_i32_u(d3)
	b3 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = b3
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = b3
	hi = *(*int64)(unsafe.Add(b, uint32(a)+2816))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = hi
	hj = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = hj
	hk = *(*int64)(unsafe.Add(b, uint32(a)+2312))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = hk
	Fn9394(m, a+2720, a+504, 2393520, a+488)
	b = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
ac:
	hl = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = hl
	hm = *(*int64)(unsafe.Add(b, uint32(a)+2816))
	*(*int64)(unsafe.Add(b, uint32(a)+2880)) = hm
	hn = *(*int64)(unsafe.Add(b, uint32(a)+2944))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = hn
	ho = *(*int64)(unsafe.Add(b, uint32(a)+2952))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = ho
	Fn10157(m, a+2720, a+472, 622144, 4810632)
	b = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = b4
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = b5
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = b5
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = b4
	Fn10157(m, a+2720, a+456, 139696, 4810704)
	b = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = b6
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = b7
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = b7
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = b6
	d7 = Fn10129(m, a+440, 5712, 6)
	b = m.M
	if d7 == 0 {
		goto ad
	}
	hp = *(*int64)(unsafe.Add(b, uint32(a)+2816))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = hp
	hq = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = hq
	Fn10157(m, a+2720, a+424, 622760, 2393592)
	b = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = b8
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = b9
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = b9
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = b8
	hr = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = hr
	hs = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = hs
	Fn9887(m, a+2720, a+408, a+392)
	b = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	ht = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = ht
	hu = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = hu
	Fn10157(m, a+2720, a+376, 639000, 2393664)
	b = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = cb
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = cb
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = ca
	hv = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = hv
	hw = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = hw
	Fn9887(m, a+2720, a+360, a+344)
	b = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
b:
	hJ = *(*int64)(unsafe.Add(b, uint32(a)+3144))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = hJ
	hK = *(*int64)(unsafe.Add(b, uint32(a)+3136))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = hK
	Fn8778(m, a+2296, a+168)
	b = m.M
	cl = *(*int64)(unsafe.Add(b, uint32(a)+2304))
	if 1 < uint64(cl+-1) {
		goto ae
	}
	cE = *(*float64)(unsafe.Add(b, uint32(a)+2296))
	cF = float64(0)
	if base.F64_gt(cE, cF)|base.F64_lt(cE, cF) == 1 {
		goto l
	}
E:
	hV = *(*int64)(unsafe.Add(b, uint32(a)+3136))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = hV
	hW = *(*int64)(unsafe.Add(b, uint32(a)+3144))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = hW
	hX = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = hX
	hY = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = hY
	hZ = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = hZ
	h0 = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = h0
	Fn8759(m, a+2720, a+40, a+24, a+8)
	b = m.M
	en = m.ExcPending
	if en == 0 {
		h1 = *(*int64)(unsafe.Add(b, uint32(a)+2728))
		*(*int64)(unsafe.Add(b, uint32(a)+2936)) = h1
		h2 = *(*int64)(unsafe.Add(b, uint32(a)+2720))
		*(*int64)(unsafe.Add(b, uint32(a)+2928)) = h2
		e = z
		goto x
	}
a:
	return
I:
	*(*uint16)(unsafe.Add(b, uint32(f)+6)) = uint16(ab)
	goto J
v:
	aK = *(*int64)(unsafe.Add(b, uint32(a)+3144))
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+3136))
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = aL
	aM = 4659096959817089024
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = aM
	aN = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = aN
	Fn9303(m, a+2720, a+1800, a+1784, 1512546099)
	b = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = aO
	eG = *(*int64)(unsafe.Add(b, uint32(a)+3136))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = eG
	eH = *(*int64)(unsafe.Add(b, uint32(a)+3144))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = eH
	eI = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = eI
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = eJ
	eK = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = eK
	eL = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = eL
	Fn9876(m, a+2720, a+1768, a+1752, a+1736, a+1720)
	b = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	eM = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = eM
	eN = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = eN
	goto L
K:
	if aJ == 0 {
		goto w
	}
	eE = *(*int64)(unsafe.Add(b, uint32(a)+2600))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = eE
	eF = *(*int64)(unsafe.Add(b, uint32(a)+2592))
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = eF
	cV = Fn10003(m, a+1816)
	b = m.M
	if cV == 0 {
		goto w
	}
	goto v
d:
	bu = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = bu
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = bu
	goto e
c:
	e6 = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	if e6 != 0 {
		goto af
	}
	ia = *(*float64)(unsafe.Add(b, uint32(a)+3040))
	if base.I32_trunc_sat_f64_u(ia) == 0 {
		goto ag
	}
af:
	Fn10117(m)
	b = m.M
	e7 = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = e7
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = e8
	Fn9116(m, a+2720, a+1560)
	b = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
ag:
	aZ = 4680774931070320640
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = aZ
	a0 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = a0
	w = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = w
	a1 = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = w
	Fn8869(m, a+2720, a+1544, a+1528, a+1512)
	b = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	ib = *(*float64)(unsafe.Add(b, uint32(a)+2720))
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*uint8)(unsafe.Add(b, uint32(i)+16)) = uint8(a2)
	*(*float64)(unsafe.Add(b, uint32(i)+8)) = ib
	if uint32(base.I32_wrap_i64(a2)) < 3 {
		goto ah
	}
	Fn10056(m, k)
	b = m.M
ah:
	ag = 0
	ah = Fn10106(m, ag, 2)
	b = m.M
	ai = d + ah
	*(*int32)(unsafe.Add(b, uint32(ai))) = ag
	cx = base.F64_convert_i32_u(ah)
	*(*float64)(unsafe.Add(b, uint32(i)+56)) = cx
	dd = 72
	*(*uint8)(unsafe.Add(b, uint32(i)+64)) = uint8(dd)
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = 72
	*(*float64)(unsafe.Add(b, uint32(a)+2800)) = cx
	Fn10056(m, k)
	b = m.M
	j = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = j
	e9 = *(*int64)(unsafe.Add(b, uint32(a)+3152))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = e9
	fa = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = fa
	fb = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = fb
	fc = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = fc
	Fn6029(m, a+2720, a+1496, k, a+1480, a+1464, a+1448)
	b = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	fd = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = fd
	fe = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = fe
	a3 = 4680770533023809536
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = a3
	a4 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = a4
	x = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = x
	a5 = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = x
	Fn9121(m, a+2720, a+1432, a+1416, a+1400)
	b = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	ff = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = ff
	fg = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = fg
	aj = 2
	Fn9120(m, a+2720, aj)
	b = m.M
	fh = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = fh
	fi = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = fi
	ic = *(*float64)(unsafe.Add(b, uint32(a)+3056))
	t = d + base.I32_trunc_sat_f64_u(ic)
	id = *(*float64)(unsafe.Add(b, uint32(a)+3104))
	*(*float64)(unsafe.Add(b, uint32(t)+24)) = id
	fj = *(*int64)(unsafe.Add(b, uint32(a)+3112))
	*(*uint8)(unsafe.Add(b, uint32(t)+16)) = uint8(fj)
	ie = *(*float64)(unsafe.Add(b, uint32(a)+3088))
	*(*float64)(unsafe.Add(b, uint32(t)+32)) = ie
	fk = *(*int64)(unsafe.Add(b, uint32(a)+3096))
	*(*uint8)(unsafe.Add(b, uint32(t)+17)) = uint8(fk)
	*(*uint16)(unsafe.Add(b, uint32(t))) = uint16(aj)
	ak = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[27])))
	if ak != 0 {
		goto ai
	}
	dg = Fn10115(m, 639112)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2136)) = base.F64_convert_i32_u(dg)
	a6 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = a6
	fl = *(*int64)(unsafe.Add(b, uint32(a)+3056))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = fl
	fm = *(*int64)(unsafe.Add(b, uint32(a)+3064))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = fm
	fn = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = fn
	Fn9394(m, a+2720, a+1384, 2393880, a+1368)
	b = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
aj:
	fo = *(*int64)(unsafe.Add(b, uint32(a)+3064))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = fo
	fp = *(*int64)(unsafe.Add(b, uint32(a)+3056))
	*(*int64)(unsafe.Add(b, uint32(l0))) = fp
	di = *(*int32)(unsafe.Add(b, uint32(ai)+12))
	if di == 0 {
		goto ak
	}
	a7 = 4689201175868735488
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = a7
	a8 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = a8
	fq = *(*int64)(unsafe.Add(b, uint32(a)+2800))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = fq
	fr = *(*int64)(unsafe.Add(b, uint32(a)+2808))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = fr
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = a8
	Fn9303(m, a+2720, a+1352, a+1336, -1178754091)
	b = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = ba
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = ba
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = a9
	fs = *(*int64)(unsafe.Add(b, uint32(a)+2800))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = fs
	ft = *(*int64)(unsafe.Add(b, uint32(a)+2808))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = ft
	Fn9881(m, a+2720, a+1320, a+1304)
	b = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	fu = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = fu
	fv = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = fv
al:
	bb = *(*int64)(unsafe.Add(b, uint32(a)+3112))
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = bb
	fA = *(*int64)(unsafe.Add(b, uint32(a)+3104))
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = fA
	bc = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = bc
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = bc
	bd = bb & 4294967295
	if bd == 72 {
		goto am
	}
	fB = *(*int64)(unsafe.Add(b, uint32(a)+3104))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = fB
	fC = *(*int64)(unsafe.Add(b, uint32(a)+3112))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = fC
	Fn9115(m, a+2720, a+1272)
	b = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = be
	Fn10116(m, a+1256)
	b = m.M
am:
	ig = *(*float64)(unsafe.Add(b, uint32(a)+3088))
	al = base.I32_trunc_sat_f64_u(ig)
	H = d + al
	g = 0
	X = float64(0)
an:
	if bd != 72 {
		goto ao
	}
	am = *(*int32)(unsafe.Add(b, uint32(H)))
	if am <= g {
		goto m
	}
	if uint32(am) <= uint32(g) {
		goto n
	}
	dn = *(*int32)(unsafe.Add(b, uint32(H)+8))
	if uint32(dn) <= uint32(g) {
		goto n
	}
	do = *(*int32)(unsafe.Add(b, uint32(H)+4))
	p = *(*int64)(unsafe.Add(b, uint32(d+do+g<<3)))
	if p == 0 {
		goto n
	}
	if 18444492273895866367 < uint64(p) {
		goto ap
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = p
o:
	P = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = P
	fK = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = fK
	if base.I32_wrap_i64(P) != 0 {
		bk = P
		goto aq
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2104)) = base.F64_convert_i32_u(al)
	bj = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = bj
	fL = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = fL
	Fn9424(m, a+3024, a+1192, g)
	b = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	fM = *(*int64)(unsafe.Add(b, uint32(a)+3032))
	bk = fM
aq:
	ij = *(*float64)(unsafe.Add(b, uint32(a)+3024))
	B = g + 1
	C = bk
	E = ij
p:
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = C
	*(*float64)(unsafe.Add(b, uint32(a)+3040)) = E
	fN = *(*int64)(unsafe.Add(b, uint32(a)+3136))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = fN
	fO = *(*int64)(unsafe.Add(b, uint32(a)+3144))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = fO
	Fn8778(m, a+2072, a+1176)
	b = m.M
	bl = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	if 1 < uint64(bl+-1) {
		goto ar
	}
	cA = *(*float64)(unsafe.Add(b, uint32(a)+2072))
	cB = float64(0)
	if base.F64_gt(cA, cB)|base.F64_lt(cA, cB) == 1 {
		goto F
	}
G:
	fX = *(*int64)(unsafe.Add(b, uint32(a)+3136))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = fX
	fY = *(*int64)(unsafe.Add(b, uint32(a)+3144))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = fY
	fZ = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = fZ
	f0 = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = f0
	Fn8757(m, a+2720, a+1064, a+1048)
	b = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	f1 = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = f1
	f2 = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = f2
as:
	f3 = *(*int64)(unsafe.Add(b, uint32(a)+3032))
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = f3
	f4 = *(*int64)(unsafe.Add(b, uint32(a)+3024))
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = f4
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+3008)) = X
	dA = *(*int32)(unsafe.Add(b, uint32(a)+3032))
	if dA == 0 {
		goto at
	}
	f5 = *(*int64)(unsafe.Add(b, uint32(a)+3024))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = f5
	f6 = *(*int64)(unsafe.Add(b, uint32(a)+3032))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = f6
	f7 = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = f7
	f8 = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = f8
	Fn9166(m, a+2720, a+1032, 45288, a+1016, 4811064, 1)
	b = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	f9 = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = f9
	ga = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = ga
	gb = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = gb
	gc = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = gc
	Fn10157(m, a+2720, a+1000, 427392, 2393952)
	b = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = bs
	bt = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = bt
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = bt
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = bs
	gd = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = gd
	ge = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = ge
	gf = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = gf
	gg = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = gg
	Fn9901(m, a+2720, a+984, a+968, a+952)
	b = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	g = B
	X = base.F64_add(X, float64(1))
	goto an
N:
	e0 = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = e0
	e1 = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = e1
	Fn9207(m, a+2720, a+1592)
	b = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	e2 = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = e2
	e3 = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = e3
	h9 = *(*float64)(unsafe.Add(b, uint32(a)+3040))
	G = d + base.I32_trunc_sat_f64_u(h9)
	c7 = *(*int32)(unsafe.Add(b, uint32(G)))
	if uint32(c7) < 3 {
		goto q
	}
	c8 = *(*int32)(unsafe.Add(b, uint32(G)+8))
	if uint32(c8) <= 2 {
		goto q
	}
	c9 = *(*int32)(unsafe.Add(b, uint32(G)+4))
	o = *(*int64)(unsafe.Add(b, uint32(d+c9)+16))
	if o == 0 {
		goto q
	}
	if 18444492273895866367 < uint64(o) {
		goto au
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = o
r:
	aY = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	if 1 < uint64(aY+-1) {
		goto av
	}
	cv = *(*float64)(unsafe.Add(b, uint32(a)+2544))
	cw = float64(0)
	if base.F64_gt(cv, cw)|base.F64_lt(cv, cw) != 1 {
		z = e
		goto f
	}
	goto c
O:
	if n&4398046511104 != 0 {
		ae = a + 2720
		*(*int64)(unsafe.Add(b, uint32(ae)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(ae))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2720)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto e
q:
	aX = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = aX
	goto r
au:
	if o&4398046511104 != 0 {
		af = a + 2544
		*(*int64)(unsafe.Add(b, uint32(af)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(af))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto r
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2544)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto r
av:
	if aY == 0 {
		z = e
		goto f
	}
	e4 = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = e4
	e5 = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = e5
	da = Fn10003(m, a+1576)
	b = m.M
	if da == 0 {
		z = e
		goto f
	}
	goto c
ai:
	*(*uint16)(unsafe.Add(b, uint32(t)+6)) = uint16(ak)
	goto aj
ak:
	fw = *(*int64)(unsafe.Add(b, uint32(a)+2800))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = fw
	fx = *(*int64)(unsafe.Add(b, uint32(a)+2808))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = fx
	Fn9073(m, a+2720, a+1288)
	b = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	fy = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = fy
	fz = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = fz
	goto al
at:
	Fn10017(m, 42, 96824)
	b = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bi = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = bi
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = bi
	goto o
m:
	fH = *(*int64)(unsafe.Add(b, uint32(a)+3064))
	if fH != 0 {
		goto aw
	}
	ii = *(*float64)(unsafe.Add(b, uint32(a)+3056))
	if base.I32_trunc_sat_f64_u(ii) == 0 {
		goto ax
	}
aw:
	Fn10117(m)
	b = m.M
	fI = *(*int64)(unsafe.Add(b, uint32(a)+3056))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = fI
	fJ = *(*int64)(unsafe.Add(b, uint32(a)+3064))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = fJ
	Fn9116(m, a+2720, a+1208)
	b = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
ax:
	m.G0 = a + 5216
	return
ao:
	fD = *(*int64)(unsafe.Add(b, uint32(a)+3056))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = fD
	fE = *(*int64)(unsafe.Add(b, uint32(a)+3064))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = fE
	Fn9207(m, a+2720, a+1240)
	b = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	Y = *(*float64)(unsafe.Add(b, uint32(a)+2720))
	ih = *(*float64)(unsafe.Add(b, uint32(a)+3056))
	I = d + base.I32_trunc_sat_f64_u(ih)
	dq = *(*int32)(unsafe.Add(b, uint32(I)))
	if uint32(dq) < 3 {
		goto s
	}
	dr = *(*int32)(unsafe.Add(b, uint32(I)+8))
	if uint32(dr) <= 2 {
		goto s
	}
	ds = *(*int32)(unsafe.Add(b, uint32(I)+4))
	q = *(*int64)(unsafe.Add(b, uint32(d+ds)+16))
	if q == 0 {
		goto s
	}
	if 18444492273895866367 < uint64(q) {
		goto ay
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = q
t:
	bh = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	if 1 < uint64(bh+-1) {
		goto az
	}
	cy = *(*float64)(unsafe.Add(b, uint32(a)+2088))
	cz = float64(0)
	if base.F64_gt(cy, cz)|base.F64_lt(cy, cz) != 1 {
		B = g
		C = O
		E = Y
		goto p
	}
	goto m
ap:
	if p&4398046511104 != 0 {
		an = a + 2720
		*(*int64)(unsafe.Add(b, uint32(an)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(an))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto o
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2720)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto o
s:
	bg = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = bg
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = bg
	goto t
ay:
	if q&4398046511104 != 0 {
		ao = a + 2088
		*(*int64)(unsafe.Add(b, uint32(ao)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(ao))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto t
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2088)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto t
az:
	if bh == 0 {
		B = g
		C = O
		E = Y
		goto p
	}
	fF = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = fF
	fG = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = fG
	dt = Fn10003(m, a+1224)
	b = m.M
	if dt == 0 {
		B = g
		C = O
		E = Y
		goto p
	}
	goto m
F:
	bm = *(*int64)(unsafe.Add(b, uint32(a)+3144))
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(a)+3136))
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = bn
	bo = 4659079367631044608
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = bo
	bp = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = bp
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = bn
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = bm
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = bo
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = bp
	Fn9303(m, a+2720, a+1144, a+1128, -1892672149)
	b = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = br
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = br
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = bq
	fR = *(*int64)(unsafe.Add(b, uint32(a)+3136))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = fR
	fS = *(*int64)(unsafe.Add(b, uint32(a)+3144))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = fS
	fT = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = fT
	fU = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = fU
	Fn9870(m, a+2720, a+1112, a+1096, a+1080)
	b = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	fV = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = fV
	fW = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = fW
	goto as
ar:
	if bl == 0 {
		goto G
	}
	fP = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = fP
	fQ = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = fQ
	dw = Fn10003(m, a+1160)
	b = m.M
	if dw == 0 {
		goto G
	}
	goto F
g:
	bF = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = bF
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = bF
	goto h
A:
	gt = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = gt
	gu = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = gu
	Fn9207(m, a+2960, a+872)
	b = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	gv = *(*int64)(unsafe.Add(b, uint32(a)+2968))
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = gv
	gw = *(*int64)(unsafe.Add(b, uint32(a)+2960))
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = gw
	gx = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = gx
	gy = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = gy
	Fn9207(m, a+2720, a+856)
	b = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	gz = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = gz
	gA = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = gA
	au = base.B2i32(bA == 0) | base.B2i32(ap != 0)
	bR = S
	goto V
y:
	if l&-129 != 67 {
		goto aA
	}
	bB = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = bB
	gm = *(*int64)(unsafe.Add(b, uint32(a)+2992))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = gm
	gn = *(*int64)(unsafe.Add(b, uint32(a)+3000))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = gn
	bC = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = bC
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = bC
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = bB
	Fn9060(m, a+2944, a+808, a+792)
	b = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	U = T
	goto B
Q:
	if r&4398046511104 != 0 {
		ar = a + 2720
		*(*int64)(unsafe.Add(b, uint32(ar)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(ar))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2720)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto h
aA:
	bD = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = bD
	bE = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = bE
	gp = *(*int64)(unsafe.Add(b, uint32(a)+2992))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = gp
	gq = *(*int64)(unsafe.Add(b, uint32(a)+3000))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = gq
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = bD
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = bE
	Fn9878(m, a+2720, a+840, a+824)
	b = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	gr = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = gr
	gs = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = gs
	U = T
	goto B
i:
	bO = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = bO
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = bO
	goto j
S:
	if l&-129 != 67 {
		goto aB
	}
	bK = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = bK
	bL = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = bL
	gF = *(*int64)(unsafe.Add(b, uint32(a)+2992))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = gF
	gG = *(*int64)(unsafe.Add(b, uint32(a)+3000))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = gG
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = bK
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = bL
	Fn9060(m, a+2720, a+744, a+728)
	b = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	gH = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = gH
	gI = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = gI
	goto C
T:
	if s&4398046511104 != 0 {
		at = a + 2720
		*(*int64)(unsafe.Add(b, uint32(at)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(at))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2720)) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto j
aB:
	bM = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = bM
	bN = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = bN
	gJ = *(*int64)(unsafe.Add(b, uint32(a)+2992))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = gJ
	gK = *(*int64)(unsafe.Add(b, uint32(a)+3000))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = gK
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = bM
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = bN
	Fn9878(m, a+2720, a+776, a+760)
	b = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	gL = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = gL
	gM = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = gM
	goto C
k:
	W = V<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(A)) | -2251799813685248
	goto D
Y:
	if base.F64_ge(A, float64(0)) == 0 {
		goto aC
	}
	if base.F64_lt(A, float64(4.294967296e+09)) != 0 {
		goto k
	}
aC:
	g2 = Fn9997(m, A)
	b = m.M
	W = g2
	goto D
Z:
	bU = 9221120237041090560
	goto aa
ab:
	*(*uint16)(unsafe.Add(b, uint32(h)+6)) = uint16(aw)
	goto ac
ad:
	hx = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = hx
	hy = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = hy
	Fn10157(m, a+2720, a+328, 622144, 4810776)
	b = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	cc = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = cc
	cd = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = cd
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = cd
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = cc
	Fn10157(m, a+2720, a+312, 139696, 4810848)
	b = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = ce
	cf = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = cf
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = cf
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = ce
	ee = Fn10129(m, a+296, 123752, 5)
	b = m.M
	if ee == 0 {
		goto b
	}
	cg = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	if 1 < uint64(cg+-1) {
		goto aD
	}
	cC = *(*float64)(unsafe.Add(b, uint32(l3)))
	cD = float64(0)
	if base.F64_gt(cC, cD)|base.F64_lt(cC, cD) != 1 {
		goto b
	}
aE:
	hB = *(*int64)(unsafe.Add(b, uint32(a)+2816))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = hB
	hC = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = hC
	Fn10157(m, a+2720, a+264, 622760, 2393736)
	b = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = ch
	ci = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = ci
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = ci
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = ch
	hD = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = hD
	hE = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = hE
	Fn9887(m, a+2720, a+248, a+232)
	b = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	hF = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = hF
	hG = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = hG
	Fn10157(m, a+2720, a+216, 639000, 2393808)
	b = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	cj = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = cj
	ck = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = ck
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = ck
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = cj
	hH = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = hH
	hI = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = hI
	Fn9887(m, a+2720, a+200, a+184)
	b = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	goto b
aD:
	if cg == 0 {
		goto b
	}
	hz = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = hz
	hA = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = hA
	ef = Fn10003(m, a+280)
	b = m.M
	if ef == 0 {
		goto b
	}
	goto aE
l:
	cm = *(*int64)(unsafe.Add(b, uint32(a)+3144))
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = cm
	cn = *(*int64)(unsafe.Add(b, uint32(a)+3136))
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = cn
	co = 4659096959817089024
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = co
	cp = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = cp
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = cn
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = cm
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = co
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = cp
	Fn9303(m, a+2720, a+136, a+120, 1512546099)
	b = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = cq
	cr = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = cr
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = cr
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = cq
	hN = *(*int64)(unsafe.Add(b, uint32(a)+3136))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = hN
	hO = *(*int64)(unsafe.Add(b, uint32(a)+3144))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = hO
	hP = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = hP
	hQ = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = hQ
	hR = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = hR
	hS = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = hS
	Fn9876(m, a+2720, a+104, a+88, a+72, a+56)
	b = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	hT = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = hT
	hU = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = hU
	e = z
	goto x
ae:
	if cl == 0 {
		goto E
	}
	hL = *(*int64)(unsafe.Add(b, uint32(a)+2304))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = hL
	hM = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = hM
	ek = Fn10003(m, a+152)
	b = m.M
	if ek == 0 {
		goto E
	}
	goto l
	goto l
}
func Fn6153(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var dl, b, dm, dn, B, aI, P, d, C, aJ, do, dp, dq, F, dr, aK int32
	var Q, ds, dt, aL, aM, aN, ae, e, l, aO, du, dv, aP, dw, af, dx int32
	var dy, dz, aQ, dA, dB, dC, aR, R, dD, dE, aS, aT, ag, aU, aV, f int32
	var ah, aW, dF, dG, aX, dH, ai, dI, dJ, dK, aY, aZ, dL, dM, dN, G int32
	var H, p, dO, a0, a1, aj, dP, dQ, dR, a2, dS, dT, dU, dV, dW, a3 int32
	var ak, dX, dY, dZ, a4, d0, d1, d2, a5, d3, d4, d5, a6, a7, a8, d6 int32
	var d7, d8, d9, ea, eb, ec, ed, al, ee, a9, S, ef, eg, eh, ba, T int32
	var bb, bc, am, ei, ej, I, bd, be, ek, el, em, bf, bg, bh, bi, bj int32
	var en, bk, bl, eo, ep, eq, er, g, q, es, bm, bn, an, et, eu, ev int32
	var bo, ew, ex, ey, ez, eA, bp, ao, eB, eC, eD, bq, eE, eF, eG, br int32
	var eH, eI, eJ, bs, U, eK, V, ap, eL, bt, bu, bv, eM, eN, eO, eP int32
	var eQ, eR, bw, D, bx, eS, eT, eU, aq, eV, by, W, eW, eX, eY, bz int32
	var X, ar, bA, bB, as, eZ, e0, J, bC, bD, e1, e2, e3, bE, bF, bG int32
	var bH, bI, e4, bJ, bK, e5, e6, e7 int32
	var c, e8, e9, bL, fa, fb, fc, fd, fe, bM, bN, E, bO, bP, bQ, Y int64
	var bR, ff, fg, fh, fi, bS, bT, fj, fk, fl, fm, fn, j, r, fo, fp int64
	var fq, fr, s, bU, bV, fs, ft, fu, fv, fw, bW, bX, Z, fx, fy, fz int64
	var fA, bY, fB, bZ, b0, fC, fD, b1, b2, aa, t, fE, fF, fG, fH, u int64
	var b3, b4, fI, fJ, fK, fL, fM, b5, b6, fN, b7, fO, fP, fQ, fR, b8 int64
	var at, b9, fS, fT, ca, cb, au, cc, ab, v, av, cd, ce, fU, fV, fW int64
	var fX, cf, cg, fY, fZ, f0, f1, f2, f3, ch, ci, f4, f5, f6, f7, cj int64
	var ck, f8, cl, f9, ga, gb, gc, gd, aw, cm, cn, w, co, cp, ge, gf int64
	var gg, gh, cq, cr, gi, gj, gk, gl, cs, ct, gm, cu, gn, gp, gq, gr int64
	var gs, gt, gu, cv, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF, cw int64
	var cx, cy, cz, gG, gH, gI, cA, cB, gJ, cC, cD, gK, gL, gM, gN, gO int64
	var gP, ac, gQ, gR, gS, gT, gU, gV, ax, cE, gW, gX, gY, gZ, g0, g1 int64
	var g2, g3, g4, g5, g6, g7, g8, cF, g9, ha, hb, hc, hd, he, hf, hg int64
	var hh, hi, hj, hk, hl, hm, hn, ay, ho, hp, hq, hr, hs, ht, cG, cH int64
	var cI, cJ, hu, cK, hv, hw, az, cL, cM, hx, hy, cN, cO, aA, cP, ad int64
	var x, aB, cQ, hz, hA, cR, cS, cT, hB, hC, hD, hE, hF, hG, hH, hI int64
	var hJ, hK, hL, hM, cU, cV, hN, cW, hO, hP, hQ, aC, cX, cY, y, cZ int64
	var c0, hR, hS, hT, hU, c1, c2, hV, hW, hX, hY, c3, c4, hZ, c5, h0 int64
	var h1, h2, h3, h4, c6, h5, h6, n, h7, h8, h9, ia, ib, ic, id, ie int64
	var ig, ih, ii, ij, ik, il, aD, aE, im, in, io, ip, h, o, iq, ir int64
	var is, it, iu, iv, c7, iw, ix, iy, c8, iz, iA, iB, iC, iD, iE, iF int64
	var iG, iH, iI, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV int64
	var iW, iX, iY, iZ, i0, i1, i2, i3, i4, i5 int64
	var i6, i7, i8, i9, ja, jb, jc, jd, k, je, c9, da, jf, jg, jh, ji float64
	var jj, db, dc, jk, dd, jl, de, jm, jn, K, jo, jp, jq, z, L, jr float64
	var js, df, aF, dg, jt, ju, aG, dh, jv, jw, jx, i, di, jy, jz, jA float64
	var N, jB, A, O, jC, jD, dj, aH, dk float64
	dl = m.G0
	b = dl - 4608
	m.G0 = b
	if 33030144 <= uint32(b+2560) {
		goto x
	}
	dm = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(dm-(b+2560)) < 131073 {
		goto x
	}
	Fn8678(m, b+2560)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
x:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = c
	B = Fn10114(m, l1, 1)
	a = m.M
	aI = b + 2544
	P = 2
	Fn9120(m, aI, P)
	a = m.M
	i6 = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	Fn9120(m, aI, P)
	a = m.M
	i7 = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	Fn9120(m, b+2528, P)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	i8 = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	C = d + base.I32_trunc_sat_f64_u(i8)
	*(*uint8)(unsafe.Add(a, uint32(C)+16)) = uint8(e8)
	*(*uint8)(unsafe.Add(a, uint32(C)+17)) = uint8(e9)
	*(*float64)(unsafe.Add(a, uint32(C)+32)) = i7
	*(*float64)(unsafe.Add(a, uint32(C)+24)) = i6
	*(*uint16)(unsafe.Add(a, uint32(C))) = uint16(P)
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[28])))
	if aJ != 0 {
		goto S
	}
	do = Fn10115(m, 889144)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = base.F64_convert_i32_u(do)
	bL = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = bL
	fa = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = fc
	Fn9394(m, b+2160, b+1648, 2603040, b+1632)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
T:
	fd = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fe
	bM = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = bM
	bN = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = bN
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = E
	bO = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = E
	Fn9121(m, b+2160, b+1616, b+1600, b+1584)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	i9 = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	F = d + B
	bP = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*uint8)(unsafe.Add(a, uint32(F)+16)) = uint8(bP)
	*(*float64)(unsafe.Add(a, uint32(F)+8)) = i9
	if uint32(base.I32_wrap_i64(bP)) < 3 {
		goto U
	}
	Fn10056(m, B)
	a = m.M
U:
	dr = *(*int32)(unsafe.Add(a, uint32(F)))
	aK = *(*int32)(unsafe.Add(a, uint32(d+dr)))
	Q = d + aK
	bQ = int64(*(*uint8)(unsafe.Add(a, uint32(Q)+256)))
	ja = *(*float64)(unsafe.Add(a, uint32(Q)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = ja
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = base.F64_convert_i32_u(aK)
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = bQ
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = Y
	jb = *(*float64)(unsafe.Add(a, uint32(Q)+uint32(_consts[29])))
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = jb
	bR = int64(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[30]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = bQ
	ff = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = ff
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = Y
	fg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fh = *(*int64)(unsafe.Add(a, uint32(l2)))
	fi = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = fi
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = fh
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = fg
	Fn9876(m, b+2496, b+1568, b+1552, b+1536, b+1520)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	bS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = bS
	bT = int64(*(*uint32)(unsafe.Add(a, uint32(b)+2504)))
	if bT == 72 {
		goto V
	}
	fj = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = fk
	Fn9115(m, b+2480, b+1504)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	fl = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = fm
	Fn10116(m, b+1488)
	a = m.M
V:
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[7]))
	jc = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	aN = base.I32_trunc_sat_f64_u(jc)
	ae = d + aN
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	jd = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	e = aL
	j = fn
	k = jd
	l = aL
b:
	if bT != 72 {
		goto W
	}
	aO = *(*int32)(unsafe.Add(a, uint32(ae)))
	if aO <= e {
		goto c
	}
	if uint32(aO) <= uint32(e) {
		goto d
	}
	du = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if uint32(du) <= uint32(e) {
		goto d
	}
	dv = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	r = *(*int64)(unsafe.Add(a, uint32(d+dv+e<<3)))
	if r == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(r) {
		goto X
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = r
e:
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = cJ
	hu = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = hu
	if base.I32_wrap_i64(cJ) != 0 {
		goto Y
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = base.F64_convert_i32_u(aN)
	cK = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cK
	hv = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = hv
	Fn9424(m, b+2448, b+656, e)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
Y:
	g = e + 1
f:
	hw = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = hw
	az = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = az
	cL = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = cL
	dh = *(*float64)(unsafe.Add(a, uint32(b)+2464))
	q = base.I32_wrap_i64(cL)
	if uint32(q+-80) < 12 {
		aB = az
		goto y
	}
	cM = 0
	if q == 72 {
		ad = cM
		goto z
	}
	if q == 195 {
		ad = cM
		goto z
	}
	hx = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = hy
	Fn9115(m, b+2160, b+640)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cN
	Fn10116(m, b+624)
	a = m.M
	jv = *(*float64)(unsafe.Add(a, uint32(b)+2448))
	bm = base.I32_trunc_sat_f64_u(jv)
	aA = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	cP = aA & 4294967295
	if cP != 0 {
		goto A
	}
	if bm != 0 {
		goto A
	}
	ad = aA
z:
	if q != 72 {
		aB = ad
		goto y
	}
	bn = base.I32_trunc_sat_f64_u(dh)
	an = d + bn
	et = *(*int32)(unsafe.Add(a, uint32(an)))
	if et == 0 {
		goto g
	}
	eu = *(*int32)(unsafe.Add(a, uint32(an)+8))
	if eu == 0 {
		goto g
	}
	ev = *(*int32)(unsafe.Add(a, uint32(an)+4))
	x = *(*int64)(unsafe.Add(a, uint32(d+ev)))
	if x == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(x) {
		goto Z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = x
h:
	cV = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = cV
	hN = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = hN
	if base.I32_wrap_i64(cV) != 0 {
		goto aa
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = base.F64_convert_i32_u(bn)
	cW = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cW
	hO = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = hO
	Fn9424(m, b+2384, b+608, 0)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
aa:
	hP = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = hQ
	aC = ad
B:
	cX = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = cX
	if q != 72 {
		goto ab
	}
	bp = base.I32_trunc_sat_f64_u(dh)
	ao = d + bp
	eB = *(*int32)(unsafe.Add(a, uint32(ao)))
	if uint32(eB) < 2 {
		goto i
	}
	eC = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	if uint32(eC) <= 1 {
		goto i
	}
	eD = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	y = *(*int64)(unsafe.Add(a, uint32(d+eD)+8))
	if y == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(y) {
		goto ac
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = y
j:
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = c4
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = hZ
	if base.I32_wrap_i64(c4) != 0 {
		goto ad
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = base.F64_convert_i32_u(bp)
	c5 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c5
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = h0
	Fn9424(m, b+2368, b+432, 1)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
ad:
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = h2
C:
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = h4
	c6 = aC
	br = 0
ae:
	if c6 != 0 {
		goto af
	}
	if br == 0 {
		goto ag
	}
af:
	Fn10117(m)
	a = m.M
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = h6
	Fn9116(m, b+2160, b+416)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
ag:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = n
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = h8
	Fn6154(m, b+2352, B, b+400, b+384, b+368)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	h9 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ia
	Fn10157(m, b+2160, b+352, 473728, 2603112)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	ib = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = ih
	bs = 0
	jw = *(*float64)(unsafe.Add(a, uint32(l2)))
	ii = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ii == 7 {
		goto ah
	}
	U = bs
ai:
	if U == 0 {
		V = bs
		goto aj
	}
	eK = int32(*(*uint16)(unsafe.Add(a, uint32(d+U)+6)))
	V = eK
aj:
	if V == 0 {
		goto D
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d+6064944+V<<2&28)))
	if int32(uint32(ap)>>16) != V {
		goto D
	}
	eL = *(*int32)(unsafe.Add(a, uint32(d+U)+12))
	bt = d + eL
	bu = ap & 65535
	bv = bu << 3
	ij = int64(*(*uint8)(unsafe.Add(a, uint32(bt+bu+bv&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = ij
	jx = *(*float64)(unsafe.Add(a, uint32(bt+bv+ap&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = jx
ak:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aD
	im = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = im
	in = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ip
	Fn9870(m, b+2288, b+320, b+304, b+288)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	eO = *(*int32)(unsafe.Add(a, uint32(F)))
	if l&1 != 0 {
		h = j
		i = k
		goto al
	}
	eP = Fn10113(m, aM+7316, B)
	a = m.M
	h = 6
	i = base.F64_convert_i32_u(eP)
al:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = o
	eQ = *(*int32)(unsafe.Add(a, uint32(d+eO)))
	iq = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ir
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = o
	is = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = it
	Fn6148(m, b+2256, b+272, eQ, b+256, b+240, b+224)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	bw = 2
	Fn9120(m, b+2240, bw)
	a = m.M
	di = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	D = d + base.I32_trunc_sat_f64_u(di)
	jy = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	*(*float64)(unsafe.Add(a, uint32(D)+24)) = jy
	iu = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*uint8)(unsafe.Add(a, uint32(D)+16)) = uint8(iu)
	jz = *(*float64)(unsafe.Add(a, uint32(b)+2256))
	*(*float64)(unsafe.Add(a, uint32(D)+32)) = jz
	iv = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*uint8)(unsafe.Add(a, uint32(D)+17)) = uint8(iv)
	*(*uint16)(unsafe.Add(a, uint32(D))) = uint16(bw)
	bx = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[31])))
	if bx != 0 {
		goto am
	}
	eS = Fn10115(m, 889176)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = base.F64_convert_i32_u(eS)
	c7 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c7
	iw = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = iy
	Fn9394(m, b+2160, b+208, 2603184, b+192)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
an:
	c8 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+2392)))
	eU = *(*int32)(unsafe.Add(a, uint32(b)+2376))
	if eU != 1 {
		goto ao
	}
	aq = base.I32_wrap_i64(c8)
	if aq == 72 {
		goto ap
	}
	if aq == 81 {
		goto aq
	}
	if aq != 0 {
		goto ar
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = i
	Fn10017(m, 42, 96824)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
S:
	*(*uint16)(unsafe.Add(a, uint32(C)+6)) = uint16(aJ)
	goto T
E:
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = i
	Fn10017(m, 42, 96824)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = cI
	goto e
c:
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = k
	fu = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	if fu != 0 {
		goto as
	}
	jf = *(*float64)(unsafe.Add(a, uint32(b)+2480))
	if base.I32_trunc_sat_f64_u(jf) == 0 {
		goto at
	}
as:
	Fn10117(m)
	a = m.M
	fv = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = fw
	Fn9116(m, b+2160, b+1440)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
at:
	dC = *(*int32)(unsafe.Add(a, uint32(F)))
	aR = *(*int32)(unsafe.Add(a, uint32(d+dC)))
	R = d + aR
	bW = int64(*(*uint8)(unsafe.Add(a, uint32(R)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = bW
	jg = *(*float64)(unsafe.Add(a, uint32(R)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = jg
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = base.F64_convert_i32_u(aR)
	bX = int64(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[32]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = bX
	jh = *(*float64)(unsafe.Add(a, uint32(R)+uint32(_consts[33])))
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = jh
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = bW
	fx = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = fx
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = Z
	fy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = fz
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = bX
	fA = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = fA
	Fn9876(m, b+2160, b+1424, b+1408, b+1392, b+1376)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = bY
	fB = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = fB
	bZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = bZ
	b0 = bY & 4294967295
	if b0 == 72 {
		goto au
	}
	fC = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = fD
	Fn9115(m, b+2160, b+1360)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = b1
	Fn10116(m, b+1344)
	a = m.M
au:
	aS = aM + 8024
	ji = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	aT = base.I32_trunc_sat_f64_u(ji)
	ag = d + aT
	aU = b + 1712
	aV = 0
	f = aV
	aa = 0
	ah = aV
F:
	if b0 != 72 {
		goto av
	}
	aW = *(*int32)(unsafe.Add(a, uint32(ag)))
	if aW <= f {
		goto k
	}
	if uint32(aW) <= uint32(f) {
		goto l
	}
	dF = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if uint32(dF) <= uint32(f) {
		goto l
	}
	dG = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	t = *(*int64)(unsafe.Add(a, uint32(d+dG+f<<3)))
	if t == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(t) {
		goto aw
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = t
m:
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = b6
	fN = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = fN
	if base.I32_wrap_i64(b6) != 0 {
		goto ax
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = base.F64_convert_i32_u(aT)
	b7 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = b7
	fO = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = fO
	Fn9424(m, b+2160, b+1280, f)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	fP = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = fQ
ax:
	G = b + 2448
	H = f + 1
n:
	fR = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = fR
	b8 = *(*int64)(unsafe.Add(a, uint32(G)+8))
	at = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = b8
	dd = *(*float64)(unsafe.Add(a, uint32(b)+2464))
	p = base.I32_wrap_i64(b8)
	if uint32(p+-80) < 12 {
		av = at
		goto G
	}
	b9 = 0
	if p == 72 {
		ab = b9
		goto H
	}
	if p == 195 {
		ab = b9
		goto H
	}
	fS = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = fT
	Fn9115(m, b+2160, b+1264)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ca
	Fn10116(m, b+1248)
	a = m.M
	jl = *(*float64)(unsafe.Add(a, uint32(b)+2448))
	a0 = base.I32_trunc_sat_f64_u(jl)
	au = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	cc = au & 4294967295
	if cc != 0 {
		goto I
	}
	if a0 != 0 {
		goto I
	}
	ab = au
H:
	if p != 72 {
		av = ab
		goto G
	}
	a1 = base.I32_trunc_sat_f64_u(dd)
	aj = d + a1
	dP = *(*int32)(unsafe.Add(a, uint32(aj)))
	if dP == 0 {
		goto o
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	if dQ == 0 {
		goto o
	}
	dR = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	v = *(*int64)(unsafe.Add(a, uint32(d+dR)))
	if v == 0 {
		goto o
	}
	if 18444492273895866367 < uint64(v) {
		goto ay
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = v
p:
	ck = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = ck
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = f8
	if base.I32_wrap_i64(ck) != 0 {
		goto az
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = base.F64_convert_i32_u(a1)
	cl = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cl
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = f9
	Fn9424(m, b+2160, b+1232, 0)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = gb
az:
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = gd
	aw = ab
J:
	cm = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = cm
	if p != 72 {
		goto aA
	}
	a3 = base.I32_trunc_sat_f64_u(dd)
	ak = d + a3
	dX = *(*int32)(unsafe.Add(a, uint32(ak)))
	if uint32(dX) < 2 {
		goto q
	}
	dY = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if uint32(dY) <= 1 {
		goto q
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	w = *(*int64)(unsafe.Add(a, uint32(d+dZ)+8))
	if w == 0 {
		goto q
	}
	if 18444492273895866367 < uint64(w) {
		goto aB
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = w
r:
	ct = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = ct
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = gm
	if base.I32_wrap_i64(ct) != 0 {
		goto aC
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = base.F64_convert_i32_u(a3)
	cu = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cu
	gn = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = gn
	Fn9424(m, b+2160, b+1056, 1)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = gq
aC:
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = gs
K:
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = gu
	a5 = 0
	cv = aw
aD:
	if cv != 0 {
		goto aE
	}
	if a5 == 0 {
		goto aF
	}
aE:
	Fn10117(m)
	a = m.M
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = gw
	Fn9116(m, b+2160, b+1040)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
aF:
	gx = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = gy
	Fn10157(m, b+2160, b+1024, 889128, 2603256)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	if gB&4294967167 != 67 {
		goto aG
	}
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = gD
aH:
	cw = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = cx
	*(*int64)(unsafe.Add(a, uint32(aU))) = cx
	*(*int64)(unsafe.Add(a, uint32(aU)+8)) = cw
	cy = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = 4664559333583880192
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = 0
	Fn10143(m, b+2336, 3, b+1696)
	a = m.M
	a6 = 0
	a7 = Fn10106(m, a6, 2)
	a = m.M
	a8 = d + a7
	*(*int32)(unsafe.Add(a, uint32(a8))) = a6
	de = base.F64_convert_i32_u(a7)
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = de
	cz = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cz
	gG = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = gI
	Fn9212(m, b+2160, b+992, b+976)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = de
	d7 = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	if d7 == 0 {
		goto aI
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cA
	Fn10157(m, b+2160, b+960, 97256, 6065016)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = gJ
	jm = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = jm
	if ah&1 != 0 {
		cD = aa
		goto aJ
	}
	cC = 6
	d9 = Fn10113(m, aS, B)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = cC
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = base.F64_convert_i32_u(d9)
	cD = cC
aJ:
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = gP
	Fn9870(m, b+2304, b+944, b+928, b+912)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	ax = cD
aK:
	cE = int64(*(*uint32)(unsafe.Add(a, uint32(b)+2392)))
	ed = *(*int32)(unsafe.Add(a, uint32(b)+2344))
	if ed != 1 {
		goto aL
	}
	al = base.I32_wrap_i64(cE)
	if al == 72 {
		goto aM
	}
	if al == 81 {
		goto aN
	}
	if al != 0 {
		goto aO
	}
	Fn10017(m, 42, 96824)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = fp
	Fn9207(m, b+2160, b+1472)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = fr
	je = *(*float64)(unsafe.Add(a, uint32(b)+2480))
	af = d + base.I32_trunc_sat_f64_u(je)
	dx = *(*int32)(unsafe.Add(a, uint32(af)))
	if uint32(dx) < 3 {
		goto s
	}
	dy = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if uint32(dy) <= 2 {
		goto s
	}
	dz = *(*int32)(unsafe.Add(a, uint32(af)+4))
	s = *(*int64)(unsafe.Add(a, uint32(d+dz)+16))
	if s == 0 {
		goto s
	}
	if 18444492273895866367 < uint64(s) {
		goto aP
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = s
t:
	bV = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	if 1 < uint64(bV+-1) {
		goto aQ
	}
	c9 = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	da = float64(0)
	if base.F64_gt(c9, da)|base.F64_lt(c9, da) != 1 {
		g = e
		goto f
	}
	goto c
X:
	if r&4398046511104 != 0 {
		aP = b + 2160
		*(*int64)(unsafe.Add(a, uint32(aP)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aP))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto e
s:
	bU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = bU
	goto t
aP:
	if s&4398046511104 != 0 {
		aQ = b + 2064
		*(*int64)(unsafe.Add(a, uint32(aQ)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aQ))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto t
aQ:
	if bV == 0 {
		g = e
		goto f
	}
	fs = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = ft
	dA = Fn10003(m, b+1456)
	a = m.M
	if dA == 0 {
		g = e
		goto f
	}
	goto c
aR:
	Fn10017(m, 42, 96824)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	b5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = b5
	goto m
k:
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	if fK != 0 {
		goto aS
	}
	jk = *(*float64)(unsafe.Add(a, uint32(b)+2480))
	if base.I32_trunc_sat_f64_u(jk) == 0 {
		goto aT
	}
aS:
	Fn10117(m)
	a = m.M
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = fM
	Fn9116(m, b+2160, b+1296)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
aT:
	m.G0 = b + 4608
	return
av:
	fE = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = fF
	Fn9207(m, b+2160, b+1328)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	fG = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = fH
	jj = *(*float64)(unsafe.Add(a, uint32(b)+2480))
	ai = d + base.I32_trunc_sat_f64_u(jj)
	dI = *(*int32)(unsafe.Add(a, uint32(ai)))
	if uint32(dI) < 3 {
		goto u
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if uint32(dJ) <= 2 {
		goto u
	}
	dK = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	u = *(*int64)(unsafe.Add(a, uint32(d+dK)+16))
	if u == 0 {
		goto u
	}
	if 18444492273895866367 < uint64(u) {
		goto aU
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = u
v:
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	if 1 < uint64(b4+-1) {
		goto aV
	}
	db = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	dc = float64(0)
	if base.F64_gt(db, dc)|base.F64_lt(db, dc) != 1 {
		G = b + 2224
		H = f
		goto n
	}
	goto k
aw:
	if t&4398046511104 != 0 {
		aX = b + 2160
		*(*int64)(unsafe.Add(a, uint32(aX)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aX))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = int64(uint64(t)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto m
u:
	b3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = b3
	goto v
aU:
	if u&4398046511104 != 0 {
		aY = b + 1840
		*(*int64)(unsafe.Add(a, uint32(aY)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aY))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = int64(uint64(u)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto v
aV:
	aZ = b + 2224
	if b4 == 0 {
		G = aZ
		H = f
		goto n
	}
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = fJ
	dL = Fn10003(m, b+1312)
	a = m.M
	if dL == 0 {
		G = aZ
		H = f
		goto n
	}
	goto k
o:
	cj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = cj
	goto p
I:
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = f3
	Fn9207(m, b+2160, b+1216)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = ch
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = f5
	Fn9207(m, b+2160, b+1200)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = f7
	a5 = base.B2i32(cc == 0) | base.B2i32(a0 != 0)
	cv = au
	goto aD
G:
	if p&-129 != 67 {
		goto aW
	}
	cd = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = cd
	ce = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = ce
	fU = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = fV
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ce
	Fn9060(m, b+2160, b+1152, b+1136)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	fW = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = fX
	aw = av
	goto J
ay:
	if v&4398046511104 != 0 {
		a2 = b + 2160
		*(*int64)(unsafe.Add(a, uint32(a2)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(a2))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(v)), float64(2.251799813685248e+15))
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = int64(uint64(v)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = base.F64_convert_i32_u(base.I32_wrap_i64(v))
	goto p
aW:
	cf = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = cf
	cg = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = cg
	fY = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = fZ
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cg
	Fn9878(m, b+2160, b+1184, b+1168)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = f1
	aw = av
	goto J
q:
	cs = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = cs
	goto r
aA:
	if p&-129 != 67 {
		goto aX
	}
	co = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = co
	cp = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = cp
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = gf
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cp
	Fn9060(m, b+2160, b+1088, b+1072)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = gh
	goto K
aB:
	if w&4398046511104 != 0 {
		a4 = b + 2160
		*(*int64)(unsafe.Add(a, uint32(a4)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(a4))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(w)), float64(2.251799813685248e+15))
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = int64(uint64(w)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = base.F64_convert_i32_u(base.I32_wrap_i64(w))
	goto r
aX:
	cq = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = cq
	cr = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = cr
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = gj
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cr
	Fn9878(m, b+2160, b+1120, b+1104)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = gl
	goto K
aG:
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = gF
	Fn9072(m, b+2160, b+1008)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	goto aH
aI:
	if aa == 6 {
		goto aY
	}
	eb = Fn10113(m, aS, B)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = base.F64_convert_i32_u(eb)
aY:
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = ac
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = gT
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ac
	Fn8733(m, b+2160, b+896, b+880, b+864)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = gV
	ax = 6
	goto aK
aL:
	if cE == 0 {
		goto aR
	}
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ht
	Fn9292(m, b+2160, b+848, b+832, b+816)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = cG
	f = H
	aa = ax
	ah = 1
	goto F
w:
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = ay
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = aG
	f = H
	aa = ax
	ah = 1
	goto F
aO:
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = hm
	Fn9292(m, b+2160, b+704, b+688, b+672)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	ju = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	aG = ju
	ay = hn
	goto w
aN:
	cF = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	if cF != 1 {
		goto aZ
	}
	jp = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	z = jp
a0:
	L = *(*float64)(unsafe.Add(a, uint32(b)+2336))
	if base.F64_gt(L, float64(-1)) == 0 {
		goto L
	}
	if base.F64_lt(L, float64(4.294967296e+09)) == 0 {
		goto L
	}
	T = base.I32_trunc_sat_f64_u(L)
a1:
	if base.F64_ne(L, base.F64_convert_i32_u(T)) != 0 {
		goto M
	}
	jr = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	bb = d + base.I32_trunc_sat_f64_u(jr)
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	if bc != -1 {
		bj = bc
		goto a2
	}
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = he
	am = b + 784
	ei = 0
	ej = m.G0
	I = ej - 16
	m.G0 = I
	bd = *(*int32)(unsafe.Add(a, _consts[0]))
	js = *(*float64)(unsafe.Add(a, uint32(am)))
	be = bd + base.I32_trunc_sat_f64_u(js)
	ek = *(*int32)(unsafe.Add(a, uint32(be)+4))
	el = *(*int32)(unsafe.Add(a, uint32(be)+8))
	em = *(*int32)(unsafe.Add(a, uint32(ek-el+bd)))
	if em&2147483647 == 2147483646 {
		bi = ei
		goto a3
	}
	hf = *(*int64)(unsafe.Add(a, uint32(am)+8))
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(am)))
	*(*int64)(unsafe.Add(a, uint32(I))) = hg
	bf = Fn9061(m, I)
	a = m.M
	bg = 0
	if bg < bf {
		goto a4
	}
	bh = bg
a5:
	bi = bh
a3:
	m.G0 = I + 16
	bj = bi
a2:
	if uint32(bj) <= uint32(T) {
		goto M
	}
	en = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	if base.F64_lt(base.F64_abs(z), float64(9.223372036854776e+18)) == 0 {
		goto a6
	}
	bl = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(z))
a7:
	*(*uint8)(unsafe.Add(a, uint32(d+en+T)+4)) = uint8(bl)
M:
	jt = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	aG = jt
	ay = cF
	goto w
aM:
	jn = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	K = *(*float64)(unsafe.Add(a, uint32(b)+2336))
	if base.F64_gt(K, float64(-1)) == 0 {
		goto N
	}
	if base.F64_lt(K, float64(4.294967296e+09)) == 0 {
		goto N
	}
	S = base.I32_trunc_sat_f64_u(K)
a8:
	if 2147483646 < uint32(S) {
		goto O
	}
	if base.F64_ne(K, base.F64_convert_i32_u(S)) != 0 {
		goto O
	}
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = gX
	Fn10112(m, base.I32_trunc_sat_f64_u(jn), S, b+720)
	a = m.M
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = gZ
a9:
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	jo = *(*float64)(unsafe.Add(a, uint32(b)+2256))
	aG = jo
	ay = g8
	goto w
N:
	if base.F64_gt(K, float64(0)) != 0 {
		goto ba
	}
	a9 = 0
bb:
	S = a9
	goto a8
ba:
	a9 = -1
	goto bb
O:
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = g5
	Fn9292(m, b+2160, b+768, b+752, b+736)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = g7
	goto a9
aZ:
	eg = *(*int32)(unsafe.Add(a, uint32(b)+2312))
	if eg != 1 {
		goto bc
	}
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = ha
bd:
	jq = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	z = jq
	goto a0
bc:
	hb = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = hc
	Fn9062(m, b+2160, b+800)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	goto bd
L:
	if base.F64_gt(L, float64(0)) != 0 {
		goto be
	}
	ba = 0
bf:
	T = ba
	goto a1
be:
	ba = -1
	goto bf
a4:
	bh = bf
	goto a5
a6:
	if 9218868437227405311 < base.I64_reinterpret_f64(z)&9223372036854775807 {
		bk = 0
		goto bg
	}
	df = float64(4.294967296e+09)
	aF = base.F64_copysign(base.F64_sub(z, base.F64_mul(base.F64_trunc(base.F64_mul(z, float64(2.3283064365386963e-10))), df)), z)
	if base.F64_lt(aF, float64(0)) != 0 {
		goto bh
	}
	dg = aF
bi:
	bk = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dg))
bg:
	bl = bk
	goto a7
bh:
	dg = base.F64_add(aF, df)
	goto bi
g:
	cU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = cU
	goto h
A:
	hF = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = hG
	Fn9207(m, b+2416, b+592)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	hH = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = hK
	Fn9207(m, b+2160, b+576)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = hM
	c6 = aA
	br = base.B2i32(cP == 0) | base.B2i32(bm != 0)
	goto ae
y:
	if q&-129 != 67 {
		goto bj
	}
	cQ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = cQ
	hz = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = hA
	cR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cQ
	Fn9060(m, b+2400, b+528, b+512)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	aC = aB
	goto B
Z:
	if x&4398046511104 != 0 {
		bo = b + 2160
		*(*int64)(unsafe.Add(a, uint32(bo)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bo))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(x)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = int64(uint64(x)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = base.F64_convert_i32_u(base.I32_wrap_i64(x))
	goto h
bj:
	cS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = cS
	cT = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = cT
	hB = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = hC
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cT
	Fn9878(m, b+2160, b+560, b+544)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	hD = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = hE
	aC = aB
	goto B
i:
	c3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = c3
	goto j
ab:
	if q&-129 != 67 {
		goto bk
	}
	cZ = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = cZ
	c0 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = c0
	hR = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = hS
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c0
	Fn9060(m, b+2160, b+464, b+448)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	hT = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = hU
	goto C
ac:
	if y&4398046511104 != 0 {
		bq = b + 2160
		*(*int64)(unsafe.Add(a, uint32(bq)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bq))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(y)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = int64(uint64(y)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = base.F64_convert_i32_u(base.I32_wrap_i64(y))
	goto j
bk:
	c1 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = c1
	c2 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = c2
	hV = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = hW
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c2
	Fn9878(m, b+2160, b+496, b+480)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	hX = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = hY
	goto C
ah:
	U = base.I32_trunc_sat_f64_u(jw)
	goto ai
D:
	ik = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = il
	Fn9162(m, b+2160, b+336, 659008, 6064944)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	goto ak
am:
	*(*uint16)(unsafe.Add(a, uint32(D)+6)) = uint16(bx)
	goto an
ao:
	if c8 == 0 {
		goto E
	}
	iY = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = i3
	Fn9292(m, b+2160, b+176, b+160, b+144)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = i5
	e = g
	j = h
	k = i
	l = 1
	goto b
ar:
	iS = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b))) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = iX
	Fn9292(m, b+2160, b+32, b+16, b)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	e = g
	j = h
	k = i
	l = 1
	goto b
aq:
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	if iJ == 1 {
		A = di
		goto bl
	}
	eX = *(*int32)(unsafe.Add(a, uint32(b)+2248))
	if eX != 1 {
		goto bm
	}
	iK = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = iL
bn:
	jB = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	A = jB
bl:
	O = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	if base.F64_gt(O, float64(-1)) == 0 {
		goto P
	}
	if base.F64_lt(O, float64(4.294967296e+09)) == 0 {
		goto P
	}
	X = base.I32_trunc_sat_f64_u(O)
bo:
	ar = 1
	if base.F64_ne(O, base.F64_convert_i32_u(X)) != 0 {
		e = g
		j = h
		k = i
		l = ar
		goto b
	}
	jC = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	bA = d + base.I32_trunc_sat_f64_u(jC)
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	if bB != -1 {
		bI = bB
		goto bp
	}
	iO = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = iP
	as = b + 112
	eZ = 0
	e0 = m.G0
	J = e0 - 16
	m.G0 = J
	bC = *(*int32)(unsafe.Add(a, _consts[0]))
	jD = *(*float64)(unsafe.Add(a, uint32(as)))
	bD = bC + base.I32_trunc_sat_f64_u(jD)
	e1 = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	e2 = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	e3 = *(*int32)(unsafe.Add(a, uint32(e1-e2+bC)))
	if e3&2147483647 == 2147483646 {
		bH = eZ
		goto bq
	}
	iQ = *(*int64)(unsafe.Add(a, uint32(as)+8))
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(as)))
	*(*int64)(unsafe.Add(a, uint32(J))) = iR
	bE = Fn9061(m, J)
	a = m.M
	bF = 0
	if bF < bE {
		goto br
	}
	bG = bF
bs:
	bH = bG
bq:
	m.G0 = J + 16
	bI = bH
bp:
	if uint32(bI) <= uint32(X) {
		e = g
		j = h
		k = i
		l = ar
		goto b
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	if base.F64_lt(base.F64_abs(A), float64(9.223372036854776e+18)) == 0 {
		goto bt
	}
	bK = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(A))
bu:
	*(*uint8)(unsafe.Add(a, uint32(d+e4+X)+4)) = uint8(bK)
	e = g
	j = h
	k = i
	l = ar
	goto b
ap:
	jA = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	N = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	if base.F64_gt(N, float64(-1)) == 0 {
		goto Q
	}
	if base.F64_lt(N, float64(4.294967296e+09)) == 0 {
		goto Q
	}
	W = base.I32_trunc_sat_f64_u(N)
bv:
	if 2147483646 < uint32(W) {
		goto R
	}
	if base.F64_ne(N, base.F64_convert_i32_u(W)) != 0 {
		goto R
	}
	iz = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = iA
	Fn10112(m, base.I32_trunc_sat_f64_u(jA), W, b+48)
	a = m.M
	iB = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = iC
	e = g
	j = h
	k = i
	l = 1
	goto b
Q:
	if base.F64_gt(N, float64(0)) != 0 {
		goto bw
	}
	by = 0
bx:
	W = by
	goto bv
bw:
	by = -1
	goto bx
R:
	iD = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = iI
	Fn9292(m, b+2224, b+96, b+80, b+64)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	e = g
	j = h
	k = i
	l = 1
	goto b
bm:
	iM = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = iN
	Fn9062(m, b+2160, b+128)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	goto bn
P:
	if base.F64_gt(O, float64(0)) != 0 {
		goto by
	}
	bz = 0
bz:
	X = bz
	goto bo
by:
	bz = -1
	goto bz
br:
	bG = bE
	goto bs
bt:
	if 9218868437227405311 < base.I64_reinterpret_f64(A)&9223372036854775807 {
		bJ = 0
		goto bA
	}
	dj = float64(4.294967296e+09)
	aH = base.F64_copysign(base.F64_sub(A, base.F64_mul(base.F64_trunc(base.F64_mul(A, float64(2.3283064365386963e-10))), dj)), A)
	if base.F64_lt(aH, float64(0)) != 0 {
		goto bB
	}
	dk = aH
bC:
	bJ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dk))
bA:
	bK = bJ
	goto bu
bB:
	dk = base.F64_add(aH, dj)
	goto bC
	goto E
}
func Fn9258(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, sk, sl, b, c, y, cH, d, sm, O, fB, sn, so, P, sp, fC int32
	var dD, sq, fD, Q, sr, fE, fF, ss, st, su, fG, fH, fI, sv, R, fJ int32
	var dE, sw, fK, S, sx, fL, fM, sy, sz, sA, sB, fN, sC, sD, T, sE int32
	var fO, dF, sF, fP, U, sG, fQ, fR, sH, sI, sJ, sK, fS, fT, sL, V int32
	var fU, dG, sM, fV, W, sN, fW, fX, sO, sP, fY, fZ, sQ, sR, X, sS int32
	var f0, dH, sT, f1, Y, sU, f2, f3, sV, sW, sX, sY, f4, f5, sZ, Z int32
	var f6, dI, s0, f7, aa, s1, f8, f9, s2, s3, s4, s5, dJ, cI, cJ, ga int32
	var s6, s7, ab, s8, gb, dK, s9, gc, ac, ta, gd, ge, tb, tc, td, te int32
	var tf, cK, gf, dL, gg, tg, th, gh, gi, ti, gj, gk, tj, tk, tl, gl int32
	var dM, gm, tm, tn, to, gn, tp, tq, tr, gp, dN, gq, gr, ts, gs, tt int32
	var tu, tv, gt, dO, gu, gv, tw, cL, gw, tx, gx, ty, tz, ad, tA, gy int32
	var dP, tB, gz, ae, tC, gA, gB, tD, tE, tF, tG, gC, dQ, gD, tH, af int32
	var gE, dR, tI, gF, ag, tJ, gG, gH, tK, tL, cM, tM, cN, gI, gJ, gK int32
	var gL, tN, ah, gM, gN, gO, gP, tO, gQ, tP, gR, dS, tQ, gS, dT, gT int32
	var tR, tS, ai, tT, gU, dU, tU, gV, aj, tV, gW, gX, tW, tX, tY, tZ int32
	var t0, gY, t1, t2, ak, t3, gZ, dV, t4, g0, al, t5, g1, g2, t6, t7 int32
	var t8, t9, ua, g3, g4, g5, g6, g7, ub, uc, am, ud, g8, dW, ue, g9 int32
	var an, uf, ha, hb, ug, uh, ui, uj, cO, uk, hc, hd, z, dX, ul, um int32
	var un, he, uo, hf, up, uq, hg, ur, ao, us, hh, dY, ut, hi, ap, uu int32
	var hj, hk, uv, uw, ux, hl, uy, uz, A, dZ, hm, hn, ho, hp, uA, uB int32
	var aq, uC, hq, d0, uD, hr, ar, uE, hs, ht, uF, uG, hu, uH, as, hv int32
	var B, uI, uJ, uK, hw, uL, hx, hy, hz, hA, uM, uN, at, uO, hB, d1 int32
	var uP, hC, au, uQ, hD, hE, uR, uS, hF, hG, uT, hH, d2, uU, uV, hI int32
	var uW, uX, av, uY, hJ, d3, uZ, hK, aw, u0, hL, hM, u1, u2, u3, hN int32
	var u4, hO, hP, u5, ax, hQ, d4, u6, hR, ay, u7, hS, hT, u8, u9, hU int32
	var hV, hW, va, vb, az, vc, hX, d5, vd, hY, aA, ve, hZ, h0, vf, vg int32
	var vh, vi, h1, h2, vj, aB, h3, d6, vk, h4, aC, vl, h5, h6, vm, vn int32
	var h7, h8, vo, aD, vp, h9, d7, vq, ia, aE, vr, ib, ic, vs, vt, vu int32
	var vv, id, vw, ie, vx, vy, aF, vz, ig, d8, vA, ih, aG, vB, ii, ij int32
	var vC, vD, vE, vF, ik, il, vG, aH, im, d9, vH, in, aI, vI, io, ip int32
	var vJ, vK, iq, ir, vL, aJ, vM, is, ea, vN, it, aK, vO, iu, iv, vP int32
	var vQ, vR, iw, vS, vT, ix, vU, iy, vV, iz, iA, cP, iB, vW, vX, aL int32
	var vY, iC, eb, vZ, iD, aM, v0, iE, iF, v1, v2, v3, v4, iG, iH, v5 int32
	var aN, iI, ec, v6, iJ, aO, v7, iK, iL, v8, v9, wa, iM, wb, iN, iO int32
	var wc, aP, iP, ed, wd, iQ, aQ, we, iR, iS, wf, wg, wh, ee, iT, wi int32
	var iU, cQ, iV, wj, aR, wk, iW, ef, wl, iX, aS, wm, iY, iZ, wn, wo int32
	var wp, wq, i0, wr, i1, ws, wt, aT, wu, i2, eg, wv, i3, aU, ww, i4 int32
	var i5, wx, wy, wz, wA, wB, i6, i7, cR, wC, wD, wE, wF, i8, wG, i9 int32
	var ja, aV, cS, jb, cT, eh, jc, ei, wH, jd, wI, je, jf, cU, jg, wJ int32
	var wK, aW, wL, jh, ej, wM, ji, aX, wN, jj, jk, wO, wP, wQ, wR, ek int32
	var jl, wS, aY, jm, el, wT, jn, aZ, wU, jo, jp, wV, wW, wX, wY, jq int32
	var jr, cV, js, wZ, a0, w0, jt, em, w1, ju, a1, w2, jv, jw, w3, w4 int32
	var w5, w6, w7, jx, w8, w9, a2, xa, jy, en, xb, jz, a3, xc, jA, jB int32
	var xd, xe, xf, xg, xh, jC, cW, jD, xi, a4, xj, jE, eo, xk, jF, a5 int32
	var xl, jG, jH, xm, xn, xo, xp, jI, jJ, cX, xq, xr, xs, jK, jL, xt int32
	var jM, jN, cY, xu, xv, xw, jO, ep, xx, jP, jQ, jR, eq, jS, jT, cZ int32
	var er, jU, jV, jW, jX, jY, jZ, xy, xz, c0, k, o, q, xA, xB, es int32
	var j0, xC, xD, j1, j2, C, j3, et, j4, c1, xE, xF, j5, xG, j6, j7 int32
	var xH, xI, j8, c2, j9, xJ, xK, xL, ka, eu, kb, xM, xN, xO, kc, xP int32
	var xQ, kd, ev, ke, xR, xS, xT, kf, xU, xV, kg, ew, kh, ki, xW, kj int32
	var kk, kl, km, xX, xY, kn, ex, ko, kp, xZ, kq, x0, x1, kr, ey, ks int32
	var kt, x2, ku, kv, x3, x4, x5, kw, ez, kx, x6, x7, x8, ky, x9, kz int32
	var ya, yb, yc, kA, eA, kB, yd, ye, yf, kC, yg, yh, yi, kD, eB, kE int32
	var yj, yk, yl, kF, ym, yn, yo, kG, eC, kH, yp, yq, yr, c3, kI, ys int32
	var yt, a6, yu, kJ, eD, yv, kK, a7, yw, kL, kM, yx, yy, yz, kN, kO int32
	var yA, a8, kP, eE, yB, kQ, a9, yC, kR, kS, yD, yE, kT, kU, kV, kW int32
	var kX, yF, yG, ba, yH, kY, eF, yI, kZ, bb, yJ, k0, k1, yK, yL, k2 int32
	var eG, k3, yM, yN, yO, k4, eH, k5, k6, yP, yQ, k7, eI, eJ, k8, yR int32
	var k9, yS, yT, bc, yU, la, eK, yV, lb, bd, yW, lc, ld, yX, yY, c4 int32
	var yZ, c5, le, lf, lg, lh, y0, be, li, lj, lk, ll, y1, lm, y2, ln int32
	var eL, y3, lo, eM, c6, y4, lp, y5, lq, lr, l, c7, y6, c8, r, c9 int32
	var y7, ls, y8, y9, za, lt, lu, eN, eO, lv, da, lw, zb, lx, eP, ly int32
	var zc, lz, lA, eQ, lB, lC, lD, zd, ze, lE, lF, lG, D, t, lH, zf int32
	var zg, zh, lI, eR, lJ, zi, zj, zk, lK, zl, zm, zn, lL, eS, lM, zo int32
	var zp, zq, lN, zr, zs, lO, e, zt, eT, lP, lQ, zu, zv, zw, lR, zx int32
	var zy, lS, f, zz, eU, lT, lU, zA, zB, zC, lV, zD, zE, eV, zF, lW int32
	var eW, zG, zH, zI, lX, zJ, zK, zL, lY, eX, lZ, zM, zN, zO, l3, l4 int32
	var zP, zQ, l5, eY, l6, l7, zR, l8, zS, zT, zU, l9, eZ, ma, mb, zV int32
	var zW, zX, zY, e0, zZ, db, p, z0, mc, z1, md, me, u, mf, z2, z3 int32
	var bf, z4, mg, e1, z5, mh, bg, z6, mi, mj, z7, z8, z9, Aa, mk, ml int32
	var Ab, bh, mm, e2, Ac, mn, bi, Ad, mo, mp, Ae, Af, mq, mr, ms, dc int32
	var Ag, Ah, Ai, mt, Aj, Ak, bj, Al, mu, e3, Am, mv, bk, An, mw, mx int32
	var Ao, Ap, Aq, my, mz, mA, Ar, bl, mB, e4, As, mC, bm, At, mD, mE int32
	var Au, Av, mF, mG, Aw, bn, Ax, mH, e5, Ay, mI, bo, Az, mJ, mK, AA int32
	var AB, AC, mL, AD, mM, mN, AE, bp, mO, e6, AF, mP, bq, AG, mQ, mR int32
	var AH, AI, mS, mT, mU, mV, mW, mX, mY, AJ, AK, br, AL, mZ, e7, AM int32
	var m0, bs, AN, m1, m2, AO, AP, m3, m4, dd, m5, AQ, bt, AR, m6, e8 int32
	var AS, m7, bu, AT, m8, m9, AU, AV, AW, AX, AY, na, AZ, A0, A1, nb int32
	var e9, nc, A2, A3, A4, nd, A5, A6, ne, fa, nf, ng, A7, nh, A8, A9 int32
	var Ba, ni, fb, nj, Bb, Bc, Bd, nk, Be, Bf, nl, g, Bg, fc, nm, nn int32
	var Bh, Bi, Bj, no, Bk, Bl, Bm, np, fd, nq, Bn, Bo, Bp, nr, Bq, Br int32
	var ns, fe, nt, nu, Bs, nv, Bt, Bu, nw, h, Bv, ff, nx, ny, Bw, Bx int32
	var By, nz, Bz, BA, bv, BB, nA, fg, BC, nB, bw, BD, nC, nD, BE, BF int32
	var BG, BH, nE, nF, BI, bx, nG, fh, BJ, nH, by, BK, nI, nJ, BL, BM int32
	var nK, nL, nM, BN, bz, BO, nN, fi, BP, nO, bA, BQ, nP, nQ, BR, BS int32
	var nR, BT, BU, nS, BV, BW, bB, BX, nT, fj, BY, nU, bC, BZ, nV, nW int32
	var B0, B1, B2, B3, nX, nY, B4, bD, nZ, fk, B5, n0, bE, B6, n1, n2 int32
	var B7, B8, n3, n4, B9, bF, Ca, n5, fl, Cb, n6, bG, Cc, n7, n8, Cd int32
	var Ce, Cf, Cg, n9, oa, Ch, bH, ob, fm, Ci, oc, bI, Cj, od, oe, Ck int32
	var Cl, of, og, oh, Cm, bJ, Cn, oi, fn, Co, oj, bK, Cp, ok, ol, Cq int32
	var Cr, om, on, oo, Cs, op, de, oq, Ct, bL, Cu, or, fo, Cv, os, bM int32
	var Cw, ot, ou, Cx, Cy, Cz, CA, ov, CB, CC, CD, ow, fp, ox, CE, CF int32
	var CG, oy, CH, CI, oz, fq, oA, oB, CJ, oC, oD, CK, CL, oE, i, CM int32
	var fr, oF, oG, CN, CO, CP, oH, oI, df, CQ, CR, CS, CT, CU int32
	var s, CV, oJ, CW, oK, CX, oL, CY, oM, CZ, oN, C0, oO, C1, oP, oQ int64
	var oR, oS, C2, oT, C3, oU, dg, C4, oV, C5, oW, dh, C6, C7, C8, oX int64
	var E, oY, C9, Da, Db, Dc, oZ, Dd, o0, F, o1, De, Df, Dg, Dh, o2 int64
	var Di, o3, Dj, o4, Dk, o5, Dl, o6, Dm, o7, Dn, o8, Do, o9, Dp, pa int64
	var pb, pc, Dq, pd, Dr, pe, Ds, pf, di, Dt, Du, Dv, pg, Dw, ph, pi int64
	var Dx, dj, Dy, Dz, DA, DB, pj, pk, pl, pm, DC, pn, DD, po, dk, DE int64
	var DF, DG, pp, DH, pq, dl, DI, DJ, DK, pr, ps, DL, dm, DM, DN, DO int64
	var DP, pt, DQ, dn, DR, DS, DT, DU, pu, pv, pw, px, py, pz, pA, pB int64
	var pC, DV, pD, DW, pE, DX, pF, pG, DY, pH, do, pI, pJ, pK, pL, dp int64
	var DZ, D0, pM, dq, D1, D2, pN, pO, pP, pQ, pR, pS, pT, D3, pU, D4 int64
	var pV, pW, D5, dr, D6, D7, D8, D9, Ea, pX, Eb, pY, Ec, pZ, Ed, p0 int64
	var Ee, p1, ds, Ef, Eg, Eh, p2, p3, p4, p5, dt, Ei, Ej, p6, p7, p8 int64
	var du, Ek, El, p9, Em, qa, En, qb, Eo, qc, Ep, qd, Eq, qe, Er, qf int64
	var Es, qg, Et, qh, dv, Eu, Ev, Ew, qi, qj, qk, dw, Ex, Ey, ql, qm int64
	var Ez, dx, EA, EB, EC, ED, qn, qo, qp int64
	var EE, bN, qq, qr, EF, bO, qs, qt, EG, bP, qu, qv, EH, bQ, qw, qx float64
	var EI, bR, qy, qz, EJ, bS, qA, qB, EK, bT, qC, qD, EL, EM, EN, EO float64
	var EP, EQ, ER, ES, bU, qE, qF, ET, bV, qG, qH, EU, EV, fs, EW, qI float64
	var qJ, bW, qK, qL, EX, bX, qM, qN, EY, qO, G, bY, qP, qQ, EZ, E0 float64
	var ft, fu, E1, H, E2, bZ, qR, qS, E3, fv, b0, qT, qU, E4, dy, fw float64
	var E5, n, b1, qV, qW, E6, qX, b2, qY, qZ, E7, b3, q0, q1, E8, b4 float64
	var q2, q3, E9, b5, q4, q5, Fa, b6, q6, q7, Fb, Fc, b7, q8, q9, Fd float64
	var b8, ra, rb, Fe, b9, rc, rd, Ff, Fg, I, ca, re, rf, Fh, cb, rg float64
	var rh, Fi, cc, ri, rj, Fj, Fk, dz, cd, rk, rl, Fl, Fm, ce, rm, rn float64
	var Fn, Fo, Fp, J, Fq, ro, Fr, Fs, K, cf, rp, rq, Ft, cg, rr, rs float64
	var Fu, Fv, dA, ch, rt, ru, Fw, ci, rv, rw, Fx, Fy, cj, rx, ry, Fz float64
	var FA, FB, dB, FC, FD, FE, FF, FG, FH, FI, FJ, FK, v, FL, FM, FN float64
	var FO, FP, FQ, FR, ck, rz, rA, FS, cl, rB, rC, FT, w, cm, rD, rE float64
	var FU, FV, FW, FX, FY, cn, rF, rG, FZ, F0, fx, F1, rH, rI, F2, L float64
	var F3, F4, F5, co, F6, F7, F8, F9, Ga, Gb, Gc, Gd, Ge, Gf, Gg, cp float64
	var rJ, fy, dC, Gh, N, cq, rK, rL, Gi, cr, rM, rN, Gj, Gk, fz, cs float64
	var rO, rP, Gl, ct, rQ, rR, Gm, cu, rS, rT, Gn, cv, rU, rV, Go, rW float64
	var rX, x, cw, rY, rZ, Gp, Gq, cx, r0, r1, Gr, Gs, Gt, Gu, Gv, Gw float64
	var Gx, Gy, Gz, GA, cy, r2, r3, GB, cz, r4, r5, GC, cA, r6, r7, GD float64
	var cB, r8, r9, GE, cC, sa, sb, GF, cD, sc, sd, GG, cE, se, sf, GH float64
	var cF, sg, sh, GI, GJ, cG, si, sj, GK, GL, GM, GN, GO, GP, fA float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = sk, sn, ss, st, sy, sz, sC, sH, sI, sO, sP, sQ, sV, sW, s2, s3
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = s6, tb, tc, tk, tp, tt, ty, tD, tE, tK, tL, tR, tW, tX, t1, t6
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = t7, ub, ug, uh, up, uv, uw, uy, uA, uF, uM, uR, uS, uW, u1, u2
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = u4, u8, u9, va, vf, vg, vm, vn, vs, vt, vx, vC, vD, vJ, vK, vP
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = vQ, vW, v1, v2, v8, v9, wf, wg, wn, ws, wx, wy, wJ, wO, wP, wV
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = wW, w3, w8, xd, xe, xm, xA, xK, xP, xU, xX, x0, x4, yb, yh, yn
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ys, yx, yy, yD, yE, yF, yK, yM, yQ, yS, yX, yY, y6, zg, zl, zD
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = zK, zP, zT, zY, zZ, z2, z7, z8, Ae, Af, Aj, Ao, Ap, Au, Av, AA
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = AB, AH, AI, AJ, AO, AP, AU, A0, A5, A8, Bl, Bq, Bz, BE, BF, BL
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = BM, BR, BS, BV, B0, B1, B7, B8, Cd, Ce, Ck, Cl, Cq, Cr, Cs, Cx
	_, _ = CC, CH
	j = l2
	sk = 0
	s = 0
	sl = m.G0
	b = sl - 864
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = s
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	y = c + l1*24
	EE = *(*float64)(unsafe.Add(a, _consts[34]))
	cH = base.I32_trunc_sat_f64_u(EE)
	d = y + cH
	sm = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch sm {
	case 0:
		goto a
	case 1:
		goto bH
	case 2:
		goto bI
	case 3:
		goto bJ
	case 4:
		goto bK
	case 5:
		goto bL
	case 6:
		goto bM
	case 7:
		goto bN
	case 8:
		goto bO
	case 9:
		goto bP
	default:
	}
	xz = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	c0 = xz & 1
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	o = *(*int32)(unsafe.Add(a, uint32(d)+4))
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	xA = 0
	xB = *(*int32)(unsafe.Add(a, _consts[0]))
	FF = *(*float64)(unsafe.Add(a, _consts[34]))
	es = xB + q*24 + base.I32_trunc_sat_f64_u(FF)
	j0 = int32(*(*uint8)(unsafe.Add(a, uint32(es))))
	switch j0 + -1 {
	case 0:
		goto bQ
	case 1:
		goto bR
	case 2:
		j2 = j0
		goto bS
	default:
	}
	j2 = 0
bS:
	C = j2
l:
	if C == 0 {
		goto h
	}
	if c0 == 0 {
		goto h
	}
	if 65534 < k {
		goto h
	}
	if 65534 < o {
		goto h
	}
	if C != 2 {
		goto bT
	}
	j3 = c + q*24 + cH
	et = *(*int32)(unsafe.Add(a, uint32(j3)+4))
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)+8))
	switch j4 + -1 {
	case 0:
		goto bU
	case 1:
		goto bV
	default:
	}
d:
	ky = 0
	FO = *(*float64)(unsafe.Add(a, _consts[35]))
	x9 = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(FO)+(j4+et)<<3+-4)))
	if 255 < x9 {
		goto bW
	}
	kz = b + 848
	ya = 8
	yb = 0
	yc = m.G0
	kA = 16
	eA = yc - kA
	m.G0 = eA
	kB = 1
	Fn8830(m, eA, kB)
	a = m.M
	yd = *(*int32)(unsafe.Add(a, _consts[0]))
	FP = *(*float64)(unsafe.Add(a, _consts[36]))
	ye = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*uint8)(unsafe.Add(a, uint32(yd+base.I32_trunc_sat_f64_u(FP)+ye))) = uint8(ya)
	pA = 0
	*(*int64)(unsafe.Add(a, uint32(kz))) = pA
	*(*int64)(unsafe.Add(a, uint32(kz)+8)) = pA
	yf = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[37])) = yf + kB
	m.G0 = eA + kA
	c3 = ky
i:
	kI = b + 848
	ys = 0
	yt = m.G0
	a6 = yt - 16
	m.G0 = a6
	yu = *(*int32)(unsafe.Add(a, _consts[37]))
	kJ = yu + 1
	eD = *(*int32)(unsafe.Add(a, _consts[38]))
	if kJ <= eD {
		goto bX
	}
	if eD != 0 {
		goto bY
	}
	ck = float64(4096)
bZ:
	if base.F64_gt(ck, float64(-2.147483649e+09)) == 0 {
		goto m
	}
	if base.F64_lt(ck, float64(2.147483648e+09)) == 0 {
		goto m
	}
	kK = base.I32_trunc_sat_f64_s(ck)
b0:
	a7 = kK
b1:
	if a7 < kJ {
		a7 = a7 << 1
		goto b1
	}
	Fn8829(m, a6, a7)
	a = m.M
	DV = *(*int64)(unsafe.Add(a, uint32(a6)+8))
	rz = *(*float64)(unsafe.Add(a, uint32(a6)))
	rA = *(*float64)(unsafe.Add(a, _consts[36]))
	if base.F64_eq(rA, float64(0)) != 0 {
		goto n
	}
	yw = 0
	kL = *(*int32)(unsafe.Add(a, _consts[37]))
	if kL == yw {
		goto n
	}
	kM = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, kM+base.I32_trunc_sat_f64_u(rz), kM+base.I32_trunc_sat_f64_u(rA), kL)
n:
	*(*int64)(unsafe.Add(a, _consts[39])) = DV
	yx = 0
	*(*float64)(unsafe.Add(a, _consts[36])) = rz
	*(*int32)(unsafe.Add(a, _consts[38])) = a7
bX:
	pD = 0
	*(*int64)(unsafe.Add(a, uint32(kI)+8)) = pD
	*(*int64)(unsafe.Add(a, uint32(kI))) = pD
	m.G0 = a6 + 16
	yy = 0
	FS = *(*float64)(unsafe.Add(a, _consts[36]))
	yz = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(FS)+yz))) = uint8(j)
	kN = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[37])) = kN + 1
	kO = b + 848
	yA = m.G0
	a8 = yA - 16
	m.G0 = a8
	kP = kN + 3
	eE = *(*int32)(unsafe.Add(a, _consts[38]))
	if kP <= eE {
		goto b2
	}
	if eE != 0 {
		goto b3
	}
	cl = float64(4096)
b4:
	if base.F64_gt(cl, float64(-2.147483649e+09)) == 0 {
		goto o
	}
	if base.F64_lt(cl, float64(2.147483648e+09)) == 0 {
		goto o
	}
	kQ = base.I32_trunc_sat_f64_s(cl)
b5:
	a9 = kQ
b6:
	if a9 < kP {
		a9 = a9 << 1
		goto b6
	}
	Fn8829(m, a8, a9)
	a = m.M
	DW = *(*int64)(unsafe.Add(a, uint32(a8)+8))
	rB = *(*float64)(unsafe.Add(a, uint32(a8)))
	rC = *(*float64)(unsafe.Add(a, _consts[36]))
	if base.F64_eq(rC, float64(0)) != 0 {
		goto p
	}
	yC = 0
	kR = *(*int32)(unsafe.Add(a, _consts[37]))
	if kR == yC {
		goto p
	}
	kS = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, kS+base.I32_trunc_sat_f64_u(rB), kS+base.I32_trunc_sat_f64_u(rC), kR)
p:
	*(*int64)(unsafe.Add(a, _consts[39])) = DW
	yD = 0
	*(*float64)(unsafe.Add(a, _consts[36])) = rB
	*(*int32)(unsafe.Add(a, _consts[38])) = a9
b2:
	pE = 0
	*(*int64)(unsafe.Add(a, uint32(kO)+8)) = pE
	*(*int64)(unsafe.Add(a, uint32(kO))) = pE
	m.G0 = a8 + 16
	yE = 0
	kT = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[37])) = kT + 2
	FT = *(*float64)(unsafe.Add(a, _consts[36]))
	*(*uint16)(unsafe.Add(a, uint32(kT+(c+base.I32_trunc_sat_f64_u(FT))))) = uint16(o)
	if k == -1 {
		goto b7
	}
	w = base.F64_convert_i32_s(k)
b8:
	if base.F64_gt(w, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(w, float64(2.147483648e+09)) == 0 {
		goto q
	}
	kW = base.I32_trunc_sat_f64_s(w)
b9:
	kX = b + 848
	yF = 0
	yG = m.G0
	ba = yG - 16
	m.G0 = ba
	yH = *(*int32)(unsafe.Add(a, _consts[37]))
	kY = yH + 2
	eF = *(*int32)(unsafe.Add(a, _consts[38]))
	if kY <= eF {
		goto ca
	}
	if eF != 0 {
		goto cb
	}
	cm = float64(4096)
cc:
	if base.F64_gt(cm, float64(-2.147483649e+09)) == 0 {
		goto r
	}
	if base.F64_lt(cm, float64(2.147483648e+09)) == 0 {
		goto r
	}
	kZ = base.I32_trunc_sat_f64_s(cm)
cd:
	bb = kZ
ce:
	if bb < kY {
		bb = bb << 1
		goto ce
	}
	Fn8829(m, ba, bb)
	a = m.M
	DX = *(*int64)(unsafe.Add(a, uint32(ba)+8))
	rD = *(*float64)(unsafe.Add(a, uint32(ba)))
	rE = *(*float64)(unsafe.Add(a, _consts[36]))
	if base.F64_eq(rE, float64(0)) != 0 {
		goto s
	}
	yJ = 0
	k0 = *(*int32)(unsafe.Add(a, _consts[37]))
	if k0 == yJ {
		goto s
	}
	k1 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, k1+base.I32_trunc_sat_f64_u(rD), k1+base.I32_trunc_sat_f64_u(rE), k0)
s:
	*(*int64)(unsafe.Add(a, _consts[39])) = DX
	yK = 0
	*(*float64)(unsafe.Add(a, _consts[36])) = rD
	*(*int32)(unsafe.Add(a, _consts[38])) = bb
ca:
	pF = 0
	*(*int64)(unsafe.Add(a, uint32(kX)+8)) = pF
	*(*int64)(unsafe.Add(a, uint32(kX))) = pF
	m.G0 = ba + 16
	yL = 0
	k2 = *(*int32)(unsafe.Add(a, _consts[37]))
	eG = k2 + 2
	*(*int32)(unsafe.Add(a, _consts[37])) = eG
	FU = *(*float64)(unsafe.Add(a, _consts[36]))
	*(*uint16)(unsafe.Add(a, uint32(k2+(c+base.I32_trunc_sat_f64_u(FU))))) = uint16(kW)
	if c3 == yL {
		goto cf
	}
	k3 = b + 848
	yM = 0
	FV = *(*float64)(unsafe.Add(a, _consts[34]))
	yN = *(*int32)(unsafe.Add(a, uint32(c+q*24+base.I32_trunc_sat_f64_u(FV))+4))
	yO = m.G0
	k4 = 16
	eH = yO - k4
	m.G0 = eH
	k5 = 2
	Fn8830(m, eH, k5)
	a = m.M
	pG = 0
	*(*int64)(unsafe.Add(a, uint32(k3))) = pG
	*(*int64)(unsafe.Add(a, uint32(k3)+8)) = pG
	k6 = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[37])) = k6 + k5
	yP = *(*int32)(unsafe.Add(a, _consts[0]))
	FW = *(*float64)(unsafe.Add(a, _consts[36]))
	*(*uint16)(unsafe.Add(a, uint32(k6+(yP+base.I32_trunc_sat_f64_u(FW))))) = uint16(yN)
	m.G0 = eH + k4
a:
	qn = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = qn
	*(*int64)(unsafe.Add(a, uint32(l0))) = qn
	m.G0 = b + 864
	return
t:
	qo = 195
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = qo
	qp = 4676430760628977664
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = qp
	*(*int64)(unsafe.Add(a, uint32(b))) = qp
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = qo
	Fn9243(m, b, b)
	a = m.M
	CU = m.ExcPending
	if CU != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
cg:
	Fn9258(m, b+848, jV, j)
	a = m.M
	CT = m.ExcPending
	if CT != 0 {
		goto b
	}
	goto a
bP:
	if j != 0 {
		goto ch
	}
	jO = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if jO == -1 {
		goto a
	}
	ep = jO
ci:
	Fn9258(m, b+848, ep, 0)
	a = m.M
	xx = m.ExcPending
	if xx != 0 {
		goto b
	}
	FD = *(*float64)(unsafe.Add(a, _consts[34]))
	jP = *(*int32)(unsafe.Add(a, uint32(c+ep*24+base.I32_trunc_sat_f64_u(FD))+16))
	if jP != -1 {
		ep = jP
		goto ci
	}
	goto a
bO:
	wF = 0
	Fp = *(*float64)(unsafe.Add(a, _consts[40]))
	pj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = pj
	pk = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = pk
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = pk
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = pj
	i8 = base.I32_trunc_sat_f64_u(Fp)
	Fn10120(m, b+848, i8, b+656)
	a = m.M
	wG = *(*int32)(unsafe.Add(a, uint32(c+i8)))
	J = base.F64_add(base.F64_convert_i32_u(wG), float64(-1))
	if base.F64_gt(J, float64(-2.147483649e+09)) == wF {
		goto u
	}
	if base.F64_lt(J, float64(2.147483648e+09)) == 0 {
		goto u
	}
	aV = base.I32_trunc_sat_f64_s(J)
cj:
	Fq = *(*float64)(unsafe.Add(a, _consts[34]))
	cS = *(*int32)(unsafe.Add(a, uint32(y+base.I32_trunc_sat_f64_u(Fq))+12))
	if cS != -1 {
		goto ck
	}
	dB = base.F64_convert_i32_s(aV)
cl:
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 72
	FC = *(*float64)(unsafe.Add(a, _consts[40]))
	jM = base.I32_trunc_sat_f64_u(FC)
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(jM)
	if -1 < aV {
		cY = aV
		goto cm
	}
	if base.F64_gt(dB, float64(0)) != 0 {
		goto cn
	}
	jN = 0
co:
	cY = jN
cm:
	if 2147483646 < uint32(cY) {
		goto v
	}
	if base.F64_ne(dB, base.F64_convert_i32_u(cY)) != 0 {
		goto v
	}
	xu = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(xu)
	pt = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = pt
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = pt
	DQ = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = DQ
	Fn10112(m, jM, cY, b+448)
	a = m.M
	goto a
bN:
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	vU = 0
	Fg = *(*float64)(unsafe.Add(a, _consts[40]))
	pb = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = pb
	pc = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = pc
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = pc
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = pb
	iy = base.I32_trunc_sat_f64_u(Fg)
	Fn10120(m, b+848, iy, b+432)
	a = m.M
	vV = *(*int32)(unsafe.Add(a, uint32(c+iy)))
	I = base.F64_add(base.F64_convert_i32_u(vV), float64(-1))
	if base.F64_gt(I, float64(-2.147483649e+09)) == vU {
		goto w
	}
	if base.F64_lt(I, float64(2.147483648e+09)) == 0 {
		goto w
	}
	cP = base.I32_trunc_sat_f64_s(I)
cp:
	iB = b + 848
	vW = 0
	vX = m.G0
	aL = vX - 16
	m.G0 = aL
	vY = *(*int32)(unsafe.Add(a, _consts[37]))
	iC = vY + 1
	eb = *(*int32)(unsafe.Add(a, _consts[38]))
	if iC <= eb {
		goto cq
	}
	if eb != 0 {
		goto cr
	}
	ca = float64(4096)
cs:
	if base.F64_gt(ca, float64(-2.147483649e+09)) == 0 {
		goto x
	}
	if base.F64_lt(ca, float64(2.147483648e+09)) == 0 {
		goto x
	}
	iD = base.I32_trunc_sat_f64_s(ca)
ct:
	aM = iD
cu:
	if aM < iC {
		aM = aM << 1
		goto cu
	}
	Fn8829(m, aL, aM)
	a = m.M
	Dq = *(*int64)(unsafe.Add(a, uint32(aL)+8))
	re = *(*float64)(unsafe.Add(a, uint32(aL)))
	rf = *(*float64)(unsafe.Add(a, _consts[36]))
	if base.F64_eq(rf, float64(0)) != 0 {
		goto y
	}
	v0 = 0
	iE = *(*int32)(unsafe.Add(a, _consts[37]))
	if iE == v0 {
		goto y
	}
	iF = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, iF+base.I32_trunc_sat_f64_u(re), iF+base.I32_trunc_sat_f64_u(rf), iE)
y:
	*(*int64)(unsafe.Add(a, _consts[39])) = Dq
	v1 = 0
	*(*float64)(unsafe.Add(a, _consts[36])) = re
	*(*int32)(unsafe.Add(a, _consts[38])) = aM
cq:
	pd = 0
	*(*int64)(unsafe.Add(a, uint32(iB)+8)) = pd
	*(*int64)(unsafe.Add(a, uint32(iB))) = pd
	m.G0 = aL + 16
	v2 = 0
	Fh = *(*float64)(unsafe.Add(a, _consts[36]))
	v3 = *(*int32)(unsafe.Add(a, _consts[37]))
	v4 = 26
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Fh)+v3))) = uint8(v4)
	iG = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[37])) = iG + 1
	iH = b + 848
	v5 = m.G0
	aN = v5 - 16
	m.G0 = aN
	iI = iG + 2
	ec = *(*int32)(unsafe.Add(a, _consts[38]))
	if iI <= ec {
		goto cv
	}
	if ec != 0 {
		goto cw
	}
	cb = float64(4096)
cx:
	if base.F64_gt(cb, float64(-2.147483649e+09)) == 0 {
		goto z
	}
	if base.F64_lt(cb, float64(2.147483648e+09)) == 0 {
		goto z
	}
	iJ = base.I32_trunc_sat_f64_s(cb)
cy:
	aO = iJ
cz:
	if aO < iI {
		aO = aO << 1
		goto cz
	}
	Fn8829(m, aN, aO)
	a = m.M
	Dr = *(*int64)(unsafe.Add(a, uint32(aN)+8))
	rg = *(*float64)(unsafe.Add(a, uint32(aN)))
	rh = *(*float64)(unsafe.Add(a, _consts[36]))
	if base.F64_eq(rh, float64(0)) != 0 {
		goto A
	}
	v7 = 0
	iK = *(*int32)(unsafe.Add(a, _consts[37]))
	if iK == v7 {
		goto A
	}
	iL = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, iL+base.I32_trunc_sat_f64_u(rg), iL+base.I32_trunc_sat_f64_u(rh), iK)
A:
	*(*int64)(unsafe.Add(a, _consts[39])) = Dr
	v8 = 0
	*(*float64)(unsafe.Add(a, _consts[36])) = rg
	*(*int32)(unsafe.Add(a, _consts[38])) = aO
cv:
	pe = 0
	*(*int64)(unsafe.Add(a, uint32(iH)+8)) = pe
	*(*int64)(unsafe.Add(a, uint32(iH))) = pe
	m.G0 = aN + 16
	v9 = 0
	Fi = *(*float64)(unsafe.Add(a, _consts[36]))
	wa = *(*int32)(unsafe.Add(a, _consts[37]))
	iM = 1
	wb = ix & iM
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Fi)+wa))) = uint8(wb)
	iN = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[37])) = iN + iM
	iO = b + 848
	wc = m.G0
	aP = wc - 16
	m.G0 = aP
	iP = iN + 2
	ed = *(*int32)(unsafe.Add(a, _consts[38]))
	if iP <= ed {
		goto cA
	}
	if ed != 0 {
		goto cB
	}
	cc = float64(4096)
cC:
	if base.F64_gt(cc, float64(-2.147483649e+09)) == 0 {
		goto B
	}
	if base.F64_lt(cc, float64(2.147483648e+09)) == 0 {
		goto B
	}
	iQ = base.I32_trunc_sat_f64_s(cc)
cD:
	aQ = iQ
cE:
	if aQ < iP {
		aQ = aQ << 1
		goto cE
	}
	Fn8829(m, aP, aQ)
	a = m.M
	Ds = *(*int64)(unsafe.Add(a, uint32(aP)+8))
	ri = *(*float64)(unsafe.Add(a, uint32(aP)))
	rj = *(*float64)(unsafe.Add(a, _consts[36]))
	if base.F64_eq(rj, float64(0)) != 0 {
		goto C
	}
	we = 0
	iR = *(*int32)(unsafe.Add(a, _consts[37]))
	if iR == we {
		goto C
	}
	iS = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, iS+base.I32_trunc_sat_f64_u(ri), iS+base.I32_trunc_sat_f64_u(rj), iR)
C:
	*(*int64)(unsafe.Add(a, _consts[39])) = Ds
	wf = 0
	*(*float64)(unsafe.Add(a, _consts[36])) = ri
	*(*int32)(unsafe.Add(a, _consts[38])) = aQ
cA:
	pf = 0
	*(*int64)(unsafe.Add(a, uint32(iO)+8)) = pf
	*(*int64)(unsafe.Add(a, uint32(iO))) = pf
	m.G0 = aP + 16
	wg = 0
	Fj = *(*float64)(unsafe.Add(a, _consts[36]))
	wh = *(*int32)(unsafe.Add(a, _consts[37]))
	ee = 1
	iT = int32(uint32(ix)>>(uint(ee)%32)) & ee
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Fj)+wh))) = uint8(iT)
	wi = *(*int32)(unsafe.Add(a, _consts[37]))
	iU = wi + ee
	*(*int32)(unsafe.Add(a, _consts[37])) = iU
	Fk = *(*float64)(unsafe.Add(a, _consts[41]))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(iU)
	di = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = di
	Dt = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = Dt
	cQ = b + 848
	iV = base.I32_trunc_sat_f64_u(Fk)
	Fn10120(m, cQ, iV, b+416)
	a = m.M
	dz = base.F64_convert_i32_s(cP)
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = di
	Du = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = Du
	Fn10120(m, cQ, iV, b+400)
	a = m.M
	wj = m.G0
	aR = wj - 16
	m.G0 = aR
	wk = *(*int32)(unsafe.Add(a, _consts[37]))
	iW = wk + 4
	ef = *(*int32)(unsafe.Add(a, _consts[38]))
	if iW <= ef {
		goto cF
	}
	if ef != 0 {
		goto cG
	}
	cd = float64(4096)
cH:
	if base.F64_gt(cd, float64(-2.147483649e+09)) == 0 {
		goto D
	}
	if base.F64_lt(cd, float64(2.147483648e+09)) == 0 {
		goto D
	}
	iX = base.I32_trunc_sat_f64_s(cd)
cI:
	aS = iX
cJ:
	if aS < iW {
		aS = aS << 1
		goto cJ
	}
	Fn8829(m, aR, aS)
	a = m.M
	Dv = *(*int64)(unsafe.Add(a, uint32(aR)+8))
	rk = *(*float64)(unsafe.Add(a, uint32(aR)))
	rl = *(*float64)(unsafe.Add(a, _consts[36]))
	if base.F64_eq(rl, float64(0)) != 0 {
		goto E
	}
	wm = 0
	iY = *(*int32)(unsafe.Add(a, _consts[37]))
	if iY == wm {
		goto E
	}
	iZ = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, iZ+base.I32_trunc_sat_f64_u(rk), iZ+base.I32_trunc_sat_f64_u(rl), iY)
E:
	*(*int64)(unsafe.Add(a, _consts[39])) = Dv
	wn = 0
	*(*float64)(unsafe.Add(a, _consts[36])) = rk
	*(*int32)(unsafe.Add(a, _consts[38])) = aS
cF:
	pg = 0
	*(*int64)(unsafe.Add(a, uint32(cQ)+8)) = pg
	*(*int64)(unsafe.Add(a, uint32(cQ))) = pg
	m.G0 = aR + 16
	wo = 0
	Fl = *(*float64)(unsafe.Add(a, _consts[36]))
	wp = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Fl)+wp))) = wo
	wq = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[37])) = wq + 4
	Fm = *(*float64)(unsafe.Add(a, _consts[34]))
	i0 = *(*int32)(unsafe.Add(a, uint32(y+base.I32_trunc_sat_f64_u(Fm))+12))
	if i0 == -1 {
		goto cK
	}
	Fn9258(m, b+848, i0, iT)
	a = m.M
	wr = m.ExcPending
	if wr != 0 {
		goto b
	}
cK:
	i1 = b + 848
	ws = 0
	wt = m.G0
	aT = wt - 16
	m.G0 = aT
	wu = *(*int32)(unsafe.Add(a, _consts[37]))
	i2 = wu + 1
	eg = *(*int32)(unsafe.Add(a, _consts[38]))
	if i2 <= eg {
		goto cL
	}
	if eg != 0 {
		goto cM
	}
	ce = float64(4096)
cN:
	if base.F64_gt(ce, float64(-2.147483649e+09)) == 0 {
		goto F
	}
	if base.F64_lt(ce, float64(2.147483648e+09)) == 0 {
		goto F
	}
	i3 = base.I32_trunc_sat_f64_s(ce)
cO:
	aU = i3
cP:
	if aU < i2 {
		aU = aU << 1
		goto cP
	}
	Fn8829(m, aT, aU)
	a = m.M
	Dw = *(*int64)(unsafe.Add(a, uint32(aT)+8))
	rm = *(*float64)(unsafe.Add(a, uint32(aT)))
	rn = *(*float64)(unsafe.Add(a, _consts[36]))
	if base.F64_eq(rn, float64(0)) != 0 {
		goto G
	}
	ww = 0
	i4 = *(*int32)(unsafe.Add(a, _consts[37]))
	if i4 == ww {
		goto G
	}
	i5 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, i5+base.I32_trunc_sat_f64_u(rm), i5+base.I32_trunc_sat_f64_u(rn), i4)
G:
	*(*int64)(unsafe.Add(a, _consts[39])) = Dw
	wx = 0
	*(*float64)(unsafe.Add(a, _consts[36])) = rm
	*(*int32)(unsafe.Add(a, _consts[38])) = aU
cL:
	ph = 0
	*(*int64)(unsafe.Add(a, uint32(i1)+8)) = ph
	*(*int64)(unsafe.Add(a, uint32(i1))) = ph
	m.G0 = aT + 16
	wy = 0
	Fn = *(*float64)(unsafe.Add(a, _consts[36]))
	wz = *(*int32)(unsafe.Add(a, _consts[37]))
	wA = 27
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Fn)+wz))) = uint8(wA)
	wB = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[37])) = wB + 1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 72
	Fo = *(*float64)(unsafe.Add(a, _consts[40]))
	i6 = base.I32_trunc_sat_f64_u(Fo)
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(i6)
	if -1 < cP {
		cR = cP
		goto cQ
	}
	if base.F64_gt(dz, float64(0)) != 0 {
		goto cR
	}
	i7 = 0
cS:
	cR = i7
cQ:
	if 2147483646 < uint32(cR) {
		goto H
	}
	if base.F64_ne(dz, base.F64_convert_i32_u(cR)) != 0 {
		goto H
	}
	wC = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(wC)
	pi = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = pi
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = pi
	Dx = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = Dx
	Fn10112(m, i6, cR, b+336)
	a = m.M
	goto a
bM:
	hV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hW = b + 848
	va = 0
	vb = m.G0
	az = vb - 16
	m.G0 = az
	vc = *(*int32)(unsafe.Add(a, _consts[37]))
	hX = vc + 1
	d5 = *(*int32)(unsafe.Add(a, _consts[38]))
	if hX <= d5 {
		goto cT
	}
	if d5 != 0 {
		goto cU
	}
	b4 = float64(4096)
cV:
	if base.F64_gt(b4, float64(-2.147483649e+09)) == 0 {
		goto I
	}
	if base.F64_lt(b4, float64(2.147483648e+09)) == 0 {
		goto I
	}
	hY = base.I32_trunc_sat_f64_s(b4)
cW:
	aA = hY
cX:
	if aA < hX {
		aA = aA << 1
		goto cX
	}
	Fn8829(m, az, aA)
	a = m.M
	Dk = *(*int64)(unsafe.Add(a, uint32(az)+8))
	q2 = *(*float64)(unsafe.Add(a, uint32(az)))
	q3 = *(*float64)(unsafe.Add(a, _consts[36]))
	if base.F64_eq(q3, float64(0)) != 0 {
		goto J
	}
	ve = 0
	hZ = *(*int32)(unsafe.Add(a, _consts[37]))
	if hZ == ve {
		goto J
	}
	h0 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, h0+base.I32_trunc_sat_f64_u(q2), h0+base.I32_trunc_sat_f64_u(q3), hZ)
J:
	*(*int64)(unsafe.Add(a, _consts[39])) = Dk
	vf = 0
	*(*float64)(unsafe.Add(a, _consts[36])) = q2
	*(*int32)(unsafe.Add(a, _consts[38])) = aA
cT:
	o5 = 0
	*(*int64)(unsafe.Add(a, uint32(hW)+8)) = o5
	*(*int64)(unsafe.Add(a, uint32(hW))) = o5
	m.G0 = az + 16
	vg = 0
	E9 = *(*float64)(unsafe.Add(a, _consts[36]))
	vh = *(*int32)(unsafe.Add(a, _consts[37]))
	vi = 18
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(E9)+vh))) = uint8(vi)
	h1 = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[37])) = h1 + 1
	h2 = b + 848
	vj = m.G0
	aB = vj - 16
	m.G0 = aB
	h3 = h1 + 3
	d6 = *(*int32)(unsafe.Add(a, _consts[38]))
	if h3 <= d6 {
		goto cY
	}
	if d6 != 0 {
		goto cZ
	}
	b5 = float64(4096)
c0:
	if base.F64_gt(b5, float64(-2.147483649e+09)) == 0 {
		goto K
	}
	if base.F64_lt(b5, float64(2.147483648e+09)) == 0 {
		goto K
	}
	h4 = base.I32_trunc_sat_f64_s(b5)
c1:
	aC = h4
c2:
	if aC < h3 {
		aC = aC << 1
		goto c2
	}
	Fn8829(m, aB, aC)
	a = m.M
	Dl = *(*int64)(unsafe.Add(a, uint32(aB)+8))
	q4 = *(*float64)(unsafe.Add(a, uint32(aB)))
	q5 = *(*float64)(unsafe.Add(a, _consts[36]))
	if base.F64_eq(q5, float64(0)) != 0 {
		goto L
	}
	vl = 0
	h5 = *(*int32)(unsafe.Add(a, _consts[37]))
	if h5 == vl {
		goto L
	}
	h6 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, h6+base.I32_trunc_sat_f64_u(q4), h6+base.I32_trunc_sat_f64_u(q5), h5)
L:
	*(*int64)(unsafe.Add(a, _consts[39])) = Dl
	vm = 0
	*(*float64)(unsafe.Add(a, _consts[36])) = q4
	*(*int32)(unsafe.Add(a, _consts[38])) = aC
cY:
	o6 = 0
	*(*int64)(unsafe.Add(a, uint32(h2)+8)) = o6
	*(*int64)(unsafe.Add(a, uint32(h2))) = o6
	m.G0 = aB + 16
	vn = 0
	h7 = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[37])) = h7 + 2
	Fa = *(*float64)(unsafe.Add(a, _consts[36]))
	*(*uint16)(unsafe.Add(a, uint32(h7+(c+base.I32_trunc_sat_f64_u(Fa))))) = uint16(hV)
	h8 = b + 848
	vo = m.G0
	aD = vo - 16
	m.G0 = aD
	vp = *(*int32)(unsafe.Add(a, _consts[37]))
	h9 = vp + 1
	d7 = *(*int32)(unsafe.Add(a, _consts[38]))
	if h9 <= d7 {
		goto c3
	}
	if d7 != 0 {
		goto c4
	}
	b6 = float64(4096)
c5:
	if base.F64_gt(b6, float64(-2.147483649e+09)) == 0 {
		goto M
	}
	if base.F64_lt(b6, float64(2.147483648e+09)) == 0 {
		goto M
	}
	ia = base.I32_trunc_sat_f64_s(b6)
c6:
	aE = ia
c7:
	if aE < h9 {
		aE = aE << 1
		goto c7
	}
	Fn8829(m, aD, aE)
	a = m.M
	Dm = *(*int64)(unsafe.Add(a, uint32(aD)+8))
	q6 = *(*float64)(unsafe.Add(a, uint32(aD)))
	q7 = *(*float64)(unsafe.Add(a, _consts[36]))
	if base.F64_eq(q7, float64(0)) != 0 {
		goto N
	}
	vr = 0
	ib = *(*int32)(unsafe.Add(a, _consts[37]))
	if ib == vr {
		goto N
	}
	ic = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, ic+base.I32_trunc_sat_f64_u(q6), ic+base.I32_trunc_sat_f64_u(q7), ib)
N:
	*(*int64)(unsafe.Add(a, _consts[39])) = Dm
	vs = 0
	*(*float64)(unsafe.Add(a, _consts[36])) = q6
	*(*int32)(unsafe.Add(a, _consts[38])) = aE
c3:
	o7 = 0
	*(*int64)(unsafe.Add(a, uint32(h8)+8)) = o7
	*(*int64)(unsafe.Add(a, uint32(h8))) = o7
	m.G0 = aD + 16
	vt = 0
	Fb = *(*float64)(unsafe.Add(a, _consts[36]))
	vu = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Fb)+vu))) = uint8(j)
	vv = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[37])) = vv + 1
	Fc = *(*float64)(unsafe.Add(a, _consts[34]))
	id = *(*int32)(unsafe.Add(a, uint32(y+base.I32_trunc_sat_f64_u(Fc))+12))
	if id == -1 {
		goto c8
	}
	Fn9258(m, b+848, id, j)
	a = m.M
	vw = m.ExcPending
	if vw != 0 {
		goto b
	}
c8:
	ie = b + 848
	vx = 0
	vy = m.G0
	aF = vy - 16
	m.G0 = aF
	vz = *(*int32)(unsafe.Add(a, _consts[37]))
	ig = vz + 1
	d8 = *(*int32)(unsafe.Add(a, _consts[38]))
	if ig <= d8 {
		goto c9
	}
	if d8 != 0 {
		goto da
	}
	b7 = float64(4096)
db:
	if base.F64_gt(b7, float64(-2.147483649e+09)) == 0 {
		goto O
	}
	if base.F64_lt(b7, float64(2.147483648e+09)) == 0 {
		goto O
	}
	ih = base.I32_trunc_sat_f64_s(b7)
dc:
	aG = ih
dd:
	if aG < ig {
		aG = aG << 1
		goto dd
	}
	Fn8829(m, aF, aG)
	a = m.M
	Dn = *(*int64)(unsafe.Add(a, uint32(aF)+8))
	q8 = *(*float64)(unsafe.Add(a, uint32(aF)))
	q9 = *(*float64)(unsafe.Add(a, _consts[36]))
	if base.F64_eq(q9, float64(0)) != 0 {
		goto P
	}
	vB = 0
	ii = *(*int32)(unsafe.Add(a, _consts[37]))
	if ii == vB {
		goto P
	}
	ij = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, ij+base.I32_trunc_sat_f64_u(q8), ij+base.I32_trunc_sat_f64_u(q9), ii)
P:
	*(*int64)(unsafe.Add(a, _consts[39])) = Dn
	vC = 0
	*(*float64)(unsafe.Add(a, _consts[36])) = q8
	*(*int32)(unsafe.Add(a, _consts[38])) = aG
c9:
	o8 = 0
	*(*int64)(unsafe.Add(a, uint32(ie)+8)) = o8
	*(*int64)(unsafe.Add(a, uint32(ie))) = o8
	m.G0 = aF + 16
	vD = 0
	Fd = *(*float64)(unsafe.Add(a, _consts[36]))
	vE = *(*int32)(unsafe.Add(a, _consts[37]))
	vF = 18
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Fd)+vE))) = uint8(vF)
	ik = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[37])) = ik + 1
	il = b + 848
	vG = m.G0
	aH = vG - 16
	m.G0 = aH
	im = ik + 3
	d9 = *(*int32)(unsafe.Add(a, _consts[38]))
	if im <= d9 {
		goto de
	}
	if d9 != 0 {
		goto df
	}
	b8 = float64(4096)
dg:
	if base.F64_gt(b8, float64(-2.147483649e+09)) == 0 {
		goto Q
	}
	if base.F64_lt(b8, float64(2.147483648e+09)) == 0 {
		goto Q
	}
	in = base.I32_trunc_sat_f64_s(b8)
dh:
	aI = in
di:
	if aI < im {
		aI = aI << 1
		goto di
	}
	Fn8829(m, aH, aI)
	a = m.M
	Do = *(*int64)(unsafe.Add(a, uint32(aH)+8))
	ra = *(*float64)(unsafe.Add(a, uint32(aH)))
	rb = *(*float64)(unsafe.Add(a, _consts[36]))
	if base.F64_eq(rb, float64(0)) != 0 {
		goto R
	}
	vI = 0
	io = *(*int32)(unsafe.Add(a, _consts[37]))
	if io == vI {
		goto R
	}
	ip = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, ip+base.I32_trunc_sat_f64_u(ra), ip+base.I32_trunc_sat_f64_u(rb), io)
R:
	*(*int64)(unsafe.Add(a, _consts[39])) = Do
	vJ = 0
	*(*float64)(unsafe.Add(a, _consts[36])) = ra
	*(*int32)(unsafe.Add(a, _consts[38])) = aI
de:
	o9 = 0
	*(*int64)(unsafe.Add(a, uint32(il)+8)) = o9
	*(*int64)(unsafe.Add(a, uint32(il))) = o9
	m.G0 = aH + 16
	vK = 0
	iq = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[37])) = iq + 2
	Fe = *(*float64)(unsafe.Add(a, _consts[36]))
	*(*uint16)(unsafe.Add(a, uint32(iq+(c+base.I32_trunc_sat_f64_u(Fe))))) = uint16(hV)
	ir = b + 848
	vL = m.G0
	aJ = vL - 16
	m.G0 = aJ
	vM = *(*int32)(unsafe.Add(a, _consts[37]))
	is = vM + 1
	ea = *(*int32)(unsafe.Add(a, _consts[38]))
	if is <= ea {
		goto dj
	}
	if ea != 0 {
		goto dk
	}
	b9 = float64(4096)
dl:
	if base.F64_gt(b9, float64(-2.147483649e+09)) == 0 {
		goto S
	}
	if base.F64_lt(b9, float64(2.147483648e+09)) == 0 {
		goto S
	}
	it = base.I32_trunc_sat_f64_s(b9)
dm:
	aK = it
dn:
	if aK < is {
		aK = aK << 1
		goto dn
	}
	Fn8829(m, aJ, aK)
	a = m.M
	Dp = *(*int64)(unsafe.Add(a, uint32(aJ)+8))
	rc = *(*float64)(unsafe.Add(a, uint32(aJ)))
	rd = *(*float64)(unsafe.Add(a, _consts[36]))
	if base.F64_eq(rd, float64(0)) != 0 {
		goto T
	}
	vO = 0
	iu = *(*int32)(unsafe.Add(a, _consts[37]))
	if iu == vO {
		goto T
	}
	iv = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, iv+base.I32_trunc_sat_f64_u(rc), iv+base.I32_trunc_sat_f64_u(rd), iu)
T:
	*(*int64)(unsafe.Add(a, _consts[39])) = Dp
	vP = 0
	*(*float64)(unsafe.Add(a, _consts[36])) = rc
	*(*int32)(unsafe.Add(a, _consts[38])) = aK
dj:
	pa = 0
	*(*int64)(unsafe.Add(a, uint32(ir)+8)) = pa
	*(*int64)(unsafe.Add(a, uint32(ir))) = pa
	m.G0 = aJ + 16
	vQ = 0
	Ff = *(*float64)(unsafe.Add(a, _consts[36]))
	vR = *(*int32)(unsafe.Add(a, _consts[37]))
	iw = 1
	vS = iw - j
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Ff)+vR))) = uint8(vS)
	vT = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[37])) = vT + iw
	goto a
bL:
	cO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	uk = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if uk != 1 {
		goto do
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 72
	E0 = *(*float64)(unsafe.Add(a, _consts[42]))
	hc = base.I32_trunc_sat_f64_u(E0)
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(hc)
	ft = base.F64_convert_i32_s(cO)
	if -1 < cO {
		z = cO
		goto dp
	}
	if base.F64_gt(ft, float64(0)) != 0 {
		goto dq
	}
	hd = 0
dr:
	z = hd
dp:
	if 2147483646 < uint32(z) {
		goto U
	}
	if base.F64_ne(ft, base.F64_convert_i32_u(z)) != 0 {
		goto U
	}
	fu = float64(0)
	dX = c + hc
	ul = *(*int32)(unsafe.Add(a, uint32(dX)))
	if uint32(ul) <= uint32(z) {
		H = fu
		goto e
	}
	um = *(*int32)(unsafe.Add(a, uint32(dX)+8))
	if uint32(um) <= uint32(z) {
		H = fu
		goto e
	}
	un = *(*int32)(unsafe.Add(a, uint32(dX)+4))
	E = *(*int64)(unsafe.Add(a, uint32(c+un+z<<3)))
	if E == 0 {
		H = fu
		goto e
	}
	if 18444492273895866367 < uint64(E) {
		goto ds
	}
	H = base.F64_reinterpret_i64(E)
e:
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 72
	hf = base.I32_trunc_sat_f64_u(H)
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(hf)
	up = 0
	E2 = *(*float64)(unsafe.Add(a, _consts[34]))
	uq = *(*int32)(unsafe.Add(a, uint32(y+base.I32_trunc_sat_f64_u(E2))+8))
	hg = b + 848
	ur = m.G0
	ao = ur - 16
	m.G0 = ao
	us = *(*int32)(unsafe.Add(a, _consts[37]))
	hh = us + 1
	dY = *(*int32)(unsafe.Add(a, _consts[38]))
	if hh <= dY {
		goto dt
	}
	if dY != 0 {
		goto du
	}
	bZ = float64(4096)
dv:
	if base.F64_gt(bZ, float64(-2.147483649e+09)) == 0 {
		goto V
	}
	if base.F64_lt(bZ, float64(2.147483648e+09)) == 0 {
		goto V
	}
	hi = base.I32_trunc_sat_f64_s(bZ)
dw:
	ap = hi
dx:
	if ap < hh {
		ap = ap << 1
		goto dx
	}
	Fn8829(m, ao, ap)
	a = m.M
	Dc = *(*int64)(unsafe.Add(a, uint32(ao)+8))
	qR = *(*float64)(unsafe.Add(a, uint32(ao)))
	qS = *(*float64)(unsafe.Add(a, _consts[36]))
	if base.F64_eq(qS, float64(0)) != 0 {
		goto W
	}
	uu = 0
	hj = *(*int32)(unsafe.Add(a, _consts[37]))
	if hj == uu {
		goto W
	}
	hk = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, hk+base.I32_trunc_sat_f64_u(qR), hk+base.I32_trunc_sat_f64_u(qS), hj)
W:
	*(*int64)(unsafe.Add(a, _consts[39])) = Dc
	uv = 0
	*(*float64)(unsafe.Add(a, _consts[36])) = qR
	*(*int32)(unsafe.Add(a, _consts[38])) = ap
dt:
	oZ = 0
	*(*int64)(unsafe.Add(a, uint32(hg)+8)) = oZ
	*(*int64)(unsafe.Add(a, uint32(hg))) = oZ
	m.G0 = ao + 16
	uw = 0
	E3 = *(*float64)(unsafe.Add(a, _consts[36]))
	ux = *(*int32)(unsafe.Add(a, _consts[37]))
	if uq != 0 {
		goto dy
	}
	hl = 21
dz:
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(E3)+ux))) = uint8(hl)
	uy = 0
	uz = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[37])) = uz + 1
	A = c + hf
	dZ = *(*int32)(unsafe.Add(a, uint32(A)))
	if -1 < dZ {
		ho = dZ
		goto dA
	}
	fv = base.F64_convert_i32_u(dZ)
	if base.F64_lt(fv, float64(0)) != 0 {
		goto dB
	}
	hm = 2147483647
dC:
	if base.F64_ne(fv, fv) != 0 {
		goto dD
	}
	hn = hm
dE:
	ho = hn
dA:
	hp = b + 848
	uA = 0
	uB = m.G0
	aq = uB - 16
	m.G0 = aq
	uC = *(*int32)(unsafe.Add(a, _consts[37]))
	hq = uC + 2
	d0 = *(*int32)(unsafe.Add(a, _consts[38]))
	if hq <= d0 {
		goto dF
	}
	if d0 != 0 {
		goto dG
	}
	b0 = float64(4096)
dH:
	if base.F64_gt(b0, float64(-2.147483649e+09)) == 0 {
		goto X
	}
	if base.F64_lt(b0, float64(2.147483648e+09)) == 0 {
		goto X
	}
	hr = base.I32_trunc_sat_f64_s(b0)
dI:
	ar = hr
dJ:
	if ar < hq {
		ar = ar << 1
		goto dJ
	}
	Fn8829(m, aq, ar)
	a = m.M
	Dd = *(*int64)(unsafe.Add(a, uint32(aq)+8))
	qT = *(*float64)(unsafe.Add(a, uint32(aq)))
	qU = *(*float64)(unsafe.Add(a, _consts[36]))
	if base.F64_eq(qU, float64(0)) != 0 {
		goto Y
	}
	uE = 0
	hs = *(*int32)(unsafe.Add(a, _consts[37]))
	if hs == uE {
		goto Y
	}
	ht = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, ht+base.I32_trunc_sat_f64_u(qT), ht+base.I32_trunc_sat_f64_u(qU), hs)
Y:
	*(*int64)(unsafe.Add(a, _consts[39])) = Dd
	uF = 0
	*(*float64)(unsafe.Add(a, _consts[36])) = qT
	*(*int32)(unsafe.Add(a, _consts[38])) = ar
dF:
	o0 = 0
	*(*int64)(unsafe.Add(a, uint32(hp)+8)) = o0
	*(*int64)(unsafe.Add(a, uint32(hp))) = o0
	m.G0 = aq + 16
	uG = 0
	hu = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[37])) = hu + 2
	E4 = *(*float64)(unsafe.Add(a, _consts[36]))
	*(*uint16)(unsafe.Add(a, uint32(hu+(c+base.I32_trunc_sat_f64_u(E4))))) = uint16(ho)
	uH = *(*int32)(unsafe.Add(a, uint32(A)))
	if uH == uG {
		goto a
	}
	as = 0
	dy = float64(0)
dK:
	if -1 < as {
		B = as
		goto dL
	}
	if base.F64_gt(dy, float64(0)) != 0 {
		goto dM
	}
	hv = 0
dN:
	B = hv
dL:
	if 2147483646 < uint32(B) {
		goto Z
	}
	if base.F64_ne(dy, base.F64_convert_i32_u(B)) != 0 {
		goto Z
	}
	fw = float64(0)
	uI = *(*int32)(unsafe.Add(a, uint32(A)))
	if uint32(uI) <= uint32(B) {
		n = fw
		goto f
	}
	uJ = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if uint32(uJ) <= uint32(B) {
		n = fw
		goto f
	}
	uK = *(*int32)(unsafe.Add(a, uint32(A)+4))
	F = *(*int64)(unsafe.Add(a, uint32(c+uK+B<<3)))
	if F == 0 {
		n = fw
		goto f
	}
	if 18444492273895866367 < uint64(F) {
		goto dO
	}
	n = base.F64_reinterpret_i64(F)
f:
	if base.F64_gt(n, float64(-2.147483649e+09)) == 0 {
		goto aa
	}
	if base.F64_lt(n, float64(2.147483648e+09)) == 0 {
		goto aa
	}
	hz = base.I32_trunc_sat_f64_s(n)
dP:
	hA = b + 848
	uM = 0
	uN = m.G0
	at = uN - 16
	m.G0 = at
	uO = *(*int32)(unsafe.Add(a, _consts[37]))
	hB = uO + 2
	d1 = *(*int32)(unsafe.Add(a, _consts[38]))
	if hB <= d1 {
		goto dQ
	}
	if d1 != 0 {
		goto dR
	}
	b1 = float64(4096)
dS:
	if base.F64_gt(b1, float64(-2.147483649e+09)) == 0 {
		goto ab
	}
	if base.F64_lt(b1, float64(2.147483648e+09)) == 0 {
		goto ab
	}
	hC = base.I32_trunc_sat_f64_s(b1)
dT:
	au = hC
dU:
	if au < hB {
		au = au << 1
		goto dU
	}
	Fn8829(m, at, au)
	a = m.M
	Dh = *(*int64)(unsafe.Add(a, uint32(at)+8))
	qV = *(*float64)(unsafe.Add(a, uint32(at)))
	qW = *(*float64)(unsafe.Add(a, _consts[36]))
	if base.F64_eq(qW, float64(0)) != 0 {
		goto ac
	}
	uQ = 0
	hD = *(*int32)(unsafe.Add(a, _consts[37]))
	if hD == uQ {
		goto ac
	}
	hE = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, hE+base.I32_trunc_sat_f64_u(qV), hE+base.I32_trunc_sat_f64_u(qW), hD)
ac:
	*(*int64)(unsafe.Add(a, _consts[39])) = Dh
	uR = 0
	*(*float64)(unsafe.Add(a, _consts[36])) = qV
	*(*int32)(unsafe.Add(a, _consts[38])) = au
dQ:
	o2 = 0
	*(*int64)(unsafe.Add(a, uint32(hA)+8)) = o2
	*(*int64)(unsafe.Add(a, uint32(hA))) = o2
	m.G0 = at + 16
	uS = 0
	hF = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[37])) = hF + 2
	E6 = *(*float64)(unsafe.Add(a, _consts[36]))
	hG = 1
	uT = hz + hG
	*(*uint16)(unsafe.Add(a, uint32(hF+(c+base.I32_trunc_sat_f64_u(E6))))) = uint16(uT)
	hH = as + hG
	if hH < as {
		goto dV
	}
	d2 = hH
dW:
	qX = base.F64_convert_i32_s(d2)
	uU = *(*int32)(unsafe.Add(a, uint32(A)))
	if base.F64_lt(qX, base.F64_convert_i32_u(uU)) != 0 {
		as = d2
		dy = qX
		goto dK
	}
	goto a
bK:
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if g3&16 != 0 {
		goto dX
	}
	qO = float64(22)
dY:
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = qO
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(g3 & 3)
	dh = 1
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dh
	C6 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = C6
	C7 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = C7
	Fn10147(m, b+848, b+256, b+240)
	a = m.M
	G = *(*float64)(unsafe.Add(a, uint32(b)+848))
	if base.F64_gt(G, float64(-2.147483649e+09)) == 0 {
		goto ad
	}
	if base.F64_lt(G, float64(2.147483648e+09)) == 0 {
		goto ad
	}
	g6 = base.I32_trunc_sat_f64_s(G)
dZ:
	g7 = b + 848
	ub = 0
	uc = m.G0
	am = uc - 16
	m.G0 = am
	ud = *(*int32)(unsafe.Add(a, _consts[37]))
	g8 = ud + 1
	dW = *(*int32)(unsafe.Add(a, _consts[38]))
	if g8 <= dW {
		goto d0
	}
	if dW != 0 {
		goto d1
	}
	bY = float64(4096)
d2:
	if base.F64_gt(bY, float64(-2.147483649e+09)) == 0 {
		goto ae
	}
	if base.F64_lt(bY, float64(2.147483648e+09)) == 0 {
		goto ae
	}
	g9 = base.I32_trunc_sat_f64_s(bY)
d3:
	an = g9
d4:
	if an < g8 {
		an = an << 1
		goto d4
	}
	Fn8829(m, am, an)
	a = m.M
	C8 = *(*int64)(unsafe.Add(a, uint32(am)+8))
	qP = *(*float64)(unsafe.Add(a, uint32(am)))
	qQ = *(*float64)(unsafe.Add(a, _consts[36]))
	if base.F64_eq(qQ, float64(0)) != 0 {
		goto af
	}
	uf = 0
	ha = *(*int32)(unsafe.Add(a, _consts[37]))
	if ha == uf {
		goto af
	}
	hb = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, hb+base.I32_trunc_sat_f64_u(qP), hb+base.I32_trunc_sat_f64_u(qQ), ha)
af:
	*(*int64)(unsafe.Add(a, _consts[39])) = C8
	ug = 0
	*(*float64)(unsafe.Add(a, _consts[36])) = qP
	*(*int32)(unsafe.Add(a, _consts[38])) = an
d0:
	oX = 0
	*(*int64)(unsafe.Add(a, uint32(g7)+8)) = oX
	*(*int64)(unsafe.Add(a, uint32(g7))) = oX
	m.G0 = am + 16
	uh = 0
	EZ = *(*float64)(unsafe.Add(a, _consts[36]))
	ui = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(EZ)+ui))) = uint8(g6)
	uj = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[37])) = uj + 1
	goto a
bJ:
	gY = b + 848
	t1 = 0
	t2 = m.G0
	ak = t2 - 16
	m.G0 = ak
	t3 = *(*int32)(unsafe.Add(a, _consts[37]))
	gZ = t3 + 1
	dV = *(*int32)(unsafe.Add(a, _consts[38]))
	if gZ <= dV {
		goto d5
	}
	if dV != 0 {
		goto d6
	}
	bX = float64(4096)
d7:
	if base.F64_gt(bX, float64(-2.147483649e+09)) == 0 {
		goto ag
	}
	if base.F64_lt(bX, float64(2.147483648e+09)) == 0 {
		goto ag
	}
	g0 = base.I32_trunc_sat_f64_s(bX)
d8:
	al = g0
d9:
	if al < gZ {
		al = al << 1
		goto d9
	}
	Fn8829(m, ak, al)
	a = m.M
	C5 = *(*int64)(unsafe.Add(a, uint32(ak)+8))
	qM = *(*float64)(unsafe.Add(a, uint32(ak)))
	qN = *(*float64)(unsafe.Add(a, _consts[36]))
	if base.F64_eq(qN, float64(0)) != 0 {
		goto ah
	}
	t5 = 0
	g1 = *(*int32)(unsafe.Add(a, _consts[37]))
	if g1 == t5 {
		goto ah
	}
	g2 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, g2+base.I32_trunc_sat_f64_u(qM), g2+base.I32_trunc_sat_f64_u(qN), g1)
ah:
	*(*int64)(unsafe.Add(a, _consts[39])) = C5
	t6 = 0
	*(*float64)(unsafe.Add(a, _consts[36])) = qM
	*(*int32)(unsafe.Add(a, _consts[38])) = al
d5:
	oW = 0
	*(*int64)(unsafe.Add(a, uint32(gY)+8)) = oW
	*(*int64)(unsafe.Add(a, uint32(gY))) = oW
	m.G0 = ak + 16
	t7 = 0
	EY = *(*float64)(unsafe.Add(a, _consts[36]))
	t8 = *(*int32)(unsafe.Add(a, _consts[37]))
	t9 = 6
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(EY)+t8))) = uint8(t9)
	ua = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[37])) = ua + 1
	goto a
bI:
	cI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch cJ {
	case 0:
		goto ea
	default:
	case 2:
		goto eb
	}
	ES = *(*float64)(unsafe.Add(a, _consts[35]))
	cL = base.I32_trunc_sat_f64_u(ES)
j:
	gw = cJ + cI
	tx = *(*int32)(unsafe.Add(a, uint32(c+cL+gw<<3+-4)))
	if 255 < tx {
		goto ec
	}
	gx = b + 848
	ty = 0
	tz = m.G0
	ad = tz - 16
	m.G0 = ad
	tA = *(*int32)(unsafe.Add(a, _consts[37]))
	gy = tA + 1
	dP = *(*int32)(unsafe.Add(a, _consts[38]))
	if gy <= dP {
		goto ed
	}
	if dP != 0 {
		goto ee
	}
	bU = float64(4096)
ef:
	if base.F64_gt(bU, float64(-2.147483649e+09)) == 0 {
		goto ai
	}
	if base.F64_lt(bU, float64(2.147483648e+09)) == 0 {
		goto ai
	}
	gz = base.I32_trunc_sat_f64_s(bU)
eg:
	ae = gz
eh:
	if ae < gy {
		ae = ae << 1
		goto eh
	}
	Fn8829(m, ad, ae)
	a = m.M
	C2 = *(*int64)(unsafe.Add(a, uint32(ad)+8))
	qE = *(*float64)(unsafe.Add(a, uint32(ad)))
	qF = *(*float64)(unsafe.Add(a, _consts[36]))
	if base.F64_eq(qF, float64(0)) != 0 {
		goto aj
	}
	tC = 0
	gA = *(*int32)(unsafe.Add(a, _consts[37]))
	if gA == tC {
		goto aj
	}
	gB = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, gB+base.I32_trunc_sat_f64_u(qE), gB+base.I32_trunc_sat_f64_u(qF), gA)
aj:
	*(*int64)(unsafe.Add(a, _consts[39])) = C2
	tD = 0
	*(*float64)(unsafe.Add(a, _consts[36])) = qE
	*(*int32)(unsafe.Add(a, _consts[38])) = ae
ed:
	oT = 0
	*(*int64)(unsafe.Add(a, uint32(gx)+8)) = oT
	*(*int64)(unsafe.Add(a, uint32(gx))) = oT
	m.G0 = ad + 16
	tE = 0
	ET = *(*float64)(unsafe.Add(a, _consts[36]))
	tF = *(*int32)(unsafe.Add(a, _consts[37]))
	tG = 4
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(ET)+tF))) = uint8(tG)
	gC = *(*int32)(unsafe.Add(a, _consts[37]))
	dQ = gC + 1
	*(*int32)(unsafe.Add(a, _consts[37])) = dQ
	gD = b + 848
	tH = m.G0
	af = tH - 16
	m.G0 = af
	gE = gC + 33
	dR = *(*int32)(unsafe.Add(a, _consts[38]))
	if gE <= dR {
		goto ei
	}
	if dR != 0 {
		goto ej
	}
	bV = float64(4096)
ek:
	if base.F64_gt(bV, float64(-2.147483649e+09)) == 0 {
		goto ak
	}
	if base.F64_lt(bV, float64(2.147483648e+09)) == 0 {
		goto ak
	}
	gF = base.I32_trunc_sat_f64_s(bV)
el:
	ag = gF
em:
	if ag < gE {
		ag = ag << 1
		goto em
	}
	Fn8829(m, af, ag)
	a = m.M
	C3 = *(*int64)(unsafe.Add(a, uint32(af)+8))
	qG = *(*float64)(unsafe.Add(a, uint32(af)))
	qH = *(*float64)(unsafe.Add(a, _consts[36]))
	if base.F64_eq(qH, float64(0)) != 0 {
		goto al
	}
	tJ = 0
	gG = *(*int32)(unsafe.Add(a, _consts[37]))
	if gG == tJ {
		goto al
	}
	gH = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, gH+base.I32_trunc_sat_f64_u(qG), gH+base.I32_trunc_sat_f64_u(qH), gG)
al:
	*(*int64)(unsafe.Add(a, _consts[39])) = C3
	tK = 0
	*(*float64)(unsafe.Add(a, _consts[36])) = qG
	*(*int32)(unsafe.Add(a, _consts[38])) = ag
ei:
	oU = 0
	*(*int64)(unsafe.Add(a, uint32(gD)+8)) = oU
	*(*int64)(unsafe.Add(a, uint32(gD))) = oU
	m.G0 = af + 16
	tL = 0
	EU = *(*float64)(unsafe.Add(a, _consts[36]))
	cM = c + base.I32_trunc_sat_f64_u(EU) + dQ
	dg = 0
	*(*int64)(unsafe.Add(a, uint32(cM)+24)) = dg
	*(*int64)(unsafe.Add(a, uint32(cM)+16)) = dg
	*(*int64)(unsafe.Add(a, uint32(cM)+8)) = dg
	*(*int64)(unsafe.Add(a, uint32(cM))) = dg
	tM = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[37])) = tM + 32
	if cJ < 1 {
		goto a
	}
	EV = *(*float64)(unsafe.Add(a, _consts[35]))
	cN = cI
	fs = EV
en:
	gI = base.I32_trunc_sat_f64_u(fs)
	gJ = cN << 3
	gK = *(*int32)(unsafe.Add(a, uint32(c+gI+gJ)))
	gL = c + gJ
	tN = *(*int32)(unsafe.Add(a, uint32(gL+gI)+4))
	if tN < gK {
		qJ = fs
		goto eo
	}
	ah = gK
ep:
	EW = *(*float64)(unsafe.Add(a, _consts[36]))
	gM = ah>>3 + dQ + base.I32_trunc_sat_f64_u(EW)
	gN = 2147483647
	if uint32(gM) < uint32(gN) {
		goto eq
	}
	gO = gN
er:
	gP = c + gO
	tO = int32(*(*uint8)(unsafe.Add(a, uint32(gP))))
	gQ = 1
	tP = int32(int64(tO) | int64(gQ<<(uint(ah&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(gP))) = uint8(tP)
	gR = ah + gQ
	if gR < ah {
		goto es
	}
	dS = gR
et:
	qI = *(*float64)(unsafe.Add(a, _consts[35]))
	tQ = *(*int32)(unsafe.Add(a, uint32(gL+base.I32_trunc_sat_f64_u(qI))+4))
	if dS <= tQ {
		ah = dS
		goto ep
	}
	qJ = qI
eo:
	gS = cN + 1
	if gS < cN {
		goto eu
	}
	dT = gS
ev:
	if dT < gw {
		cN = dT
		fs = qJ
		goto en
	}
	goto a
bH:
	O = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if 255 < O {
		goto ew
	}
	fB = b + 848
	sn = 0
	so = m.G0
	P = so - 16
	m.G0 = P
	sp = *(*int32)(unsafe.Add(a, _consts[37]))
	fC = sp + 1
	dD = *(*int32)(unsafe.Add(a, _consts[38]))
	if fC <= dD {
		goto ex
	}
	if dD != 0 {
		goto ey
	}
	bN = float64(4096)
ez:
	if base.F64_gt(bN, float64(-2.147483649e+09)) == 0 {
		goto am
	}
	if base.F64_lt(bN, float64(2.147483648e+09)) == 0 {
		goto am
	}
	fD = base.I32_trunc_sat_f64_s(bN)
eA:
	Q = fD
eB:
	if Q < fC {
		Q = Q << 1
		goto eB
	}
	Fn8829(m, P, Q)
	a = m.M
	CV = *(*int64)(unsafe.Add(a, uint32(P)+8))
	qq = *(*float64)(unsafe.Add(a, uint32(P)))
	qr = *(*float64)(unsafe.Add(a, _consts[36]))
	if base.F64_eq(qr, float64(0)) != 0 {
		goto an
	}
	sr = 0
	fE = *(*int32)(unsafe.Add(a, _consts[37]))
	if fE == sr {
		goto an
	}
	fF = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, fF+base.I32_trunc_sat_f64_u(qq), fF+base.I32_trunc_sat_f64_u(qr), fE)
an:
	*(*int64)(unsafe.Add(a, _consts[39])) = CV
	ss = 0
	*(*float64)(unsafe.Add(a, _consts[36])) = qq
	*(*int32)(unsafe.Add(a, _consts[38])) = Q
ex:
	oJ = 0
	*(*int64)(unsafe.Add(a, uint32(fB)+8)) = oJ
	*(*int64)(unsafe.Add(a, uint32(fB))) = oJ
	m.G0 = P + 16
	st = 0
	EF = *(*float64)(unsafe.Add(a, _consts[36]))
	su = *(*int32)(unsafe.Add(a, _consts[37]))
	fG = 1
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(EF)+su))) = uint8(fG)
	fH = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[37])) = fH + fG
	fI = b + 848
	sv = m.G0
	R = sv - 16
	m.G0 = R
	fJ = fH + 2
	dE = *(*int32)(unsafe.Add(a, _consts[38]))
	if fJ <= dE {
		goto eC
	}
	if dE != 0 {
		goto eD
	}
	bO = float64(4096)
eE:
	if base.F64_gt(bO, float64(-2.147483649e+09)) == 0 {
		goto ao
	}
	if base.F64_lt(bO, float64(2.147483648e+09)) == 0 {
		goto ao
	}
	fK = base.I32_trunc_sat_f64_s(bO)
eF:
	S = fK
eG:
	if S < fJ {
		S = S << 1
		goto eG
	}
	Fn8829(m, R, S)
	a = m.M
	CW = *(*int64)(unsafe.Add(a, uint32(R)+8))
	qs = *(*float64)(unsafe.Add(a, uint32(R)))
	qt = *(*float64)(unsafe.Add(a, _consts[36]))
	if base.F64_eq(qt, float64(0)) != 0 {
		goto ap
	}
	sx = 0
	fL = *(*int32)(unsafe.Add(a, _consts[37]))
	if fL == sx {
		goto ap
	}
	fM = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, fM+base.I32_trunc_sat_f64_u(qs), fM+base.I32_trunc_sat_f64_u(qt), fL)
ap:
	*(*int64)(unsafe.Add(a, _consts[39])) = CW
	sy = 0
	*(*float64)(unsafe.Add(a, _consts[36])) = qs
	*(*int32)(unsafe.Add(a, _consts[38])) = S
eC:
	oK = 0
	*(*int64)(unsafe.Add(a, uint32(fI)+8)) = oK
	*(*int64)(unsafe.Add(a, uint32(fI))) = oK
	m.G0 = R + 16
	sz = 0
	EG = *(*float64)(unsafe.Add(a, _consts[36]))
	sA = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(EG)+sA))) = uint8(O)
	sB = *(*int32)(unsafe.Add(a, _consts[37]))
	dJ = sB + 1
aq:
	*(*int32)(unsafe.Add(a, _consts[37])) = dJ
	goto a
ew:
	if 65535 < uint32(O) {
		goto eH
	}
	fN = b + 848
	sC = 0
	sD = m.G0
	T = sD - 16
	m.G0 = T
	sE = *(*int32)(unsafe.Add(a, _consts[37]))
	fO = sE + 1
	dF = *(*int32)(unsafe.Add(a, _consts[38]))
	if fO <= dF {
		goto eI
	}
	if dF != 0 {
		goto eJ
	}
	bP = float64(4096)
eK:
	if base.F64_gt(bP, float64(-2.147483649e+09)) == 0 {
		goto ar
	}
	if base.F64_lt(bP, float64(2.147483648e+09)) == 0 {
		goto ar
	}
	fP = base.I32_trunc_sat_f64_s(bP)
eL:
	U = fP
eM:
	if U < fO {
		U = U << 1
		goto eM
	}
	Fn8829(m, T, U)
	a = m.M
	CX = *(*int64)(unsafe.Add(a, uint32(T)+8))
	qu = *(*float64)(unsafe.Add(a, uint32(T)))
	qv = *(*float64)(unsafe.Add(a, _consts[36]))
	if base.F64_eq(qv, float64(0)) != 0 {
		goto as
	}
	sG = 0
	fQ = *(*int32)(unsafe.Add(a, _consts[37]))
	if fQ == sG {
		goto as
	}
	fR = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, fR+base.I32_trunc_sat_f64_u(qu), fR+base.I32_trunc_sat_f64_u(qv), fQ)
as:
	*(*int64)(unsafe.Add(a, _consts[39])) = CX
	sH = 0
	*(*float64)(unsafe.Add(a, _consts[36])) = qu
	*(*int32)(unsafe.Add(a, _consts[38])) = U
eI:
	oL = 0
	*(*int64)(unsafe.Add(a, uint32(fN)+8)) = oL
	*(*int64)(unsafe.Add(a, uint32(fN))) = oL
	m.G0 = T + 16
	sI = 0
	EH = *(*float64)(unsafe.Add(a, _consts[36]))
	sJ = *(*int32)(unsafe.Add(a, _consts[37]))
	sK = 2
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(EH)+sJ))) = uint8(sK)
	fS = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[37])) = fS + 1
	fT = b + 848
	sL = m.G0
	V = sL - 16
	m.G0 = V
	fU = fS + 3
	dG = *(*int32)(unsafe.Add(a, _consts[38]))
	if fU <= dG {
		goto eN
	}
	if dG != 0 {
		goto eO
	}
	bQ = float64(4096)
eP:
	if base.F64_gt(bQ, float64(-2.147483649e+09)) == 0 {
		goto at
	}
	if base.F64_lt(bQ, float64(2.147483648e+09)) == 0 {
		goto at
	}
	fV = base.I32_trunc_sat_f64_s(bQ)
eQ:
	W = fV
eR:
	if W < fU {
		W = W << 1
		goto eR
	}
	Fn8829(m, V, W)
	a = m.M
	CY = *(*int64)(unsafe.Add(a, uint32(V)+8))
	qw = *(*float64)(unsafe.Add(a, uint32(V)))
	qx = *(*float64)(unsafe.Add(a, _consts[36]))
	if base.F64_eq(qx, float64(0)) != 0 {
		goto au
	}
	sN = 0
	fW = *(*int32)(unsafe.Add(a, _consts[37]))
	if fW == sN {
		goto au
	}
	fX = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, fX+base.I32_trunc_sat_f64_u(qw), fX+base.I32_trunc_sat_f64_u(qx), fW)
au:
	*(*int64)(unsafe.Add(a, _consts[39])) = CY
	sO = 0
	*(*float64)(unsafe.Add(a, _consts[36])) = qw
	*(*int32)(unsafe.Add(a, _consts[38])) = W
eN:
	oM = 0
	*(*int64)(unsafe.Add(a, uint32(fT)+8)) = oM
	*(*int64)(unsafe.Add(a, uint32(fT))) = oM
	m.G0 = V + 16
	sP = 0
	EI = *(*float64)(unsafe.Add(a, _consts[36]))
	fY = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*uint16)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(EI)+fY))) = uint16(O)
	dJ = fY + 2
	goto aq
am:
	sq = Fn10005(m, bN)
	a = m.M
	fD = sq
	goto eA
ey:
	bN = base.F64_convert_i32_s(dD)
	goto ez
ao:
	sw = Fn10005(m, bO)
	a = m.M
	fK = sw
	goto eF
eD:
	bO = base.F64_convert_i32_s(dE)
	goto eE
eH:
	fZ = b + 848
	sQ = 0
	sR = m.G0
	X = sR - 16
	m.G0 = X
	sS = *(*int32)(unsafe.Add(a, _consts[37]))
	f0 = sS + 1
	dH = *(*int32)(unsafe.Add(a, _consts[38]))
	if f0 <= dH {
		goto eS
	}
	if dH != 0 {
		goto eT
	}
	bR = float64(4096)
eU:
	if base.F64_gt(bR, float64(-2.147483649e+09)) == 0 {
		goto av
	}
	if base.F64_lt(bR, float64(2.147483648e+09)) == 0 {
		goto av
	}
	f1 = base.I32_trunc_sat_f64_s(bR)
eV:
	Y = f1
eW:
	if Y < f0 {
		Y = Y << 1
		goto eW
	}
	Fn8829(m, X, Y)
	a = m.M
	CZ = *(*int64)(unsafe.Add(a, uint32(X)+8))
	qy = *(*float64)(unsafe.Add(a, uint32(X)))
	qz = *(*float64)(unsafe.Add(a, _consts[36]))
	if base.F64_eq(qz, float64(0)) != 0 {
		goto aw
	}
	sU = 0
	f2 = *(*int32)(unsafe.Add(a, _consts[37]))
	if f2 == sU {
		goto aw
	}
	f3 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, f3+base.I32_trunc_sat_f64_u(qy), f3+base.I32_trunc_sat_f64_u(qz), f2)
aw:
	*(*int64)(unsafe.Add(a, _consts[39])) = CZ
	sV = 0
	*(*float64)(unsafe.Add(a, _consts[36])) = qy
	*(*int32)(unsafe.Add(a, _consts[38])) = Y
eS:
	oN = 0
	*(*int64)(unsafe.Add(a, uint32(fZ)+8)) = oN
	*(*int64)(unsafe.Add(a, uint32(fZ))) = oN
	m.G0 = X + 16
	sW = 0
	EJ = *(*float64)(unsafe.Add(a, _consts[36]))
	sX = *(*int32)(unsafe.Add(a, _consts[37]))
	sY = 29
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(EJ)+sX))) = uint8(sY)
	f4 = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[37])) = f4 + 1
	f5 = b + 848
	sZ = m.G0
	Z = sZ - 16
	m.G0 = Z
	f6 = f4 + 5
	dI = *(*int32)(unsafe.Add(a, _consts[38]))
	if f6 <= dI {
		goto eX
	}
	if dI != 0 {
		goto eY
	}
	bS = float64(4096)
eZ:
	if base.F64_gt(bS, float64(-2.147483649e+09)) == 0 {
		goto ax
	}
	if base.F64_lt(bS, float64(2.147483648e+09)) == 0 {
		goto ax
	}
	f7 = base.I32_trunc_sat_f64_s(bS)
e0:
	aa = f7
e1:
	if aa < f6 {
		aa = aa << 1
		goto e1
	}
	Fn8829(m, Z, aa)
	a = m.M
	C0 = *(*int64)(unsafe.Add(a, uint32(Z)+8))
	qA = *(*float64)(unsafe.Add(a, uint32(Z)))
	qB = *(*float64)(unsafe.Add(a, _consts[36]))
	if base.F64_eq(qB, float64(0)) != 0 {
		goto ay
	}
	s1 = 0
	f8 = *(*int32)(unsafe.Add(a, _consts[37]))
	if f8 == s1 {
		goto ay
	}
	f9 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, f9+base.I32_trunc_sat_f64_u(qA), f9+base.I32_trunc_sat_f64_u(qB), f8)
ay:
	*(*int64)(unsafe.Add(a, _consts[39])) = C0
	s2 = 0
	*(*float64)(unsafe.Add(a, _consts[36])) = qA
	*(*int32)(unsafe.Add(a, _consts[38])) = aa
eX:
	oO = 0
	*(*int64)(unsafe.Add(a, uint32(f5)+8)) = oO
	*(*int64)(unsafe.Add(a, uint32(f5))) = oO
	m.G0 = Z + 16
	s3 = 0
	EK = *(*float64)(unsafe.Add(a, _consts[36]))
	s4 = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(EK)+s4))) = O
	s5 = *(*int32)(unsafe.Add(a, _consts[37]))
	dJ = s5 + 4
	goto aq
ar:
	sF = Fn10005(m, bP)
	a = m.M
	fP = sF
	goto eL
eJ:
	bP = base.F64_convert_i32_s(dF)
	goto eK
at:
	sM = Fn10005(m, bQ)
	a = m.M
	fV = sM
	goto eQ
eO:
	bQ = base.F64_convert_i32_s(dG)
	goto eP
av:
	sT = Fn10005(m, bR)
	a = m.M
	f1 = sT
	goto eV
eT:
	bR = base.F64_convert_i32_s(dH)
	goto eU
ax:
	s0 = Fn10005(m, bS)
	a = m.M
	f7 = s0
	goto e0
eY:
	bS = base.F64_convert_i32_s(dI)
	goto eZ
eb:
	EM = *(*float64)(unsafe.Add(a, _consts[35]))
	cK = base.I32_trunc_sat_f64_u(EM)
	gf = c + cK
	dL = cI << 3
	gg = gf + dL
	tg = *(*int32)(unsafe.Add(a, uint32(gg)))
	th = *(*int32)(unsafe.Add(a, uint32(gg)+4))
	if tg != th {
		cL = cK
		goto j
	}
	gh = dL + 8
	gi = gf + gh
	ti = *(*int32)(unsafe.Add(a, uint32(gi)))
	gj = *(*int32)(unsafe.Add(a, uint32(gi)+4))
	if ti != gj {
		cL = cK
		goto j
	}
	if 55295 < gj {
		cL = cK
		goto j
	}
	gk = b + 848
	tj = 3
	tk = 0
	tl = m.G0
	gl = 16
	dM = tl - gl
	m.G0 = dM
	gm = 1
	Fn8830(m, dM, gm)
	a = m.M
	tm = *(*int32)(unsafe.Add(a, _consts[0]))
	EN = *(*float64)(unsafe.Add(a, _consts[36]))
	tn = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*uint8)(unsafe.Add(a, uint32(tm+base.I32_trunc_sat_f64_u(EN)+tn))) = uint8(tj)
	oQ = 0
	*(*int64)(unsafe.Add(a, uint32(gk))) = oQ
	*(*int64)(unsafe.Add(a, uint32(gk)+8)) = oQ
	to = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[37])) = to + gm
	m.G0 = dM + gl
	gn = b + 848
	tp = 0
	EO = *(*float64)(unsafe.Add(a, _consts[35]))
	tq = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(EO)+dL)))
	tr = m.G0
	gp = 16
	dN = tr - gp
	m.G0 = dN
	gq = 2
	Fn8830(m, dN, gq)
	a = m.M
	oR = 0
	*(*int64)(unsafe.Add(a, uint32(gn))) = oR
	*(*int64)(unsafe.Add(a, uint32(gn)+8)) = oR
	gr = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[37])) = gr + gq
	ts = *(*int32)(unsafe.Add(a, _consts[0]))
	EP = *(*float64)(unsafe.Add(a, _consts[36]))
	*(*uint16)(unsafe.Add(a, uint32(gr+(ts+base.I32_trunc_sat_f64_u(EP))))) = uint16(tq)
	m.G0 = dN + gp
	gs = b + 848
	tt = 0
	EQ = *(*float64)(unsafe.Add(a, _consts[35]))
	tu = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(EQ)+gh)))
	tv = m.G0
	gt = 16
	dO = tv - gt
	m.G0 = dO
	gu = 2
	Fn8830(m, dO, gu)
	a = m.M
	oS = 0
	*(*int64)(unsafe.Add(a, uint32(gs))) = oS
	*(*int64)(unsafe.Add(a, uint32(gs)+8)) = oS
	gv = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[37])) = gv + gu
	tw = *(*int32)(unsafe.Add(a, _consts[0]))
	ER = *(*float64)(unsafe.Add(a, _consts[36]))
	*(*uint16)(unsafe.Add(a, uint32(gv+(tw+base.I32_trunc_sat_f64_u(ER))))) = uint16(tu)
	m.G0 = dO + gt
	goto a
ea:
	ga = b + 848
	s6 = 0
	s7 = m.G0
	ab = s7 - 16
	m.G0 = ab
	s8 = *(*int32)(unsafe.Add(a, _consts[37]))
	gb = s8 + 1
	dK = *(*int32)(unsafe.Add(a, _consts[38]))
	if gb <= dK {
		goto e2
	}
	if dK != 0 {
		goto e3
	}
	bT = float64(4096)
e4:
	if base.F64_gt(bT, float64(-2.147483649e+09)) == 0 {
		goto az
	}
	if base.F64_lt(bT, float64(2.147483648e+09)) == 0 {
		goto az
	}
	gc = base.I32_trunc_sat_f64_s(bT)
e5:
	ac = gc
e6:
	if ac < gb {
		ac = ac << 1
		goto e6
	}
	Fn8829(m, ab, ac)
	a = m.M
	C1 = *(*int64)(unsafe.Add(a, uint32(ab)+8))
	qC = *(*float64)(unsafe.Add(a, uint32(ab)))
	qD = *(*float64)(unsafe.Add(a, _consts[36]))
	if base.F64_eq(qD, float64(0)) != 0 {
		goto aA
	}
	ta = 0
	gd = *(*int32)(unsafe.Add(a, _consts[37]))
	if gd == ta {
		goto aA
	}
	ge = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, ge+base.I32_trunc_sat_f64_u(qC), ge+base.I32_trunc_sat_f64_u(qD), gd)
aA:
	*(*int64)(unsafe.Add(a, _consts[39])) = C1
	tb = 0
	*(*float64)(unsafe.Add(a, _consts[36])) = qC
	*(*int32)(unsafe.Add(a, _consts[38])) = ac
e2:
	oP = 0
	*(*int64)(unsafe.Add(a, uint32(ga)+8)) = oP
	*(*int64)(unsafe.Add(a, uint32(ga))) = oP
	m.G0 = ab + 16
	tc = 0
	EL = *(*float64)(unsafe.Add(a, _consts[36]))
	td = *(*int32)(unsafe.Add(a, _consts[37]))
	te = 28
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(EL)+td))) = uint8(te)
	tf = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[37])) = tf + 1
	goto a
az:
	s9 = Fn10005(m, bT)
	a = m.M
	gc = s9
	goto e5
e3:
	bT = base.F64_convert_i32_s(dK)
	goto e4
ec:
	gT = b + 848
	tR = 0
	tS = m.G0
	ai = tS - 16
	m.G0 = ai
	tT = *(*int32)(unsafe.Add(a, _consts[37]))
	gU = tT + 1
	dU = *(*int32)(unsafe.Add(a, _consts[38]))
	if gU <= dU {
		goto e7
	}
	if dU != 0 {
		goto e8
	}
	bW = float64(4096)
e9:
	if base.F64_gt(bW, float64(-2.147483649e+09)) == 0 {
		goto aB
	}
	if base.F64_lt(bW, float64(2.147483648e+09)) == 0 {
		goto aB
	}
	gV = base.I32_trunc_sat_f64_s(bW)
fa:
	aj = gV
fb:
	if aj < gU {
		aj = aj << 1
		goto fb
	}
	Fn8829(m, ai, aj)
	a = m.M
	C4 = *(*int64)(unsafe.Add(a, uint32(ai)+8))
	qK = *(*float64)(unsafe.Add(a, uint32(ai)))
	qL = *(*float64)(unsafe.Add(a, _consts[36]))
	if base.F64_eq(qL, float64(0)) != 0 {
		goto aC
	}
	tV = 0
	gW = *(*int32)(unsafe.Add(a, _consts[37]))
	if gW == tV {
		goto aC
	}
	gX = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, gX+base.I32_trunc_sat_f64_u(qK), gX+base.I32_trunc_sat_f64_u(qL), gW)
aC:
	*(*int64)(unsafe.Add(a, _consts[39])) = C4
	tW = 0
	*(*float64)(unsafe.Add(a, _consts[36])) = qK
	*(*int32)(unsafe.Add(a, _consts[38])) = aj
e7:
	oV = 0
	*(*int64)(unsafe.Add(a, uint32(gT)+8)) = oV
	*(*int64)(unsafe.Add(a, uint32(gT))) = oV
	m.G0 = ai + 16
	tX = 0
	EX = *(*float64)(unsafe.Add(a, _consts[36]))
	tY = *(*int32)(unsafe.Add(a, _consts[37]))
	tZ = 5
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(EX)+tY))) = uint8(tZ)
	t0 = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[37])) = t0 + 1
	Fn9257(m, b+848, cI, cJ)
	a = m.M
	goto a
ai:
	tB = Fn10005(m, bU)
	a = m.M
	gz = tB
	goto eg
ee:
	bU = base.F64_convert_i32_s(dP)
	goto ef
ak:
	tI = Fn10005(m, bV)
	a = m.M
	gF = tI
	goto el
ej:
	bV = base.F64_convert_i32_s(dR)
	goto ek
eq:
	gO = gM
	goto er
es:
	dS = 2147483647
	goto et
eu:
	dT = 2147483647
	goto ev
aB:
	tU = Fn10005(m, bW)
	a = m.M
	gV = tU
	goto fa
e8:
	bW = base.F64_convert_i32_s(dU)
	goto e9
ag:
	t4 = Fn10005(m, bX)
	a = m.M
	g0 = t4
	goto d8
d6:
	bX = base.F64_convert_i32_s(dV)
	goto d7
dX:
	qO = float64(34)
	goto dY
ad:
	if base.F64_lt(G, float64(0)) != 0 {
		goto fc
	}
	g4 = 2147483647
fd:
	if base.F64_ne(G, G) != 0 {
		goto fe
	}
	g5 = g4
ff:
	g6 = g5
	goto dZ
fc:
	g4 = -2147483648
	goto fd
fe:
	g5 = 0
	goto ff
ae:
	ue = Fn10005(m, bY)
	a = m.M
	g9 = ue
	goto d3
d1:
	bY = base.F64_convert_i32_s(dW)
	goto d2
do:
	uV = *(*int32)(unsafe.Add(a, uint32(d)+8))
	hI = b + 848
	uW = 0
	uX = m.G0
	av = uX - 16
	m.G0 = av
	uY = *(*int32)(unsafe.Add(a, _consts[37]))
	hJ = uY + 1
	d3 = *(*int32)(unsafe.Add(a, _consts[38]))
	if hJ <= d3 {
		goto fg
	}
	if d3 != 0 {
		goto fh
	}
	b2 = float64(4096)
fi:
	if base.F64_gt(b2, float64(-2.147483649e+09)) == 0 {
		goto aD
	}
	if base.F64_lt(b2, float64(2.147483648e+09)) == 0 {
		goto aD
	}
	hK = base.I32_trunc_sat_f64_s(b2)
fj:
	aw = hK
fk:
	if aw < hJ {
		aw = aw << 1
		goto fk
	}
	Fn8829(m, av, aw)
	a = m.M
	Di = *(*int64)(unsafe.Add(a, uint32(av)+8))
	qY = *(*float64)(unsafe.Add(a, uint32(av)))
	qZ = *(*float64)(unsafe.Add(a, _consts[36]))
	if base.F64_eq(qZ, float64(0)) != 0 {
		goto aE
	}
	u0 = 0
	hL = *(*int32)(unsafe.Add(a, _consts[37]))
	if hL == u0 {
		goto aE
	}
	hM = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, hM+base.I32_trunc_sat_f64_u(qY), hM+base.I32_trunc_sat_f64_u(qZ), hL)
aE:
	*(*int64)(unsafe.Add(a, _consts[39])) = Di
	u1 = 0
	*(*float64)(unsafe.Add(a, _consts[36])) = qY
	*(*int32)(unsafe.Add(a, _consts[38])) = aw
fg:
	o3 = 0
	*(*int64)(unsafe.Add(a, uint32(hI)+8)) = o3
	*(*int64)(unsafe.Add(a, uint32(hI))) = o3
	m.G0 = av + 16
	u2 = 0
	E7 = *(*float64)(unsafe.Add(a, _consts[36]))
	u3 = *(*int32)(unsafe.Add(a, _consts[37]))
	if uV != 0 {
		goto fl
	}
	hN = 20
fm:
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(E7)+u3))) = uint8(hN)
	u4 = 0
	hO = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[37])) = hO + 1
	hP = b + 848
	u5 = m.G0
	ax = u5 - 16
	m.G0 = ax
	hQ = hO + 3
	d4 = *(*int32)(unsafe.Add(a, _consts[38]))
	if hQ <= d4 {
		goto fn
	}
	if d4 != 0 {
		goto fo
	}
	b3 = float64(4096)
fp:
	if base.F64_gt(b3, float64(-2.147483649e+09)) == 0 {
		goto aF
	}
	if base.F64_lt(b3, float64(2.147483648e+09)) == 0 {
		goto aF
	}
	hR = base.I32_trunc_sat_f64_s(b3)
fq:
	ay = hR
fr:
	if ay < hQ {
		ay = ay << 1
		goto fr
	}
	Fn8829(m, ax, ay)
	a = m.M
	Dj = *(*int64)(unsafe.Add(a, uint32(ax)+8))
	q0 = *(*float64)(unsafe.Add(a, uint32(ax)))
	q1 = *(*float64)(unsafe.Add(a, _consts[36]))
	if base.F64_eq(q1, float64(0)) != 0 {
		goto aG
	}
	u7 = 0
	hS = *(*int32)(unsafe.Add(a, _consts[37]))
	if hS == u7 {
		goto aG
	}
	hT = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, hT+base.I32_trunc_sat_f64_u(q0), hT+base.I32_trunc_sat_f64_u(q1), hS)
aG:
	*(*int64)(unsafe.Add(a, _consts[39])) = Dj
	u8 = 0
	*(*float64)(unsafe.Add(a, _consts[36])) = q0
	*(*int32)(unsafe.Add(a, _consts[38])) = ay
fn:
	o4 = 0
	*(*int64)(unsafe.Add(a, uint32(hP)+8)) = o4
	*(*int64)(unsafe.Add(a, uint32(hP))) = o4
	m.G0 = ax + 16
	u9 = 0
	hU = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[37])) = hU + 2
	E8 = *(*float64)(unsafe.Add(a, _consts[36]))
	*(*uint16)(unsafe.Add(a, uint32(hU+(c+base.I32_trunc_sat_f64_u(E8))))) = uint16(cO)
	goto a
dq:
	hd = -1
	goto dr
aH:
	E1 = *(*float64)(unsafe.Add(a, uint32(b)+848))
	H = E1
	goto e
U:
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = ft
	oY = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = oY
	C9 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = C9
	Da = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = Da
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = oY
	Db = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = Db
	Fn9290(m, b+848, b+320, b+304)
	a = m.M
	uo = m.ExcPending
	if uo != 0 {
		goto b
	}
	goto aH
ds:
	if E&4398046511104 != 0 {
		he = b + 848
		*(*int64)(unsafe.Add(a, uint32(he)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(he))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(E)), float64(2.251799813685248e+15))
		goto aH
	}
	H = base.F64_convert_i32_u(base.I32_wrap_i64(E))
	goto e
b:
	return
V:
	ut = Fn10005(m, bZ)
	a = m.M
	hi = ut
	goto dw
du:
	bZ = base.F64_convert_i32_s(dY)
	goto dv
dy:
	hl = 39
	goto dz
dB:
	hm = -2147483648
	goto dC
dD:
	hn = 0
	goto dE
X:
	uD = Fn10005(m, b0)
	a = m.M
	hr = uD
	goto dI
dG:
	b0 = base.F64_convert_i32_s(d0)
	goto dH
dM:
	hv = -1
	goto dN
aI:
	E5 = *(*float64)(unsafe.Add(a, uint32(b)+848))
	n = E5
	goto f
Z:
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = dy
	o1 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = o1
	De = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = De
	Df = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = Df
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = o1
	Dg = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = Dg
	Fn9290(m, b+848, b+288, b+272)
	a = m.M
	uL = m.ExcPending
	if uL != 0 {
		goto b
	}
	goto aI
dO:
	if F&4398046511104 != 0 {
		hw = b + 848
		*(*int64)(unsafe.Add(a, uint32(hw)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(hw))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(F)), float64(2.251799813685248e+15))
		goto aI
	}
	n = base.F64_convert_i32_u(base.I32_wrap_i64(F))
	goto f
aa:
	if base.F64_lt(n, float64(0)) != 0 {
		goto fs
	}
	hx = 2147483647
ft:
	if base.F64_ne(n, n) != 0 {
		goto fu
	}
	hy = hx
fv:
	hz = hy
	goto dP
fs:
	hx = -2147483648
	goto ft
fu:
	hy = 0
	goto fv
ab:
	uP = Fn10005(m, b1)
	a = m.M
	hC = uP
	goto dT
dR:
	b1 = base.F64_convert_i32_s(d1)
	goto dS
dV:
	d2 = 2147483647
	goto dW
aD:
	uZ = Fn10005(m, b2)
	a = m.M
	hK = uZ
	goto fj
fh:
	b2 = base.F64_convert_i32_s(d3)
	goto fi
fl:
	hN = 38
	goto fm
aF:
	u6 = Fn10005(m, b3)
	a = m.M
	hR = u6
	goto fq
fo:
	b3 = base.F64_convert_i32_s(d4)
	goto fp
I:
	vd = Fn10005(m, b4)
	a = m.M
	hY = vd
	goto cW
cU:
	b4 = base.F64_convert_i32_s(d5)
	goto cV
K:
	vk = Fn10005(m, b5)
	a = m.M
	h4 = vk
	goto c1
cZ:
	b5 = base.F64_convert_i32_s(d6)
	goto c0
M:
	vq = Fn10005(m, b6)
	a = m.M
	ia = vq
	goto c6
c4:
	b6 = base.F64_convert_i32_s(d7)
	goto c5
O:
	vA = Fn10005(m, b7)
	a = m.M
	ih = vA
	goto dc
da:
	b7 = base.F64_convert_i32_s(d8)
	goto db
Q:
	vH = Fn10005(m, b8)
	a = m.M
	in = vH
	goto dh
df:
	b8 = base.F64_convert_i32_s(d9)
	goto dg
S:
	vN = Fn10005(m, b9)
	a = m.M
	it = vN
	goto dm
dk:
	b9 = base.F64_convert_i32_s(ea)
	goto dl
w:
	if base.F64_lt(I, float64(0)) != 0 {
		goto fw
	}
	iz = 2147483647
fx:
	if base.F64_ne(I, I) != 0 {
		goto fy
	}
	iA = iz
fz:
	cP = iA
	goto cp
fw:
	iz = -2147483648
	goto fx
fy:
	iA = 0
	goto fz
x:
	vZ = Fn10005(m, ca)
	a = m.M
	iD = vZ
	goto ct
cr:
	ca = base.F64_convert_i32_s(eb)
	goto cs
z:
	v6 = Fn10005(m, cb)
	a = m.M
	iJ = v6
	goto cy
cw:
	cb = base.F64_convert_i32_s(ec)
	goto cx
B:
	wd = Fn10005(m, cc)
	a = m.M
	iQ = wd
	goto cD
cB:
	cc = base.F64_convert_i32_s(ed)
	goto cC
D:
	wl = Fn10005(m, cd)
	a = m.M
	iX = wl
	goto cI
cG:
	cd = base.F64_convert_i32_s(ef)
	goto cH
F:
	wv = Fn10005(m, ce)
	a = m.M
	i3 = wv
	goto cO
cM:
	ce = base.F64_convert_i32_s(eg)
	goto cN
cR:
	i7 = -1
	goto cS
H:
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = dz
	wD = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_s(wD)
	dj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dj
	Dy = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = Dy
	Dz = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = Dz
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dj
	DA = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = DA
	DB = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = DB
	Fn9292(m, b+816, b+384, b+368, b+352)
	a = m.M
	wE = m.ExcPending
	if wE != 0 {
		goto b
	}
	goto a
u:
	if base.F64_lt(J, float64(0)) != 0 {
		goto fA
	}
	i9 = 2147483647
fB:
	if base.F64_ne(J, J) != 0 {
		goto fC
	}
	ja = i9
fD:
	aV = ja
	goto cj
fA:
	i9 = -2147483648
	goto fB
fC:
	ja = 0
	goto fD
ck:
	ro = base.F64_convert_i32_s(aV)
	Fr = *(*float64)(unsafe.Add(a, _consts[34]))
	jb = *(*int32)(unsafe.Add(a, uint32(c+cS*24+base.I32_trunc_sat_f64_u(Fr))+16))
	if jb != -1 {
		goto fE
	}
	jL = cS
fF:
	Fn9258(m, b+848, jL, j)
	a = m.M
	xt = m.ExcPending
	if xt != 0 {
		goto b
	}
	dB = ro
	goto cl
fE:
	eh = jb
	ei = cS
	cT = eh
	jc = ei
fG:
	wH = 0
	Fs = *(*float64)(unsafe.Add(a, _consts[40]))
	pl = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = pl
	pm = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = pm
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = pm
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = pl
	jd = base.I32_trunc_sat_f64_u(Fs)
	Fn10120(m, b+848, jd, b+640)
	a = m.M
	wI = *(*int32)(unsafe.Add(a, uint32(c+jd)))
	K = base.F64_add(base.F64_convert_i32_u(wI), float64(-1))
	if base.F64_gt(K, float64(-2.147483649e+09)) == wH {
		goto aJ
	}
	if base.F64_lt(K, float64(2.147483648e+09)) == 0 {
		goto aJ
	}
	cU = base.I32_trunc_sat_f64_s(K)
fH:
	jg = b + 848
	wJ = 0
	wK = m.G0
	aW = wK - 16
	m.G0 = aW
	wL = *(*int32)(unsafe.Add(a, _consts[37]))
	jh = wL + 1
	ej = *(*int32)(unsafe.Add(a, _consts[38]))
	if jh <= ej {
		goto fI
	}
	if ej != 0 {
		goto fJ
	}
	cf = float64(4096)
fK:
	if base.F64_gt(cf, float64(-2.147483649e+09)) == 0 {
		goto aK
	}
	if base.F64_lt(cf, float64(2.147483648e+09)) == 0 {
		goto aK
	}
	ji = base.I32_trunc_sat_f64_s(cf)
fL:
	aX = ji
fM:
	if aX < jh {
		aX = aX << 1
		goto fM
	}
	Fn8829(m, aW, aX)
	a = m.M
	DC = *(*int64)(unsafe.Add(a, uint32(aW)+8))
	rp = *(*float64)(unsafe.Add(a, uint32(aW)))
	rq = *(*float64)(unsafe.Add(a, _consts[36]))
	if base.F64_eq(rq, float64(0)) != 0 {
		goto aL
	}
	wN = 0
	jj = *(*int32)(unsafe.Add(a, _consts[37]))
	if jj == wN {
		goto aL
	}
	jk = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, jk+base.I32_trunc_sat_f64_u(rp), jk+base.I32_trunc_sat_f64_u(rq), jj)
aL:
	*(*int64)(unsafe.Add(a, _consts[39])) = DC
	wO = 0
	*(*float64)(unsafe.Add(a, _consts[36])) = rp
	*(*int32)(unsafe.Add(a, _consts[38])) = aX
fI:
	pn = 0
	*(*int64)(unsafe.Add(a, uint32(jg)+8)) = pn
	*(*int64)(unsafe.Add(a, uint32(jg))) = pn
	m.G0 = aW + 16
	wP = 0
	Ft = *(*float64)(unsafe.Add(a, _consts[36]))
	wQ = *(*int32)(unsafe.Add(a, _consts[37]))
	wR = 11
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Ft)+wQ))) = uint8(wR)
	ek = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[37])) = ek + 1
	jl = b + 848
	wS = m.G0
	aY = wS - 16
	m.G0 = aY
	jm = ek + 5
	el = *(*int32)(unsafe.Add(a, _consts[38]))
	if jm <= el {
		goto fN
	}
	if el != 0 {
		goto fO
	}
	cg = float64(4096)
fP:
	if base.F64_gt(cg, float64(-2.147483649e+09)) == 0 {
		goto aM
	}
	if base.F64_lt(cg, float64(2.147483648e+09)) == 0 {
		goto aM
	}
	jn = base.I32_trunc_sat_f64_s(cg)
fQ:
	aZ = jn
fR:
	if aZ < jm {
		aZ = aZ << 1
		goto fR
	}
	Fn8829(m, aY, aZ)
	a = m.M
	DD = *(*int64)(unsafe.Add(a, uint32(aY)+8))
	rr = *(*float64)(unsafe.Add(a, uint32(aY)))
	rs = *(*float64)(unsafe.Add(a, _consts[36]))
	if base.F64_eq(rs, float64(0)) != 0 {
		goto aN
	}
	wU = 0
	jo = *(*int32)(unsafe.Add(a, _consts[37]))
	if jo == wU {
		goto aN
	}
	jp = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, jp+base.I32_trunc_sat_f64_u(rr), jp+base.I32_trunc_sat_f64_u(rs), jo)
aN:
	*(*int64)(unsafe.Add(a, _consts[39])) = DD
	wV = 0
	*(*float64)(unsafe.Add(a, _consts[36])) = rr
	*(*int32)(unsafe.Add(a, _consts[38])) = aZ
fN:
	po = 0
	*(*int64)(unsafe.Add(a, uint32(jl)+8)) = po
	*(*int64)(unsafe.Add(a, uint32(jl))) = po
	m.G0 = aY + 16
	wW = 0
	Fu = *(*float64)(unsafe.Add(a, _consts[36]))
	wX = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Fu)+wX))) = ek + 9
	wY = *(*int32)(unsafe.Add(a, _consts[37]))
	jq = 4
	jr = wY + jq
	*(*int32)(unsafe.Add(a, _consts[37])) = jr
	Fv = *(*float64)(unsafe.Add(a, _consts[41]))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(jr)
	dk = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dk
	DE = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = DE
	cV = b + 848
	js = base.I32_trunc_sat_f64_u(Fv)
	Fn10120(m, cV, js, b+624)
	a = m.M
	dA = base.F64_convert_i32_s(cU)
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dk
	DF = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = DF
	Fn10120(m, cV, js, b+608)
	a = m.M
	wZ = m.G0
	a0 = wZ - 16
	m.G0 = a0
	w0 = *(*int32)(unsafe.Add(a, _consts[37]))
	jt = w0 + jq
	em = *(*int32)(unsafe.Add(a, _consts[38]))
	if jt <= em {
		goto fS
	}
	if em != 0 {
		goto fT
	}
	ch = float64(4096)
fU:
	if base.F64_gt(ch, float64(-2.147483649e+09)) == 0 {
		goto aO
	}
	if base.F64_lt(ch, float64(2.147483648e+09)) == 0 {
		goto aO
	}
	ju = base.I32_trunc_sat_f64_s(ch)
fV:
	a1 = ju
fW:
	if a1 < jt {
		a1 = a1 << 1
		goto fW
	}
	Fn8829(m, a0, a1)
	a = m.M
	DG = *(*int64)(unsafe.Add(a, uint32(a0)+8))
	rt = *(*float64)(unsafe.Add(a, uint32(a0)))
	ru = *(*float64)(unsafe.Add(a, _consts[36]))
	if base.F64_eq(ru, float64(0)) != 0 {
		goto aP
	}
	w2 = 0
	jv = *(*int32)(unsafe.Add(a, _consts[37]))
	if jv == w2 {
		goto aP
	}
	jw = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, jw+base.I32_trunc_sat_f64_u(rt), jw+base.I32_trunc_sat_f64_u(ru), jv)
aP:
	*(*int64)(unsafe.Add(a, _consts[39])) = DG
	w3 = 0
	*(*float64)(unsafe.Add(a, _consts[36])) = rt
	*(*int32)(unsafe.Add(a, _consts[38])) = a1
fS:
	pp = 0
	*(*int64)(unsafe.Add(a, uint32(cV)+8)) = pp
	*(*int64)(unsafe.Add(a, uint32(cV))) = pp
	m.G0 = a0 + 16
	w4 = 0
	Fw = *(*float64)(unsafe.Add(a, _consts[36]))
	w5 = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Fw)+w5))) = w4
	w6 = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[37])) = w6 + 4
	Fn9258(m, b+848, jc, j)
	a = m.M
	w7 = m.ExcPending
	if w7 != 0 {
		goto b
	}
	jx = b + 848
	w8 = 0
	w9 = m.G0
	a2 = w9 - 16
	m.G0 = a2
	xa = *(*int32)(unsafe.Add(a, _consts[37]))
	jy = xa + 1
	en = *(*int32)(unsafe.Add(a, _consts[38]))
	if jy <= en {
		goto fX
	}
	if en != 0 {
		goto fY
	}
	ci = float64(4096)
fZ:
	if base.F64_gt(ci, float64(-2.147483649e+09)) == 0 {
		goto aQ
	}
	if base.F64_lt(ci, float64(2.147483648e+09)) == 0 {
		goto aQ
	}
	jz = base.I32_trunc_sat_f64_s(ci)
f0:
	a3 = jz
f1:
	if a3 < jy {
		a3 = a3 << 1
		goto f1
	}
	Fn8829(m, a2, a3)
	a = m.M
	DH = *(*int64)(unsafe.Add(a, uint32(a2)+8))
	rv = *(*float64)(unsafe.Add(a, uint32(a2)))
	rw = *(*float64)(unsafe.Add(a, _consts[36]))
	if base.F64_eq(rw, float64(0)) != 0 {
		goto aR
	}
	xc = 0
	jA = *(*int32)(unsafe.Add(a, _consts[37]))
	if jA == xc {
		goto aR
	}
	jB = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, jB+base.I32_trunc_sat_f64_u(rv), jB+base.I32_trunc_sat_f64_u(rw), jA)
aR:
	*(*int64)(unsafe.Add(a, _consts[39])) = DH
	xd = 0
	*(*float64)(unsafe.Add(a, _consts[36])) = rv
	*(*int32)(unsafe.Add(a, _consts[38])) = a3
fX:
	pq = 0
	*(*int64)(unsafe.Add(a, uint32(jx)+8)) = pq
	*(*int64)(unsafe.Add(a, uint32(jx))) = pq
	m.G0 = a2 + 16
	xe = 0
	Fx = *(*float64)(unsafe.Add(a, _consts[36]))
	xf = *(*int32)(unsafe.Add(a, _consts[37]))
	xg = 12
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Fx)+xf))) = uint8(xg)
	xh = *(*int32)(unsafe.Add(a, _consts[37]))
	jC = xh + 1
	*(*int32)(unsafe.Add(a, _consts[37])) = jC
	Fy = *(*float64)(unsafe.Add(a, _consts[41]))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(jC)
	dl = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dl
	DI = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = DI
	cW = b + 848
	jD = base.I32_trunc_sat_f64_u(Fy)
	Fn10120(m, cW, jD, b+592)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = ro
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dl
	DJ = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = DJ
	Fn10120(m, cW, jD, b+576)
	a = m.M
	xi = m.G0
	a4 = xi - 16
	m.G0 = a4
	xj = *(*int32)(unsafe.Add(a, _consts[37]))
	jE = xj + 4
	eo = *(*int32)(unsafe.Add(a, _consts[38]))
	if jE <= eo {
		goto f2
	}
	if eo != 0 {
		goto f3
	}
	cj = float64(4096)
f4:
	if base.F64_gt(cj, float64(-2.147483649e+09)) == 0 {
		goto aS
	}
	if base.F64_lt(cj, float64(2.147483648e+09)) == 0 {
		goto aS
	}
	jF = base.I32_trunc_sat_f64_s(cj)
f5:
	a5 = jF
f6:
	if a5 < jE {
		a5 = a5 << 1
		goto f6
	}
	Fn8829(m, a4, a5)
	a = m.M
	DK = *(*int64)(unsafe.Add(a, uint32(a4)+8))
	rx = *(*float64)(unsafe.Add(a, uint32(a4)))
	ry = *(*float64)(unsafe.Add(a, _consts[36]))
	if base.F64_eq(ry, float64(0)) != 0 {
		goto aT
	}
	xl = 0
	jG = *(*int32)(unsafe.Add(a, _consts[37]))
	if jG == xl {
		goto aT
	}
	jH = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, jH+base.I32_trunc_sat_f64_u(rx), jH+base.I32_trunc_sat_f64_u(ry), jG)
aT:
	*(*int64)(unsafe.Add(a, _consts[39])) = DK
	xm = 0
	*(*float64)(unsafe.Add(a, _consts[36])) = rx
	*(*int32)(unsafe.Add(a, _consts[38])) = a5
f2:
	pr = 0
	*(*int64)(unsafe.Add(a, uint32(cW)+8)) = pr
	*(*int64)(unsafe.Add(a, uint32(cW))) = pr
	m.G0 = a4 + 16
	xn = 0
	Fz = *(*float64)(unsafe.Add(a, _consts[36]))
	xo = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Fz)+xo))) = xn
	xp = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[37])) = xp + 4
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 72
	FA = *(*float64)(unsafe.Add(a, _consts[40]))
	jI = base.I32_trunc_sat_f64_u(FA)
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(jI)
	if -1 < cU {
		cX = cU
		goto f7
	}
	if base.F64_gt(dA, float64(0)) != 0 {
		goto f8
	}
	jJ = 0
f9:
	cX = jJ
f7:
	if 2147483646 < uint32(cX) {
		goto aU
	}
	if base.F64_ne(dA, base.F64_convert_i32_u(cX)) != 0 {
		goto aU
	}
	xq = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(xq)
	ps = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ps
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ps
	DL = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = DL
	Fn10112(m, jI, cX, b+512)
	a = m.M
ga:
	FB = *(*float64)(unsafe.Add(a, _consts[34]))
	jK = *(*int32)(unsafe.Add(a, uint32(c+cT*24+base.I32_trunc_sat_f64_u(FB))+16))
	if jK != -1 {
		eh = jK
		ei = cT
		cT = eh
		jc = ei
		goto fG
	}
	jL = cT
	goto fF
aJ:
	if base.F64_lt(K, float64(0)) != 0 {
		goto gb
	}
	je = 2147483647
gc:
	if base.F64_ne(K, K) != 0 {
		goto gd
	}
	jf = je
ge:
	cU = jf
	goto fH
gb:
	je = -2147483648
	goto gc
gd:
	jf = 0
	goto ge
aK:
	wM = Fn10005(m, cf)
	a = m.M
	ji = wM
	goto fL
fJ:
	cf = base.F64_convert_i32_s(ej)
	goto fK
aM:
	wT = Fn10005(m, cg)
	a = m.M
	jn = wT
	goto fQ
fO:
	cg = base.F64_convert_i32_s(el)
	goto fP
aO:
	w1 = Fn10005(m, ch)
	a = m.M
	ju = w1
	goto fV
fT:
	ch = base.F64_convert_i32_s(em)
	goto fU
aQ:
	xb = Fn10005(m, ci)
	a = m.M
	jz = xb
	goto f0
fY:
	ci = base.F64_convert_i32_s(en)
	goto fZ
aS:
	xk = Fn10005(m, cj)
	a = m.M
	jF = xk
	goto f5
f3:
	cj = base.F64_convert_i32_s(eo)
	goto f4
f8:
	jJ = -1
	goto f9
aU:
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = dA
	xr = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_s(xr)
	dm = 1
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dm
	DM = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = DM
	DN = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = DN
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dm
	DO = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = DO
	DP = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = DP
	Fn9292(m, b+832, b+560, b+544, b+528)
	a = m.M
	xs = m.ExcPending
	if xs != 0 {
		goto b
	}
	goto ga
cn:
	jN = -1
	goto co
v:
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = dB
	xv = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_s(xv)
	dn = 1
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dn
	DR = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = DR
	DS = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = DS
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dn
	DT = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = DT
	DU = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = DU
	Fn9292(m, b+816, b+496, b+480, b+464)
	a = m.M
	xw = m.ExcPending
	if xw != 0 {
		goto b
	}
	goto a
ch:
	jQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if jQ == -1 {
		goto a
	}
	jR = jQ
	eq = -1
gf:
	jS = eq + 1
	jT = *(*int32)(unsafe.Add(a, uint32(c+cH+jR*24)+16))
	if jT != -1 {
		jR = jT
		eq = jS
		goto gf
	}
	cZ = eq + 2
	er = jS
gg:
	FE = *(*float64)(unsafe.Add(a, _consts[34]))
	jU = base.I32_trunc_sat_f64_u(FE)
	jV = *(*int32)(unsafe.Add(a, uint32(y+jU)+12))
	if uint32(cZ) < 2 {
		goto cg
	}
	jW = jV
	jX = er
gh:
	jY = *(*int32)(unsafe.Add(a, uint32(c+jU+jW*24)+16))
	jZ = jX + -1
	if jZ != 0 {
		jW = jY
		jX = jZ
		goto gh
	}
	Fn9258(m, b+848, jY, j)
	a = m.M
	xy = m.ExcPending
	if xy != 0 {
		goto b
	}
	if 1 < cZ {
		cZ = cZ + -1
		er = er + -1
		goto gg
	}
	goto a
h:
	c6 = *(*int32)(unsafe.Add(a, uint32(c+q*24+cH)+20))
	y4 = 0
	F2 = *(*float64)(unsafe.Add(a, _consts[40]))
	pI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = pI
	pJ = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = pJ
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = pJ
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = pI
	lp = base.I32_trunc_sat_f64_u(F2)
	Fn10120(m, b+848, lp, b+224)
	a = m.M
	y5 = *(*int32)(unsafe.Add(a, uint32(c+lp)))
	L = base.F64_add(base.F64_convert_i32_u(y5), float64(-1))
	if base.F64_gt(L, float64(-2.147483649e+09)) == y4 {
		goto aV
	}
	if base.F64_lt(L, float64(2.147483648e+09)) == 0 {
		goto aV
	}
	l = base.I32_trunc_sat_f64_s(L)
gi:
	c7 = int32(uint32(c6) >> 16)
	if k != 1 {
		goto gj
	}
	if o != 0 {
		goto aW
	}
	y6 = 0
	c8 = *(*int32)(unsafe.Add(a, _consts[0]))
	F3 = *(*float64)(unsafe.Add(a, _consts[34]))
	r = c8 + q*24 + base.I32_trunc_sat_f64_u(F3)
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	switch c9 + -1 {
	case 0:
		goto gk
	case 1:
		goto gl
	case 2:
		D = 1
		goto g
	default:
	}
	if c9&251 == 0 {
		goto aX
	}
	if c9&253 == 5 {
		goto aX
	}
	switch c9 + -6 {
	case 0, 3:
		goto gm
	default:
		D = 0
	case 2:
		goto gn
	case 4:
		goto gp
	}
g:
	t = D
c:
	if t == 0 {
		goto gq
	}
	lH = b + 848
	zf = 11
	zg = 0
	zh = m.G0
	lI = 16
	eR = zh - lI
	m.G0 = eR
	lJ = 1
	Fn8830(m, eR, lJ)
	a = m.M
	zi = *(*int32)(unsafe.Add(a, _consts[0]))
	F7 = *(*float64)(unsafe.Add(a, _consts[36]))
	zj = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*uint8)(unsafe.Add(a, uint32(zi+base.I32_trunc_sat_f64_u(F7)+zj))) = uint8(zf)
	pK = 0
	*(*int64)(unsafe.Add(a, uint32(lH))) = pK
	*(*int64)(unsafe.Add(a, uint32(lH)+8)) = pK
	zk = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[37])) = zk + lJ
	m.G0 = eR + lI
	if c0 == 0 {
		goto gr
	}
	lK = b + 848
	zl = 0
	zm = *(*int32)(unsafe.Add(a, _consts[37]))
	zn = m.G0
	lL = 16
	eS = zn - lL
	m.G0 = eS
	lM = 4
	Fn8830(m, eS, lM)
	a = m.M
	zo = *(*int32)(unsafe.Add(a, _consts[0]))
	F8 = *(*float64)(unsafe.Add(a, _consts[36]))
	zp = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(zo+base.I32_trunc_sat_f64_u(F8)+zp))) = zm + 8
	pL = 0
	*(*int64)(unsafe.Add(a, uint32(lK))) = pL
	*(*int64)(unsafe.Add(a, uint32(lK)+8)) = pL
	zq = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[37])) = zq + lM
	m.G0 = eS + lL
	lN = b + 848
	zr = 0
	zs = m.G0
	lO = 64
	e = zs - lO
	m.G0 = e
	F9 = *(*float64)(unsafe.Add(a, _consts[41]))
	zt = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_s(zt)
	dp = 1
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = dp
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = dp
	DZ = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = DZ
	eT = e + 48
	lP = base.I32_trunc_sat_f64_u(F9)
	Fn10120(m, eT, lP, e+16)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_s(l)
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = dp
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = dp
	D0 = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e))) = D0
	Fn10120(m, eT, lP, e)
	a = m.M
	lQ = 4
	Fn8830(m, eT, lQ)
	a = m.M
	zu = *(*int32)(unsafe.Add(a, _consts[0]))
	Ga = *(*float64)(unsafe.Add(a, _consts[36]))
	zv = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(zu+base.I32_trunc_sat_f64_u(Ga)+zv))) = zr
	pM = 0
	*(*int64)(unsafe.Add(a, uint32(lN))) = pM
	*(*int64)(unsafe.Add(a, uint32(lN)+8)) = pM
	zw = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[37])) = zw + lQ
	m.G0 = e + lO
aW:
	if c7 != 0 {
		lX = b + 848
		zJ = 19
		zK = 0
		zL = m.G0
		lY = 16
		eX = zL - lY
		m.G0 = eX
		lZ = 1
		Fn8830(m, eX, lZ)
		a = m.M
		zM = *(*int32)(unsafe.Add(a, _consts[0]))
		Ge = *(*float64)(unsafe.Add(a, _consts[36]))
		zN = *(*int32)(unsafe.Add(a, _consts[37]))
		*(*uint8)(unsafe.Add(a, uint32(zM+base.I32_trunc_sat_f64_u(Ge)+zN))) = uint8(zJ)
		pP = 0
		*(*int64)(unsafe.Add(a, uint32(lX))) = pP
		*(*int64)(unsafe.Add(a, uint32(lX)+8)) = pP
		zO = *(*int32)(unsafe.Add(a, _consts[37]))
		*(*int32)(unsafe.Add(a, _consts[37])) = zO + lZ
		m.G0 = eX + lY
		l3 = b + 848
		l4 = c6 & 65535
		zP = 0
		zQ = m.G0
		l5 = 16
		eY = zQ - l5
		m.G0 = eY
		l6 = 2
		Fn8830(m, eY, l6)
		a = m.M
		pQ = 0
		*(*int64)(unsafe.Add(a, uint32(l3))) = pQ
		*(*int64)(unsafe.Add(a, uint32(l3)+8)) = pQ
		l7 = *(*int32)(unsafe.Add(a, _consts[37]))
		*(*int32)(unsafe.Add(a, _consts[37])) = l7 + l6
		zR = *(*int32)(unsafe.Add(a, _consts[0]))
		Gf = *(*float64)(unsafe.Add(a, _consts[36]))
		*(*uint16)(unsafe.Add(a, uint32(l7+(zR+base.I32_trunc_sat_f64_u(Gf))))) = uint16(l4)
		m.G0 = eY + l5
		l8 = b + 848
		zS = l4 + c7
		zT = 0
		zU = m.G0
		l9 = 16
		eZ = zU - l9
		m.G0 = eZ
		ma = 2
		Fn8830(m, eZ, ma)
		a = m.M
		pR = 0
		*(*int64)(unsafe.Add(a, uint32(l8))) = pR
		*(*int64)(unsafe.Add(a, uint32(l8)+8)) = pR
		mb = *(*int32)(unsafe.Add(a, _consts[37]))
		*(*int32)(unsafe.Add(a, _consts[37])) = mb + ma
		zV = *(*int32)(unsafe.Add(a, _consts[0]))
		Gg = *(*float64)(unsafe.Add(a, _consts[36]))
		*(*uint16)(unsafe.Add(a, uint32(mb+(zV+base.I32_trunc_sat_f64_u(Gg))))) = uint16(zS)
		m.G0 = eZ + l9
	}
	Fn9258(m, b+848, q, j)
	a = m.M
	zW = m.ExcPending
	if zW != 0 {
		goto b
	}
	Fn8924(m, b+848, l)
	a = m.M
	zX = m.ExcPending
	if zX != 0 {
		goto b
	}
	goto a
bR:
	xD = *(*int32)(unsafe.Add(a, uint32(es)+8))
	if xD != 0 {
		goto gs
	}
	j1 = 0
gt:
	C = j1
	goto l
bQ:
	xC = *(*int32)(unsafe.Add(a, uint32(es)+4))
	C = base.B2i32(xC < 65536)
	goto l
gs:
	j1 = 2
	goto gt
gu:
	kF = b + 848
	ym = 10
	yn = 0
	yo = m.G0
	kG = 16
	eC = yo - kG
	m.G0 = eC
	kH = 1
	Fn8830(m, eC, kH)
	a = m.M
	yp = *(*int32)(unsafe.Add(a, _consts[0]))
	FR = *(*float64)(unsafe.Add(a, _consts[36]))
	yq = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*uint8)(unsafe.Add(a, uint32(yp+base.I32_trunc_sat_f64_u(FR)+yq))) = uint8(ym)
	pC = 0
	*(*int64)(unsafe.Add(a, uint32(kF))) = pC
	*(*int64)(unsafe.Add(a, uint32(kF)+8)) = pC
	yr = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[37])) = yr + kH
	m.G0 = eC + kG
	c3 = 0
	goto i
bT:
	ku = 1
	if C != ku {
		goto gu
	}
	kv = b + 848
	x3 = 7
	x4 = 0
	x5 = m.G0
	kw = 16
	ez = x5 - kw
	m.G0 = ez
	kx = 1
	Fn8830(m, ez, kx)
	a = m.M
	x6 = *(*int32)(unsafe.Add(a, _consts[0]))
	FN = *(*float64)(unsafe.Add(a, _consts[36]))
	x7 = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*uint8)(unsafe.Add(a, uint32(x6+base.I32_trunc_sat_f64_u(FN)+x7))) = uint8(x3)
	pz = 0
	*(*int64)(unsafe.Add(a, uint32(kv))) = pz
	*(*int64)(unsafe.Add(a, uint32(kv)+8)) = pz
	x8 = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[37])) = x8 + kx
	m.G0 = ez + kw
	c3 = ku
	goto i
aY:
	if c2 == -1 {
		goto d
	}
	if 65535 < c2 {
		goto d
	}
	j9 = b + 848
	xJ = 32
	xK = 0
	xL = m.G0
	ka = 16
	eu = xL - ka
	m.G0 = eu
	kb = 1
	Fn8830(m, eu, kb)
	a = m.M
	xM = *(*int32)(unsafe.Add(a, _consts[0]))
	FI = *(*float64)(unsafe.Add(a, _consts[36]))
	xN = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*uint8)(unsafe.Add(a, uint32(xM+base.I32_trunc_sat_f64_u(FI)+xN))) = uint8(xJ)
	pu = 0
	*(*int64)(unsafe.Add(a, uint32(j9))) = pu
	*(*int64)(unsafe.Add(a, uint32(j9)+8)) = pu
	xO = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[37])) = xO + kb
	m.G0 = eu + ka
	kc = b + 848
	xP = 0
	xQ = m.G0
	kd = 16
	ev = xQ - kd
	m.G0 = ev
	ke = 1
	Fn8830(m, ev, ke)
	a = m.M
	xR = *(*int32)(unsafe.Add(a, _consts[0]))
	FJ = *(*float64)(unsafe.Add(a, _consts[36]))
	xS = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*uint8)(unsafe.Add(a, uint32(xR+base.I32_trunc_sat_f64_u(FJ)+xS))) = uint8(j)
	pv = 0
	*(*int64)(unsafe.Add(a, uint32(kc))) = pv
	*(*int64)(unsafe.Add(a, uint32(kc)+8)) = pv
	xT = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[37])) = xT + ke
	m.G0 = ev + kd
	kf = b + 848
	xU = 0
	xV = m.G0
	kg = 16
	ew = xV - kg
	m.G0 = ew
	kh = 2
	Fn8830(m, ew, kh)
	a = m.M
	pw = 0
	*(*int64)(unsafe.Add(a, uint32(kf))) = pw
	*(*int64)(unsafe.Add(a, uint32(kf)+8)) = pw
	ki = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[37])) = ki + kh
	xW = *(*int32)(unsafe.Add(a, _consts[0]))
	FK = *(*float64)(unsafe.Add(a, _consts[36]))
	*(*uint16)(unsafe.Add(a, uint32(ki+(xW+base.I32_trunc_sat_f64_u(FK))))) = uint16(o)
	m.G0 = ew + kg
	if k == -1 {
		goto gv
	}
	v = base.F64_convert_i32_s(k)
gw:
	if base.F64_gt(v, float64(-2.147483649e+09)) == 0 {
		goto aZ
	}
	if base.F64_lt(v, float64(2.147483648e+09)) == 0 {
		goto aZ
	}
	kl = base.I32_trunc_sat_f64_s(v)
gx:
	km = b + 848
	xX = 0
	xY = m.G0
	kn = 16
	ex = xY - kn
	m.G0 = ex
	ko = 2
	Fn8830(m, ex, ko)
	a = m.M
	px = 0
	*(*int64)(unsafe.Add(a, uint32(km))) = px
	*(*int64)(unsafe.Add(a, uint32(km)+8)) = px
	kp = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[37])) = kp + ko
	xZ = *(*int32)(unsafe.Add(a, _consts[0]))
	FL = *(*float64)(unsafe.Add(a, _consts[36]))
	*(*uint16)(unsafe.Add(a, uint32(kp+(xZ+base.I32_trunc_sat_f64_u(FL))))) = uint16(kl)
	m.G0 = ex + kn
	kq = b + 848
	x0 = 0
	x1 = m.G0
	kr = 16
	ey = x1 - kr
	m.G0 = ey
	ks = 2
	Fn8830(m, ey, ks)
	a = m.M
	py = 0
	*(*int64)(unsafe.Add(a, uint32(kq))) = py
	*(*int64)(unsafe.Add(a, uint32(kq)+8)) = py
	kt = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[37])) = kt + ks
	x2 = *(*int32)(unsafe.Add(a, _consts[0]))
	FM = *(*float64)(unsafe.Add(a, _consts[36]))
	*(*uint16)(unsafe.Add(a, uint32(kt+(x2+base.I32_trunc_sat_f64_u(FM))))) = uint16(c2)
	m.G0 = ey + kr
	goto a
bU:
	FH = *(*float64)(unsafe.Add(a, _consts[35]))
	j7 = c + base.I32_trunc_sat_f64_u(FH) + et<<3
	xH = *(*int32)(unsafe.Add(a, uint32(j7)))
	if xH != 1 {
		goto d
	}
	xI = *(*int32)(unsafe.Add(a, uint32(j7)+4))
	if xI < 1114111 {
		goto gy
	}
	j8 = 0
gz:
	c2 = j8
	goto aY
bV:
	FG = *(*float64)(unsafe.Add(a, _consts[35]))
	c1 = c + base.I32_trunc_sat_f64_u(FG) + et<<3
	xE = *(*int32)(unsafe.Add(a, uint32(c1)))
	if xE != 0 {
		goto d
	}
	xF = *(*int32)(unsafe.Add(a, uint32(c1+12)))
	if xF < 1114111 {
		goto d
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	xG = *(*int32)(unsafe.Add(a, uint32(c1+8)))
	if xG-j5 == 2 {
		goto gA
	}
	j6 = -1
gB:
	c2 = j6
	goto aY
gA:
	j6 = j5 + 1
	goto gB
gy:
	j8 = -1
	goto gz
aZ:
	if base.F64_lt(v, float64(0)) != 0 {
		goto gC
	}
	kj = 2147483647
gD:
	if base.F64_ne(v, v) != 0 {
		goto gE
	}
	kk = kj
gF:
	kl = kk
	goto gx
gv:
	v = float64(65535)
	goto gw
gC:
	kj = -2147483648
	goto gD
gE:
	kk = 0
	goto gF
bW:
	kC = b + 848
	yg = 9
	yh = 0
	yi = m.G0
	kD = 16
	eB = yi - kD
	m.G0 = eB
	kE = 1
	Fn8830(m, eB, kE)
	a = m.M
	yj = *(*int32)(unsafe.Add(a, _consts[0]))
	FQ = *(*float64)(unsafe.Add(a, _consts[36]))
	yk = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*uint8)(unsafe.Add(a, uint32(yj+base.I32_trunc_sat_f64_u(FQ)+yk))) = uint8(yg)
	pB = 0
	*(*int64)(unsafe.Add(a, uint32(kC))) = pB
	*(*int64)(unsafe.Add(a, uint32(kC)+8)) = pB
	yl = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[37])) = yl + kE
	m.G0 = eB + kD
	c3 = ky
	goto i
m:
	yv = Fn10005(m, ck)
	a = m.M
	kK = yv
	goto b0
bY:
	ck = base.F64_convert_i32_s(eD)
	goto bZ
o:
	yB = Fn10005(m, cl)
	a = m.M
	kQ = yB
	goto b5
b3:
	cl = base.F64_convert_i32_s(eE)
	goto b4
q:
	if base.F64_lt(w, float64(0)) != 0 {
		goto gG
	}
	kU = 2147483647
gH:
	if base.F64_ne(w, w) != 0 {
		goto gI
	}
	kV = kU
gJ:
	kW = kV
	goto b9
b7:
	w = float64(65535)
	goto b8
gG:
	kU = -2147483648
	goto gH
gI:
	kV = 0
	goto gJ
r:
	yI = Fn10005(m, cm)
	a = m.M
	kZ = yI
	goto cd
cb:
	cm = base.F64_convert_i32_s(eF)
	goto cc
cf:
	if C != 2 {
		goto a
	}
	yQ = 0
	FX = *(*float64)(unsafe.Add(a, _consts[35]))
	FY = *(*float64)(unsafe.Add(a, _consts[34]))
	k7 = c + q*24 + base.I32_trunc_sat_f64_u(FY)
	eI = *(*int32)(unsafe.Add(a, uint32(k7)+8))
	eJ = *(*int32)(unsafe.Add(a, uint32(k7)+4))
	k8 = eI + eJ
	yR = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(FX)+k8<<3+-4)))
	if 255 < yR {
		goto gK
	}
	k9 = b + 848
	yS = 0
	yT = m.G0
	bc = yT - 16
	m.G0 = bc
	yU = *(*int32)(unsafe.Add(a, _consts[37]))
	la = yU + 32
	eK = *(*int32)(unsafe.Add(a, _consts[38]))
	if la <= eK {
		goto gL
	}
	if eK != 0 {
		goto gM
	}
	cn = float64(4096)
gN:
	if base.F64_gt(cn, float64(-2.147483649e+09)) == 0 {
		goto a0
	}
	if base.F64_lt(cn, float64(2.147483648e+09)) == 0 {
		goto a0
	}
	lb = base.I32_trunc_sat_f64_s(cn)
gO:
	bd = lb
gP:
	if bd < la {
		bd = bd << 1
		goto gP
	}
	Fn8829(m, bc, bd)
	a = m.M
	DY = *(*int64)(unsafe.Add(a, uint32(bc)+8))
	rF = *(*float64)(unsafe.Add(a, uint32(bc)))
	rG = *(*float64)(unsafe.Add(a, _consts[36]))
	if base.F64_eq(rG, float64(0)) != 0 {
		goto a1
	}
	yW = 0
	lc = *(*int32)(unsafe.Add(a, _consts[37]))
	if lc == yW {
		goto a1
	}
	ld = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, ld+base.I32_trunc_sat_f64_u(rF), ld+base.I32_trunc_sat_f64_u(rG), lc)
a1:
	*(*int64)(unsafe.Add(a, _consts[39])) = DY
	yX = 0
	*(*float64)(unsafe.Add(a, _consts[36])) = rF
	*(*int32)(unsafe.Add(a, _consts[38])) = bd
gL:
	pH = 0
	*(*int64)(unsafe.Add(a, uint32(k9)+8)) = pH
	*(*int64)(unsafe.Add(a, uint32(k9))) = pH
	m.G0 = bc + 16
	yY = 0
	FZ = *(*float64)(unsafe.Add(a, _consts[36]))
	c4 = c + base.I32_trunc_sat_f64_u(FZ) + eG
	do = 0
	*(*int64)(unsafe.Add(a, uint32(c4)+24)) = do
	*(*int64)(unsafe.Add(a, uint32(c4)+16)) = do
	*(*int64)(unsafe.Add(a, uint32(c4)+8)) = do
	*(*int64)(unsafe.Add(a, uint32(c4))) = do
	yZ = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[37])) = yZ + 32
	if eI < 1 {
		goto a
	}
	F0 = *(*float64)(unsafe.Add(a, _consts[35]))
	c5 = eJ
	fx = F0
gQ:
	le = base.I32_trunc_sat_f64_u(fx)
	lf = c5 << 3
	lg = *(*int32)(unsafe.Add(a, uint32(c+le+lf)))
	lh = c + lf
	y0 = *(*int32)(unsafe.Add(a, uint32(lh+le)+4))
	if y0 < lg {
		rI = fx
		goto gR
	}
	be = lg
gS:
	F1 = *(*float64)(unsafe.Add(a, _consts[36]))
	li = be>>3 + eG + base.I32_trunc_sat_f64_u(F1)
	lj = 2147483647
	if uint32(li) < uint32(lj) {
		goto gT
	}
	lk = lj
gU:
	ll = c + lk
	y1 = int32(*(*uint8)(unsafe.Add(a, uint32(ll))))
	lm = 1
	y2 = int32(int64(y1) | int64(lm<<(uint(be&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(ll))) = uint8(y2)
	ln = be + lm
	if ln < be {
		goto gV
	}
	eL = ln
gW:
	rH = *(*float64)(unsafe.Add(a, _consts[35]))
	y3 = *(*int32)(unsafe.Add(a, uint32(lh+base.I32_trunc_sat_f64_u(rH))+4))
	if eL <= y3 {
		be = eL
		goto gS
	}
	rI = rH
gR:
	lo = c5 + 1
	if lo < c5 {
		goto gX
	}
	eM = lo
gY:
	if eM < k8 {
		c5 = eM
		fx = rI
		goto gQ
	}
	goto a
gK:
	Fn9257(m, b+848, eJ, eI)
	a = m.M
	goto a
a0:
	yV = Fn10005(m, cn)
	a = m.M
	lb = yV
	goto gO
gM:
	cn = base.F64_convert_i32_s(eK)
	goto gN
gT:
	lk = li
	goto gU
gV:
	eL = 2147483647
	goto gW
gX:
	eM = 2147483647
	goto gY
aV:
	if base.F64_lt(L, float64(0)) != 0 {
		goto gZ
	}
	lq = 2147483647
g0:
	if base.F64_ne(L, L) != 0 {
		goto g1
	}
	lr = lq
g2:
	l = lr
	goto gi
gZ:
	lq = -2147483648
	goto g0
g1:
	lr = 0
	goto g2
k:
	z0 = 0
	Gh = *(*float64)(unsafe.Add(a, _consts[40]))
	pS = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = pS
	pT = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = pT
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = pT
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = pS
	mc = base.I32_trunc_sat_f64_u(Gh)
	Fn10120(m, b+848, mc, b+208)
	a = m.M
	z1 = *(*int32)(unsafe.Add(a, uint32(c+mc)))
	N = base.F64_add(base.F64_convert_i32_u(z1), float64(-1))
	if base.F64_gt(N, float64(-2.147483649e+09)) == z0 {
		goto a2
	}
	if base.F64_lt(N, float64(2.147483648e+09)) == 0 {
		goto a2
	}
	u = base.I32_trunc_sat_f64_s(N)
g3:
	if base.F64_eq(dC, float64(0)) != 0 {
		goto g4
	}
	mf = b + 848
	z2 = 0
	z3 = m.G0
	bf = z3 - 16
	m.G0 = bf
	z4 = *(*int32)(unsafe.Add(a, _consts[37]))
	mg = z4 + 1
	e1 = *(*int32)(unsafe.Add(a, _consts[38]))
	if mg <= e1 {
		goto g5
	}
	if e1 != 0 {
		goto g6
	}
	cq = float64(4096)
g7:
	if base.F64_gt(cq, float64(-2.147483649e+09)) == 0 {
		goto a3
	}
	if base.F64_lt(cq, float64(2.147483648e+09)) == 0 {
		goto a3
	}
	mh = base.I32_trunc_sat_f64_s(cq)
g8:
	bg = mh
g9:
	if bg < mg {
		bg = bg << 1
		goto g9
	}
	Fn8829(m, bf, bg)
	a = m.M
	D3 = *(*int64)(unsafe.Add(a, uint32(bf)+8))
	rK = *(*float64)(unsafe.Add(a, uint32(bf)))
	rL = *(*float64)(unsafe.Add(a, _consts[36]))
	if base.F64_eq(rL, float64(0)) != 0 {
		goto a4
	}
	z6 = 0
	mi = *(*int32)(unsafe.Add(a, _consts[37]))
	if mi == z6 {
		goto a4
	}
	mj = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, mj+base.I32_trunc_sat_f64_u(rK), mj+base.I32_trunc_sat_f64_u(rL), mi)
a4:
	*(*int64)(unsafe.Add(a, _consts[39])) = D3
	z7 = 0
	*(*float64)(unsafe.Add(a, _consts[36])) = rK
	*(*int32)(unsafe.Add(a, _consts[38])) = bg
g5:
	pU = 0
	*(*int64)(unsafe.Add(a, uint32(mf)+8)) = pU
	*(*int64)(unsafe.Add(a, uint32(mf))) = pU
	m.G0 = bf + 16
	z8 = 0
	Gi = *(*float64)(unsafe.Add(a, _consts[36]))
	z9 = *(*int32)(unsafe.Add(a, _consts[37]))
	Aa = 15
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Gi)+z9))) = uint8(Aa)
	mk = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[37])) = mk + 1
	ml = b + 848
	Ab = m.G0
	bh = Ab - 16
	m.G0 = bh
	mm = mk + 3
	e2 = *(*int32)(unsafe.Add(a, _consts[38]))
	if mm <= e2 {
		goto ha
	}
	if e2 != 0 {
		goto hb
	}
	cr = float64(4096)
hc:
	if base.F64_gt(cr, float64(-2.147483649e+09)) == 0 {
		goto a5
	}
	if base.F64_lt(cr, float64(2.147483648e+09)) == 0 {
		goto a5
	}
	mn = base.I32_trunc_sat_f64_s(cr)
hd:
	bi = mn
he:
	if bi < mm {
		bi = bi << 1
		goto he
	}
	Fn8829(m, bh, bi)
	a = m.M
	D4 = *(*int64)(unsafe.Add(a, uint32(bh)+8))
	rM = *(*float64)(unsafe.Add(a, uint32(bh)))
	rN = *(*float64)(unsafe.Add(a, _consts[36]))
	if base.F64_eq(rN, float64(0)) != 0 {
		goto a6
	}
	Ad = 0
	mo = *(*int32)(unsafe.Add(a, _consts[37]))
	if mo == Ad {
		goto a6
	}
	mp = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, mp+base.I32_trunc_sat_f64_u(rM), mp+base.I32_trunc_sat_f64_u(rN), mo)
a6:
	*(*int64)(unsafe.Add(a, _consts[39])) = D4
	Ae = 0
	*(*float64)(unsafe.Add(a, _consts[36])) = rM
	*(*int32)(unsafe.Add(a, _consts[38])) = bi
ha:
	pV = 0
	*(*int64)(unsafe.Add(a, uint32(ml)+8)) = pV
	*(*int64)(unsafe.Add(a, uint32(ml))) = pV
	m.G0 = bh + 16
	Af = 0
	mq = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[37])) = mq + 2
	Gj = *(*float64)(unsafe.Add(a, _consts[36]))
	*(*uint16)(unsafe.Add(a, uint32(mq+(c+base.I32_trunc_sat_f64_u(Gj))))) = uint16(p)
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 72
	Gk = *(*float64)(unsafe.Add(a, _consts[40]))
	mr = base.I32_trunc_sat_f64_u(Gk)
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(mr)
	fz = base.F64_convert_i32_s(u)
	if -1 < u {
		dc = u
		goto hf
	}
	if base.F64_gt(fz, float64(0)) != 0 {
		goto hg
	}
	ms = 0
hh:
	dc = ms
hf:
	if 2147483646 < uint32(dc) {
		goto a7
	}
	if base.F64_ne(fz, base.F64_convert_i32_u(dc)) != 0 {
		goto a7
	}
	Ag = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(Ag)
	pW = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = pW
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = pW
	D5 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = D5
	Fn10112(m, mr, dc, b+144)
	a = m.M
hi:
	mt = b + 848
	Aj = 0
	Ak = m.G0
	bj = Ak - 16
	m.G0 = bj
	Al = *(*int32)(unsafe.Add(a, _consts[37]))
	mu = Al + 1
	e3 = *(*int32)(unsafe.Add(a, _consts[38]))
	if mu <= e3 {
		goto hj
	}
	if e3 != 0 {
		goto hk
	}
	cs = float64(4096)
hl:
	if base.F64_gt(cs, float64(-2.147483649e+09)) == 0 {
		goto a8
	}
	if base.F64_lt(cs, float64(2.147483648e+09)) == 0 {
		goto a8
	}
	mv = base.I32_trunc_sat_f64_s(cs)
hm:
	bk = mv
hn:
	if bk < mu {
		bk = bk << 1
		goto hn
	}
	Fn8829(m, bj, bk)
	a = m.M
	Ea = *(*int64)(unsafe.Add(a, uint32(bj)+8))
	rO = *(*float64)(unsafe.Add(a, uint32(bj)))
	rP = *(*float64)(unsafe.Add(a, _consts[36]))
	if base.F64_eq(rP, float64(0)) != 0 {
		goto a9
	}
	An = 0
	mw = *(*int32)(unsafe.Add(a, _consts[37]))
	if mw == An {
		goto a9
	}
	mx = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, mx+base.I32_trunc_sat_f64_u(rO), mx+base.I32_trunc_sat_f64_u(rP), mw)
a9:
	*(*int64)(unsafe.Add(a, _consts[39])) = Ea
	Ao = 0
	*(*float64)(unsafe.Add(a, _consts[36])) = rO
	*(*int32)(unsafe.Add(a, _consts[38])) = bk
hj:
	pX = 0
	*(*int64)(unsafe.Add(a, uint32(mt)+8)) = pX
	*(*int64)(unsafe.Add(a, uint32(mt))) = pX
	m.G0 = bj + 16
	Ap = 0
	Gl = *(*float64)(unsafe.Add(a, _consts[36]))
	Aq = *(*int32)(unsafe.Add(a, _consts[37]))
	my = 16
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Gl)+Aq))) = uint8(my)
	mz = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[37])) = mz + 1
	mA = b + 848
	Ar = m.G0
	bl = Ar - my
	m.G0 = bl
	mB = mz + 3
	e4 = *(*int32)(unsafe.Add(a, _consts[38]))
	if mB <= e4 {
		goto ho
	}
	if e4 != 0 {
		goto hp
	}
	ct = float64(4096)
hq:
	if base.F64_gt(ct, float64(-2.147483649e+09)) == 0 {
		goto ba
	}
	if base.F64_lt(ct, float64(2.147483648e+09)) == 0 {
		goto ba
	}
	mC = base.I32_trunc_sat_f64_s(ct)
hr:
	bm = mC
hs:
	if bm < mB {
		bm = bm << 1
		goto hs
	}
	Fn8829(m, bl, bm)
	a = m.M
	Eb = *(*int64)(unsafe.Add(a, uint32(bl)+8))
	rQ = *(*float64)(unsafe.Add(a, uint32(bl)))
	rR = *(*float64)(unsafe.Add(a, _consts[36]))
	if base.F64_eq(rR, float64(0)) != 0 {
		goto bb
	}
	At = 0
	mD = *(*int32)(unsafe.Add(a, _consts[37]))
	if mD == At {
		goto bb
	}
	mE = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, mE+base.I32_trunc_sat_f64_u(rQ), mE+base.I32_trunc_sat_f64_u(rR), mD)
bb:
	*(*int64)(unsafe.Add(a, _consts[39])) = Eb
	Au = 0
	*(*float64)(unsafe.Add(a, _consts[36])) = rQ
	*(*int32)(unsafe.Add(a, _consts[38])) = bm
ho:
	pY = 0
	*(*int64)(unsafe.Add(a, uint32(mA)+8)) = pY
	*(*int64)(unsafe.Add(a, uint32(mA))) = pY
	m.G0 = bl + 16
	Av = 0
	mF = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[37])) = mF + 2
	Gm = *(*float64)(unsafe.Add(a, _consts[36]))
	*(*uint16)(unsafe.Add(a, uint32(mF+(c+base.I32_trunc_sat_f64_u(Gm))))) = uint16(p)
	mG = b + 848
	Aw = m.G0
	bn = Aw - 16
	m.G0 = bn
	Ax = *(*int32)(unsafe.Add(a, _consts[37]))
	mH = Ax + 1
	e5 = *(*int32)(unsafe.Add(a, _consts[38]))
	if mH <= e5 {
		goto ht
	}
	if e5 != 0 {
		goto hu
	}
	cu = float64(4096)
hv:
	if base.F64_gt(cu, float64(-2.147483649e+09)) == 0 {
		goto bc
	}
	if base.F64_lt(cu, float64(2.147483648e+09)) == 0 {
		goto bc
	}
	mI = base.I32_trunc_sat_f64_s(cu)
hw:
	bo = mI
hx:
	if bo < mH {
		bo = bo << 1
		goto hx
	}
	Fn8829(m, bn, bo)
	a = m.M
	Ec = *(*int64)(unsafe.Add(a, uint32(bn)+8))
	rS = *(*float64)(unsafe.Add(a, uint32(bn)))
	rT = *(*float64)(unsafe.Add(a, _consts[36]))
	if base.F64_eq(rT, float64(0)) != 0 {
		goto bd
	}
	Az = 0
	mJ = *(*int32)(unsafe.Add(a, _consts[37]))
	if mJ == Az {
		goto bd
	}
	mK = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, mK+base.I32_trunc_sat_f64_u(rS), mK+base.I32_trunc_sat_f64_u(rT), mJ)
bd:
	*(*int64)(unsafe.Add(a, _consts[39])) = Ec
	AA = 0
	*(*float64)(unsafe.Add(a, _consts[36])) = rS
	*(*int32)(unsafe.Add(a, _consts[38])) = bo
ht:
	pZ = 0
	*(*int64)(unsafe.Add(a, uint32(mG)+8)) = pZ
	*(*int64)(unsafe.Add(a, uint32(mG))) = pZ
	m.G0 = bn + 16
	AB = 0
	Gn = *(*float64)(unsafe.Add(a, _consts[36]))
	AC = *(*int32)(unsafe.Add(a, _consts[37]))
	mL = 1
	AD = c0 ^ mL
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Gn)+AC))) = uint8(AD)
	mM = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[37])) = mM + mL
	mN = b + 848
	AE = m.G0
	bp = AE - 16
	m.G0 = bp
	mO = mM + 3
	e6 = *(*int32)(unsafe.Add(a, _consts[38]))
	if mO <= e6 {
		goto hy
	}
	if e6 != 0 {
		goto hz
	}
	cv = float64(4096)
hA:
	if base.F64_gt(cv, float64(-2.147483649e+09)) == 0 {
		goto be
	}
	if base.F64_lt(cv, float64(2.147483648e+09)) == 0 {
		goto be
	}
	mP = base.I32_trunc_sat_f64_s(cv)
hB:
	bq = mP
hC:
	if bq < mO {
		bq = bq << 1
		goto hC
	}
	Fn8829(m, bp, bq)
	a = m.M
	Ed = *(*int64)(unsafe.Add(a, uint32(bp)+8))
	rU = *(*float64)(unsafe.Add(a, uint32(bp)))
	rV = *(*float64)(unsafe.Add(a, _consts[36]))
	if base.F64_eq(rV, float64(0)) != 0 {
		goto bf
	}
	AG = 0
	mQ = *(*int32)(unsafe.Add(a, _consts[37]))
	if mQ == AG {
		goto bf
	}
	mR = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, mR+base.I32_trunc_sat_f64_u(rU), mR+base.I32_trunc_sat_f64_u(rV), mQ)
bf:
	*(*int64)(unsafe.Add(a, _consts[39])) = Ed
	AH = 0
	*(*float64)(unsafe.Add(a, _consts[36])) = rU
	*(*int32)(unsafe.Add(a, _consts[38])) = bq
hy:
	p0 = 0
	*(*int64)(unsafe.Add(a, uint32(mN)+8)) = p0
	*(*int64)(unsafe.Add(a, uint32(mN))) = p0
	m.G0 = bp + 16
	AI = 0
	mS = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[37])) = mS + 2
	Go = *(*float64)(unsafe.Add(a, _consts[36]))
	mT = 65534
	if o < mT {
		goto hD
	}
	mU = mT
hE:
	*(*uint16)(unsafe.Add(a, uint32(mS+(c+base.I32_trunc_sat_f64_u(Go))))) = uint16(mU)
	rW = float64(65535)
	if 65534 < k {
		goto hF
	}
	rX = base.F64_convert_i32_s(k)
hG:
	if k == -1 {
		goto hH
	}
	x = rX
hI:
	if base.F64_gt(x, float64(-2.147483649e+09)) == 0 {
		goto bg
	}
	if base.F64_lt(x, float64(2.147483648e+09)) == 0 {
		goto bg
	}
	mX = base.I32_trunc_sat_f64_s(x)
hJ:
	mY = b + 848
	AJ = 0
	AK = m.G0
	br = AK - 16
	m.G0 = br
	AL = *(*int32)(unsafe.Add(a, _consts[37]))
	mZ = AL + 2
	e7 = *(*int32)(unsafe.Add(a, _consts[38]))
	if mZ <= e7 {
		goto hK
	}
	if e7 != 0 {
		goto hL
	}
	cw = float64(4096)
hM:
	if base.F64_gt(cw, float64(-2.147483649e+09)) == 0 {
		goto bh
	}
	if base.F64_lt(cw, float64(2.147483648e+09)) == 0 {
		goto bh
	}
	m0 = base.I32_trunc_sat_f64_s(cw)
hN:
	bs = m0
hO:
	if bs < mZ {
		bs = bs << 1
		goto hO
	}
	Fn8829(m, br, bs)
	a = m.M
	Ee = *(*int64)(unsafe.Add(a, uint32(br)+8))
	rY = *(*float64)(unsafe.Add(a, uint32(br)))
	rZ = *(*float64)(unsafe.Add(a, _consts[36]))
	if base.F64_eq(rZ, float64(0)) != 0 {
		goto bi
	}
	AN = 0
	m1 = *(*int32)(unsafe.Add(a, _consts[37]))
	if m1 == AN {
		goto bi
	}
	m2 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, m2+base.I32_trunc_sat_f64_u(rY), m2+base.I32_trunc_sat_f64_u(rZ), m1)
bi:
	*(*int64)(unsafe.Add(a, _consts[39])) = Ee
	AO = 0
	*(*float64)(unsafe.Add(a, _consts[36])) = rY
	*(*int32)(unsafe.Add(a, _consts[38])) = bs
hK:
	p1 = 0
	*(*int64)(unsafe.Add(a, uint32(mY)+8)) = p1
	*(*int64)(unsafe.Add(a, uint32(mY))) = p1
	m.G0 = br + 16
	AP = 0
	Gp = *(*float64)(unsafe.Add(a, _consts[36]))
	m3 = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*uint16)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Gp)+m3))) = uint16(mX)
	m4 = m3 + 2
	*(*int32)(unsafe.Add(a, _consts[37])) = m4
	Gq = *(*float64)(unsafe.Add(a, _consts[41]))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(m4)
	ds = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ds
	Ef = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Ef
	dd = b + 848
	m5 = base.I32_trunc_sat_f64_u(Gq)
	Fn10120(m, dd, m5, b+128)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(l)
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ds
	Eg = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Eg
	Fn10120(m, dd, m5, b+112)
	a = m.M
	AQ = m.G0
	bt = AQ - 16
	m.G0 = bt
	AR = *(*int32)(unsafe.Add(a, _consts[37]))
	m6 = AR + 4
	e8 = *(*int32)(unsafe.Add(a, _consts[38]))
	if m6 <= e8 {
		goto hP
	}
	if e8 != 0 {
		goto hQ
	}
	cx = float64(4096)
hR:
	if base.F64_gt(cx, float64(-2.147483649e+09)) == 0 {
		goto bj
	}
	if base.F64_lt(cx, float64(2.147483648e+09)) == 0 {
		goto bj
	}
	m7 = base.I32_trunc_sat_f64_s(cx)
hS:
	bu = m7
hT:
	if bu < m6 {
		bu = bu << 1
		goto hT
	}
	Fn8829(m, bt, bu)
	a = m.M
	Eh = *(*int64)(unsafe.Add(a, uint32(bt)+8))
	r0 = *(*float64)(unsafe.Add(a, uint32(bt)))
	r1 = *(*float64)(unsafe.Add(a, _consts[36]))
	if base.F64_eq(r1, float64(0)) != 0 {
		goto bk
	}
	AT = 0
	m8 = *(*int32)(unsafe.Add(a, _consts[37]))
	if m8 == AT {
		goto bk
	}
	m9 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, m9+base.I32_trunc_sat_f64_u(r0), m9+base.I32_trunc_sat_f64_u(r1), m8)
bk:
	*(*int64)(unsafe.Add(a, _consts[39])) = Eh
	AU = 0
	*(*float64)(unsafe.Add(a, _consts[36])) = r0
	*(*int32)(unsafe.Add(a, _consts[38])) = bu
hP:
	p2 = 0
	*(*int64)(unsafe.Add(a, uint32(dd)+8)) = p2
	*(*int64)(unsafe.Add(a, uint32(dd))) = p2
	m.G0 = bt + 16
	AV = 0
	Gr = *(*float64)(unsafe.Add(a, _consts[36]))
	AW = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Gr)+AW))) = AV
	AX = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[37])) = AX + 4
bl:
	if c7 == 0 {
		goto hU
	}
	nz = b + 848
	Bz = 0
	BA = m.G0
	bv = BA - 16
	m.G0 = bv
	BB = *(*int32)(unsafe.Add(a, _consts[37]))
	nA = BB + 1
	fg = *(*int32)(unsafe.Add(a, _consts[38]))
	if nA <= fg {
		goto hV
	}
	if fg != 0 {
		goto hW
	}
	cy = float64(4096)
hX:
	if base.F64_gt(cy, float64(-2.147483649e+09)) == 0 {
		goto bm
	}
	if base.F64_lt(cy, float64(2.147483648e+09)) == 0 {
		goto bm
	}
	nB = base.I32_trunc_sat_f64_s(cy)
hY:
	bw = nB
hZ:
	if bw < nA {
		bw = bw << 1
		goto hZ
	}
	Fn8829(m, bv, bw)
	a = m.M
	Em = *(*int64)(unsafe.Add(a, uint32(bv)+8))
	r2 = *(*float64)(unsafe.Add(a, uint32(bv)))
	r3 = *(*float64)(unsafe.Add(a, _consts[36]))
	if base.F64_eq(r3, float64(0)) != 0 {
		goto bn
	}
	BD = 0
	nC = *(*int32)(unsafe.Add(a, _consts[37]))
	if nC == BD {
		goto bn
	}
	nD = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, nD+base.I32_trunc_sat_f64_u(r2), nD+base.I32_trunc_sat_f64_u(r3), nC)
bn:
	*(*int64)(unsafe.Add(a, _consts[39])) = Em
	BE = 0
	*(*float64)(unsafe.Add(a, _consts[36])) = r2
	*(*int32)(unsafe.Add(a, _consts[38])) = bw
hV:
	qa = 0
	*(*int64)(unsafe.Add(a, uint32(nz)+8)) = qa
	*(*int64)(unsafe.Add(a, uint32(nz))) = qa
	m.G0 = bv + 16
	BF = 0
	GB = *(*float64)(unsafe.Add(a, _consts[36]))
	BG = *(*int32)(unsafe.Add(a, _consts[37]))
	BH = 19
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(GB)+BG))) = uint8(BH)
	nE = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[37])) = nE + 1
	nF = b + 848
	BI = m.G0
	bx = BI - 16
	m.G0 = bx
	nG = nE + 3
	fh = *(*int32)(unsafe.Add(a, _consts[38]))
	if nG <= fh {
		goto h0
	}
	if fh != 0 {
		goto h1
	}
	cz = float64(4096)
h2:
	if base.F64_gt(cz, float64(-2.147483649e+09)) == 0 {
		goto bo
	}
	if base.F64_lt(cz, float64(2.147483648e+09)) == 0 {
		goto bo
	}
	nH = base.I32_trunc_sat_f64_s(cz)
h3:
	by = nH
h4:
	if by < nG {
		by = by << 1
		goto h4
	}
	Fn8829(m, bx, by)
	a = m.M
	En = *(*int64)(unsafe.Add(a, uint32(bx)+8))
	r4 = *(*float64)(unsafe.Add(a, uint32(bx)))
	r5 = *(*float64)(unsafe.Add(a, _consts[36]))
	if base.F64_eq(r5, float64(0)) != 0 {
		goto bp
	}
	BK = 0
	nI = *(*int32)(unsafe.Add(a, _consts[37]))
	if nI == BK {
		goto bp
	}
	nJ = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, nJ+base.I32_trunc_sat_f64_u(r4), nJ+base.I32_trunc_sat_f64_u(r5), nI)
bp:
	*(*int64)(unsafe.Add(a, _consts[39])) = En
	BL = 0
	*(*float64)(unsafe.Add(a, _consts[36])) = r4
	*(*int32)(unsafe.Add(a, _consts[38])) = by
h0:
	qb = 0
	*(*int64)(unsafe.Add(a, uint32(nF)+8)) = qb
	*(*int64)(unsafe.Add(a, uint32(nF))) = qb
	m.G0 = bx + 16
	BM = 0
	nK = *(*int32)(unsafe.Add(a, _consts[37]))
	nL = 2
	*(*int32)(unsafe.Add(a, _consts[37])) = nK + nL
	GC = *(*float64)(unsafe.Add(a, _consts[36]))
	*(*uint16)(unsafe.Add(a, uint32(nK+(c+base.I32_trunc_sat_f64_u(GC))))) = uint16(c6)
	nM = b + 848
	BN = m.G0
	bz = BN - 16
	m.G0 = bz
	BO = *(*int32)(unsafe.Add(a, _consts[37]))
	nN = BO + nL
	fi = *(*int32)(unsafe.Add(a, _consts[38]))
	if nN <= fi {
		goto h5
	}
	if fi != 0 {
		goto h6
	}
	cA = float64(4096)
h7:
	if base.F64_gt(cA, float64(-2.147483649e+09)) == 0 {
		goto bq
	}
	if base.F64_lt(cA, float64(2.147483648e+09)) == 0 {
		goto bq
	}
	nO = base.I32_trunc_sat_f64_s(cA)
h8:
	bA = nO
h9:
	if bA < nN {
		bA = bA << 1
		goto h9
	}
	Fn8829(m, bz, bA)
	a = m.M
	Eo = *(*int64)(unsafe.Add(a, uint32(bz)+8))
	r6 = *(*float64)(unsafe.Add(a, uint32(bz)))
	r7 = *(*float64)(unsafe.Add(a, _consts[36]))
	if base.F64_eq(r7, float64(0)) != 0 {
		goto br
	}
	BQ = 0
	nP = *(*int32)(unsafe.Add(a, _consts[37]))
	if nP == BQ {
		goto br
	}
	nQ = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, nQ+base.I32_trunc_sat_f64_u(r6), nQ+base.I32_trunc_sat_f64_u(r7), nP)
br:
	*(*int64)(unsafe.Add(a, _consts[39])) = Eo
	BR = 0
	*(*float64)(unsafe.Add(a, _consts[36])) = r6
	*(*int32)(unsafe.Add(a, _consts[38])) = bA
h5:
	qc = 0
	*(*int64)(unsafe.Add(a, uint32(nM)+8)) = qc
	*(*int64)(unsafe.Add(a, uint32(nM))) = qc
	m.G0 = bz + 16
	BS = 0
	nR = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[37])) = nR + 2
	GD = *(*float64)(unsafe.Add(a, _consts[36]))
	BT = c7 + c6
	*(*uint16)(unsafe.Add(a, uint32(nR+(c+base.I32_trunc_sat_f64_u(GD))))) = uint16(BT)
hU:
	Fn9258(m, b+848, q, j)
	a = m.M
	BU = m.ExcPending
	if BU != 0 {
		goto b
	}
	if base.F64_eq(dC, float64(0)) != 0 {
		goto ia
	}
	nS = b + 848
	BV = 0
	BW = m.G0
	bB = BW - 16
	m.G0 = bB
	BX = *(*int32)(unsafe.Add(a, _consts[37]))
	nT = BX + 1
	fj = *(*int32)(unsafe.Add(a, _consts[38]))
	if nT <= fj {
		goto ib
	}
	if fj != 0 {
		goto ic
	}
	cB = float64(4096)
id:
	if base.F64_gt(cB, float64(-2.147483649e+09)) == 0 {
		goto bs
	}
	if base.F64_lt(cB, float64(2.147483648e+09)) == 0 {
		goto bs
	}
	nU = base.I32_trunc_sat_f64_s(cB)
ie:
	bC = nU
ig:
	if bC < nT {
		bC = bC << 1
		goto ig
	}
	Fn8829(m, bB, bC)
	a = m.M
	Ep = *(*int64)(unsafe.Add(a, uint32(bB)+8))
	r8 = *(*float64)(unsafe.Add(a, uint32(bB)))
	r9 = *(*float64)(unsafe.Add(a, _consts[36]))
	if base.F64_eq(r9, float64(0)) != 0 {
		goto bt
	}
	BZ = 0
	nV = *(*int32)(unsafe.Add(a, _consts[37]))
	if nV == BZ {
		goto bt
	}
	nW = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, nW+base.I32_trunc_sat_f64_u(r8), nW+base.I32_trunc_sat_f64_u(r9), nV)
bt:
	*(*int64)(unsafe.Add(a, _consts[39])) = Ep
	B0 = 0
	*(*float64)(unsafe.Add(a, _consts[36])) = r8
	*(*int32)(unsafe.Add(a, _consts[38])) = bC
ib:
	qd = 0
	*(*int64)(unsafe.Add(a, uint32(nS)+8)) = qd
	*(*int64)(unsafe.Add(a, uint32(nS))) = qd
	m.G0 = bB + 16
	B1 = 0
	GE = *(*float64)(unsafe.Add(a, _consts[36]))
	B2 = *(*int32)(unsafe.Add(a, _consts[37]))
	B3 = 17
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(GE)+B2))) = uint8(B3)
	nX = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[37])) = nX + 1
	nY = b + 848
	B4 = m.G0
	bD = B4 - 16
	m.G0 = bD
	nZ = nX + 3
	fk = *(*int32)(unsafe.Add(a, _consts[38]))
	if nZ <= fk {
		goto ih
	}
	if fk != 0 {
		goto ii
	}
	cC = float64(4096)
ij:
	if base.F64_gt(cC, float64(-2.147483649e+09)) == 0 {
		goto bu
	}
	if base.F64_lt(cC, float64(2.147483648e+09)) == 0 {
		goto bu
	}
	n0 = base.I32_trunc_sat_f64_s(cC)
ik:
	bE = n0
il:
	if bE < nZ {
		bE = bE << 1
		goto il
	}
	Fn8829(m, bD, bE)
	a = m.M
	Eq = *(*int64)(unsafe.Add(a, uint32(bD)+8))
	sa = *(*float64)(unsafe.Add(a, uint32(bD)))
	sb = *(*float64)(unsafe.Add(a, _consts[36]))
	if base.F64_eq(sb, float64(0)) != 0 {
		goto bv
	}
	B6 = 0
	n1 = *(*int32)(unsafe.Add(a, _consts[37]))
	if n1 == B6 {
		goto bv
	}
	n2 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, n2+base.I32_trunc_sat_f64_u(sa), n2+base.I32_trunc_sat_f64_u(sb), n1)
bv:
	*(*int64)(unsafe.Add(a, _consts[39])) = Eq
	B7 = 0
	*(*float64)(unsafe.Add(a, _consts[36])) = sa
	*(*int32)(unsafe.Add(a, _consts[38])) = bE
ih:
	qe = 0
	*(*int64)(unsafe.Add(a, uint32(nY)+8)) = qe
	*(*int64)(unsafe.Add(a, uint32(nY))) = qe
	m.G0 = bD + 16
	B8 = 0
	n3 = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[37])) = n3 + 2
	GF = *(*float64)(unsafe.Add(a, _consts[36]))
	*(*uint16)(unsafe.Add(a, uint32(n3+(c+base.I32_trunc_sat_f64_u(GF))))) = uint16(p)
	n4 = b + 848
	B9 = m.G0
	bF = B9 - 16
	m.G0 = bF
	Ca = *(*int32)(unsafe.Add(a, _consts[37]))
	n5 = Ca + 1
	fl = *(*int32)(unsafe.Add(a, _consts[38]))
	if n5 <= fl {
		goto im
	}
	if fl != 0 {
		goto in
	}
	cD = float64(4096)
io:
	if base.F64_gt(cD, float64(-2.147483649e+09)) == 0 {
		goto bw
	}
	if base.F64_lt(cD, float64(2.147483648e+09)) == 0 {
		goto bw
	}
	n6 = base.I32_trunc_sat_f64_s(cD)
ip:
	bG = n6
iq:
	if bG < n5 {
		bG = bG << 1
		goto iq
	}
	Fn8829(m, bF, bG)
	a = m.M
	Er = *(*int64)(unsafe.Add(a, uint32(bF)+8))
	sc = *(*float64)(unsafe.Add(a, uint32(bF)))
	sd = *(*float64)(unsafe.Add(a, _consts[36]))
	if base.F64_eq(sd, float64(0)) != 0 {
		goto bx
	}
	Cc = 0
	n7 = *(*int32)(unsafe.Add(a, _consts[37]))
	if n7 == Cc {
		goto bx
	}
	n8 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, n8+base.I32_trunc_sat_f64_u(sc), n8+base.I32_trunc_sat_f64_u(sd), n7)
bx:
	*(*int64)(unsafe.Add(a, _consts[39])) = Er
	Cd = 0
	*(*float64)(unsafe.Add(a, _consts[36])) = sc
	*(*int32)(unsafe.Add(a, _consts[38])) = bG
im:
	qf = 0
	*(*int64)(unsafe.Add(a, uint32(n4)+8)) = qf
	*(*int64)(unsafe.Add(a, uint32(n4))) = qf
	m.G0 = bF + 16
	Ce = 0
	GG = *(*float64)(unsafe.Add(a, _consts[36]))
	Cf = *(*int32)(unsafe.Add(a, _consts[37]))
	Cg = 30
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(GG)+Cf))) = uint8(Cg)
	n9 = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[37])) = n9 + 1
	oa = b + 848
	Ch = m.G0
	bH = Ch - 16
	m.G0 = bH
	ob = n9 + 3
	fm = *(*int32)(unsafe.Add(a, _consts[38]))
	if ob <= fm {
		goto ir
	}
	if fm != 0 {
		goto is
	}
	cE = float64(4096)
it:
	if base.F64_gt(cE, float64(-2.147483649e+09)) == 0 {
		goto by
	}
	if base.F64_lt(cE, float64(2.147483648e+09)) == 0 {
		goto by
	}
	oc = base.I32_trunc_sat_f64_s(cE)
iu:
	bI = oc
iv:
	if bI < ob {
		bI = bI << 1
		goto iv
	}
	Fn8829(m, bH, bI)
	a = m.M
	Es = *(*int64)(unsafe.Add(a, uint32(bH)+8))
	se = *(*float64)(unsafe.Add(a, uint32(bH)))
	sf = *(*float64)(unsafe.Add(a, _consts[36]))
	if base.F64_eq(sf, float64(0)) != 0 {
		goto bz
	}
	Cj = 0
	od = *(*int32)(unsafe.Add(a, _consts[37]))
	if od == Cj {
		goto bz
	}
	oe = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, oe+base.I32_trunc_sat_f64_u(se), oe+base.I32_trunc_sat_f64_u(sf), od)
bz:
	*(*int64)(unsafe.Add(a, _consts[39])) = Es
	Ck = 0
	*(*float64)(unsafe.Add(a, _consts[36])) = se
	*(*int32)(unsafe.Add(a, _consts[38])) = bI
ir:
	qg = 0
	*(*int64)(unsafe.Add(a, uint32(oa)+8)) = qg
	*(*int64)(unsafe.Add(a, uint32(oa))) = qg
	m.G0 = bH + 16
	Cl = 0
	of = *(*int32)(unsafe.Add(a, _consts[37]))
	og = 2
	*(*int32)(unsafe.Add(a, _consts[37])) = of + og
	GH = *(*float64)(unsafe.Add(a, _consts[36]))
	*(*uint16)(unsafe.Add(a, uint32(of+(c+base.I32_trunc_sat_f64_u(GH))))) = uint16(p)
	oh = b + 848
	Cm = m.G0
	bJ = Cm - 16
	m.G0 = bJ
	Cn = *(*int32)(unsafe.Add(a, _consts[37]))
	oi = Cn + og
	fn = *(*int32)(unsafe.Add(a, _consts[38]))
	if oi <= fn {
		goto iw
	}
	if fn != 0 {
		goto ix
	}
	cF = float64(4096)
iy:
	if base.F64_gt(cF, float64(-2.147483649e+09)) == 0 {
		goto bA
	}
	if base.F64_lt(cF, float64(2.147483648e+09)) == 0 {
		goto bA
	}
	oj = base.I32_trunc_sat_f64_s(cF)
iz:
	bK = oj
iA:
	if bK < oi {
		bK = bK << 1
		goto iA
	}
	Fn8829(m, bJ, bK)
	a = m.M
	Et = *(*int64)(unsafe.Add(a, uint32(bJ)+8))
	sg = *(*float64)(unsafe.Add(a, uint32(bJ)))
	sh = *(*float64)(unsafe.Add(a, _consts[36]))
	if base.F64_eq(sh, float64(0)) != 0 {
		goto bB
	}
	Cp = 0
	ok = *(*int32)(unsafe.Add(a, _consts[37]))
	if ok == Cp {
		goto bB
	}
	ol = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, ol+base.I32_trunc_sat_f64_u(sg), ol+base.I32_trunc_sat_f64_u(sh), ok)
bB:
	*(*int64)(unsafe.Add(a, _consts[39])) = Et
	Cq = 0
	*(*float64)(unsafe.Add(a, _consts[36])) = sg
	*(*int32)(unsafe.Add(a, _consts[38])) = bK
iw:
	qh = 0
	*(*int64)(unsafe.Add(a, uint32(oh)+8)) = qh
	*(*int64)(unsafe.Add(a, uint32(oh))) = qh
	m.G0 = bJ + 16
	Cr = 0
	GI = *(*float64)(unsafe.Add(a, _consts[36]))
	om = *(*int32)(unsafe.Add(a, _consts[37]))
	on = 65534
	if o < on {
		goto iB
	}
	oo = on
iC:
	*(*uint16)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(GI)+om))) = uint16(oo)
	Cs = 0
	op = om + 2
	*(*int32)(unsafe.Add(a, _consts[37])) = op
	GJ = *(*float64)(unsafe.Add(a, _consts[41]))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(op)
	dv = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dv
	Eu = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Eu
	de = b + 848
	oq = base.I32_trunc_sat_f64_u(GJ)
	Fn10120(m, de, oq, b+96)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(u)
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dv
	Ev = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Ev
	Fn10120(m, de, oq, b+80)
	a = m.M
	Ct = m.G0
	bL = Ct - 16
	m.G0 = bL
	Cu = *(*int32)(unsafe.Add(a, _consts[37]))
	or = Cu + 4
	fo = *(*int32)(unsafe.Add(a, _consts[38]))
	if or <= fo {
		goto iD
	}
	if fo != 0 {
		goto iE
	}
	cG = float64(4096)
iF:
	if base.F64_gt(cG, float64(-2.147483649e+09)) == 0 {
		goto bC
	}
	if base.F64_lt(cG, float64(2.147483648e+09)) == 0 {
		goto bC
	}
	os = base.I32_trunc_sat_f64_s(cG)
iG:
	bM = os
iH:
	if bM < or {
		bM = bM << 1
		goto iH
	}
	Fn8829(m, bL, bM)
	a = m.M
	Ew = *(*int64)(unsafe.Add(a, uint32(bL)+8))
	si = *(*float64)(unsafe.Add(a, uint32(bL)))
	sj = *(*float64)(unsafe.Add(a, _consts[36]))
	if base.F64_eq(sj, float64(0)) != 0 {
		goto bD
	}
	Cw = 0
	ot = *(*int32)(unsafe.Add(a, _consts[37]))
	if ot == Cw {
		goto bD
	}
	ou = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, ou+base.I32_trunc_sat_f64_u(si), ou+base.I32_trunc_sat_f64_u(sj), ot)
bD:
	*(*int64)(unsafe.Add(a, _consts[39])) = Ew
	Cx = 0
	*(*float64)(unsafe.Add(a, _consts[36])) = si
	*(*int32)(unsafe.Add(a, _consts[38])) = bM
iD:
	qi = 0
	*(*int64)(unsafe.Add(a, uint32(de)+8)) = qi
	*(*int64)(unsafe.Add(a, uint32(de))) = qi
	m.G0 = bL + 16
	Cy = 0
	GK = *(*float64)(unsafe.Add(a, _consts[36]))
	Cz = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(GK)+Cz))) = Cy
	CA = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[37])) = CA + 4
iI:
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 72
	GP = *(*float64)(unsafe.Add(a, _consts[40]))
	oH = base.I32_trunc_sat_f64_u(GP)
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(oH)
	fA = base.F64_convert_i32_s(l)
	if -1 < l {
		df = l
		goto iJ
	}
	if base.F64_gt(fA, float64(0)) != 0 {
		goto iK
	}
	oI = 0
iL:
	df = oI
iJ:
	if 2147483646 < uint32(df) {
		goto bE
	}
	if base.F64_ne(fA, base.F64_convert_i32_u(df)) != 0 {
		goto bE
	}
	CQ = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(CQ)
	qm = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = qm
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = qm
	Ez = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Ez
	Fn10112(m, oH, df, b+16)
	a = m.M
	goto a
gj:
	zZ = 0
	db = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, _consts[43])) = db + 1
	if 65535 < db {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 2
	if 0 < o {
		goto iM
	}
	cp = float64(0)
iN:
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = cp
	rJ = float64(0)
	if base.F64_gt(cp, rJ)|base.F64_lt(cp, rJ) != 0 {
		p = db
		dC = cp
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 2
	if k != -1 {
		goto iO
	}
	fy = float64(0)
iP:
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = fy
	p = db
	dC = fy
	goto k
gq:
	zY = 0
	e0 = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, _consts[43])) = e0 + 1
	if e0 < 65536 {
		p = e0
		dC = float64(0)
		goto k
	}
	goto t
aX:
	t = 0
	goto c
gl:
	y8 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if y8 != 0 {
		goto iQ
	}
	t = 65535
	goto c
gk:
	y7 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if 65535 < y7 {
		goto iR
	}
	ls = 1
iS:
	t = ls
	goto c
iR:
	ls = 2
	goto iS
iQ:
	F4 = *(*float64)(unsafe.Add(a, _consts[35]))
	y9 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	za = *(*int32)(unsafe.Add(a, uint32(c8+base.I32_trunc_sat_f64_u(F4)+y9<<3)))
	if 65535 < za {
		goto iT
	}
	lt = 1
iU:
	t = lt
	goto c
iT:
	lt = 2
	goto iU
gp:
	lC = 0
	lD = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if lD == lC {
		D = lC
		goto g
	}
	zd = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ze = Fn9260(m, zd)
	a = m.M
	lE = ze * lD
	lF = 65535
	if lE < lF {
		goto iV
	}
	lG = lF
iW:
	D = lG
	goto g
gm:
	lx = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if lx == -1 {
		D = 0
		goto g
	}
	eP = lx
	ly = 0
iX:
	zc = Fn9260(m, eP)
	a = m.M
	lz = zc + ly
	lA = 65535
	if lz < lA {
		goto iY
	}
	eQ = lA
iZ:
	F6 = *(*float64)(unsafe.Add(a, _consts[34]))
	lB = *(*int32)(unsafe.Add(a, uint32(c8+eP*24+base.I32_trunc_sat_f64_u(F6))+16))
	if lB != -1 {
		eP = lB
		ly = eQ
		goto iX
	}
	D = eQ
	goto g
gn:
	lu = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if lu == -1 {
		goto bF
	}
	eN = lu
	eO = 65535
i0:
	lv = Fn9260(m, eN)
	a = m.M
	if lv < eO {
		goto i1
	}
	da = eO
i2:
	F5 = *(*float64)(unsafe.Add(a, _consts[34]))
	lw = *(*int32)(unsafe.Add(a, uint32(c8+eN*24+base.I32_trunc_sat_f64_u(F5))+16))
	if lw != -1 {
		eN = lw
		eO = da
		goto i0
	}
	if da == 65535 {
		goto bF
	}
	co = base.F64_convert_i32_s(da)
i3:
	if base.F64_gt(co, float64(-2.147483649e+09)) == 0 {
		goto bG
	}
	if base.F64_lt(co, float64(2.147483648e+09)) == 0 {
		goto bG
	}
	t = base.I32_trunc_sat_f64_s(co)
	goto c
bF:
	co = float64(0)
	goto i3
i1:
	da = lv
	goto i2
bG:
	zb = Fn10005(m, co)
	a = m.M
	t = zb
	goto c
iY:
	eQ = lz
	goto iZ
iV:
	lG = lE
	goto iW
gr:
	lR = b + 848
	zx = 0
	zy = m.G0
	lS = 64
	f = zy - lS
	m.G0 = f
	Gb = *(*float64)(unsafe.Add(a, _consts[41]))
	zz = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = base.F64_convert_i32_s(zz)
	dq = 1
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = dq
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = dq
	D1 = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = D1
	eU = f + 48
	lT = base.I32_trunc_sat_f64_u(Gb)
	Fn10120(m, eU, lT, f+16)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = base.F64_convert_i32_s(l)
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = dq
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = dq
	D2 = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f))) = D2
	Fn10120(m, eU, lT, f)
	a = m.M
	lU = 4
	Fn8830(m, eU, lU)
	a = m.M
	zA = *(*int32)(unsafe.Add(a, _consts[0]))
	Gc = *(*float64)(unsafe.Add(a, _consts[36]))
	zB = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(zA+base.I32_trunc_sat_f64_u(Gc)+zB))) = zx
	pN = 0
	*(*int64)(unsafe.Add(a, uint32(lR))) = pN
	*(*int64)(unsafe.Add(a, uint32(lR)+8)) = pN
	zC = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[37])) = zC + lU
	m.G0 = f + lS
	lV = b + 848
	zD = 0
	zE = *(*int32)(unsafe.Add(a, _consts[37]))
	eV = 4
	zF = m.G0
	lW = 16
	eW = zF - lW
	m.G0 = eW
	Fn8830(m, eW, eV)
	a = m.M
	zG = *(*int32)(unsafe.Add(a, _consts[0]))
	Gd = *(*float64)(unsafe.Add(a, _consts[36]))
	zH = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(zG+base.I32_trunc_sat_f64_u(Gd)+zH))) = zE + eV
	pO = 0
	*(*int64)(unsafe.Add(a, uint32(lV))) = pO
	*(*int64)(unsafe.Add(a, uint32(lV)+8)) = pO
	zI = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[37])) = zI + eV
	m.G0 = eW + lW
	goto aW
iM:
	cp = float64(1)
	goto iN
iO:
	fy = float64(1)
	goto iP
a2:
	if base.F64_lt(N, float64(0)) != 0 {
		goto i4
	}
	md = 2147483647
i5:
	if base.F64_ne(N, N) != 0 {
		goto i6
	}
	me = md
i7:
	u = me
	goto g3
i4:
	md = -2147483648
	goto i5
i6:
	me = 0
	goto i7
g4:
	Fn8924(m, b+784, u)
	a = m.M
	AY = m.ExcPending
	if AY != 0 {
		goto b
	}
	if c0 == 0 {
		goto i8
	}
	na = b + 848
	AZ = 13
	A0 = 0
	A1 = m.G0
	nb = 16
	e9 = A1 - nb
	m.G0 = e9
	nc = 1
	Fn8830(m, e9, nc)
	a = m.M
	A2 = *(*int32)(unsafe.Add(a, _consts[0]))
	Gs = *(*float64)(unsafe.Add(a, _consts[36]))
	A3 = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*uint8)(unsafe.Add(a, uint32(A2+base.I32_trunc_sat_f64_u(Gs)+A3))) = uint8(AZ)
	p3 = 0
	*(*int64)(unsafe.Add(a, uint32(na))) = p3
	*(*int64)(unsafe.Add(a, uint32(na)+8)) = p3
	A4 = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[37])) = A4 + nc
	m.G0 = e9 + nb
	nd = b + 848
	A5 = 0
	A6 = m.G0
	ne = 16
	fa = A6 - ne
	m.G0 = fa
	nf = 2
	Fn8830(m, fa, nf)
	a = m.M
	p4 = 0
	*(*int64)(unsafe.Add(a, uint32(nd))) = p4
	*(*int64)(unsafe.Add(a, uint32(nd)+8)) = p4
	ng = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[37])) = ng + nf
	A7 = *(*int32)(unsafe.Add(a, _consts[0]))
	Gt = *(*float64)(unsafe.Add(a, _consts[36]))
	*(*uint16)(unsafe.Add(a, uint32(ng+(A7+base.I32_trunc_sat_f64_u(Gt))))) = uint16(p)
	m.G0 = fa + ne
	nh = b + 848
	A8 = 0
	A9 = *(*int32)(unsafe.Add(a, _consts[37]))
	Ba = m.G0
	ni = 16
	fb = Ba - ni
	m.G0 = fb
	nj = 4
	Fn8830(m, fb, nj)
	a = m.M
	Bb = *(*int32)(unsafe.Add(a, _consts[0]))
	Gu = *(*float64)(unsafe.Add(a, _consts[36]))
	Bc = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(Bb+base.I32_trunc_sat_f64_u(Gu)+Bc))) = A9 + 8
	p5 = 0
	*(*int64)(unsafe.Add(a, uint32(nh))) = p5
	*(*int64)(unsafe.Add(a, uint32(nh)+8)) = p5
	Bd = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[37])) = Bd + nj
	m.G0 = fb + ni
	nk = b + 848
	Be = 0
	Bf = m.G0
	nl = 64
	g = Bf - nl
	m.G0 = g
	Gv = *(*float64)(unsafe.Add(a, _consts[41]))
	Bg = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = base.F64_convert_i32_s(Bg)
	dt = 1
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = dt
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = dt
	Ei = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = Ei
	fc = g + 48
	nm = base.I32_trunc_sat_f64_u(Gv)
	Fn10120(m, fc, nm, g+16)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = base.F64_convert_i32_s(l)
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = dt
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = dt
	Ej = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(g))) = Ej
	Fn10120(m, fc, nm, g)
	a = m.M
	nn = 4
	Fn8830(m, fc, nn)
	a = m.M
	Bh = *(*int32)(unsafe.Add(a, _consts[0]))
	Gw = *(*float64)(unsafe.Add(a, _consts[36]))
	Bi = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(Bh+base.I32_trunc_sat_f64_u(Gw)+Bi))) = Be
	p6 = 0
	*(*int64)(unsafe.Add(a, uint32(nk))) = p6
	*(*int64)(unsafe.Add(a, uint32(nk)+8)) = p6
	Bj = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[37])) = Bj + nn
	m.G0 = g + nl
	goto bl
a3:
	z5 = Fn10005(m, cq)
	a = m.M
	mh = z5
	goto g8
g6:
	cq = base.F64_convert_i32_s(e1)
	goto g7
a5:
	Ac = Fn10005(m, cr)
	a = m.M
	mn = Ac
	goto hd
hb:
	cr = base.F64_convert_i32_s(e2)
	goto hc
hg:
	ms = -1
	goto hh
a7:
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = fz
	Ah = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_s(Ah)
	dr = 1
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dr
	D6 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = D6
	D7 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = D7
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dr
	D8 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = D8
	D9 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = D9
	Fn9292(m, b+832, b+192, b+176, b+160)
	a = m.M
	Ai = m.ExcPending
	if Ai != 0 {
		goto b
	}
	goto hi
a8:
	Am = Fn10005(m, cs)
	a = m.M
	mv = Am
	goto hm
hk:
	cs = base.F64_convert_i32_s(e3)
	goto hl
ba:
	As = Fn10005(m, ct)
	a = m.M
	mC = As
	goto hr
hp:
	ct = base.F64_convert_i32_s(e4)
	goto hq
bc:
	Ay = Fn10005(m, cu)
	a = m.M
	mI = Ay
	goto hw
hu:
	cu = base.F64_convert_i32_s(e5)
	goto hv
be:
	AF = Fn10005(m, cv)
	a = m.M
	mP = AF
	goto hB
hz:
	cv = base.F64_convert_i32_s(e6)
	goto hA
hD:
	mU = o
	goto hE
bg:
	if base.F64_lt(x, float64(0)) != 0 {
		goto i9
	}
	mV = 2147483647
ja:
	if base.F64_ne(x, x) != 0 {
		goto jb
	}
	mW = mV
jc:
	mX = mW
	goto hJ
hF:
	rX = rW
	goto hG
hH:
	x = rW
	goto hI
i9:
	mV = -2147483648
	goto ja
jb:
	mW = 0
	goto jc
bh:
	AM = Fn10005(m, cw)
	a = m.M
	m0 = AM
	goto hN
hL:
	cw = base.F64_convert_i32_s(e7)
	goto hM
bj:
	AS = Fn10005(m, cx)
	a = m.M
	m7 = AS
	goto hS
hQ:
	cx = base.F64_convert_i32_s(e8)
	goto hR
i8:
	no = b + 848
	Bk = 31
	Bl = 0
	Bm = m.G0
	np = 16
	fd = Bm - np
	m.G0 = fd
	nq = 1
	Fn8830(m, fd, nq)
	a = m.M
	Bn = *(*int32)(unsafe.Add(a, _consts[0]))
	Gx = *(*float64)(unsafe.Add(a, _consts[36]))
	Bo = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*uint8)(unsafe.Add(a, uint32(Bn+base.I32_trunc_sat_f64_u(Gx)+Bo))) = uint8(Bk)
	p7 = 0
	*(*int64)(unsafe.Add(a, uint32(no))) = p7
	*(*int64)(unsafe.Add(a, uint32(no)+8)) = p7
	Bp = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[37])) = Bp + nq
	m.G0 = fd + np
	nr = b + 848
	Bq = 0
	Br = m.G0
	ns = 16
	fe = Br - ns
	m.G0 = fe
	nt = 2
	Fn8830(m, fe, nt)
	a = m.M
	p8 = 0
	*(*int64)(unsafe.Add(a, uint32(nr))) = p8
	*(*int64)(unsafe.Add(a, uint32(nr)+8)) = p8
	nu = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[37])) = nu + nt
	Bs = *(*int32)(unsafe.Add(a, _consts[0]))
	Gy = *(*float64)(unsafe.Add(a, _consts[36]))
	*(*uint16)(unsafe.Add(a, uint32(nu+(Bs+base.I32_trunc_sat_f64_u(Gy))))) = uint16(p)
	m.G0 = fe + ns
	nv = b + 848
	Bt = 0
	Bu = m.G0
	nw = 64
	h = Bu - nw
	m.G0 = h
	Gz = *(*float64)(unsafe.Add(a, _consts[41]))
	Bv = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = base.F64_convert_i32_s(Bv)
	du = 1
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = du
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = du
	Ek = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = Ek
	ff = h + 48
	nx = base.I32_trunc_sat_f64_u(Gz)
	Fn10120(m, ff, nx, h+16)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = base.F64_convert_i32_s(l)
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = du
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = du
	El = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(h))) = El
	Fn10120(m, ff, nx, h)
	a = m.M
	ny = 4
	Fn8830(m, ff, ny)
	a = m.M
	Bw = *(*int32)(unsafe.Add(a, _consts[0]))
	GA = *(*float64)(unsafe.Add(a, _consts[36]))
	Bx = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(Bw+base.I32_trunc_sat_f64_u(GA)+Bx))) = Bt
	p9 = 0
	*(*int64)(unsafe.Add(a, uint32(nv))) = p9
	*(*int64)(unsafe.Add(a, uint32(nv)+8)) = p9
	By = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[37])) = By + ny
	m.G0 = h + nw
	goto bl
bm:
	BC = Fn10005(m, cy)
	a = m.M
	nB = BC
	goto hY
hW:
	cy = base.F64_convert_i32_s(fg)
	goto hX
bo:
	BJ = Fn10005(m, cz)
	a = m.M
	nH = BJ
	goto h3
h1:
	cz = base.F64_convert_i32_s(fh)
	goto h2
bq:
	BP = Fn10005(m, cA)
	a = m.M
	nO = BP
	goto h8
h6:
	cA = base.F64_convert_i32_s(fi)
	goto h7
ia:
	ov = b + 848
	CB = 14
	CC = 0
	CD = m.G0
	ow = 16
	fp = CD - ow
	m.G0 = fp
	ox = 1
	Fn8830(m, fp, ox)
	a = m.M
	CE = *(*int32)(unsafe.Add(a, _consts[0]))
	GL = *(*float64)(unsafe.Add(a, _consts[36]))
	CF = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*uint8)(unsafe.Add(a, uint32(CE+base.I32_trunc_sat_f64_u(GL)+CF))) = uint8(CB)
	qj = 0
	*(*int64)(unsafe.Add(a, uint32(ov))) = qj
	*(*int64)(unsafe.Add(a, uint32(ov)+8)) = qj
	CG = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[37])) = CG + ox
	m.G0 = fp + ow
	oy = b + 848
	CH = 0
	CI = m.G0
	oz = 16
	fq = CI - oz
	m.G0 = fq
	oA = 2
	Fn8830(m, fq, oA)
	a = m.M
	qk = 0
	*(*int64)(unsafe.Add(a, uint32(oy))) = qk
	*(*int64)(unsafe.Add(a, uint32(oy)+8)) = qk
	oB = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[37])) = oB + oA
	CJ = *(*int32)(unsafe.Add(a, _consts[0]))
	GM = *(*float64)(unsafe.Add(a, _consts[36]))
	*(*uint16)(unsafe.Add(a, uint32(oB+(CJ+base.I32_trunc_sat_f64_u(GM))))) = uint16(p)
	m.G0 = fq + oz
	oC = b + 848
	if k == 1 {
		goto jd
	}
	oD = u
je:
	CK = 0
	CL = m.G0
	oE = 64
	i = CL - oE
	m.G0 = i
	GN = *(*float64)(unsafe.Add(a, _consts[41]))
	CM = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = base.F64_convert_i32_s(CM)
	dw = 1
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = dw
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = dw
	Ex = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = Ex
	fr = i + 48
	oF = base.I32_trunc_sat_f64_u(GN)
	Fn10120(m, fr, oF, i+16)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = base.F64_convert_i32_s(oD)
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = dw
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = dw
	Ey = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(i))) = Ey
	Fn10120(m, fr, oF, i)
	a = m.M
	oG = 4
	Fn8830(m, fr, oG)
	a = m.M
	CN = *(*int32)(unsafe.Add(a, _consts[0]))
	GO = *(*float64)(unsafe.Add(a, _consts[36]))
	CO = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(CN+base.I32_trunc_sat_f64_u(GO)+CO))) = CK
	ql = 0
	*(*int64)(unsafe.Add(a, uint32(oC))) = ql
	*(*int64)(unsafe.Add(a, uint32(oC)+8)) = ql
	CP = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[37])) = CP + oG
	m.G0 = i + oE
	goto iI
bs:
	BY = Fn10005(m, cB)
	a = m.M
	nU = BY
	goto ie
ic:
	cB = base.F64_convert_i32_s(fj)
	goto id
bu:
	B5 = Fn10005(m, cC)
	a = m.M
	n0 = B5
	goto ik
ii:
	cC = base.F64_convert_i32_s(fk)
	goto ij
bw:
	Cb = Fn10005(m, cD)
	a = m.M
	n6 = Cb
	goto ip
in:
	cD = base.F64_convert_i32_s(fl)
	goto io
by:
	Ci = Fn10005(m, cE)
	a = m.M
	oc = Ci
	goto iu
is:
	cE = base.F64_convert_i32_s(fm)
	goto it
bA:
	Co = Fn10005(m, cF)
	a = m.M
	oj = Co
	goto iz
ix:
	cF = base.F64_convert_i32_s(fn)
	goto iy
iB:
	oo = o
	goto iC
bC:
	Cv = Fn10005(m, cG)
	a = m.M
	os = Cv
	goto iG
iE:
	cG = base.F64_convert_i32_s(fo)
	goto iF
jd:
	oD = l
	goto je
iK:
	oI = -1
	goto iL
bE:
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = fA
	CR = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_s(CR)
	dx = 1
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dx
	EA = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = EA
	EB = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = EB
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dx
	EC = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = EC
	ED = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ED
	Fn9292(m, b+832, b+64, b+48, b+32)
	a = m.M
	CS = m.ExcPending
	if CS != 0 {
		goto b
	}
	goto a
	goto a
}
