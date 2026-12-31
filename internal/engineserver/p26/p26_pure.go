package p26

import (
	base "github.com/rin2yh/goreact/internal/engineserver/base"
	_ "github.com/rin2yh/goreact/internal/engineserver/p25"
	"unsafe"
)

func Fn36(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aS, b, aT, aU, i, g, aV, aW, aX, G, H, I, x, l, aY, aZ int32
	var a0, a1, h, a2, J, n, K, L, a3, N, a4, y, O, P, a5, a6 int32
	var Q, a7, a8, a9, ba, bb, bc, R, S, T, z, o, bd, be, bf, j int32
	var p, U, bg, V, bh, A, W, X, bi, bj, Y, bk, bl, bm, B, bn int32
	var bo, bp, q, bq, br, bs, bt, bu, Z, aa, ab, C, r, bv, bw, bx int32
	var k, s, ac, by, ad, bz, D, ae, af, bA, bB, ag, bC, bD, bE int32
	var c, ah, bF, bG, bH, ai, aj, bI, bJ, bK, bL, ak, al, am, an, ao int64
	var t, ap, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ int64
	var b0, b1, b2, b3, b4, aq, ar, as, at, au, u, av, aw, b5, b6, b7 int64
	var b8, b9, ca, cb, cc, cd, ce, cf, cg, ax, ch, ci, ay, cj, ck, E int64
	var cl, cm, az, aA, cn, co, cp, cq, cr, cs, ct, cu, aB, aC, cv, cw int64
	var cx, cy, cz, cA, cB, cC, aD, aE, aF, aG, aH, v, aI, aJ, aK, aL int64
	var cD, cE, cF, cG, cH, w, cI, cJ, cK, cL, cM, cN, aM int64
	var cO, cP, aN, d, cQ, e, cR, cS, aO, aP, aQ, aR, F, f float64
	aS = m.G0
	b = aS - 2912
	m.G0 = b
	if 33030144 <= uint32(b+864) {
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aT-(b+864)) < 131073 {
		goto h
	}
	Fn390(m, b+864)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
h:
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
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	g = i + l2
	ah = int64(*(*uint8)(unsafe.Add(a, uint32(g)+192)))
	cO = *(*float64)(unsafe.Add(a, uint32(g)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ah
	bF = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bF
	Fn1867(m, b+832, b+576, 67504, 1068960)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+840))
	if aW != 7 {
		goto s
	}
	cP = *(*float64)(unsafe.Add(a, uint32(b)+832))
	if base.I32_trunc_sat_f64_u(cP) == 0 {
		goto t
	}
s:
	bG = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bH
	Fn1867(m, b+720, b+560, 68976, 1069032)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ai
	aN = *(*float64)(unsafe.Add(a, uint32(b)+720))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = aN
	G = base.I32_trunc_sat_f64_u(aN)
	aj = ai & 4294967295
	if aj != 7 {
		goto i
	}
	if G != 0 {
		goto i
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bJ
	H = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	I = int32(*(*uint16)(unsafe.Add(a, uint32(H<<1)+uint32(_consts[3]))))
	x = H * 12
	l = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[4])))
	aY = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[5])))
	if uint32(aY) <= uint32(l) {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[4]))) = l + I
	aZ = *(*int32)(unsafe.Add(a, _consts[6]))
	a0 = 72
	*(*uint8)(unsafe.Add(a, uint32(aZ+int32(uint32(l)>>4)))) = uint8(a0)
	h = l
v:
	a2 = 0
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	n = J + h
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = a2
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 4
	K = h + 16
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	base.MemoryFill(m, J+K, int32(0), int32(32))
	bK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bL
	L = b + 336
	d = *(*float64)(unsafe.Add(a, uint32(L)))
	ak = *(*int64)(unsafe.Add(a, uint32(L)+8))
	al = ak + -1
	if 3 < uint64(al) {
		goto c
	}
	switch base.I32_wrap_i64(al) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto w
	}
	am = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(am) {
		goto x
	}
	an = am
y:
	t = an
j:
	a5 = 0
	a6 = *(*int32)(unsafe.Add(a, _consts[0]))
	Q = a6 + h
	*(*int32)(unsafe.Add(a, uint32(Q))) = 1
	if t == 0 {
		goto z
	}
	ap = t
A:
	*(*int64)(unsafe.Add(a, uint32(Q+a5)+16)) = ap
	*(*int32)(unsafe.Add(a, uint32(i+h))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(h)
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+856))
	if a7 == 0 {
		goto B
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bP
	Fn529(m, b+800, b+320, 68976, b+304, 1069104, 1)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
b:
	bE = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bE == 0 {
		goto C
	}
	cM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cN
D:
	m.G0 = b + 2912
	return
a:
	return
k:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = w
	cI = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	cK = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b))) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cL
	Fn1159(m, b+720, b+32, b+16, b)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto b
l:
	cG = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cH
	goto k
d:
	Z = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	aa = 72
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(Z<<1)+uint32(_consts[3]))))
	C = Z * 12
	r = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[4])))
	bv = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[5])))
	if uint32(bv) <= uint32(r) {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[4]))) = r + ab
	bw = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(bw+int32(uint32(r)>>4)))) = uint8(aa)
	k = r
F:
	s = i + k
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = k + 16
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	cB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cC
	ac = b + 96
	f = *(*float64)(unsafe.Add(a, uint32(ac)))
	aD = *(*int64)(unsafe.Add(a, uint32(ac)+8))
	aE = aD + -1
	if 3 < uint64(aE) {
		goto e
	}
	switch base.I32_wrap_i64(aE) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto G
	}
	aF = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(aF) {
		goto H
	}
	aG = aF
I:
	v = aG
m:
	bA = 0
	bB = *(*int32)(unsafe.Add(a, _consts[0]))
	ag = bB + k
	*(*int32)(unsafe.Add(a, uint32(ag))) = 1
	if v == 0 {
		goto J
	}
	aI = v
K:
	*(*int64)(unsafe.Add(a, uint32(ag+bA)+16)) = aI
	*(*int32)(unsafe.Add(a, uint32(s))) = 1
	aJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aJ
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(k)
	aK = 7
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aK
	aL = 72
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aL
	cD = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aJ
	cF = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cF
	Fn806(m, b+768, b+80, b+64, b+48)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto l
B:
	Fn1758(m, 42, 67216)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	cg = int64(*(*uint8)(unsafe.Add(a, uint32(g)+224)))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 37
	cR = *(*float64)(unsafe.Add(a, uint32(g)+216))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(l2)
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cg
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = cR
	ax = int64(*(*uint8)(unsafe.Add(a, uint32(g)+240)))
	cS = *(*float64)(unsafe.Add(a, uint32(g)+232))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ax
	if ax != 6 {
		goto L
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ci
	Fn993(m, b+672, b+208)
	a = m.M
	ay = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if 1 < uint64(ay+-1) {
		goto M
	}
	aO = *(*float64)(unsafe.Add(a, uint32(b)+672))
	aP = float64(0)
	if base.F64_gt(aO, aP)|base.F64_lt(aO, aP) == 1 {
		goto n
	}
	goto d
i:
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bT
	Fn1173(m, b+704, b+544, b+528)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+712))
	if bU != 1 {
		goto b
	}
	cQ = *(*float64)(unsafe.Add(a, uint32(b)+704))
	if base.F64_ne(cQ, float64(-1)) != 0 {
		goto b
	}
	if aj != 72 {
		goto N
	}
	ba = *(*int32)(unsafe.Add(a, uint32(i+G)+12))
	if ba == 0 {
		goto O
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bW
	Fn1867(m, b+768, b+448, 68168, 1069176)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = b2
	Fn1159(m, b+800, b+432, b+416, b+400)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto b
u:
	a1 = Fn1760(m, I, 72)
	a = m.M
	h = a1
	goto v
c:
	t = ak<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto j
w:
	if base.F64_ge(d, float64(0)) == 0 {
		goto P
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto c
	}
P:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto o
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto o
	}
	P = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
Q:
	t = base.I64_extend_i32_u(P) | -2212217395085312
	goto j
x:
	an = 9221120237041090560
	goto y
o:
	a3 = 0
	N = Fn1738(m, a3, 4)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, _consts[0]))
	y = N + a4
	ao = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(y))) = base.F64_lt(d, float64(0))
	if uint64(ao) < 4294967296 {
		goto R
	}
	O = 2
S:
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = O
	P = N
	goto Q
R:
	O = 1
	goto S
z:
	ap = -2243003720663040
	goto A
N:
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = b9
	Fn1867(m, b+752, b+512, 68168, 1255008)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cf
	Fn1159(m, b+720, b+496, b+480, b+464)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto b
O:
	R = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	S = 72
	T = int32(*(*uint16)(unsafe.Add(a, uint32(R<<1)+uint32(_consts[3]))))
	z = R * 12
	o = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[4])))
	bd = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[5])))
	if uint32(bd) <= uint32(o) {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[4]))) = o + T
	be = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(be+int32(uint32(o)>>4)))) = uint8(S)
	j = o
U:
	p = i + j
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = j + 16
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	b3 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = b4
	U = b + 384
	e = *(*float64)(unsafe.Add(a, uint32(U)))
	aq = *(*int64)(unsafe.Add(a, uint32(U)+8))
	ar = aq + -1
	if 3 < uint64(ar) {
		goto f
	}
	switch base.I32_wrap_i64(ar) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto V
	}
	as = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(as) {
		goto W
	}
	at = as
X:
	u = at
p:
	bi = 0
	bj = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = bj + j
	*(*int32)(unsafe.Add(a, uint32(Y))) = 1
	if u == 0 {
		goto Y
	}
	av = u
Z:
	*(*int64)(unsafe.Add(a, uint32(Y+bi)+16)) = av
	*(*int32)(unsafe.Add(a, uint32(p))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(j)
	aw = 72
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aw
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b7
	Fn804(m, b+800, b+368, b+352)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto b
T:
	bf = Fn1760(m, T, S)
	a = m.M
	j = bf
	goto U
f:
	u = aq<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto p
V:
	if base.F64_ge(e, float64(0)) == 0 {
		goto aa
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto f
	}
aa:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto q
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto q
	}
	X = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
ab:
	u = base.I64_extend_i32_u(X) | -2212217395085312
	goto p
W:
	at = 9221120237041090560
	goto X
q:
	bg = 0
	V = Fn1738(m, bg, 4)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, _consts[0]))
	A = V + bh
	au = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(A))) = base.F64_lt(e, float64(0))
	if uint64(au) < 4294967296 {
		goto ac
	}
	W = 2
ad:
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = W
	X = V
	goto ab
ac:
	W = 1
	goto ad
Y:
	av = -2243003720663040
	goto Z
L:
	ct = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cu
	Fn1867(m, b+736, b+288, 68992, 1255152)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	aB = 7
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aB
	aC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aB
	cv = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cA
	Fn1166(m, b+784, b+272, b+256, b+240, b+224)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto k
n:
	cl = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cm
	Fn1867(m, b+752, b+176, 68992, 1069752)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	az = 7
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = az
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = az
	cn = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cs
	Fn1166(m, b+768, b+160, b+144, b+128, b+112)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto l
M:
	if ay == 0 {
		goto d
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ck
	B = b + 192
	E = *(*int64)(unsafe.Add(a, uint32(B)+8))
	if E != 1 {
		goto ae
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(B)))
	aR = float64(0)
	q = base.F64_gt(aQ, aR) | base.F64_lt(aQ, aR)
g:
	if q == 0 {
		goto d
	}
	goto n
ae:
	F = *(*float64)(unsafe.Add(a, uint32(B)))
	if E&-129 == 67 {
		bn = 0
		bo = *(*int32)(unsafe.Add(a, _consts[0]))
		bp = *(*int32)(unsafe.Add(a, uint32(bo+base.I32_trunc_sat_f64_u(F))))
		q = base.B2i32(bp != bn)
		goto g
	}
	if E == 4 {
		q = base.F64_ne(F, float64(0))
		goto g
	}
	q = base.B2i32(base.I32_trunc_sat_f64_u(F) != 0)
	goto g
E:
	bx = Fn1760(m, ab, aa)
	a = m.M
	k = bx
	goto F
e:
	v = aD<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto m
G:
	if base.F64_ge(f, float64(0)) == 0 {
		goto af
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto e
	}
af:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto r
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto r
	}
	af = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
ag:
	v = base.I64_extend_i32_u(af) | -2212217395085312
	goto m
H:
	aG = 9221120237041090560
	goto I
r:
	by = 0
	ad = Fn1738(m, by, 4)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, _consts[0]))
	D = ad + bz
	aH = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(D))) = base.F64_lt(f, float64(0))
	if uint64(aH) < 4294967296 {
		goto ah
	}
	ae = 2
ai:
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = ae
	af = ad
	goto ag
ah:
	ae = 1
	goto ai
J:
	aI = -2243003720663040
	goto K
C:
	aM = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aM
	*(*int64)(unsafe.Add(a, uint32(l0))) = aM
	goto D
}
func Fn158(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aR, b, aS, aT, o, h, aU, aV, c, Q, s, aW, aX, aY, R, S int32
	var T, U, t, aZ, u, v, a0, a1, a2, a3, a4, a5, j, a6, a7, V int32
	var W, X, w, a8, x, y, a9, ba, bb, bc, bd, be, k, bf, bg, bh int32
	var bi, Y, Z, aa, z, bj, A, B, bk, bl, bm, bn, bo, bp, l, ab int32
	var ac, ad, C, bq, D, E, br, bs, i, ae, F, bt, G, af, bu, bv int32
	var bw, bx, by, ag, bz, bA, bB, ah, bC, bD, bE, ai, aj, bF, ak, al int32
	var H, p, bG, bH, bI, bJ, q, bK, bL, r, am, an, ao, d, bM, ap int32
	var bN, bO, e, bP, n, I, aq, J, bQ, bR, bS, K, L, N, bT, bU int32
	var ar, as, bV, bW, bX, at, bY, bZ, b0, b1 int32
	var f, b2, O, b3, b4, au, g, av, aw, b5, b6, b7, b8, b9, ax, ca int64
	var cb, ay, cc, cd, ce, cf, az, cg, ch, ci, cj, ck, cl, aA, cm, cn int64
	var aB, co, cp, aC, cq, cr, cs, ct, aD, cu, aE, aF, cv, cw, cx, cy int64
	var cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, aG, aH, cK, aI, cL int64
	var cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, aJ, cW, cX, cY, cZ, c0 int64
	var c1, c2, c3, c4, c5, c6, aK int64
	var c7, c8, c9, aL, da, db, dc, dd, de, df, aM, P, dg, dh, aN, aO float64
	var di, aP, dj, aQ, dk, dl, dm float64
	aR = m.G0
	b = aR - 4656
	m.G0 = b
	if 33030144 <= uint32(b+560) {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aS-(b+560)) < 131073 {
		goto h
	}
	Fn390(m, b+560)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
h:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = f
	b2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if b2&4294967167 != 67 {
		goto b
	}
	O = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	o = base.I32_wrap_i64(O)
	if o != 33 {
		goto o
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = b4
	h = b + 480
	aU = 0
	aV = m.G0
	c = aV - 48
	m.G0 = c
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	c7 = *(*float64)(unsafe.Add(a, uint32(b+432)))
	s = Q + base.I32_trunc_sat_f64_u(c7)
	aW = *(*int32)(unsafe.Add(a, uint32(s)))
	if aW == aU {
		goto p
	}
	aX = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if aX != 0 {
		goto q
	}
p:
	au = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = au
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = au
c:
	aw = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aw
	b5 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = b5
	R = base.I32_wrap_i64(aw)
	if R == 33 {
		goto r
	}
	if R != 6 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(h))) = 4665131079630323712
i:
	m.G0 = c + 48
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = b9
	S = b + 416
	T = 7664
	U = 6
	ax = *(*int64)(unsafe.Add(a, uint32(S)+8))
	if ax&-129 == 67 {
		goto t
	}
	j = 0
d:
	aL = base.F64_convert_i32_s(j)
u:
	if base.F64_eq(aL, float64(0)) != 0 {
		goto v
	}
	if o != 7 {
		goto w
	}
	da = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(da) == 0 {
		goto j
	}
w:
	ca = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cb
	Fn1867(m, b+2608, b+400, 71240, 1080480)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	if ay == 0 {
		goto k
	}
	if ay != 7 {
		goto x
	}
	db = *(*float64)(unsafe.Add(a, uint32(b)+2608))
	if base.I32_trunc_sat_f64_u(db) == 0 {
		goto k
	}
x:
	cc = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cd
	Fn1867(m, b+544, b+384, 71240, 1080552)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cf
	V = b + 368
	W = 71368
	X = 6
	az = *(*int64)(unsafe.Add(a, uint32(V)+8))
	if az&-129 == 67 {
		goto y
	}
	k = 0
e:
	if k == 0 {
		goto b
	}
k:
	cg = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ch
	Fn1867(m, b+2608, b+352, 71240, 1080624)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cl
	Fn1867(m, b+528, b+336, 71168, 1080696)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+536))
	dd = *(*float64)(unsafe.Add(a, uint32(b)+528))
	if 33030144 <= uint32(b+2608) {
		goto l
	}
	bh = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bh-(b+2608)) < 131073 {
		goto l
	}
	Fn390(m, b+2608)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
l:
	cm = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cn
	Y = b + 320
	Z = 71248
	aa = 4
	aB = *(*int64)(unsafe.Add(a, uint32(Y)+8))
	if aB&-129 == 67 {
		goto z
	}
	l = 0
f:
	if l == 0 {
		goto A
	}
	F = 195
	P = float64(0)
m:
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = 37
	bt = 0
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	af = G + l1
	dg = *(*float64)(unsafe.Add(a, uint32(af)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = dg
	aD = int64(*(*uint8)(unsafe.Add(a, uint32(af)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aD
	cu = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cu
	Fn1867(m, b+464, b+288, 70752, 1080768)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aE
	Fn1867(m, b+512, b+272, 70656, 1080840)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	cv = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cw
	Fn1867(m, b+464, b+256, 71256, 1080912)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if cx&4294967167 != 67 {
		ag = 0
		aN = float64(0)
		goto B
	}
	cy = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cz
	Fn1867(m, b+464, b+240, 71256, 1080984)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(b)+472)))
	dh = *(*float64)(unsafe.Add(a, uint32(b)+464))
	ag = by
	aN = dh
B:
	cA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cB
	Fn1867(m, b+464, b+224, 71384, 1081056)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	aO = float64(0)
	cC = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if cC&4294967167 != 67 {
		ah = bt
		aP = aO
		goto C
	}
	cD = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cE
	Fn1867(m, b+464, b+208, 71384, 1081128)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+472)))
	di = *(*float64)(unsafe.Add(a, uint32(b)+464))
	ah = bB
	aP = di
C:
	cF = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cG
	Fn1867(m, b+464, b+192, 71272, 1081200)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if cH&4294967167 != 67 {
		aQ = aO
		ai = 0
		goto D
	}
	cI = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cJ
	Fn1867(m, b+464, b+176, 71272, 1081272)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+472)))
	dj = *(*float64)(unsafe.Add(a, uint32(b)+464))
	aQ = dj
	ai = bE
D:
	aj = b + 496
	bF = 4
	ak = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	al = int32(*(*uint16)(unsafe.Add(a, uint32(ak<<1)+uint32(_consts[3]))))
	H = ak * 12
	p = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[4])))
	bG = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[5])))
	if uint32(bG) <= uint32(p) {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[4]))) = p + al
	bH = *(*int32)(unsafe.Add(a, _consts[6]))
	bI = 7
	*(*uint8)(unsafe.Add(a, uint32(bH+int32(uint32(p)>>4)))) = uint8(bI)
	q = p
F:
	*(*int64)(unsafe.Add(a, uint32(aj)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aj))) = base.F64_convert_i32_u(q)
	bK = 0
	bL = *(*int32)(unsafe.Add(a, _consts[0]))
	r = bL + q
	*(*uint16)(unsafe.Add(a, uint32(r)+2)) = uint16(bF)
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(bK)
	*(*int64)(unsafe.Add(a, uint32(r)+4)) = 65536
	am = q + 16
	an = 2147483647
	if uint32(am) < uint32(an) {
		goto G
	}
	ao = an
H:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = ao
	dk = *(*float64)(unsafe.Add(a, uint32(b)+496))
	d = G + base.I32_trunc_sat_f64_u(dk)
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(ah)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(F)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(ag)
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(ai)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = aN
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = P
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = aP
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = aQ
	bM = 4
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(bM)
	ap = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[9])))
	if ap != 0 {
		goto I
	}
	bN = 0
	bO = m.G0
	e = bO - 32
	m.G0 = e
	bP = *(*int32)(unsafe.Add(a, _consts[0]))
	n = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[10])))
	I = Fn1828(m, n, n)
	a = m.M
	aq = n << 3
	if aq == bN {
		goto J
	}
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	bQ = *(*int32)(unsafe.Add(a, uint32(J+I)+4))
	base.MemoryCopy(m, J+bQ, J+71488, aq)
J:
	if n < 1 {
		goto K
	}
	bR = 0
	bS = *(*int32)(unsafe.Add(a, _consts[0]))
	K = 71488
	L = bR
	N = bS
L:
	aG = *(*int64)(unsafe.Add(a, uint32(N+K)))
	if aG&-8796093022208 != -1618481116086272 {
		ar = N
		goto M
	}
	bT = Fn1837(m, base.I32_wrap_i64(aG))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = base.F64_convert_i32_u(bT)
	aH = 72
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aH
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aH
	cK = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = cK
	Fn1834(m, I, L, e)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, _consts[0]))
	ar = bU
M:
	as = L + 1
	if n != as {
		K = K + 8
		L = as
		N = ar
		goto L
	}
K:
	m.G0 = e + 32
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(I)
	aI = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aI
	cL = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cN
	Fn721(m, b+464, b+160, 1054488, b+144)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
N:
	cO = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	cT = *(*int64)(unsafe.Add(a, uint32(l4)))
	cU = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cS
	Fn1166(m, b+464, b+128, b+112, b+96, b+80)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
b:
	b1 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if b1 == 0 {
		goto O
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c6
P:
	m.G0 = b + 4656
	return
a:
	return
o:
	aL = base.F64_convert_i32_u(base.B2i32(2 < uint32(o&-5)) & base.B2i32(o&-129 != 67))
	goto u
q:
	aY = *(*int32)(unsafe.Add(a, uint32(s)+4))
	g = *(*int64)(unsafe.Add(a, uint32(Q+aY)))
	if g == 0 {
		av = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = av
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = av
		goto c
	}
	if !(18444492273895866367 < uint64(g)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = g
		goto c
	}
	if g&4398046511104 != 0 {
		Fn1739(m, c+32, g)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto c
s:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(h))) = 4665148671816368128
	goto i
r:
	b6 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = b7
	Fn732(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 195
	c8 = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(h))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(c8))
	goto i
t:
	c9 = *(*float64)(unsafe.Add(a, uint32(S)))
	t = base.I32_trunc_sat_f64_u(c9)
	if T == t {
		j = 1
		goto d
	}
	aZ = 0
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	v = u + t
	a0 = *(*int32)(unsafe.Add(a, uint32(v)))
	if a0 != U {
		goto Q
	}
	if ax == 195 {
		goto R
	}
	a1 = Fn1848(m, T, t, U)
	a = m.M
	j = a1
	goto d
Q:
	j = aZ
	goto d
R:
	a2 = *(*int32)(unsafe.Add(a, uint32(v+4)))
	a3 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[11])))
	a4 = *(*int32)(unsafe.Add(a, uint32(v+6)))
	a5 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[12])))
	j = base.B2i32(a2 == a3) & base.B2i32(a4 == a5)
	goto d
n:
	bX = *(*int32)(unsafe.Add(a, _consts[0]))
	at = bX + l1
	dm = *(*float64)(unsafe.Add(a, uint32(at)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = dm
	aJ = int64(*(*uint8)(unsafe.Add(a, uint32(at)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aJ
	cW = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cW
	Fn1867(m, b+528, b+64, 70752, 1081344)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cY
	Fn1867(m, b+512, b+48, 70656, 1081416)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c4
	Fn1159(m, b+464, b+32, b+16, b)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	goto b
j:
	if O != 7 {
		goto b
	}
	dl = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(dl) != 0 {
		goto b
	}
	goto n
v:
	if O == 0 {
		goto n
	}
	goto j
y:
	dc = *(*float64)(unsafe.Add(a, uint32(V)))
	w = base.I32_trunc_sat_f64_u(dc)
	if W == w {
		k = 1
		goto e
	}
	a8 = 0
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	y = x + w
	a9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if a9 != X {
		goto S
	}
	if az == 195 {
		goto T
	}
	ba = Fn1848(m, W, w, X)
	a = m.M
	k = ba
	goto e
S:
	k = a8
	goto e
T:
	bb = *(*int32)(unsafe.Add(a, uint32(y+4)))
	bc = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[13])))
	bd = *(*int32)(unsafe.Add(a, uint32(y+6)))
	be = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[14])))
	k = base.B2i32(bb == bc) & base.B2i32(bd == be)
	goto e
A:
	if aA&4294967167 == 67 {
		goto U
	}
	F = 0
	P = float64(0)
	goto m
z:
	de = *(*float64)(unsafe.Add(a, uint32(Y)))
	z = base.I32_trunc_sat_f64_u(de)
	if Z == z {
		l = 1
		goto f
	}
	bj = 0
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	B = A + z
	bk = *(*int32)(unsafe.Add(a, uint32(B)))
	if bk != aa {
		goto V
	}
	if aB == 195 {
		goto W
	}
	bl = Fn1848(m, Z, z, aa)
	a = m.M
	l = bl
	goto f
V:
	l = bj
	goto f
W:
	bm = *(*int32)(unsafe.Add(a, uint32(B+4)))
	bn = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[15])))
	bo = *(*int32)(unsafe.Add(a, uint32(B+4)))
	bp = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[15])))
	l = base.B2i32(bm == bn) & base.B2i32(bo == bp)
	goto f
U:
	co = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cp
	ab = b + 304
	ac = 71184
	ad = 15
	aC = *(*int64)(unsafe.Add(a, uint32(ab)+8))
	if aC&-129 == 67 {
		goto X
	}
	i = 0
g:
	if i != 0 {
		goto Y
	}
	ae = -61
Z:
	if i != 0 {
		goto aa
	}
	aM = float64(0)
ab:
	F = ae
	P = aM
	goto m
X:
	df = *(*float64)(unsafe.Add(a, uint32(ab)))
	C = base.I32_trunc_sat_f64_u(df)
	if ac == C {
		i = 1
		goto g
	}
	bq = 0
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	E = D + C
	br = *(*int32)(unsafe.Add(a, uint32(E)))
	if br != ad {
		goto ac
	}
	if aC == 195 {
		goto ad
	}
	bs = Fn1848(m, ac, C, ad)
	a = m.M
	i = bs
	goto g
ac:
	i = bq
	goto g
ad:
	cq = *(*int64)(unsafe.Add(a, uint32(E+4)))
	cr = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[16])))
	cs = *(*int64)(unsafe.Add(a, uint32(E+11)))
	ct = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[17])))
	i = base.B2i32(cq == cr) & base.B2i32(cs == ct)
	goto g
Y:
	ae = base.I32_wrap_i64(aA)
	goto Z
aa:
	aM = dd
	goto ab
E:
	bJ = Fn1760(m, al, 7)
	a = m.M
	q = bJ
	goto F
G:
	ao = am
	goto H
I:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(ap)
	goto N
O:
	aK = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aK
	*(*int64)(unsafe.Add(a, uint32(l0))) = aK
	goto P
}
func Fn160(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aM, b, aN, aO, o, aP, aQ, aR, j, aS, aT, aU, aV, L, N, O int32
	var p, aW, q, r, aX, aY, aZ, a0, a1, a2, g, P, Q, R, s, a3 int32
	var t, u, a4, a5, f, S, v, a6, w, T, a7, a8, a9, ba, U, V int32
	var W, x, bb, y, z, bc, bd, be, bf, bg, bh, h, bi, X, bj, Y int32
	var bk, bl, Z, bm, bn, bo, aa, bp, bq, br, ab, ac, bs, ad, ae, A int32
	var k, bt, bu, bv, bw, l, bx, by, n, af, ag, ah, c, bz, ai, bA int32
	var bB, e, bC, i, B, aj, C, bD, bE, bF, D, E, F, bG, bH, ak int32
	var al, bI, bJ, bK, am, bL, bM, bN, bO int32
	var d, bP, an, bQ, bR, G, bS, bT, bU, bV, bW, ao, bX, bY, ap, bZ int64
	var b0, aq, b1, b2, b3, b4, ar, b5, H, I, b6, b7, b8, b9, ca, cb int64
	var cc, cd, ce, as, cf, cg, at, au, ch, ci, cj, ck, cl, cm, cn, co int64
	var cp, cq, cr, cs, ct, cu, cv, av, aw, cw, ax, cx, cy, cz, cA, cB int64
	var cC, cD, cE, cF, cG, cH, ay, cI, cJ, cK, cL, cM, cN, cO, cP, cQ int64
	var cR, cS, az int64
	var aA, aB, aC, aD, J, cT, cU, aE, cV, cW, aF, K, cX, cY, aG, aH float64
	var aI, cZ, aJ, c0, aK, c1, aL, c2, c3 float64
	aM = m.G0
	b = aM - 4672
	m.G0 = b
	if 33030144 <= uint32(b+576) {
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aN-(b+576)) < 131073 {
		goto f
	}
	Fn390(m, b+576)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	bP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if bP&4294967167 != 67 {
		goto g
	}
	an = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(an+-1) {
		goto m
	}
	aA = *(*float64)(unsafe.Add(a, uint32(l5)))
	aB = float64(0)
	if base.F64_gt(aA, aB)|base.F64_lt(aA, aB) == 1 {
		goto h
	}
i:
	bK = *(*int32)(unsafe.Add(a, _consts[0]))
	am = bK + l1
	c3 = *(*float64)(unsafe.Add(a, uint32(am)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = c3
	ay = int64(*(*uint8)(unsafe.Add(a, uint32(am)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ay
	cI = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cI
	Fn1867(m, b+544, b+64, 70752, 1084080)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cK
	Fn1867(m, b+528, b+48, 70640, 1084152)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cQ
	Fn1159(m, b+2624, b+32, b+16, b)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
g:
	bO = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bO == 0 {
		goto n
	}
	cR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cS
o:
	m.G0 = b + 4672
	return
a:
	return
h:
	bS = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bT
	Fn1867(m, b+2624, b+416, 71240, 1083144)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bU
	cT = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = cT
	bV = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bW
	Fn1867(m, b+544, b+400, 71168, 1083216)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+552))
	cU = *(*float64)(unsafe.Add(a, uint32(b)+544))
	if 33030144 <= uint32(b+2624) {
		goto j
	}
	aU = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aU-(b+2624)) < 131073 {
		goto j
	}
	Fn390(m, b+2624)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
j:
	bX = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bY
	aE = float64(0)
	L = b + 384
	N = 71248
	O = 4
	ap = *(*int64)(unsafe.Add(a, uint32(L)+8))
	if ap&-129 == 67 {
		goto p
	}
	g = 0
b:
	if g == 0 {
		goto q
	}
	K = aE
	v = 195
k:
	a6 = 0
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	T = w + l1
	cX = *(*float64)(unsafe.Add(a, uint32(T)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = cX
	ar = int64(*(*uint8)(unsafe.Add(a, uint32(T)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ar
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b5
	Fn1867(m, b+512, b+352, 70752, 1083288)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = H
	Fn1867(m, b+528, b+336, 70640, 1083360)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = b9
	Fn1867(m, b+464, b+320, 71240, 1083432)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if ca&4294967167 != 67 {
		goto l
	}
	cb = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cc
	Fn1867(m, b+496, b+304, 71240, 1083504)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ce
	U = b + 288
	V = 71368
	W = 6
	as = *(*int64)(unsafe.Add(a, uint32(U)+8))
	if as&-129 == 67 {
		goto r
	}
	h = 0
c:
	if h != 0 {
		goto l
	}
	cf = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cg
	Fn1867(m, b+464, b+272, 71240, 1083576)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = at
	aG = *(*float64)(unsafe.Add(a, uint32(b)+464))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = aG
	X = base.I32_wrap_i64(at)
	aH = aG
s:
	ch = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ci
	Fn1867(m, b+464, b+256, 71256, 1083648)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	aI = float64(0)
	Y = 0
	cj = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if cj&4294967167 != 67 {
		Z = Y
		aJ = aI
		goto t
	}
	ck = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cl
	Fn1867(m, b+464, b+240, 71256, 1083720)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+472)))
	cZ = *(*float64)(unsafe.Add(a, uint32(b)+464))
	Z = bl
	aJ = cZ
t:
	cm = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cn
	Fn1867(m, b+464, b+224, 71384, 1083792)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if co&4294967167 != 67 {
		aa = Y
		aK = aI
		goto u
	}
	cp = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cq
	Fn1867(m, b+464, b+208, 71384, 1083864)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(b)+472)))
	c0 = *(*float64)(unsafe.Add(a, uint32(b)+464))
	aa = bo
	aK = c0
u:
	cr = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cs
	Fn1867(m, b+464, b+192, 71272, 1083936)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if ct&4294967167 == 67 {
		goto v
	}
	ab = 0
	aL = float64(0)
w:
	ac = b + 480
	bs = 5
	ad = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(ad<<1)+uint32(_consts[3]))))
	A = ad * 12
	k = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[4])))
	bt = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[5])))
	if uint32(bt) <= uint32(k) {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[4]))) = k + ae
	bu = *(*int32)(unsafe.Add(a, _consts[6]))
	bv = 7
	*(*uint8)(unsafe.Add(a, uint32(bu+int32(uint32(k)>>4)))) = uint8(bv)
	l = k
y:
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(ac))) = base.F64_convert_i32_u(l)
	bx = 0
	by = *(*int32)(unsafe.Add(a, _consts[0]))
	n = by + l
	*(*uint16)(unsafe.Add(a, uint32(n)+2)) = uint16(bs)
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(bx)
	*(*int64)(unsafe.Add(a, uint32(n)+4)) = 65536
	af = l + 16
	ag = 2147483647
	if uint32(af) < uint32(ag) {
		goto z
	}
	ah = ag
A:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ah
	c2 = *(*float64)(unsafe.Add(a, uint32(b)+480))
	c = w + base.I32_trunc_sat_f64_u(c2)
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(aa)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(X)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(v)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(Z)
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(ab)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = K
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = aH
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = aJ
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = aK
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = aL
	bz = 5
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(bz)
	ai = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[19])))
	if ai != 0 {
		goto B
	}
	bA = 0
	bB = m.G0
	e = bB - 32
	m.G0 = e
	bC = *(*int32)(unsafe.Add(a, _consts[0]))
	i = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[20])))
	B = Fn1828(m, i, i)
	a = m.M
	aj = i << 3
	if aj == bA {
		goto C
	}
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	bD = *(*int32)(unsafe.Add(a, uint32(C+B)+4))
	base.MemoryCopy(m, C+bD, C+71736, aj)
C:
	if i < 1 {
		goto D
	}
	bE = 0
	bF = *(*int32)(unsafe.Add(a, _consts[0]))
	D = 71736
	E = bE
	F = bF
E:
	av = *(*int64)(unsafe.Add(a, uint32(F+D)))
	if av&-8796093022208 != -1618481116086272 {
		ak = F
		goto F
	}
	bG = Fn1837(m, base.I32_wrap_i64(av))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = base.F64_convert_i32_u(bG)
	aw = 72
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aw
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aw
	cw = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = cw
	Fn1834(m, B, E, e)
	a = m.M
	bH = *(*int32)(unsafe.Add(a, _consts[0]))
	ak = bH
F:
	al = E + 1
	if i != al {
		D = D + 8
		E = al
		F = ak
		goto E
	}
D:
	m.G0 = e + 32
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(B)
	ax = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ax
	cx = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cz
	Fn721(m, b+464, b+160, 1054632, b+144)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
G:
	cA = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cH
	Fn1166(m, b+464, b+128, b+112, b+96, b+80)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto g
m:
	if an == 0 {
		goto i
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bR
	o = b + 432
	G = *(*int64)(unsafe.Add(a, uint32(o)+8))
	if G != 1 {
		goto H
	}
	aC = *(*float64)(unsafe.Add(a, uint32(o)))
	aD = float64(0)
	j = base.F64_gt(aC, aD) | base.F64_lt(aC, aD)
e:
	if j == 0 {
		goto i
	}
	goto h
H:
	J = *(*float64)(unsafe.Add(a, uint32(o)))
	if G&-129 == 67 {
		aP = 0
		aQ = *(*int32)(unsafe.Add(a, _consts[0]))
		aR = *(*int32)(unsafe.Add(a, uint32(aQ+base.I32_trunc_sat_f64_u(J))))
		j = base.B2i32(aR != aP)
		goto e
	}
	if G == 4 {
		j = base.F64_ne(J, float64(0))
		goto e
	}
	j = base.B2i32(base.I32_trunc_sat_f64_u(J) != 0)
	goto e
q:
	if ao&4294967167 == 67 {
		goto I
	}
	K = aE
	v = 0
	goto k
p:
	cV = *(*float64)(unsafe.Add(a, uint32(L)))
	p = base.I32_trunc_sat_f64_u(cV)
	if N == p {
		g = 1
		goto b
	}
	aW = 0
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	r = q + p
	aX = *(*int32)(unsafe.Add(a, uint32(r)))
	if aX != O {
		goto J
	}
	if ap == 195 {
		goto K
	}
	aY = Fn1848(m, N, p, O)
	a = m.M
	g = aY
	goto b
J:
	g = aW
	goto b
K:
	aZ = *(*int32)(unsafe.Add(a, uint32(r+4)))
	a0 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[15])))
	a1 = *(*int32)(unsafe.Add(a, uint32(r+4)))
	a2 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[15])))
	g = base.B2i32(aZ == a0) & base.B2i32(a1 == a2)
	goto b
I:
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = b0
	P = b + 368
	Q = 71184
	R = 15
	aq = *(*int64)(unsafe.Add(a, uint32(P)+8))
	if aq&-129 == 67 {
		goto L
	}
	f = 0
d:
	if f != 0 {
		goto M
	}
	S = -61
N:
	if f != 0 {
		goto O
	}
	aF = float64(0)
P:
	K = aF
	v = S
	goto k
L:
	cW = *(*float64)(unsafe.Add(a, uint32(P)))
	s = base.I32_trunc_sat_f64_u(cW)
	if Q == s {
		f = 1
		goto d
	}
	a3 = 0
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	u = t + s
	a4 = *(*int32)(unsafe.Add(a, uint32(u)))
	if a4 != R {
		goto Q
	}
	if aq == 195 {
		goto R
	}
	a5 = Fn1848(m, Q, s, R)
	a = m.M
	f = a5
	goto d
Q:
	f = a3
	goto d
R:
	b1 = *(*int64)(unsafe.Add(a, uint32(u+4)))
	b2 = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[16])))
	b3 = *(*int64)(unsafe.Add(a, uint32(u+11)))
	b4 = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[17])))
	f = base.B2i32(b1 == b2) & base.B2i32(b3 == b4)
	goto d
M:
	S = base.I32_wrap_i64(ao)
	goto N
O:
	aF = cU
	goto P
l:
	au = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = au
	X = a6
	aH = float64(0)
	goto s
r:
	cY = *(*float64)(unsafe.Add(a, uint32(U)))
	x = base.I32_trunc_sat_f64_u(cY)
	if V == x {
		h = 1
		goto c
	}
	bb = 0
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	z = y + x
	bc = *(*int32)(unsafe.Add(a, uint32(z)))
	if bc != W {
		goto S
	}
	if as == 195 {
		goto T
	}
	bd = Fn1848(m, V, x, W)
	a = m.M
	h = bd
	goto c
S:
	h = bb
	goto c
T:
	be = *(*int32)(unsafe.Add(a, uint32(z+4)))
	bf = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[13])))
	bg = *(*int32)(unsafe.Add(a, uint32(z+6)))
	bh = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[14])))
	h = base.B2i32(be == bf) & base.B2i32(bg == bh)
	goto c
v:
	cu = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cv
	Fn1867(m, b+464, b+176, 71272, 1084008)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(b)+472)))
	c1 = *(*float64)(unsafe.Add(a, uint32(b)+464))
	ab = br
	aL = c1
	goto w
x:
	bw = Fn1760(m, ae, 7)
	a = m.M
	l = bw
	goto y
z:
	ah = af
	goto A
B:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(ai)
	goto G
n:
	az = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = az
	*(*int64)(unsafe.Add(a, uint32(l0))) = az
	goto o
}
func Fn165(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var aC, b, aD, aE, x, y, aF, aG, aH, aI, aJ, aK, aL, aM, aN, z int32
	var A, B, t, l, aO, aP, aQ, j, n, C, aR, D, aS, u, E, F int32
	var aT, aU, G, aV, aW, aX, aY, aZ, a0, a1, H, a2, a3, a4, a5, a6 int32
	var a7, a8, I, J, K, v, o, a9, ba, bb, k, p, L, bc, N, bd int32
	var w, O, P, be, bf, Q, bg, bh, bi, bj int32
	var q, R, S, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw int64
	var bx, T, U, by, bz, V, bA, W, X, Y, Z, aa, ab, ac, ad, r int64
	var ae, g, af, ag, ah, bB, ai, aj, c, bC, bD, h, bE, bF, bG, bH int64
	var bI, bJ, bK, bL, ak, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW int64
	var al, am, an, ao, ap, aq, ar, as, s, at, i, au, av, aw, bX, ax int64
	var ay, d, bY, bZ int64
	var az, aA, aB, b0, e, f float64
	aC = m.G0
	b = aC - 3024
	m.G0 = b
	if 33030144 <= uint32(b+976) {
		goto f
	}
	aD = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aD-(b+976)) < 131073 {
		goto f
	}
	Fn390(m, b+976)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
f:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = q
	az = *(*float64)(unsafe.Add(a, uint32(l5)))
	R = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	aA = *(*float64)(unsafe.Add(a, uint32(l6)))
	S = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if S != 1 {
		goto m
	}
	if R != 1 {
		goto b
	}
	if base.F64_ne(az, aA) != 0 {
		goto b
	}
c:
	a6 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a6 == 0 {
		goto n
	}
	bV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bW
o:
	m.G0 = b + 3024
	return
a:
	return
p:
	Fn1758(m, 42, 67216)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	a8 = *(*int32)(unsafe.Add(a, _consts[0]))
	I = 72
	J = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	K = int32(*(*uint16)(unsafe.Add(a, uint32(J<<1)+uint32(_consts[3]))))
	v = J * 12
	o = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[4])))
	a9 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[5])))
	if uint32(a9) <= uint32(o) {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[4]))) = o + K
	ba = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(ba+int32(uint32(o)>>4)))) = uint8(I)
	k = o
s:
	p = a8 + k
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = k + 16
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	am = 4645762082795421696
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = am
	an = 1
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = am
	L = b + 368
	f = *(*float64)(unsafe.Add(a, uint32(L)))
	ao = *(*int64)(unsafe.Add(a, uint32(L)+8))
	ap = ao + -1
	if 3 < uint64(ap) {
		goto d
	}
	switch base.I32_wrap_i64(ap) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto t
	}
	aq = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(aq) {
		goto u
	}
	ar = aq
v:
	s = ar
g:
	be = 0
	bf = *(*int32)(unsafe.Add(a, _consts[0]))
	Q = bf + k
	*(*int32)(unsafe.Add(a, uint32(Q))) = 1
	if s == 0 {
		goto w
	}
	at = s
x:
	*(*int64)(unsafe.Add(a, uint32(Q+be)+16)) = at
	*(*int32)(unsafe.Add(a, uint32(p))) = 1
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = i
	au = 4645762082795421696
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = au
	av = 1
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = av
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(k)
	aw = 72
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aw
	bX = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bX
	Fn214(m, b+928, b+352, b+336, b+320, b+304)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ay
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	Fn471(m, b+688, b+288, b+272, b+256, b+240)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bZ
	Fn1756(m, b+224)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn1758(m, 42, 67216)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bo = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bp
	Fn1867(m, b+960, b+544, 67256, 1156800)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = br
	aH = *(*int32)(unsafe.Add(a, uint32(b)+968))
	Fn1867(m, b+944, b+528, 94016, 1156872)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH == 0 {
		goto y
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bv
	Fn529(m, b+928, b+512, 69208, b+496, 1156944, 1)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bx
	Fn1867(m, b+928, b+480, 94000, 1157016)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = U
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(l5))) = U
	by = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bz
	Fn1867(m, b+928, b+464, 94000, 1157088)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = V
	bA = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bA
	W = V & 4294967295
	aB = *(*float64)(unsafe.Add(a, uint32(b)+960))
	aM = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if aM != 7 {
		goto h
	}
	b0 = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(b0) != 0 {
		goto h
	}
	if W != 7 {
		goto z
	}
	if base.I32_trunc_sat_f64_u(aB) == 0 {
		goto i
	}
z:
	aN = *(*int32)(unsafe.Add(a, _consts[0]))
	z = 72
	A = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	B = int32(*(*uint16)(unsafe.Add(a, uint32(A<<1)+uint32(_consts[3]))))
	t = A * 12
	l = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[4])))
	aO = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[5])))
	if uint32(aO) <= uint32(l) {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[4]))) = l + B
	aP = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(aP+int32(uint32(l)>>4)))) = uint8(z)
	j = l
B:
	n = aN + j
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = j + 16
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	X = 4645762082795421696
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = X
	Y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = X
	C = b + 208
	e = *(*float64)(unsafe.Add(a, uint32(C)))
	Z = *(*int64)(unsafe.Add(a, uint32(C)+8))
	aa = Z + -1
	if 3 < uint64(aa) {
		goto e
	}
	switch base.I32_wrap_i64(aa) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto C
	}
	ab = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(ab) {
		goto D
	}
	ac = ab
E:
	r = ac
j:
	aT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[0]))
	G = aU + j
	*(*int32)(unsafe.Add(a, uint32(G))) = 1
	if r == 0 {
		goto F
	}
	ae = r
G:
	*(*int64)(unsafe.Add(a, uint32(G+aT)+16)) = ae
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = g
	af = 4645762082795421696
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = af
	ag = 1
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ag
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(j)
	ah = 72
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ah
	bB = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bB
	Fn214(m, b+928, b+192, b+176, b+160, b+144)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aj
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	Fn471(m, b+832, b+128, b+112, b+96, b+80)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bD
	Fn1756(m, b+64)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	x = base.I32_wrap_i64(R)
	y = base.I32_wrap_i64(S)
	if y&-129 != 67 {
		goto H
	}
	if x&-129 == 67 {
		goto I
	}
H:
	if y != x {
		goto b
	}
	if base.I32_trunc_sat_f64_u(az) != base.I32_trunc_sat_f64_u(aA) {
		goto b
	}
	goto c
I:
	bk = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bn
	aF = Fn1850(m, b+576, b+560)
	a = m.M
	if aF != 0 {
		goto c
	}
	goto b
i:
	bK = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bL
	Fn1867(m, b+592, b+48, 67256, 1157160)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ak
	bM = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bO
	Fn1867(m, b+592, b+32, 4392, 1157232)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bQ
	if base.I32_wrap_i64(ak) == 0 {
		goto p
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b))) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bU
	Fn529(m, b+592, b+16, 69208, b, 1157304, 1)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto c
h:
	if W != 7 {
		goto J
	}
	if base.I32_trunc_sat_f64_u(aB) == 0 {
		goto q
	}
J:
	aY = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[21]))
	a0 = Fn1738(m, aY, 6)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, _consts[0]))
	H = a0 + a1
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(H))) = aZ + 176
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = h
	bE = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bJ
	Fn165(m, b+592, b+448, l2, b+432, b+416, b+400, b+384)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto i
A:
	aQ = Fn1760(m, B, z)
	a = m.M
	j = aQ
	goto B
e:
	r = Z<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto j
C:
	if base.F64_ge(e, float64(0)) == 0 {
		goto K
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto e
	}
K:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto k
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto k
	}
	F = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
L:
	r = base.I64_extend_i32_u(F) | -2212217395085312
	goto j
D:
	ac = 9221120237041090560
	goto E
k:
	aR = 0
	D = Fn1738(m, aR, 4)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, _consts[0]))
	u = D + aS
	ad = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(u))) = base.F64_lt(e, float64(0))
	if uint64(ad) < 4294967296 {
		goto M
	}
	E = 2
N:
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = E
	F = D
	goto L
M:
	E = 1
	goto N
F:
	ae = -2243003720663040
	goto G
n:
	al = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	*(*int64)(unsafe.Add(a, uint32(l0))) = al
	goto o
r:
	bb = Fn1760(m, K, I)
	a = m.M
	k = bb
	goto s
d:
	s = ao<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto g
t:
	if base.F64_ge(f, float64(0)) == 0 {
		goto O
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto d
	}
O:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto l
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto l
	}
	P = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
P:
	s = base.I64_extend_i32_u(P) | -2212217395085312
	goto g
u:
	ar = 9221120237041090560
	goto v
l:
	bc = 0
	N = Fn1738(m, bc, 4)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, _consts[0]))
	w = N + bd
	as = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(w))) = base.F64_lt(f, float64(0))
	if uint64(as) < 4294967296 {
		goto Q
	}
	O = 2
R:
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = O
	P = N
	goto P
Q:
	O = 1
	goto R
w:
	at = -2243003720663040
	goto x
}
func Fn189(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bo, b, bp, bq, E, n, br, bs, c, ae, F, bt, bu, bv, af, ag int32
	var ah, ai, G, bw, H, I, bx, by, bz, bA, bB, bC, r, bD, aj, o int32
	var bE, bF, d, ak, J, bG, bH, bI, al, am, an, ao, K, bJ, L, N int32
	var bK, bL, s, bM, bN, O, P, Q, bO, bP, u, v, ap, bQ, bR, w int32
	var aq, bS, bT, bU, R, S, T, ar, as, at, au, U, x, bV, bW, bX int32
	var t, y, av, bY, aw, bZ, V, ax, ay, b0, b1, az, b2, aA, aB, aC int32
	var W, z, b3, b4, b5, p, A, aD, b6, aE, b7, X, aF, aG, b8, b9 int32
	var aH, aI, ca, aJ, cb, Y, aK, aL, cc, aM, cd, ce, cf, cg, ch int32
	var q, aN, ci, cj, aO, k, aP, aQ, ck, cl, cm, cn, co, aR, cp, cq int64
	var cr, cs, aS, l, aT, aU, ct, cu, cv, cw, cx, aV, cy, cz, cA, cB int64
	var cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, Z, cM, cN, cO, cP, cQ int64
	var cR, cS, aa, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5 int64
	var c6, c7, c8, c9, da, db, aW, aX, aY, aZ, a0, B, a1, i, a2, dc int64
	var dd, de, df, dg, a3, a4, a5, a6, a7, a8, a9, C, ba, dh, di, bb int64
	var bc, bd, be, bf, D, bg, j, bh, bi, bj, dj, e, dk, dl, dm, dn int64
	var do, dp, dq, dr int64
	var ds, dt, du, dv, ab, dw, dx, dy, bk, bl, dz, ac, bm, ad, bn, dA float64
	var f, g, h float64
	bo = m.G0
	b = bo - 2912
	m.G0 = b
	if 33030144 <= uint32(b+848) {
		goto m
	}
	bp = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bp-(b+848)) < 131073 {
		goto m
	}
	Fn390(m, b+848)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
m:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = q
	aN = int64(*(*uint32)(unsafe.Add(a, uint32(l4)+8)))
	if aN != 7 {
		goto y
	}
	ds = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(ds) == 0 {
		goto b
	}
y:
	E = base.I32_wrap_i64(aN)
	if E != 33 {
		goto z
	}
	ci = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cj
	n = b + 784
	br = 0
	bs = m.G0
	c = bs - 48
	m.G0 = c
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	dt = *(*float64)(unsafe.Add(a, uint32(b+544)))
	F = ae + base.I32_trunc_sat_f64_u(dt)
	bt = *(*int32)(unsafe.Add(a, uint32(F)))
	if bt == br {
		goto A
	}
	bu = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if bu != 0 {
		goto B
	}
A:
	aO = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aO
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aO
c:
	aQ = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aQ
	ck = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ck
	af = base.I32_wrap_i64(aQ)
	if af == 33 {
		goto C
	}
	if af != 6 {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(n))) = 4665131079630323712
n:
	m.G0 = c + 48
	cn = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = co
	ag = b + 528
	ah = 7664
	ai = 6
	aR = *(*int64)(unsafe.Add(a, uint32(ag)+8))
	if aR&-129 == 67 {
		goto E
	}
	r = 0
d:
	ab = base.F64_convert_i32_s(r)
F:
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = ab
	if base.F64_eq(ab, float64(0)) != 0 {
		goto b
	}
	cp = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cq
	Fn1867(m, b+832, b+512, 31320, 1146936)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+840))
	if aj != 33 {
		goto G
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cs
	o = b + 768
	bE = 0
	bF = m.G0
	d = bF - 48
	m.G0 = d
	ak = *(*int32)(unsafe.Add(a, _consts[0]))
	dw = *(*float64)(unsafe.Add(a, uint32(b+496)))
	J = ak + base.I32_trunc_sat_f64_u(dw)
	bG = *(*int32)(unsafe.Add(a, uint32(J)))
	if bG == bE {
		goto H
	}
	bH = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if bH != 0 {
		goto I
	}
H:
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = aS
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = aS
e:
	aU = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aU
	ct = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ct
	al = base.I32_wrap_i64(aU)
	if al == 33 {
		goto J
	}
	if al != 6 {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(o))) = 4665131079630323712
o:
	m.G0 = d + 48
	cw = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cx
	am = b + 480
	an = 7648
	ao = 8
	aV = *(*int64)(unsafe.Add(a, uint32(am)+8))
	if aV&-129 == 67 {
		goto L
	}
	s = 0
f:
	bl = base.F64_convert_i32_s(s)
M:
	if base.F64_eq(bl, float64(0)) != 0 {
		goto N
	}
	cC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cD
	Fn188(m, b+800, l1, b+288)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bN == 0 {
		goto O
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cH
	O = b + 272
	P = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if P < 6 {
		goto p
	}
	if P&2147483519 == 67 {
		goto p
	}
	dz = *(*float64)(unsafe.Add(a, uint32(O)))
	if base.B2i32(P != 7)|base.B2i32(base.I32_trunc_sat_f64_u(dz) != 0) != 0 {
		Q = O
		goto P
	}
p:
	Q = b + 256
P:
	cI = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(Q)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cJ
h:
	m.G0 = b + 2912
	return
a:
	return
i:
	do = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dp
	Fn230(m, b+752, l1, b+416)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	dq = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dr
	Fn1756(m, b+400)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ar = *(*int32)(unsafe.Add(a, _consts[0]))
	as = 72
	at = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	au = int32(*(*uint16)(unsafe.Add(a, uint32(at<<1)+uint32(_consts[3]))))
	U = at * 12
	x = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[4])))
	bV = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[5])))
	if uint32(bV) <= uint32(x) {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[4]))) = x + au
	bW = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(bW+int32(uint32(x)>>4)))) = uint8(as)
	t = x
R:
	y = ar + t
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = t + 16
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	da = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = da
	db = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = db
	av = b + 240
	f = *(*float64)(unsafe.Add(a, uint32(av)))
	aW = *(*int64)(unsafe.Add(a, uint32(av)+8))
	aX = aW + -1
	if 3 < uint64(aX) {
		goto j
	}
	switch base.I32_wrap_i64(aX) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto S
	}
	aY = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(aY) {
		goto T
	}
	aZ = aY
U:
	B = aZ
q:
	b0 = 0
	b1 = *(*int32)(unsafe.Add(a, _consts[0]))
	az = b1 + t
	*(*int32)(unsafe.Add(a, uint32(az))) = 1
	if B == 0 {
		goto V
	}
	a1 = B
W:
	*(*int64)(unsafe.Add(a, uint32(az+b0)+16)) = a1
	*(*int32)(unsafe.Add(a, uint32(y))) = 1
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(t)
	a2 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i
	dc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	dd = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a2
	de = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dc
	Fn579(m, b+2896, b+224, b+208, b+192, b+176)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	df = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dg
	aA = 72
	aB = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(aB<<1)+uint32(_consts[3]))))
	W = aB * 12
	z = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[4])))
	b3 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[5])))
	if uint32(b3) <= uint32(z) {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[4]))) = z + aC
	b4 = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(b4+int32(uint32(z)>>4)))) = uint8(aA)
	p = z
Y:
	A = ar + p
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = p + 16
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	a3 = 4646412993679065088
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = a3
	a4 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a3
	aD = b + 160
	g = *(*float64)(unsafe.Add(a, uint32(aD)))
	a5 = *(*int64)(unsafe.Add(a, uint32(aD)+8))
	a6 = a5 + -1
	if 3 < uint64(a6) {
		goto k
	}
	switch base.I32_wrap_i64(a6) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto Z
	}
	a7 = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(a7) {
		goto aa
	}
	a8 = a7
ab:
	C = a8
r:
	b8 = 0
	b9 = *(*int32)(unsafe.Add(a, _consts[0]))
	aH = b9 + p
	*(*int32)(unsafe.Add(a, uint32(aH))) = 1
	if C == 0 {
		goto ac
	}
	ba = C
ad:
	*(*int64)(unsafe.Add(a, uint32(aH+b8)+16)) = ba
	dh = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = di
	aI = b + 144
	h = *(*float64)(unsafe.Add(a, uint32(aI)))
	bb = *(*int64)(unsafe.Add(a, uint32(aI)+8))
	bc = bb + -1
	if 3 < uint64(bc) {
		goto l
	}
	switch base.I32_wrap_i64(bc) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto ae
	}
	bd = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(bd) {
		goto af
	}
	be = bd
ag:
	D = be
s:
	cc = *(*int32)(unsafe.Add(a, _consts[0]))
	aM = cc + p
	*(*int32)(unsafe.Add(a, uint32(aM))) = 2
	if D == 0 {
		goto ah
	}
	bg = D
ai:
	*(*int64)(unsafe.Add(a, uint32(aM+8)+16)) = bg
	*(*int32)(unsafe.Add(a, uint32(A))) = 2
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = j
	bh = 4646412993679065088
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = j
	bi = 1
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bi
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(p)
	bj = 72
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bj
	dj = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dj
	Fn214(m, b+816, b+128, b+112, b+96, b+80)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	dk = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dl
	Fn471(m, b+608, b+64, b+48, b+32, b+16)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	dm = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b))) = dn
	Fn1756(m, b)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	ab = base.F64_convert_i32_u(base.B2i32(2 < uint32(E&-5)) & base.B2i32(E&-129 != 67))
	goto F
B:
	bv = *(*int32)(unsafe.Add(a, uint32(F)+4))
	k = *(*int64)(unsafe.Add(a, uint32(ae+bv)))
	if k == 0 {
		aP = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = aP
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = aP
		goto c
	}
	if !(18444492273895866367 < uint64(k)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = k
		goto c
	}
	if k&4398046511104 != 0 {
		Fn1739(m, c+32, k)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto c
D:
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(n))) = 4665148671816368128
	goto n
C:
	cl = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cm
	Fn732(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 195
	du = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(n))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(du))
	goto n
E:
	dv = *(*float64)(unsafe.Add(a, uint32(ag)))
	G = base.I32_trunc_sat_f64_u(dv)
	if ah == G {
		r = 1
		goto d
	}
	bw = 0
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	I = H + G
	bx = *(*int32)(unsafe.Add(a, uint32(I)))
	if bx != ai {
		goto aj
	}
	if aR == 195 {
		goto ak
	}
	by = Fn1848(m, ah, G, ai)
	a = m.M
	r = by
	goto d
aj:
	r = bw
	goto d
ak:
	bz = *(*int32)(unsafe.Add(a, uint32(I+4)))
	bA = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[11])))
	bB = *(*int32)(unsafe.Add(a, uint32(I+6)))
	bC = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[12])))
	r = base.B2i32(bz == bA) & base.B2i32(bB == bC)
	goto d
G:
	if aj == 6 {
		goto al
	}
	bk = float64(0)
am:
	bl = bk
	goto M
I:
	bI = *(*int32)(unsafe.Add(a, uint32(J)+4))
	l = *(*int64)(unsafe.Add(a, uint32(ak+bI)))
	if l == 0 {
		aT = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = aT
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = aT
		goto e
	}
	if !(18444492273895866367 < uint64(l)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = l
		goto e
	}
	if l&4398046511104 != 0 {
		Fn1739(m, d+32, l)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto e
K:
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(o))) = 4665148671816368128
	goto o
J:
	cu = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = cv
	Fn732(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 195
	dx = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(o))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(dx))
	goto o
L:
	dy = *(*float64)(unsafe.Add(a, uint32(am)))
	K = base.I32_trunc_sat_f64_u(dy)
	if an == K {
		s = 1
		goto f
	}
	bJ = 0
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	N = L + K
	bK = *(*int32)(unsafe.Add(a, uint32(N)))
	if bK != ao {
		goto an
	}
	if aV == 195 {
		goto ao
	}
	bL = Fn1848(m, an, K, ao)
	a = m.M
	s = bL
	goto f
an:
	s = bJ
	goto f
ao:
	cy = *(*int64)(unsafe.Add(a, uint32(N+4)))
	cz = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[22])))
	cA = *(*int64)(unsafe.Add(a, uint32(N+4)))
	cB = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[22])))
	s = base.B2i32(cy == cz) & base.B2i32(cA == cB)
	goto f
al:
	bk = float64(1)
	goto am
O:
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c9
	goto h
N:
	cK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cL
	Fn1867(m, b+2896, b+464, 67896, 1148088)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = Z
	cM = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cM
	bP = *(*int32)(unsafe.Add(a, _consts[0]))
	u = bP + l1
	ac = *(*float64)(unsafe.Add(a, uint32(u)+1160))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1168)))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = base.I64_extend_i32_u(v)
	*(*float64)(unsafe.Add(a, uint32(b)+2896)) = ac
	bm = *(*float64)(unsafe.Add(a, uint32(b)+832))
	if Z != 1 {
		goto ap
	}
	if v != 1 {
		goto g
	}
	if base.F64_eq(bm, ac) != 0 {
		goto i
	}
g:
	cR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cS
	Fn1867(m, b+2896, b+384, 67896, 1148232)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aa
	cT = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cT
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 37
	ad = *(*float64)(unsafe.Add(a, uint32(u)+872))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(u)+880)))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = base.I64_extend_i32_u(w)
	*(*float64)(unsafe.Add(a, uint32(b)+2896)) = ad
	bn = *(*float64)(unsafe.Add(a, uint32(b)+832))
	if aa != 1 {
		goto aq
	}
	if w != 1 {
		goto b
	}
	if base.F64_ne(bn, ad) != 0 {
		goto b
	}
t:
	cY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cZ
	Fn1867(m, b+800, b+336, 69208, 1148304)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bU == 0 {
		goto ar
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c3
	R = b + 320
	S = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if S < 6 {
		goto u
	}
	if S&2147483519 == 67 {
		goto u
	}
	dA = *(*float64)(unsafe.Add(a, uint32(R)))
	if base.B2i32(S != 7)|base.B2i32(base.I32_trunc_sat_f64_u(dA) != 0) != 0 {
		T = R
		goto as
	}
u:
	T = b + 304
as:
	c4 = *(*int64)(unsafe.Add(a, uint32(T)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(T)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c5
	goto h
ap:
	ap = base.I32_wrap_i64(Z)
	if ap&-129 != 67 {
		goto at
	}
	if v&127 == 67 {
		goto au
	}
at:
	if ap != v {
		goto g
	}
	if base.I32_trunc_sat_f64_u(bm) != base.I32_trunc_sat_f64_u(ac) {
		goto g
	}
	goto i
au:
	cN = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cQ
	bQ = Fn1850(m, b+448, b+432)
	a = m.M
	if bQ != 0 {
		goto i
	}
	goto g
aq:
	aq = base.I32_wrap_i64(aa)
	if aq&-129 != 67 {
		goto av
	}
	if w&127 == 67 {
		goto aw
	}
av:
	if aq != w {
		goto b
	}
	if base.I32_trunc_sat_f64_u(bn) == base.I32_trunc_sat_f64_u(ad) {
		goto t
	}
	goto b
aw:
	cU = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cX
	bS = Fn1850(m, b+368, b+352)
	a = m.M
	if bS == 0 {
		goto b
	}
	goto t
ar:
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c7
	goto h
Q:
	bX = Fn1760(m, au, as)
	a = m.M
	t = bX
	goto R
j:
	B = aW<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto q
S:
	if base.F64_ge(f, float64(0)) == 0 {
		goto ax
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto j
	}
ax:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto v
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto v
	}
	ay = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
ay:
	B = base.I64_extend_i32_u(ay) | -2212217395085312
	goto q
T:
	aZ = 9221120237041090560
	goto U
v:
	bY = 0
	aw = Fn1738(m, bY, 4)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, _consts[0]))
	V = aw + bZ
	a0 = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(V))) = base.F64_lt(f, float64(0))
	if uint64(a0) < 4294967296 {
		goto az
	}
	ax = 2
aA:
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = ax
	ay = aw
	goto ay
az:
	ax = 1
	goto aA
V:
	a1 = -2243003720663040
	goto W
X:
	b5 = Fn1760(m, aC, aA)
	a = m.M
	p = b5
	goto Y
k:
	C = a5<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto r
Z:
	if base.F64_ge(g, float64(0)) == 0 {
		goto aB
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto k
	}
aB:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto w
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto w
	}
	aG = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
aC:
	C = base.I64_extend_i32_u(aG) | -2212217395085312
	goto r
aa:
	a8 = 9221120237041090560
	goto ab
w:
	b6 = 0
	aE = Fn1738(m, b6, 4)
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, _consts[0]))
	X = aE + b7
	a9 = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = a9
	*(*int32)(unsafe.Add(a, uint32(X))) = base.F64_lt(g, float64(0))
	if uint64(a9) < 4294967296 {
		goto aD
	}
	aF = 2
aE:
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = aF
	aG = aE
	goto aC
aD:
	aF = 1
	goto aE
ac:
	ba = -2243003720663040
	goto ad
l:
	D = bb<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto s
ae:
	if base.F64_ge(h, float64(0)) == 0 {
		goto aF
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto l
	}
aF:
	if base.F64_ge(h, float64(2.251799813685248e+15)) == 0 {
		goto x
	}
	if base.F64_lt(h, float64(2.251804108652544e+15)) == 0 {
		goto x
	}
	aL = base.I32_trunc_sat_f64_u(base.F64_add(h, float64(-2.251799813685248e+15)))
aG:
	D = base.I64_extend_i32_u(aL) | -2212217395085312
	goto s
af:
	be = 9221120237041090560
	goto ag
x:
	ca = 0
	aJ = Fn1738(m, ca, 4)
	a = m.M
	cb = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = aJ + cb
	bf = base.I64_trunc_sat_f64_u(base.F64_abs(h))
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = bf
	*(*int32)(unsafe.Add(a, uint32(Y))) = base.F64_lt(h, float64(0))
	if uint64(bf) < 4294967296 {
		goto aH
	}
	aK = 2
aI:
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = aK
	aL = aJ
	goto aG
aH:
	aK = 1
	goto aI
ah:
	bg = -2243003720663040
	goto ai
}
func Fn230(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var J, bi, b, p, aj, u, l, ak, bj, bk, bl, al, n, bm, bn, c int32
	var am, K, bo, bp, bq, an, ao, ap, aq, L, br, N, O, bs, bt, q int32
	var P, bu, ar, as, bv, bw, at, Q, R, r, au, bx, by, av, bz, aw int32
	var bA, ax, ay, v, w, az, bB, bC, bD, bE, bF, d, e, aA, aB, aC int32
	var S, x, bG, bH, bI, y, o, z, bJ, bK, aD, bL, aE, aF, T, A int32
	var bM, bN, bO, bP, B, bQ, bR, C, aG, aH, aI, D, bS, aJ, bT, bU int32
	var f, bV, s, U, aK, V, bW, bX, bY, W, X, Y, bZ, b0, aL, aM int32
	var b1, b2, aN, aO, b3, aP, aQ, Z, E, b4, b5, b6, b7, F, b8, b9 int32
	var G, aR, aS, aT, H, ca, cb, aU, cc, cd, g, ce, t, aa, aV, ab int32
	var cf, cg, ch, ac, ad, ae, ci, cj, aW, aX, ck, cl, cm, aY, aZ, af int32
	var a0, a1, cn, ag, co, cp, cq int32
	var h, cr, cs, a2, ct, cu, cv, a3, k, a4, a5, cw, cx, cy, cz, cA int64
	var a6, cB, cC, cD, cE, I, cF, cG, cH, cI, a7, cJ, cK, ah, i, a8 int64
	var a9, cL, cM, cN, ba, cO, cP, cQ, bb, bc, cR, bd, cS, cT, cU, cV int64
	var cW, j, cX, cY, cZ, c0, c1, c2, c3, c4, c5, be, bf, c6, bg, c7 int64
	var c8, c9, da, db, dc, dd, de, df, dg, dh, di int64
	var dj, dk, dl, bh, ai, dm, dn, do, dp, dq, dr float64
	_, _, _, _, _ = bu, bw, bx, bC, bE
	J = 0
	bi = m.G0
	b = bi - 2768
	m.G0 = b
	p = l2 + 8
	aj = -1
	u = J
	l = J
	ak = J
k:
	if aj == 1 {
		v = u
		w = l
		az = ak
		goto e
	}
	if 33030144 <= uint32(b+704) {
		goto f
	}
	bj = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bj-(b+704)) < 131073 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2764)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2760)) = l
	Fn390(m, b+704)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
f:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2760)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2764)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = h
	cr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cs
	Fn1867(m, b+688, b+312, 70952, 1148160)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = a2
	ct = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(l2))) = ct
	al = base.I32_wrap_i64(a2)
	if al != 33 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2764)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2760)) = l
	cu = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cv
	n = b + 608
	bm = 0
	bn = m.G0
	c = bn - 48
	m.G0 = c
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	dj = *(*float64)(unsafe.Add(a, uint32(b+296)))
	K = am + base.I32_trunc_sat_f64_u(dj)
	bo = *(*int32)(unsafe.Add(a, uint32(K)))
	if bo == bm {
		goto m
	}
	bp = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if bp != 0 {
		goto n
	}
m:
	a3 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = a3
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = a3
b:
	a5 = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = a5
	cw = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cw
	an = base.I32_wrap_i64(a5)
	if an == 33 {
		goto o
	}
	if an != 6 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(n))) = 4665131079630323712
g:
	m.G0 = c + 48
	*(*int32)(unsafe.Add(a, uint32(b)+2764)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2760)) = l
	cz = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cA
	ao = b + 280
	ap = 7648
	aq = 8
	a6 = *(*int64)(unsafe.Add(a, uint32(ao)+8))
	if a6&-129 == 67 {
		goto q
	}
	q = 0
c:
	ai = base.F64_convert_i32_s(q)
r:
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = ai
	P = b + 696
	if base.F64_eq(ai, float64(0)) != 0 {
		goto s
	}
	bu = 0
	ar = *(*int32)(unsafe.Add(a, _consts[23]))
	as = ar + 1
	*(*int32)(unsafe.Add(a, _consts[23])) = as
	bv = *(*int32)(unsafe.Add(a, _consts[24]))
	if ar < bv {
		aw = as
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2764)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2760)) = P
	bw = 0
	at = *(*int32)(unsafe.Add(a, _consts[23]))
	Q = *(*int32)(unsafe.Add(a, _consts[24]))
	if at <= Q {
		au = Q
		goto t
	}
	R = Q
u:
	if R != 0 {
		goto v
	}
	r = 8
w:
	if r < at {
		R = r
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[24])) = r
	au = r
t:
	bx = 0
	by = *(*int32)(unsafe.Add(a, _consts[25]))
	av = Fn386(m, by, au*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[25])) = av
	if av != 0 {
		goto x
	}
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	dh = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(l0))) = di
	m.G0 = b + 2768
	return
a:
	cm = int32(m.ExcTag)
	dg = int64(m.ExcVals[0])
	m.ExcPending = 0
	if cm == 0 {
		goto z
	}
	m.ExcPending = 1
A:
	return
d:
	*(*int32)(unsafe.Add(a, uint32(b)+2764)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2760)) = e
	aA = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	aB = 72
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(aA<<1)+uint32(_consts[3]))))
	S = aA * 12
	x = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[4])))
	bG = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[5])))
	if uint32(bG) <= uint32(x) {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[4]))) = x + aC
	bH = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(bH+int32(uint32(x)>>4)))) = uint8(aB)
	y = x
C:
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	z = o + y
	ah = 4648515259911372800
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = ah
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = y + 16
	*(*int32)(unsafe.Add(a, uint32(z))) = 1
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = i
	a8 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ah
	a9 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+2760)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2764)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(y)
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a8
	cL = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a9
	Fn214(m, b+544, b+232, b+216, b+200, b+184)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	cM = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cN
	bK = *(*int32)(unsafe.Add(a, uint32(d)))
	if bK != 0 {
		goto i
	}
	dn = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(dn) != 0 {
		goto i
	}
	ba = 0
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ba
D:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2760)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2764)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = j
	cX = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c0
	Fn471(m, b+432, b+136, b+120, b+104, b+88)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = c2
	*(*int64)(unsafe.Add(a, uint32(e))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(l1)
	aN = o + l1
	dq = *(*float64)(unsafe.Add(a, uint32(aN)+1160))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = dq
	c3 = int64(*(*uint8)(unsafe.Add(a, uint32(aN)+1168)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = c3
	*(*int32)(unsafe.Add(a, uint32(b)+2760)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2764)) = d
	aO = b + 384
	b3 = 2
	aP = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(aP<<1)+uint32(_consts[3]))))
	Z = aP * 12
	E = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[4])))
	b4 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[5])))
	if uint32(b4) <= uint32(E) {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[4]))) = E + aQ
	b5 = *(*int32)(unsafe.Add(a, _consts[6]))
	b6 = 7
	*(*uint8)(unsafe.Add(a, uint32(b5+int32(uint32(E)>>4)))) = uint8(b6)
	F = E
F:
	*(*int64)(unsafe.Add(a, uint32(aO)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aO))) = base.F64_convert_i32_u(F)
	b8 = 0
	b9 = *(*int32)(unsafe.Add(a, _consts[0]))
	G = b9 + F
	*(*uint16)(unsafe.Add(a, uint32(G)+2)) = uint16(b3)
	*(*uint16)(unsafe.Add(a, uint32(G))) = uint16(b8)
	*(*int64)(unsafe.Add(a, uint32(G)+4)) = 65536
	aR = F + 16
	aS = 2147483647
	if uint32(aR) < uint32(aS) {
		goto G
	}
	aT = aS
H:
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = aT
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = c5
	dr = *(*float64)(unsafe.Add(a, uint32(b)+640))
	H = o + base.I32_trunc_sat_f64_u(dr)
	ca = 2
	*(*uint8)(unsafe.Add(a, uint32(H)+16)) = uint8(ca)
	*(*int64)(unsafe.Add(a, uint32(H)+24)) = 4607182418800017408
	cb = 1
	*(*uint16)(unsafe.Add(a, uint32(H))) = uint16(cb)
	aU = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[27])))
	if aU != 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2764)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2760)) = e
	cc = 0
	cd = m.G0
	g = cd - 32
	m.G0 = g
	ce = *(*int32)(unsafe.Add(a, _consts[0]))
	t = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[28])))
	aa = Fn1828(m, t, t)
	a = m.M
	aV = t << 3
	if aV == cc {
		goto J
	}
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	cf = *(*int32)(unsafe.Add(a, uint32(ab+aa)+4))
	base.MemoryCopy(m, ab+cf, ab+92784, aV)
J:
	if t < 1 {
		goto K
	}
	cg = 0
	ch = *(*int32)(unsafe.Add(a, _consts[0]))
	ac = 92784
	ad = cg
	ae = ch
L:
	be = *(*int64)(unsafe.Add(a, uint32(ae+ac)))
	if be&-8796093022208 != -1618481116086272 {
		aW = ae
		goto M
	}
	ci = Fn1837(m, base.I32_wrap_i64(be))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = base.F64_convert_i32_u(ci)
	bf = 72
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = bf
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = bf
	c6 = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(g))) = c6
	Fn1834(m, aa, ad, g)
	a = m.M
	cj = *(*int32)(unsafe.Add(a, _consts[0]))
	aW = cj
M:
	aX = ad + 1
	if t != aX {
		ac = ac + 8
		ad = aX
		ae = aW
		goto L
	}
K:
	m.G0 = g + 32
	bg = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bg
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(aa)
	*(*int32)(unsafe.Add(a, uint32(b)+2760)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2764)) = d
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bg
	Fn721(m, b+352, b+72, 1056576, b+56)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b)+2760)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2764)) = d
	da = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = df
	Fn808(m, b+336, b+40, b+24, b+8)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto y
s:
	cJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cK
	d = p
	e = P
	goto d
e:
	if az != 0 {
		goto O
	}
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+2760)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+2764)) = v
	cF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = I
	Fn1170(m, b+592, b+264, b+248)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = 0
	bD = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = bD + -1
	cH = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cI
	d = v
	e = w
	goto d
l:
	if al == 6 {
		goto P
	}
	bh = float64(0)
Q:
	ai = bh
	goto r
n:
	bq = *(*int32)(unsafe.Add(a, uint32(K)+4))
	k = *(*int64)(unsafe.Add(a, uint32(am+bq)))
	if k == 0 {
		a4 = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = a4
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = a4
		goto b
	}
	if !(18444492273895866367 < uint64(k)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = k
		goto b
	}
	if k&4398046511104 != 0 {
		Fn1739(m, c+32, k)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto b
p:
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(n))) = 4665148671816368128
	goto g
o:
	cx = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cy
	Fn732(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 195
	dk = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(n))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(dk))
	goto g
q:
	dl = *(*float64)(unsafe.Add(a, uint32(ao)))
	L = base.I32_trunc_sat_f64_u(dl)
	if ap == L {
		q = 1
		goto c
	}
	br = 0
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	O = N + L
	bs = *(*int32)(unsafe.Add(a, uint32(O)))
	if bs != aq {
		goto R
	}
	if a6 == 195 {
		goto S
	}
	bt = Fn1848(m, ap, L, aq)
	a = m.M
	q = bt
	goto c
R:
	q = br
	goto c
S:
	cB = *(*int64)(unsafe.Add(a, uint32(O+4)))
	cC = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[22])))
	cD = *(*int64)(unsafe.Add(a, uint32(O+4)))
	cE = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[22])))
	q = base.B2i32(cB == cC) & base.B2i32(cD == cE)
	goto c
P:
	bh = float64(1)
	goto Q
h:
	bA = *(*int32)(unsafe.Add(a, _consts[25]))
	ax = bA + aw*164 + -164
	ay = b + 332
	if ay == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ay
	v = p
	w = P
	az = 0
	goto e
x:
	bz = *(*int32)(unsafe.Add(a, _consts[23]))
	aw = bz
	goto h
v:
	r = R << 1
	goto w
T:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	bE = 0
	bF = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = bF + -1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 4681103135291211776
	a7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = a7
	dm = *(*float64)(unsafe.Add(a, uint32(b)+568))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = a7
	d = v
	e = w
	goto d
B:
	bI = Fn1760(m, aC, aB)
	a = m.M
	y = bI
	goto C
i:
	cO = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cP
	*(*int32)(unsafe.Add(a, uint32(b)+2760)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2764)) = d
	aD = b + 624
	bL = 2
	aE = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(aE<<1)+uint32(_consts[3]))))
	T = aE * 12
	A = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[4])))
	bM = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[5])))
	if uint32(bM) <= uint32(A) {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[4]))) = A + aF
	bN = *(*int32)(unsafe.Add(a, _consts[6]))
	bO = 7
	*(*uint8)(unsafe.Add(a, uint32(bN+int32(uint32(A)>>4)))) = uint8(bO)
	B = A
V:
	*(*int64)(unsafe.Add(a, uint32(aD)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aD))) = base.F64_convert_i32_u(B)
	bQ = 0
	bR = *(*int32)(unsafe.Add(a, _consts[0]))
	C = bR + B
	*(*uint16)(unsafe.Add(a, uint32(C)+2)) = uint16(bL)
	*(*uint16)(unsafe.Add(a, uint32(C))) = uint16(bQ)
	*(*int64)(unsafe.Add(a, uint32(C)+4)) = 65536
	aG = B + 16
	aH = 2147483647
	if uint32(aG) < uint32(aH) {
		goto W
	}
	aI = aH
X:
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = aI
	do = *(*float64)(unsafe.Add(a, uint32(b)+624))
	D = o + base.I32_trunc_sat_f64_u(do)
	dp = *(*float64)(unsafe.Add(a, uint32(b)+640))
	*(*float64)(unsafe.Add(a, uint32(D)+24)) = dp
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*uint8)(unsafe.Add(a, uint32(D)+16)) = uint8(cQ)
	bS = 1
	*(*uint16)(unsafe.Add(a, uint32(D))) = uint16(bS)
	aJ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[29])))
	if aJ != 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2764)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2760)) = e
	bT = 0
	bU = m.G0
	f = bU - 32
	m.G0 = f
	bV = *(*int32)(unsafe.Add(a, _consts[0]))
	s = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[30])))
	U = Fn1828(m, s, s)
	a = m.M
	aK = s << 3
	if aK == bT {
		goto Z
	}
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	bW = *(*int32)(unsafe.Add(a, uint32(V+U)+4))
	base.MemoryCopy(m, V+bW, V+92760, aK)
Z:
	if s < 1 {
		goto aa
	}
	bX = 0
	bY = *(*int32)(unsafe.Add(a, _consts[0]))
	W = 92760
	X = bX
	Y = bY
ab:
	bb = *(*int64)(unsafe.Add(a, uint32(Y+W)))
	if bb&-8796093022208 != -1618481116086272 {
		aL = Y
		goto ac
	}
	bZ = Fn1837(m, base.I32_wrap_i64(bb))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = base.F64_convert_i32_u(bZ)
	bc = 72
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bc
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bc
	cR = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f))) = cR
	Fn1834(m, U, X, f)
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, _consts[0]))
	aL = b0
ac:
	aM = X + 1
	if s != aM {
		W = W + 8
		X = aM
		Y = aL
		goto ab
	}
aa:
	m.G0 = f + 32
	bd = 72
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bd
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(U)
	*(*int32)(unsafe.Add(a, uint32(b)+2760)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2764)) = d
	cS = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bd
	Fn721(m, b+448, b+168, 1056504, b+152)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
ad:
	cV = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cW
	goto D
U:
	bP = Fn1760(m, aF, 7)
	a = m.M
	B = bP
	goto V
W:
	aI = aG
	goto X
Y:
	*(*uint16)(unsafe.Add(a, uint32(D)+6)) = uint16(aJ)
	goto ad
E:
	b7 = Fn1760(m, aQ, 7)
	a = m.M
	F = b7
	goto F
G:
	aT = aR
	goto H
I:
	*(*uint16)(unsafe.Add(a, uint32(H)+6)) = uint16(aU)
	goto N
z:
	aY = int32(dg)
	m.G0 = b
	aZ = *(*int32)(unsafe.Add(a, uint32(aY+4)))
	af = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = b + 332
	a1 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if a1 == 0 {
		goto j
	}
	if a0 == 0 {
		goto j
	}
	cn = *(*int32)(unsafe.Add(a, uint32(af)))
	if cn == a0 {
		goto ae
	}
	ag = 0
af:
	if ag != 0 {
		co = *(*int32)(unsafe.Add(a, uint32(b)+2764))
		cp = *(*int32)(unsafe.Add(a, uint32(b)+2760))
		aj = ag
		u = co
		l = cp
		ak = aZ
		goto k
	}
	Fn22(m, af, aZ)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	ag = a1
	goto af
}
func Fn234(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var aK, b, aL, aM, o, c, K, f, aN, aO, aP, aQ, aR, aS, aT, aU int32
	var aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, L, N, O, z, p, a5 int32
	var a6, a7, l, q, P, a8, Q, a9, A, R, S, ba, bb, T, bc, bd int32
	var be, r, U, bf, V, W, X, Y, B, s, bg, bh, bi, bj, t, bk int32
	var bl, u, Z, aa, ab, j, bm, bn, ac, bo, bp, g, bq, n, C, ad int32
	var D, br, bs, bt, E, F, G, bu, bv, ae, af, bw, ag, ah, bx, H int32
	var by, ai, bz, aj, ak, bA, bB, bC, v, bD, bE, bF, bG, bH, bI, bJ int32
	var bK, bL, bM, bN, bO int32
	var h, al, am, bP, bQ, bR, bS, an, ao, ap, aq, ar, as, at, w, au int64
	var i, av, aw, ax, bT, d, bU, bV, bW, bX, ay, bY, bZ, b0, b1, b2 int64
	var az, aA, b3, aB, b4, b5, b6, aC, k, aD, aE, b7, b8, aF, b9, ca int64
	var cb, aG, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp int64
	var cq, cr, cs, ct, cu, cv, cw, aH int64
	var x, e, I, aI, cx, cy, J, aJ, cz, y, cA, cB, cC, cD float64
	aK = m.G0
	b = aK - 2816
	m.G0 = b
	if 33030144 <= uint32(b+736) {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aL-(b+736)) < 131073 {
		goto g
	}
	Fn390(m, b+736)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
g:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = h
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	c = o + l1
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1200)))
	al = base.I64_extend_i32_u(K)
	am = al & 255
	x = *(*float64)(unsafe.Add(a, uint32(c)+1192))
	if al&127 != 67 {
		goto m
	}
	f = base.I32_trunc_sat_f64_u(x)
	aN = *(*int32)(unsafe.Add(a, _consts[31]))
	if aN != f {
		goto n
	}
	aO = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = aO
n:
	aP = *(*int32)(unsafe.Add(a, _consts[33]))
	if aP != f {
		goto o
	}
	aQ = 0
	*(*int32)(unsafe.Add(a, _consts[34])) = aQ
o:
	aR = *(*int32)(unsafe.Add(a, _consts[35]))
	if aR != f {
		goto p
	}
	aS = 0
	*(*int32)(unsafe.Add(a, _consts[36])) = aS
p:
	aT = *(*int32)(unsafe.Add(a, _consts[37]))
	if aT != f {
		goto q
	}
	aU = 0
	*(*int32)(unsafe.Add(a, _consts[38])) = aU
q:
	aV = *(*int32)(unsafe.Add(a, _consts[39]))
	if aV != f {
		goto r
	}
	aW = 0
	*(*int32)(unsafe.Add(a, _consts[40])) = aW
r:
	aX = *(*int32)(unsafe.Add(a, _consts[41]))
	if aX != f {
		goto s
	}
	aY = 0
	*(*int32)(unsafe.Add(a, _consts[42])) = aY
s:
	aZ = *(*int32)(unsafe.Add(a, _consts[43]))
	if aZ != f {
		goto t
	}
	a0 = 0
	*(*int32)(unsafe.Add(a, _consts[44])) = a0
t:
	a1 = *(*int32)(unsafe.Add(a, _consts[45]))
	if a1 != f {
		goto u
	}
	a2 = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = a2
u:
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = 4627730092099895296
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = am
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = x
v:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bS
	a3 = Fn1862(m, b+448, b+432)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if 0 < a3 {
		goto h
	}
w:
	L = 72
	N = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	O = int32(*(*uint16)(unsafe.Add(a, uint32(N<<1)+uint32(_consts[3]))))
	z = N * 12
	p = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[4])))
	a5 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[5])))
	if uint32(a5) <= uint32(p) {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[4]))) = p + O
	a6 = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(a6+int32(uint32(p)>>4)))) = uint8(L)
	l = p
y:
	q = o + l
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = l + 16
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	an = 4644002864190980096
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = an
	ao = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = an
	P = b + 144
	e = *(*float64)(unsafe.Add(a, uint32(P)))
	ap = *(*int64)(unsafe.Add(a, uint32(P)+8))
	aq = ap + -1
	if 3 < uint64(aq) {
		goto c
	}
	switch base.I32_wrap_i64(aq) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto z
	}
	ar = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(ar) {
		goto A
	}
	as = ar
B:
	w = as
i:
	ba = 0
	bb = *(*int32)(unsafe.Add(a, _consts[0]))
	T = bb + l
	*(*int32)(unsafe.Add(a, uint32(T))) = 1
	if w == 0 {
		goto C
	}
	au = w
D:
	*(*int64)(unsafe.Add(a, uint32(T+ba)+16)) = au
	*(*int32)(unsafe.Add(a, uint32(q))) = 1
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = i
	av = 4644002864190980096
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = i
	aw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aw
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(l)
	ax = 72
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ax
	bT = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bT
	Fn214(m, b+720, b+128, b+112, b+96, b+80)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	bU = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bV
	Fn471(m, b+576, b+64, b+48, b+32, b+16)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b))) = bX
	Fn1756(m, b)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
h:
	I = *(*float64)(unsafe.Add(a, uint32(c)+1176))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1184)))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = base.I64_extend_i32_u(r)
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = I
	aI = *(*float64)(unsafe.Add(a, uint32(l4)))
	ay = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if ay != 1 {
		goto E
	}
	if r != 1 {
		goto b
	}
	if base.F64_eq(aI, I) != 0 {
		goto d
	}
b:
	bN = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bN == 0 {
		goto F
	}
	cv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cw
G:
	m.G0 = b + 2816
	return
m:
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = 4627730092099895296
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = am
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = x
	if K&255 != 1 {
		goto v
	}
	if base.F64_ge(x, float64(25)) != 0 {
		goto w
	}
	goto h
x:
	a7 = Fn1760(m, O, L)
	a = m.M
	l = a7
	goto y
c:
	w = ap<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto i
z:
	if base.F64_ge(e, float64(0)) == 0 {
		goto H
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto c
	}
H:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto j
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto j
	}
	S = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
I:
	w = base.I64_extend_i32_u(S) | -2212217395085312
	goto i
A:
	as = 9221120237041090560
	goto B
j:
	a8 = 0
	Q = Fn1738(m, a8, 4)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, _consts[0]))
	A = Q + a9
	at = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(A))) = base.F64_lt(e, float64(0))
	if uint64(at) < 4294967296 {
		goto J
	}
	R = 2
K:
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = R
	S = Q
	goto I
J:
	R = 1
	goto K
C:
	au = -2243003720663040
	goto D
L:
	Fn1758(m, 42, 67216)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	V = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+1328)) = uint8(V)
	*(*int64)(unsafe.Add(a, uint32(c)+1320)) = 4607182418800017408
	cx = *(*float64)(unsafe.Add(a, uint32(l6)))
	b2 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	W = b + 704
	X = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(X<<1)+uint32(_consts[3]))))
	B = X * 12
	s = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[4])))
	bg = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[5])))
	if uint32(bg) <= uint32(s) {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[4]))) = s + Y
	bh = *(*int32)(unsafe.Add(a, _consts[6]))
	bi = 7
	*(*uint8)(unsafe.Add(a, uint32(bh+int32(uint32(s)>>4)))) = uint8(bi)
	t = s
N:
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(W))) = base.F64_convert_i32_u(t)
	bk = 0
	bl = *(*int32)(unsafe.Add(a, _consts[0]))
	u = bl + t
	*(*uint16)(unsafe.Add(a, uint32(u)+2)) = uint16(V)
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(bk)
	*(*int64)(unsafe.Add(a, uint32(u)+4)) = 65536
	Z = t + 16
	aa = 2147483647
	if uint32(Z) < uint32(aa) {
		goto O
	}
	ab = aa
P:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = ab
	cy = *(*float64)(unsafe.Add(a, uint32(b)+704))
	j = o + base.I32_trunc_sat_f64_u(cy)
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(b2)
	bm = 7
	*(*uint8)(unsafe.Add(a, uint32(j)+17)) = uint8(bm)
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = 0
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = cx
	bn = 2
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(bn)
	ac = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[47])))
	if ac != 0 {
		goto Q
	}
	bo = 0
	bp = m.G0
	g = bp - 32
	m.G0 = g
	bq = *(*int32)(unsafe.Add(a, _consts[0]))
	n = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[48])))
	C = Fn1828(m, n, n)
	a = m.M
	ad = n << 3
	if ad == bo {
		goto R
	}
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	br = *(*int32)(unsafe.Add(a, uint32(D+C)+4))
	base.MemoryCopy(m, D+br, D+92928, ad)
R:
	if n < 1 {
		goto S
	}
	bs = 0
	bt = *(*int32)(unsafe.Add(a, _consts[0]))
	E = 92928
	F = bs
	G = bt
T:
	az = *(*int64)(unsafe.Add(a, uint32(G+E)))
	if az&-8796093022208 != -1618481116086272 {
		ae = G
		goto U
	}
	bu = Fn1837(m, base.I32_wrap_i64(az))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = base.F64_convert_i32_u(bu)
	aA = 72
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = aA
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = aA
	b3 = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(g))) = b3
	Fn1834(m, C, F, g)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, _consts[0]))
	ae = bv
U:
	af = F + 1
	if n != af {
		E = E + 8
		F = af
		G = ae
		goto T
	}
S:
	m.G0 = g + 32
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(C)
	aB = 72
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aB
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = b6
	Fn721(m, b+2800, b+384, 1056792, b+368)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
V:
	ag = 7
	J = *(*float64)(unsafe.Add(a, uint32(c)+1336))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1344)))
	if ah == ag {
		goto W
	}
	v = ah
	y = J
e:
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = y
	aF = base.I64_extend_i32_u(v) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aF
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aF
	ca = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cb
	Fn1157(m, l6, b+304, b+288)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if bE != 0 {
		goto k
	}
	cA = *(*float64)(unsafe.Add(a, uint32(l6)))
	if base.I32_trunc_sat_f64_u(cA) != 0 {
		goto k
	}
	aG = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1344)))
	cB = *(*float64)(unsafe.Add(a, uint32(c)+1336))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aG
	cc = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	ce = *(*int64)(unsafe.Add(a, uint32(l5)))
	cf = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cd
	Fn1164(m, b+2800, b+192, b+176, b+160)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto b
E:
	U = base.I32_wrap_i64(ay)
	if U&-129 != 67 {
		goto X
	}
	if r&127 == 67 {
		goto Y
	}
X:
	if U != r {
		goto b
	}
	if base.I32_trunc_sat_f64_u(aI) == base.I32_trunc_sat_f64_u(I) {
		goto d
	}
	goto b
Y:
	bY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = b1
	bf = Fn1850(m, b+416, b+400)
	a = m.M
	if bf == 0 {
		goto b
	}
	goto d
M:
	bj = Fn1760(m, Y, 7)
	a = m.M
	t = bj
	goto N
O:
	ab = Z
	goto P
Q:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(ac)
	goto V
W:
	if base.I32_trunc_sat_f64_u(J) != 0 {
		v = ag
		y = J
		goto e
	}
	aC = 6
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aC
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = k
	aD = 7
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = k
	aE = 4678102018303197184
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = k
	Fn474(m, b+688, b+352, b+336, b+320)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+688))
	*(*float64)(unsafe.Add(a, uint32(c)+1336)) = aJ
	H = *(*int32)(unsafe.Add(a, uint32(b)+696))
	*(*uint8)(unsafe.Add(a, uint32(c)+1344)) = uint8(H)
	if uint32(H) < 3 {
		v = H
		y = aJ
		goto e
	}
	by = 0
	ai = *(*int32)(unsafe.Add(a, _consts[49]))
	if ai == by {
		goto l
	}
	if uint32(l1) < uint32(ai) {
		goto Z
	}
	bz = *(*int32)(unsafe.Add(a, _consts[50]))
	aj = int32(uint32(l1) >> 5)
	ak = bz + aj&134217472 + aj&224
	b7 = *(*int64)(unsafe.Add(a, uint32(ak)))
	b8 = *(*int64)(unsafe.Add(a, uint32(ak)+16))
	if b7&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(b8^-1) == 0 {
		goto l
	}
Z:
	bA = *(*int32)(unsafe.Add(a, _consts[51]))
	bB = 1
	*(*uint8)(unsafe.Add(a, uint32(bA+int32(uint32(l1)>>9)))) = uint8(bB)
l:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1344)))
	cz = *(*float64)(unsafe.Add(a, uint32(c)+1336))
	v = bC
	y = cz
	goto e
k:
	ch = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(l5))) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ck
	Fn1867(m, b+2800, b+272, 4208, 1149456)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(b)+2808))
	if bH != 7 {
		goto f
	}
	cC = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	if base.I32_trunc_sat_f64_u(cC) == 0 {
		goto aa
	}
f:
	cl = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cm
	Fn1867(m, b+672, b+256, 4208, 1149528)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(l5))) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cq
	Fn1867(m, b+2800, b+240, 4208, 1149456)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	cD = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	bK = *(*int32)(unsafe.Add(a, uint32(b)+2808))
	if bK != 7 {
		goto f
	}
	if base.I32_trunc_sat_f64_u(cD) != 0 {
		goto f
	}
aa:
	bL = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if bL == 0 {
		goto L
	}
	cr = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cu
	Fn529(m, b+2800, b+224, 4208, b+208, 1149600, 1)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto b
F:
	aH = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aH
	*(*int64)(unsafe.Add(a, uint32(l0))) = aH
	goto G
}
func Fn254(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aK, b, aL, aM, aN, aO, y, z, A, aP, aQ, aR, B, C, D, aS int32
	var E, aT, q, aU, aV, r, aW, aX, aY, aZ, F, a0, a1, a2, G, H int32
	var I, s, j, a3, a4, a5, g, k, J, a6, K, a7, t, L, N, a8 int32
	var a9, O, P, ba, Q, bb, u, R, S, bc, T, U, bd, V, be, v int32
	var W, X, bf, Y, bg, bh, bi, bj, bk int32
	var c, bl, bm, bn, bo, bp, Z, aa, bq, br, bs, bt, bu, ab, bv, bw int64
	var bx, l, by, bz, bA, ac, bB, bC, ad, bD, bE, ae, af, bF, bG, ag int64
	var bH, bI, ah, bJ, bK, ai, bL, bM, aj, bN, bO, ak, bP, bQ, bR, bS int64
	var bT, bU, bV, bW, bX, bY, bZ, b0, al, b1, b2, am, an, ao, ap, aq int64
	var n, ar, b3, b4, as, at, au, av, aw, o, ax, b5, b6, ay, az, aA int64
	var aB, aC, p, aD, aE, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch int64
	var ci, cj, ck, cl, aF int64
	var h, aG, w, aH, i, aI, x, aJ, cm, cn, co, d, e, f float64
	aK = m.G0
	b = aK - 2928
	m.G0 = b
	if 33030144 <= uint32(b+880) {
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aL-(b+880)) < 131073 {
		goto h
	}
	Fn390(m, b+880)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
h:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = c
	bl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bm
	Fn1867(m, b+864, b+528, 82800, 1172352)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+872))
	if bn == 1 {
		y = b + 864
		goto p
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bp
	Fn489(m, b+672, b+512)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	y = b + 672
p:
	h = *(*float64)(unsafe.Add(a, uint32(y)))
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto q
	}
	A = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
r:
	if A&32 != 0 {
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aP == 0 {
		goto s
	}
	Z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = Z
	aa = 4680426385884315648
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aa
	bq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = Z
	Fn807(m, b+848, b+496, b+480, 2012170045)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+856))
	if bs == 1 {
		B = b + 848
		goto t
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bu
	Fn489(m, b+624, b+464)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	B = b + 624
t:
	i = *(*float64)(unsafe.Add(a, uint32(B)))
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto u
	}
	D = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
v:
	ab = 1
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_s(D | 32)
	bv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ab
	Fn529(m, b+672, b+448, 82800, b+432, 1172424, 1)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = l
	by = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = by
	if l == 0 {
		goto i
	}
	cm = *(*float64)(unsafe.Add(a, uint32(b)+848))
	E = base.I32_trunc_sat_f64_u(cm)
	if l != 7 {
		goto w
	}
	if E == 0 {
		goto i
	}
w:
	bz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bA
	Fn1867(m, b+832, b+416, 84384, 1172496)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+840))
	if q < 6 {
		goto c
	}
	cn = *(*float64)(unsafe.Add(a, uint32(b)+832))
	if base.B2i32(q == 7)&base.B2i32(base.I32_trunc_sat_f64_u(cn) == 0) != 0 {
		goto c
	}
	if q|128 == 195 {
		goto c
	}
	ac = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ac
	bB = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bC
	ad = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ac
	Fn795(m, b+816, b+400, b+384)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
x:
	ae = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ae
	af = 4680534687779651584
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ae
	bF = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bG
	Fn740(m, b+800, b+368, b+352)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+808))
	if r < 6 {
		goto d
	}
	co = *(*float64)(unsafe.Add(a, uint32(b)+800))
	if base.B2i32(r == 7)&base.B2i32(base.I32_trunc_sat_f64_u(co) == 0) != 0 {
		goto d
	}
	if r|128 == 195 {
		goto d
	}
	ag = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ag
	bH = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bI
	ah = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ag
	Fn795(m, b+784, b+336, b+320)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
y:
	ai = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ai
	bL = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bM
	aj = 4680536337047093248
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ai
	Fn740(m, b+768, b+304, b+288)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bO
	Fn252(m, b+752, l1, b+272)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	ak = 195
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = 4680536886802907136
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = 4680353268361068544
	if base.I32_wrap_i64(l) != 72 {
		goto z
	}
	aZ = 0
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	a0 = *(*int32)(unsafe.Add(a, uint32(F+E)+12))
	if a0 == aZ {
		goto A
	}
	bP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bQ
	Fn1867(m, b+704, b+160, 68168, 1172568)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bU = *(*int64)(unsafe.Add(a, uint32(l2)))
	bV = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bT
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b0
	Fn1696(m, b+672, b+144, b+128, b+112, b+96, b+80)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
b:
	aF = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aF
	*(*int64)(unsafe.Add(a, uint32(l0))) = aF
	m.G0 = b + 2928
	return
a:
	return
q:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		z = 0
		goto B
	}
	aG = float64(4.294967296e+09)
	w = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), aG)), h)
	if base.F64_lt(w, float64(0)) != 0 {
		goto C
	}
	aH = w
D:
	z = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aH))
B:
	A = z
	goto r
C:
	aH = base.F64_add(w, aG)
	goto D
i:
	Fn1758(m, 42, 68032)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn1758(m, 42, 67216)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		C = 0
		goto E
	}
	aI = float64(4.294967296e+09)
	x = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), aI)), i)
	if base.F64_lt(x, float64(0)) != 0 {
		goto F
	}
	aJ = x
G:
	C = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aJ))
E:
	D = C
	goto v
F:
	aJ = base.F64_add(x, aI)
	goto G
c:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bE
	goto x
d:
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bK
	goto y
z:
	ca = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cb
	Fn1867(m, b+688, b+256, 68168, 1276248)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cf = *(*int64)(unsafe.Add(a, uint32(l2)))
	cg = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ce
	ck = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cl
	Fn1696(m, b+672, b+240, b+224, b+208, b+192, b+176)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto b
A:
	G = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	H = 72
	I = int32(*(*uint16)(unsafe.Add(a, uint32(G<<1)+uint32(_consts[3]))))
	s = G * 12
	j = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[4])))
	a3 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[5])))
	if uint32(a3) <= uint32(j) {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[4]))) = j + I
	a4 = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(a4+int32(uint32(j)>>4)))) = uint8(H)
	g = j
I:
	k = F + g
	al = 3
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = g + 16
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b2
	J = b + 64
	d = *(*float64)(unsafe.Add(a, uint32(J)))
	am = *(*int64)(unsafe.Add(a, uint32(J)+8))
	an = am + -1
	if uint64(al) < uint64(an) {
		goto e
	}
	switch base.I32_wrap_i64(an) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto J
	}
	ao = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(ao) {
		goto K
	}
	ap = ao
L:
	n = ap
j:
	a8 = 0
	a9 = *(*int32)(unsafe.Add(a, _consts[0]))
	O = a9 + g
	*(*int32)(unsafe.Add(a, uint32(O))) = 1
	if n == 0 {
		goto M
	}
	ar = n
N:
	*(*int64)(unsafe.Add(a, uint32(O+a8)+16)) = ar
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b4
	P = b + 48
	e = *(*float64)(unsafe.Add(a, uint32(P)))
	as = *(*int64)(unsafe.Add(a, uint32(P)+8))
	at = as + -1
	if 3 < uint64(at) {
		goto f
	}
	switch base.I32_wrap_i64(at) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto O
	}
	au = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(au) {
		goto P
	}
	av = au
Q:
	o = av
k:
	bc = *(*int32)(unsafe.Add(a, _consts[0]))
	T = bc + g
	*(*int32)(unsafe.Add(a, uint32(T))) = 2
	if o == 0 {
		goto R
	}
	ax = o
S:
	*(*int64)(unsafe.Add(a, uint32(T+8)+16)) = ax
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b6
	U = b + 32
	f = *(*float64)(unsafe.Add(a, uint32(U)))
	ay = *(*int64)(unsafe.Add(a, uint32(U)+8))
	az = ay + -1
	if 3 < uint64(az) {
		goto g
	}
	switch base.I32_wrap_i64(az) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto T
	}
	aA = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(aA) {
		goto U
	}
	aB = aA
V:
	p = aB
l:
	bf = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = bf + g
	*(*int32)(unsafe.Add(a, uint32(Y))) = 3
	if p == 0 {
		goto W
	}
	aD = p
X:
	*(*int64)(unsafe.Add(a, uint32(Y+16)+16)) = aD
	*(*int32)(unsafe.Add(a, uint32(k))) = 3
	aE = 72
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aE
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(g)
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b))) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b7
	Fn804(m, b+672, b+16, b)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto b
H:
	a5 = Fn1760(m, I, H)
	a = m.M
	g = a5
	goto I
e:
	n = am<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto j
J:
	if base.F64_ge(d, float64(0)) == 0 {
		goto Y
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto e
	}
Y:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto m
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto m
	}
	N = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
Z:
	n = base.I64_extend_i32_u(N) | -2212217395085312
	goto j
K:
	ap = 9221120237041090560
	goto L
m:
	a6 = 0
	K = Fn1738(m, a6, 4)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, _consts[0]))
	t = K + a7
	aq = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(t))) = base.F64_lt(d, float64(0))
	if uint64(aq) < 4294967296 {
		goto aa
	}
	L = 2
ab:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = L
	N = K
	goto Z
aa:
	L = 1
	goto ab
M:
	ar = -2243003720663040
	goto N
f:
	o = as<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto k
O:
	if base.F64_ge(e, float64(0)) == 0 {
		goto ac
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto f
	}
ac:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto n
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto n
	}
	S = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
ad:
	o = base.I64_extend_i32_u(S) | -2212217395085312
	goto k
P:
	av = 9221120237041090560
	goto Q
n:
	ba = 0
	Q = Fn1738(m, ba, 4)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, _consts[0]))
	u = Q + bb
	aw = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(u))) = base.F64_lt(e, float64(0))
	if uint64(aw) < 4294967296 {
		goto ae
	}
	R = 2
af:
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = R
	S = Q
	goto ad
ae:
	R = 1
	goto af
R:
	ax = -2243003720663040
	goto S
g:
	p = ay<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto l
T:
	if base.F64_ge(f, float64(0)) == 0 {
		goto ag
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto g
	}
ag:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto o
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto o
	}
	X = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
ah:
	p = base.I64_extend_i32_u(X) | -2212217395085312
	goto l
U:
	aB = 9221120237041090560
	goto V
o:
	bd = 0
	V = Fn1738(m, bd, 4)
	a = m.M
	be = *(*int32)(unsafe.Add(a, _consts[0]))
	v = V + be
	aC = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(v))) = base.F64_lt(f, float64(0))
	if uint64(aC) < 4294967296 {
		goto ai
	}
	W = 2
aj:
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = W
	X = V
	goto ah
ai:
	W = 1
	goto aj
W:
	aD = -2243003720663040
	goto X
}
func Fn411(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var ah, b, ai, aj, i, ak, j, al, am, an, c, t, u, ao, ap, aq int32
	var ar, as, at, au, av, aw, ax, v, ay, az, w, x, aA, aB, aC, y int32
	var z, aD, aE, aF, aG, k, aH, aI, aJ, d, aK, l, aL, aM, aN, e int32
	var aO, aP int32
	var f, aQ, aR, aS, aT, A, aU, aV, n, B, C, aW, aX, aY, aZ, g int64
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf int64
	var bg, bh, D, E, bi, bj, bk, bl, bm, bn, bo, bp, F, bq, G, H int64
	var br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG int64
	var I, bH, bI, o, J, K, bJ, bK, L, bL, bM, p, h, N, O, bN int64
	var bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY int64
	var P, Q, R, S, q, T, U, bZ, V, W, b0, X, Y, Z, aa, ab float64
	var ac, r, ad, ae, af, ag, s float64
	_, _ = aq, ar
	ah = m.G0
	b = ah - 4800
	m.G0 = b
	if 33030144 <= uint32(b+688) {
		goto k
	}
	ai = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ai-(b+688)) < 131073 {
		goto k
	}
	Fn390(m, b+688)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
k:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = f
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i == 5 {
		goto f
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aT
	Fn404(m, b+2752, b+576, b+560)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	if 1 < uint64(A+-1) {
		goto r
	}
	P = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	Q = float64(0)
	if base.F64_gt(P, Q)|base.F64_lt(P, Q) == 1 {
		goto f
	}
l:
	V = *(*float64)(unsafe.Add(a, uint32(l5)))
	D = *(*int64)(unsafe.Add(a, _consts[52]))
	W = *(*float64)(unsafe.Add(a, _consts[53]))
	E = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if E != 1 {
		goto s
	}
	if D != 1 {
		goto c
	}
	if base.F64_ne(V, W) != 0 {
		goto c
	}
m:
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = 0
t:
	F = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = F
	bq = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bq
	if base.I32_wrap_i64(F) != 0 {
		goto u
	}
	b0 = *(*float64)(unsafe.Add(a, uint32(b)+656))
	if base.I32_trunc_sat_f64_u(b0) == 0 {
		goto g
	}
u:
	X = *(*float64)(unsafe.Add(a, uint32(l5)))
	G = *(*int64)(unsafe.Add(a, _consts[52]))
	Y = *(*float64)(unsafe.Add(a, _consts[53]))
	H = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if H != 1 {
		goto v
	}
	if G != 1 {
		goto b
	}
	if base.F64_ne(X, Y) != 0 {
		goto b
	}
n:
	if i != 1 {
		goto w
	}
	bv = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bv
	bw = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = by
	Fn789(m, b+2752, b+400, b+384)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bA
x:
	I = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if 1 < uint64(I+-1) {
		goto y
	}
	Z = *(*float64)(unsafe.Add(a, uint32(b)+672))
	aa = float64(0)
	if base.F64_gt(Z, aa)|base.F64_lt(Z, aa) == 1 {
		goto b
	}
o:
	J = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = J
	K = 4679009115396112384
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = K
	bJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = J
	Fn1161(m, b+624, b+352, b+336)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+632))
	if 1 < uint64(L+-1) {
		goto z
	}
	ad = *(*float64)(unsafe.Add(a, uint32(b)+624))
	ae = float64(0)
	if base.F64_gt(ad, ae)|base.F64_lt(ad, ae) == 1 {
		goto b
	}
g:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = h
	N = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = N
	O = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = O
	bN = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bS
	Fn1696(m, b+2752, b+256, b+240, b+224, b+208, b+192)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	m.G0 = b + 4800
	return
a:
	return
f:
	T = *(*float64)(unsafe.Add(a, uint32(l5)))
	B = *(*int64)(unsafe.Add(a, _consts[52]))
	U = *(*float64)(unsafe.Add(a, _consts[53]))
	C = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if C != 1 {
		goto A
	}
	if B != 1 {
		goto d
	}
	if base.F64_ne(T, U) != 0 {
		goto d
	}
p:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	aq = 8
	a0 = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a0
	ar = 0
	a1 = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a1
	a2 = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a2
	a3 = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a7
	Fn1696(m, b+2752, b+144, b+128, b+112, b+96, b+80)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto e
r:
	if A == 0 {
		goto l
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aV
	j = b + 544
	n = *(*int64)(unsafe.Add(a, uint32(j)+8))
	if n != 1 {
		goto B
	}
	R = *(*float64)(unsafe.Add(a, uint32(j)))
	S = float64(0)
	c = base.F64_gt(R, S) | base.F64_lt(R, S)
h:
	if c == 0 {
		goto l
	}
	goto f
B:
	q = *(*float64)(unsafe.Add(a, uint32(j)))
	if n&-129 == 67 {
		al = 0
		am = *(*int32)(unsafe.Add(a, _consts[0]))
		an = *(*int32)(unsafe.Add(a, uint32(am+base.I32_trunc_sat_f64_u(q))))
		c = base.B2i32(an != al)
		goto h
	}
	if n == 4 {
		c = base.F64_ne(q, float64(0))
		goto h
	}
	c = base.B2i32(base.I32_trunc_sat_f64_u(q) != 0)
	goto h
d:
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bd
	Fn1162(m, b+2752, b+64, b+48, b+32)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if i&-129 != 67 {
		goto e
	}
	if 33030144 <= uint32(b+2752) {
		goto q
	}
	au = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(au-(b+2752)) < 131073 {
		goto q
	}
	Fn390(m, b+2752)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
q:
	be = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bf
	bg = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(b))) = bg
	bh = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bh
	Fn789(m, b+2736, b+16, b)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, _consts[60]))
	bZ = *(*float64)(unsafe.Add(a, uint32(b)+2736))
	v = ax + base.I32_trunc_sat_f64_u(bZ)
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	az = ay | 1
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(az)
	goto e
A:
	t = base.I32_wrap_i64(B)
	u = base.I32_wrap_i64(C)
	if u&-129 != 67 {
		goto C
	}
	if t&-129 == 67 {
		goto D
	}
C:
	if u != t {
		goto d
	}
	if base.I32_trunc_sat_f64_u(T) == base.I32_trunc_sat_f64_u(U) {
		goto p
	}
	goto d
D:
	aW = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aX
	ao = 0
	aY = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aY
	aZ = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aZ
	ap = Fn1850(m, b+176, b+160)
	a = m.M
	if ap == ao {
		goto d
	}
	goto p
c:
	bm = *(*int64)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bm
	bn = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bp
	Fn1157(m, b+672, b+496, b+480)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto t
s:
	w = base.I32_wrap_i64(D)
	x = base.I32_wrap_i64(E)
	if x&-129 != 67 {
		goto E
	}
	if w&-129 == 67 {
		goto F
	}
E:
	if x != w {
		goto c
	}
	if base.I32_trunc_sat_f64_u(V) == base.I32_trunc_sat_f64_u(W) {
		goto m
	}
	goto c
F:
	bi = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bj
	aA = 0
	bk = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bk
	bl = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bl
	aB = Fn1850(m, b+528, b+512)
	a = m.M
	if aB == aA {
		goto c
	}
	goto m
b:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bY
	Fn395(m, b+2752, b+304, b+288, b+272)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto e
v:
	y = base.I32_wrap_i64(G)
	z = base.I32_wrap_i64(H)
	if z&-129 != 67 {
		goto G
	}
	if y&-129 == 67 {
		goto H
	}
G:
	if z != y {
		goto b
	}
	if base.I32_trunc_sat_f64_u(X) == base.I32_trunc_sat_f64_u(Y) {
		goto n
	}
	goto b
H:
	br = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bs
	aD = 0
	bt = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bt
	bu = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bu
	aE = Fn1850(m, b+464, b+448)
	a = m.M
	if aE == aD {
		goto b
	}
	goto n
w:
	bB = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bB
	bC = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bE
	Fn789(m, b+2752, b+432, b+416)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bG
	goto x
y:
	if I == 0 {
		goto o
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bI
	k = b + 368
	o = *(*int64)(unsafe.Add(a, uint32(k)+8))
	if o != 1 {
		goto I
	}
	ab = *(*float64)(unsafe.Add(a, uint32(k)))
	ac = float64(0)
	d = base.F64_gt(ab, ac) | base.F64_lt(ab, ac)
i:
	if d != 0 {
		goto b
	}
	goto o
I:
	r = *(*float64)(unsafe.Add(a, uint32(k)))
	if o&-129 == 67 {
		aH = 0
		aI = *(*int32)(unsafe.Add(a, _consts[0]))
		aJ = *(*int32)(unsafe.Add(a, uint32(aI+base.I32_trunc_sat_f64_u(r))))
		d = base.B2i32(aJ != aH)
		goto i
	}
	if o == 4 {
		d = base.F64_ne(r, float64(0))
		goto i
	}
	d = base.B2i32(base.I32_trunc_sat_f64_u(r) != 0)
	goto i
z:
	if L == 0 {
		goto g
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bM
	l = b + 320
	p = *(*int64)(unsafe.Add(a, uint32(l)+8))
	if p != 1 {
		goto J
	}
	af = *(*float64)(unsafe.Add(a, uint32(l)))
	ag = float64(0)
	e = base.F64_gt(af, ag) | base.F64_lt(af, ag)
j:
	if e != 0 {
		goto b
	}
	goto g
J:
	s = *(*float64)(unsafe.Add(a, uint32(l)))
	if p&-129 == 67 {
		aL = 0
		aM = *(*int32)(unsafe.Add(a, _consts[0]))
		aN = *(*int32)(unsafe.Add(a, uint32(aM+base.I32_trunc_sat_f64_u(s))))
		e = base.B2i32(aN != aL)
		goto j
	}
	if p == 4 {
		e = base.F64_ne(s, float64(0))
		goto j
	}
	e = base.B2i32(base.I32_trunc_sat_f64_u(s) != 0)
	goto j
}
func Fn432(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bE, b, bF, bG, g, k, bH, bI, c, af, x, bJ, bK, bL, ag, ah int32
	var ai, aj, y, bM, z, A, bN, bO, bP, bQ, bR, bS, n, ak, bT, bU int32
	var al, bV, am, B, bW, bX, an, ao, bY, ap, aq, C, bZ, b0, ar, as int32
	var at, D, b1, E, F, b2, b3, b4, b5, b6, b7, o, b8, au, G, b9 int32
	var ca, av, aw, cb, ax, ay, H, cc, cd, az, aA, aB, I, ce, J, K int32
	var cf, cg, ch, ci, cj, ck, p, L, cl, cm, cn, s, co, aC, N, cp int32
	var cq, aD, aE, cr, aF, aG, O, cs, ct, aH, aI, aJ, P, cu, cv, aK int32
	var aL, cw, aM, aN, Q, cx, cy, q, l, cz, f, aO, aP, cA, t, cB int32
	var aQ, R, cC, cD, aR, aS, cE, aT, aU, S, cF, cG, cH, aV, aW, aX int32
	var T, cI, U, V, cJ, cK, cL, cM, cN, cO, r, cP, cQ, aY, cR, cS int32
	var W, cT, aZ, X, cU, cV, a0, a1, cW, a2, a3, Y, cX, cY, cZ, c0 int32
	var a4, h, e, a5, Z, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db int32
	var a6, aa, dc, dd, a7, a8, de, a9, ba, ab, df, dg int32
	var u, bb, dh, di, bc, i, bd, be, dj, dk, dl, dm, dn, bf, do, dp int64
	var bg, dq, dr, bh, bi, ds, dt, ac, bj, bk, du, dv, bl, dw, dx, dy int64
	var dz, dA, dB, dC, bm, dD, dE, bn, dF, dG, bo, dH, ad, bp, dI, dJ int64
	var dK, dL, bq, j, br, bs, bt, dM, dN, bu, dO, dP, dQ, dR, dS, dT int64
	var dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, bv, bw int64
	var d8, d9, ea, eb, ec, ed, bx int64
	var ee, ef, eg, eh, ei, ej, ek, by, bz, bA, bB, ae, v, bC, el, em float64
	var en, eo, ep, eq, bD, er, w, d, es, et, eu float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bT, bX, bZ, ca, cc, cq, cs, cv, cx, cD, cF, cV, cX, dd, df
	bE = m.G0
	b = bE - 2544
	m.G0 = b
	if 33030144 <= uint32(b+464) {
		goto o
	}
	bF = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bF-(b+464)) < 131073 {
		goto o
	}
	Fn390(m, b+464)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
o:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = u
	bb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	g = base.I32_wrap_i64(bb)
	switch g {
	case 0:
		goto w
	case 1:
		goto x
	case 2:
		goto y
	case 3, 4, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66:
		goto z
	case 5:
		goto A
	case 6:
		goto B
	case 33:
		goto C
	case 67:
		goto p
	default:
	}
	if g == 195 {
		goto p
	}
z:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 4665148671816368128
c:
	dm = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dn
	ah = b + 352
	ai = 240
	aj = 6
	bf = *(*int64)(unsafe.Add(a, uint32(ah)+8))
	if bf&-129 == 67 {
		goto D
	}
	n = 0
d:
	if n == 0 {
		goto E
	}
	if g == 195 {
		goto F
	}
	ak = 5
G:
	bT = 0
	bU = *(*int32)(unsafe.Add(a, _consts[0]))
	eh = *(*float64)(unsafe.Add(a, uint32(l1)))
	al = bU + base.I32_trunc_sat_f64_u(eh)
	bV = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, _consts[63]))
	B = *(*int32)(unsafe.Add(a, _consts[64]))
	bW = *(*int32)(unsafe.Add(a, _consts[65]))
	if B != bW {
		ap = am
		aq = B
		goto H
	}
	bX = 0
	an = B<<1 + 64
	*(*int32)(unsafe.Add(a, _consts[65])) = an
	ao = Fn386(m, am, an<<4)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[63])) = ao
	bY = *(*int32)(unsafe.Add(a, _consts[64]))
	ap = ao
	aq = bY
H:
	C = ap + aq<<4
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = bV
	*(*int32)(unsafe.Add(a, uint32(C))) = ak
	*(*float64)(unsafe.Add(a, uint32(C)+8)) = base.F64_convert_i32_u(al + 4)
	bZ = 0
	b0 = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, _consts[64])) = b0 + 1
b:
	bx = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bx
	*(*int64)(unsafe.Add(a, uint32(l0))) = bx
	m.G0 = b + 2544
	return
a:
	return
p:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 4642648265865560064
	goto c
C:
	dh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = di
	k = b + 448
	bH = 0
	bI = m.G0
	c = bI - 48
	m.G0 = c
	af = *(*int32)(unsafe.Add(a, _consts[0]))
	ee = *(*float64)(unsafe.Add(a, uint32(b+368)))
	x = af + base.I32_trunc_sat_f64_u(ee)
	bJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if bJ == bH {
		goto I
	}
	bK = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if bK != 0 {
		goto J
	}
I:
	bc = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bc
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bc
e:
	be = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = be
	dj = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = dj
	ag = base.I32_wrap_i64(be)
	if ag == 33 {
		goto K
	}
	if ag != 6 {
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(k))) = 4665131079630323712
q:
	m.G0 = c + 48
	goto c
A:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 4679022309535645696
	goto c
B:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 4679020110512390144
	goto c
w:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 4657900691166068736
	goto c
y:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 4679017911489134592
	goto c
x:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 4658340495817179136
	goto c
J:
	bL = *(*int32)(unsafe.Add(a, uint32(x)+4))
	i = *(*int64)(unsafe.Add(a, uint32(af+bL)))
	if i == 0 {
		bd = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = bd
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = bd
		goto e
	}
	if !(18444492273895866367 < uint64(i)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = i
		goto e
	}
	if i&4398046511104 != 0 {
		Fn1739(m, c+32, i)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto e
L:
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(k))) = 4665148671816368128
	goto q
K:
	dk = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = dl
	Fn732(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 195
	ef = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(k))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(ef))
	goto q
E:
	do = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dp
	ar = b + 336
	as = 2784
	at = 6
	bg = *(*int64)(unsafe.Add(a, uint32(ar)+8))
	if bg&-129 == 67 {
		goto M
	}
	o = 0
f:
	if o == 0 {
		goto N
	}
	b8 = 0
	ej = *(*float64)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, _consts[63]))
	G = *(*int32)(unsafe.Add(a, _consts[64]))
	b9 = *(*int32)(unsafe.Add(a, _consts[65]))
	if G != b9 {
		ax = au
		ay = G
		goto O
	}
	ca = 0
	av = G<<1 + 64
	*(*int32)(unsafe.Add(a, _consts[65])) = av
	aw = Fn386(m, au, av<<4)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[63])) = aw
	cb = *(*int32)(unsafe.Add(a, _consts[64]))
	ax = aw
	ay = cb
O:
	H = ax + ay<<4
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = b8
	*(*int32)(unsafe.Add(a, uint32(H))) = 3
	*(*float64)(unsafe.Add(a, uint32(H)+8)) = ej
	cc = 0
	cd = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, _consts[64])) = cd + 1
	goto b
D:
	eg = *(*float64)(unsafe.Add(a, uint32(ah)))
	y = base.I32_trunc_sat_f64_u(eg)
	if ai == y {
		n = 1
		goto d
	}
	bM = 0
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	A = z + y
	bN = *(*int32)(unsafe.Add(a, uint32(A)))
	if bN != aj {
		goto P
	}
	if bf == 195 {
		goto Q
	}
	bO = Fn1848(m, ai, y, aj)
	a = m.M
	n = bO
	goto d
P:
	n = bM
	goto d
Q:
	bP = *(*int32)(unsafe.Add(a, uint32(A+4)))
	bQ = *(*int32)(unsafe.Add(a, uint32(z+244)))
	bR = *(*int32)(unsafe.Add(a, uint32(A+6)))
	bS = *(*int32)(unsafe.Add(a, uint32(z+246)))
	n = base.B2i32(bP == bQ) & base.B2i32(bR == bS)
	goto d
F:
	ak = 4
	goto G
N:
	dq = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dr
	az = b + 320
	aA = 63920
	aB = 7
	bh = *(*int64)(unsafe.Add(a, uint32(az)+8))
	if bh&-129 == 67 {
		goto R
	}
	p = 0
g:
	if p == 0 {
		goto S
	}
	bi = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(bi+-1) {
		goto T
	}
	by = *(*float64)(unsafe.Add(a, uint32(l1)))
	bz = float64(0)
	if base.F64_gt(by, bz)|base.F64_lt(by, bz) != 1 {
		goto j
	}
	v = float64(1)
r:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = v
	co = 0
	aC = *(*int32)(unsafe.Add(a, _consts[63]))
	N = *(*int32)(unsafe.Add(a, _consts[64]))
	cp = *(*int32)(unsafe.Add(a, _consts[65]))
	if N != cp {
		aF = aC
		aG = N
		goto U
	}
	cq = 0
	aD = N<<1 + 64
	*(*int32)(unsafe.Add(a, _consts[65])) = aD
	aE = Fn386(m, aC, aD<<4)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[63])) = aE
	cr = *(*int32)(unsafe.Add(a, _consts[64]))
	aF = aE
	aG = cr
U:
	O = aF + aG<<4
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = co
	*(*int32)(unsafe.Add(a, uint32(O))) = 2
	*(*float64)(unsafe.Add(a, uint32(O)+8)) = v
	cs = 0
	ct = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, _consts[64])) = ct + 1
	goto b
M:
	ei = *(*float64)(unsafe.Add(a, uint32(ar)))
	D = base.I32_trunc_sat_f64_u(ei)
	if as == D {
		o = 1
		goto f
	}
	b1 = 0
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	F = E + D
	b2 = *(*int32)(unsafe.Add(a, uint32(F)))
	if b2 != at {
		goto V
	}
	if bg == 195 {
		goto W
	}
	b3 = Fn1848(m, as, D, at)
	a = m.M
	o = b3
	goto f
V:
	o = b1
	goto f
W:
	b4 = *(*int32)(unsafe.Add(a, uint32(F+4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(E+2788)))
	b6 = *(*int32)(unsafe.Add(a, uint32(F+6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(E+2790)))
	o = base.B2i32(b4 == b5) & base.B2i32(b6 == b7)
	goto f
S:
	bC = *(*float64)(unsafe.Add(a, uint32(l1)))
	aH = base.I32_trunc_sat_f64_u(bC)
	if bb&4294967295 != 0 {
		goto s
	}
	if aH != 0 {
		goto s
	}
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[63]))
	P = *(*int32)(unsafe.Add(a, _consts[64]))
	cu = *(*int32)(unsafe.Add(a, _consts[65]))
	if P != cu {
		aM = aJ
		aN = P
		goto X
	}
	cv = 0
	aK = P<<1 + 64
	*(*int32)(unsafe.Add(a, _consts[65])) = aK
	aL = Fn386(m, aJ, aK<<4)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[63])) = aL
	cw = *(*int32)(unsafe.Add(a, _consts[64]))
	aM = aL
	aN = cw
X:
	Q = aM + aN<<4
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(Q))) = aI
	*(*float64)(unsafe.Add(a, uint32(Q)+8)) = float64(0)
	cx = 0
	cy = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, _consts[64])) = cy + 1
	goto b
R:
	ek = *(*float64)(unsafe.Add(a, uint32(az)))
	I = base.I32_trunc_sat_f64_u(ek)
	if aA == I {
		p = 1
		goto g
	}
	ce = 0
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	K = J + I
	cf = *(*int32)(unsafe.Add(a, uint32(K)))
	if cf != aB {
		goto Y
	}
	if bh == 195 {
		goto Z
	}
	cg = Fn1848(m, aA, I, aB)
	a = m.M
	p = cg
	goto g
Y:
	p = ce
	goto g
Z:
	ch = *(*int32)(unsafe.Add(a, uint32(K+4)))
	ci = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[66])))
	cj = *(*int32)(unsafe.Add(a, uint32(K+7)))
	ck = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[67])))
	p = base.B2i32(ch == ci) & base.B2i32(cj == ck)
	goto g
j:
	v = float64(0)
	goto r
T:
	if bi == 0 {
		goto j
	}
	ds = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dt
	L = b + 304
	ac = *(*int64)(unsafe.Add(a, uint32(L)+8))
	if ac != 1 {
		goto aa
	}
	bA = *(*float64)(unsafe.Add(a, uint32(L)))
	bB = float64(0)
	s = base.F64_gt(bA, bB) | base.F64_lt(bA, bB)
k:
	if s == 0 {
		goto j
	}
	v = float64(1)
	goto r
aa:
	ae = *(*float64)(unsafe.Add(a, uint32(L)))
	if ac&-129 == 67 {
		cl = 0
		cm = *(*int32)(unsafe.Add(a, _consts[0]))
		cn = *(*int32)(unsafe.Add(a, uint32(cm+base.I32_trunc_sat_f64_u(ae))))
		s = base.B2i32(cn != cl)
		goto k
	}
	if ac == 4 {
		s = base.F64_ne(ae, float64(0))
		goto k
	}
	s = base.B2i32(base.I32_trunc_sat_f64_u(ae) != 0)
	goto k
s:
	bj = 7
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bj
	bk = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bk
	du = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bj
	q = b + 288
	l = b + 272
	cz = m.G0
	f = cz - 32
	m.G0 = f
	bl = *(*int64)(unsafe.Add(a, uint32(q)+8))
	if bl != 1 {
		goto ab
	}
	dw = *(*int64)(unsafe.Add(a, uint32(l)+8))
	el = *(*float64)(unsafe.Add(a, uint32(q)))
	em = *(*float64)(unsafe.Add(a, uint32(l)))
	t = base.B2i32(dw == 1) & base.F64_eq(el, em)
l:
	m.G0 = f + 32
	if t == 0 {
		goto ac
	}
	cB = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[63]))
	R = *(*int32)(unsafe.Add(a, _consts[64]))
	cC = *(*int32)(unsafe.Add(a, _consts[65]))
	if R != cC {
		aT = aQ
		aU = R
		goto ad
	}
	cD = 0
	aR = R<<1 + 64
	*(*int32)(unsafe.Add(a, _consts[65])) = aR
	aS = Fn386(m, aQ, aR<<4)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[63])) = aS
	cE = *(*int32)(unsafe.Add(a, _consts[64]))
	aT = aS
	aU = cE
ad:
	S = aT + aU<<4
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = cB
	*(*int32)(unsafe.Add(a, uint32(S))) = 1
	*(*float64)(unsafe.Add(a, uint32(S)+8)) = float64(0)
	cF = 0
	cG = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, _consts[64])) = cG + 1
	goto b
ac:
	dB = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dC
	cH = *(*int32)(unsafe.Add(a, _consts[68]))
	aV = b + 256
	aW = 7664
	aX = 6
	bm = *(*int64)(unsafe.Add(a, uint32(aV)+8))
	if bm&-129 == 67 {
		goto ae
	}
	r = 0
h:
	if r == 0 {
		goto m
	}
	if cH == g {
		goto m
	}
	dD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dE
	Fn737(m, b+2528, b+240)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	eq = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	if base.F64_eq(eq, float64(0)) != 0 {
		goto af
	}
	if g != 72 {
		goto ag
	}
	bn = 1
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bn
	cQ = *(*int32)(unsafe.Add(a, _consts[0]))
	aY = base.I32_trunc_sat_f64_u(bC)
	cR = *(*int32)(unsafe.Add(a, uint32(cQ+aY)))
	bD = base.F64_convert_i32_u(cR)
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = bD
	ad = bn
	W = aY
	w = bD
ah:
	cT = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[63]))
	X = *(*int32)(unsafe.Add(a, _consts[64]))
	cU = *(*int32)(unsafe.Add(a, _consts[65]))
	if X != cU {
		a2 = aZ
		a3 = X
		goto ai
	}
	cV = 0
	a0 = X<<1 + 64
	*(*int32)(unsafe.Add(a, _consts[65])) = a0
	a1 = Fn386(m, aZ, a0<<4)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[63])) = a1
	cW = *(*int32)(unsafe.Add(a, _consts[64]))
	a2 = a1
	a3 = cW
ai:
	Y = a2 + a3<<4
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = cT
	*(*int32)(unsafe.Add(a, uint32(Y))) = 12
	*(*float64)(unsafe.Add(a, uint32(Y)+8)) = w
	cX = 0
	cY = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, _consts[64])) = cY + 1
	d = float64(0)
aj:
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = w
	bp = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = ad
	if ad != bp {
		goto ak
	}
	if base.F64_lt(d, w) != 0 {
		goto t
	}
	goto b
ab:
	aO = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aP = base.I32_wrap_i64(bl)
	if aP&-129 != 67 {
		goto al
	}
	if aO&-129 == 67 {
		dx = *(*int64)(unsafe.Add(a, uint32(q)+8))
		*(*int64)(unsafe.Add(a, uint32(f)+24)) = dx
		dy = *(*int64)(unsafe.Add(a, uint32(q)))
		*(*int64)(unsafe.Add(a, uint32(f)+16)) = dy
		dz = *(*int64)(unsafe.Add(a, uint32(l)))
		*(*int64)(unsafe.Add(a, uint32(f))) = dz
		dA = *(*int64)(unsafe.Add(a, uint32(l)+8))
		*(*int64)(unsafe.Add(a, uint32(f)+8)) = dA
		cA = Fn1850(m, f+16, f)
		a = m.M
		t = cA
		goto l
	}
al:
	if aP != aO {
		t = 0
		goto l
	}
	en = *(*float64)(unsafe.Add(a, uint32(q)))
	eo = *(*float64)(unsafe.Add(a, uint32(l)))
	t = base.B2i32(base.I32_trunc_sat_f64_u(en) == base.I32_trunc_sat_f64_u(eo))
	goto l
m:
	ec = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ed
	Fn1888(m, b)
	a = m.M
	goto b
ae:
	ep = *(*float64)(unsafe.Add(a, uint32(aV)))
	T = base.I32_trunc_sat_f64_u(ep)
	if aW == T {
		r = 1
		goto h
	}
	cI = 0
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	V = U + T
	cJ = *(*int32)(unsafe.Add(a, uint32(V)))
	if cJ != aX {
		goto am
	}
	if bm == 195 {
		goto an
	}
	cK = Fn1848(m, aW, T, aX)
	a = m.M
	r = cK
	goto h
am:
	r = cI
	goto h
an:
	cL = *(*int32)(unsafe.Add(a, uint32(V+4)))
	cM = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[11])))
	cN = *(*int32)(unsafe.Add(a, uint32(V+6)))
	cO = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[12])))
	r = base.B2i32(cL == cM) & base.B2i32(cN == cO)
	goto h
af:
	d6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d7
	bv = 4681892034884141056
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bv
	bw = 6
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bw
	d8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bw
	Fn527(m, b+2528, b+224, b+208)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	et = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	if base.F64_eq(et, float64(0)) != 0 {
		goto m
	}
	ea = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eb
	Fn1867(m, b+432, b+192, 64632, 1051096)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	db = 0
	eu = *(*float64)(unsafe.Add(a, uint32(b)+432))
	a6 = *(*int32)(unsafe.Add(a, _consts[63]))
	aa = *(*int32)(unsafe.Add(a, _consts[64]))
	dc = *(*int32)(unsafe.Add(a, _consts[65]))
	if aa != dc {
		a9 = a6
		ba = aa
		goto ao
	}
	dd = 0
	a7 = aa<<1 + 64
	*(*int32)(unsafe.Add(a, _consts[65])) = a7
	a8 = Fn386(m, a6, a7<<4)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[63])) = a8
	de = *(*int32)(unsafe.Add(a, _consts[64]))
	a9 = a8
	ba = de
ao:
	ab = a9 + ba<<4
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = db
	*(*int32)(unsafe.Add(a, uint32(ab))) = 16
	*(*float64)(unsafe.Add(a, uint32(ab)+8)) = eu
	df = 0
	dg = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, _consts[64])) = dg + 1
	goto b
ag:
	dF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dG
	Fn1167(m, b+2528, b+176)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bo
	dH = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dH
	er = *(*float64)(unsafe.Add(a, uint32(b)+448))
	ad = bo
	W = aH
	w = er
	goto ah
t:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = d
	if g != 72 {
		goto ap
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto u
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto u
	}
	h = base.I32_trunc_sat_f64_u(d)
aq:
	if 2147483646 < uint32(h) {
		goto v
	}
	if base.F64_ne(d, base.F64_convert_i32_u(h)) != 0 {
		goto v
	}
	e = b + 2528
	a5 = *(*int32)(unsafe.Add(a, _consts[0]))
	Z = a5 + W
	c1 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(c1) <= uint32(h) {
		goto ar
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if uint32(h) < uint32(c2) {
		goto as
	}
ar:
	bq = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bq
	*(*int64)(unsafe.Add(a, uint32(e))) = bq
i:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	if base.I32_wrap_i64(bs) != 0 {
		bu = bs
		goto at
	}
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(W)
	bt = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bt
	dM = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dM
	Fn1040(m, b+2528, b+32, h)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	dN = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	bu = dN
at:
	es = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bu
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = es
n:
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d5
	Fn432(m, b+2528, b+16)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	d = base.F64_add(d, float64(1))
	goto aj
ak:
	dI = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dL
	cZ = Fn1862(m, b+160, b+144)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	if cZ != -1 {
		goto b
	}
	goto t
ap:
	if g&-129 != 67 {
		goto au
	}
	dS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dV
	Fn584(m, b+2528, b+96, b+80)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	dW = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dX
	goto n
u:
	if base.F64_gt(d, float64(0)) != 0 {
		goto av
	}
	a4 = 0
aw:
	h = a4
	goto aq
av:
	a4 = -1
	goto aw
v:
	dO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dR
	Fn1160(m, b+432, b+64, b+48)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	goto n
as:
	c3 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	j = *(*int64)(unsafe.Add(a, uint32(a5+c3+h<<3)))
	if j == 0 {
		br = 0
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = br
		*(*int64)(unsafe.Add(a, uint32(e))) = br
		goto i
	}
	if !(18444492273895866367 < uint64(j)) {
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(e))) = j
		goto i
	}
	if j&4398046511104 != 0 {
		Fn1739(m, e, j)
		a = m.M
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto i
au:
	dY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d1
	Fn1160(m, b+2528, b+128, b+112)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d3
	goto n
}
func Fn447(m *base.Module) {
	a := m.M
	var bc, b, X, Y, B, o, bd, be, bf, bg, p, bh, Z, bi, aa, bj int32
	var ab, bk, ac, ad, C, q, bl, bm, bn, bo, r, bp, bq, s, ae, af int32
	var ag, ah, br, ai, aj, D, t, bs, bt, bu, bv, u, bw, bx, v, ak int32
	var al, am, by, E, F, bz, bA, e, bB, l, G, an, H, bC, bD, bE int32
	var I, J, K, bF, bG, ao, ap, bH, bI, bJ, aq, ar, L, w, bK, bL int32
	var bM, bN, i, bO, as, x, at, bP, bQ, N, d, au, O, bR, bS, bT int32
	var bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9 int32
	var ca, av, cb, aw, ax, P, y, cc, cd, ce, cf, z, cg, ch, A, ay int32
	var az, aA, k, ci, cj, aB, ck, cl, f, cm, n, Q, aC, R, cn, co int32
	var cp, S, T, U, cq, cr, aD, aE, cs, ct int32
	var cu, cv, cw, aF, aG, cx, aH, cy, cz, cA, aI, aJ, aK, aL, cB, cC int64
	var aM, cD, aN, j, aO, aP, cE, aQ, cF, cG, cH, aR, aS, aT, aU, aV int64
	var aW, aX, cI, c, V, cJ, cK, cL, cM, cN, cO, cP, cQ, g, aY, aZ int64
	var cR, cS, a0, a1, a2, a3, a4, a5, cT, cU, cV, cW, cX, cY, W, a6 int64
	var a7, cZ, a8, c0, c1, c2, c3, c4, h, a9, ba, c5, c6 int64
	var c7, c8, bb, c9, da, db float64
	_, _, _, _, _, _ = bX, bY, b0, b1, b6, b7
	bc = m.G0
	b = bc - 640
	m.G0 = b
	X = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(X<<1)+uint32(_consts[3]))))
	B = X * 12
	o = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[4])))
	bd = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[5])))
	if uint32(bd) <= uint32(o) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[4]))) = o + Y
	be = *(*int32)(unsafe.Add(a, _consts[6]))
	bf = 37
	*(*uint8)(unsafe.Add(a, uint32(be+int32(uint32(o)>>4)))) = uint8(bf)
	p = o
d:
	bh = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(bh+p))) = 0
	Z = 0
	bi = *(*int32)(unsafe.Add(a, _consts[0]))
	aa = bi + p + Z
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(aa)+16)) = uint8(Z)
	bj = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(bj+p)+4)) = 1
	ab = b + 624
	bk = 2
	ac = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(ac<<1)+uint32(_consts[3]))))
	C = ac * 12
	q = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[4])))
	bl = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[5])))
	if uint32(bl) <= uint32(q) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[4]))) = q + ad
	bm = *(*int32)(unsafe.Add(a, _consts[6]))
	bn = 7
	*(*uint8)(unsafe.Add(a, uint32(bm+int32(uint32(q)>>4)))) = uint8(bn)
	r = q
f:
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(ab))) = base.F64_convert_i32_u(r)
	bp = 0
	bq = *(*int32)(unsafe.Add(a, _consts[0]))
	s = bq + r
	*(*uint16)(unsafe.Add(a, uint32(s)+2)) = uint16(bk)
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(bp)
	*(*int64)(unsafe.Add(a, uint32(s)+4)) = 65536
	ae = r + 16
	af = 2147483647
	if uint32(ae) < uint32(af) {
		goto g
	}
	ag = af
h:
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = ag
	cu = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cv
	ah = b + 592
	br = 2
	ai = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(ai<<1)+uint32(_consts[3]))))
	D = ai * 12
	t = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[4])))
	bs = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[5])))
	if uint32(bs) <= uint32(t) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[4]))) = t + aj
	bt = *(*int32)(unsafe.Add(a, _consts[6]))
	bu = 7
	*(*uint8)(unsafe.Add(a, uint32(bt+int32(uint32(t)>>4)))) = uint8(bu)
	u = t
j:
	*(*int64)(unsafe.Add(a, uint32(ah)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(ah))) = base.F64_convert_i32_u(u)
	bw = 0
	bx = *(*int32)(unsafe.Add(a, _consts[0]))
	v = bx + u
	*(*uint16)(unsafe.Add(a, uint32(v)+2)) = uint16(br)
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(bw)
	*(*int64)(unsafe.Add(a, uint32(v)+4)) = 65536
	ak = u + 16
	al = 2147483647
	if uint32(ak) < uint32(al) {
		goto k
	}
	am = al
l:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = am
	by = 0
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	c7 = *(*float64)(unsafe.Add(a, uint32(b)+592))
	F = E + base.I32_trunc_sat_f64_u(c7)
	c8 = *(*float64)(unsafe.Add(a, uint32(b)+608))
	*(*float64)(unsafe.Add(a, uint32(F)+24)) = c8
	cw = *(*int64)(unsafe.Add(a, uint32(b)+616))
	bz = 1
	*(*uint16)(unsafe.Add(a, uint32(F))) = uint16(bz)
	*(*uint8)(unsafe.Add(a, uint32(F)+16)) = uint8(cw)
	bA = m.G0
	e = bA - 32
	m.G0 = e
	bB = *(*int32)(unsafe.Add(a, _consts[0]))
	l = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[70])))
	G = Fn1828(m, l, l)
	a = m.M
	an = l << 3
	if an == by {
		goto m
	}
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	bC = *(*int32)(unsafe.Add(a, uint32(H+G)+4))
	base.MemoryCopy(m, H+bC, H+63440, an)
m:
	if l < 1 {
		goto n
	}
	bD = 0
	bE = *(*int32)(unsafe.Add(a, _consts[0]))
	I = 63440
	J = bD
	K = bE
o:
	aF = *(*int64)(unsafe.Add(a, uint32(K+I)))
	if aF&-8796093022208 != -1618481116086272 {
		ao = K
		goto p
	}
	bF = Fn1837(m, base.I32_wrap_i64(aF))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = base.F64_convert_i32_u(bF)
	aG = 72
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aG
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aG
	cx = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = cx
	Fn1834(m, G, J, e)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, _consts[0]))
	ao = bG
p:
	ap = J + 1
	if l != ap {
		I = I + 8
		J = ap
		K = ao
		goto o
	}
n:
	m.G0 = e + 32
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(G)
	aH = 72
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aH
	cy = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cA
	Fn721(m, b+560, b+336, 1049648, b+320)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, _consts[71])) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, _consts[72])) = aJ
	aK = 4678947542744956928
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aK
	aL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aJ
	Fn807(m, b+560, b+304, b+288, -1057653075)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, _consts[73])) = cB
	bJ = 0
	cC = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, _consts[74])) = cC
	aq = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(aq<<1)+uint32(_consts[3]))))
	L = aq * 12
	w = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[4])))
	bK = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[5])))
	if uint32(bK) <= uint32(w) {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[4]))) = w + ar
	bL = *(*int32)(unsafe.Add(a, _consts[6]))
	bM = 72
	*(*uint8)(unsafe.Add(a, uint32(bL+int32(uint32(w)>>4)))) = uint8(bM)
	i = w
r:
	bO = 0
	as = *(*int32)(unsafe.Add(a, _consts[0]))
	x = as + i
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = bO
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 4
	at = i + 16
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(x))) = bJ
	base.MemoryFill(m, as+at, int32(0), int32(32))
	bP = Fn690(m)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(bP)
	aM = 7
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aM
	cD = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cD
	N = 0
	Fn1834(m, i, N, b+272)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E+i))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 72
	bb = base.F64_convert_i32_u(i)
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = bb
	d = b + 560
	au = *(*int32)(unsafe.Add(a, _consts[0]))
	O = au + i
	bR = *(*int32)(unsafe.Add(a, uint32(O)))
	if uint32(bR) <= uint32(N) {
		goto s
	}
	bS = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if uint32(N) < uint32(bS) {
		goto t
	}
s:
	aN = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aN
	*(*int64)(unsafe.Add(a, uint32(d))) = aN
b:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aP
	cE = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cE
	if base.I32_wrap_i64(aP) != 0 {
		goto u
	}
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = bb
	aQ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aQ
	cF = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cF
	Fn1040(m, b+560, b+256, 0)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cH
u:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, _consts[53])) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, _consts[52])) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aR
	bV = Fn690(m)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	bX = 0
	aT = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, _consts[75])) = aT
	bY = 8
	aU = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, _consts[76])) = aU
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(bV)
	aV = 7
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aV
	aW = 4678953040303095808
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aW
	aX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aU
	cI = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cI
	Fn794(m, b+560, b+240, b+224, b+208)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	b0 = 8
	c = 1
	*(*int64)(unsafe.Add(a, _consts[77])) = c
	b1 = 0
	*(*int64)(unsafe.Add(a, _consts[78])) = 4607182418800017408
	*(*int64)(unsafe.Add(a, _consts[79])) = c
	*(*int64)(unsafe.Add(a, _consts[80])) = 4611686018427387904
	*(*int64)(unsafe.Add(a, _consts[81])) = c
	*(*int64)(unsafe.Add(a, _consts[82])) = 4613937818241073152
	*(*int64)(unsafe.Add(a, _consts[83])) = c
	*(*int64)(unsafe.Add(a, _consts[84])) = 4616189618054758400
	*(*int64)(unsafe.Add(a, _consts[85])) = c
	*(*int64)(unsafe.Add(a, _consts[86])) = 4617315517961601024
	*(*int64)(unsafe.Add(a, _consts[87])) = c
	*(*int64)(unsafe.Add(a, _consts[88])) = 4618441417868443648
	*(*int64)(unsafe.Add(a, _consts[89])) = c
	*(*int64)(unsafe.Add(a, _consts[90])) = 4620693217682128896
	*(*int64)(unsafe.Add(a, _consts[91])) = c
	*(*int64)(unsafe.Add(a, _consts[92])) = 4621256167635550208
	*(*int64)(unsafe.Add(a, _consts[93])) = c
	*(*int64)(unsafe.Add(a, _consts[94])) = 4621819117588971520
	*(*int64)(unsafe.Add(a, _consts[95])) = c
	*(*int64)(unsafe.Add(a, _consts[96])) = 4622382067542392832
	*(*int64)(unsafe.Add(a, _consts[97])) = c
	*(*int64)(unsafe.Add(a, _consts[98])) = 4625196817309499392
	*(*int64)(unsafe.Add(a, _consts[99])) = c
	*(*int64)(unsafe.Add(a, _consts[100])) = 4625759767262920704
	V = 6
	*(*int64)(unsafe.Add(a, _consts[101])) = V
	*(*int64)(unsafe.Add(a, _consts[102])) = 4678883771070545920
	*(*int64)(unsafe.Add(a, _consts[103])) = V
	*(*int64)(unsafe.Add(a, _consts[104])) = 4678881572047290368
	*(*int64)(unsafe.Add(a, _consts[105])) = V
	*(*int64)(unsafe.Add(a, _consts[106])) = 4678882671558918144
	Fn389(m, b+560)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, _consts[61])) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, _consts[62])) = cK
	Fn389(m, b+560)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, _consts[107])) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, _consts[108])) = cM
	Fn389(m, b+560)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, _consts[109])) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, _consts[110])) = cO
	Fn389(m, b+560)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	b6 = 8
	*(*int64)(unsafe.Add(a, _consts[111])) = 1
	b7 = 0
	*(*int64)(unsafe.Add(a, _consts[112])) = 4611686018427387904
	cP = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, _consts[113])) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, _consts[114])) = cQ
	c9 = *(*float64)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, _consts[115])) = base.I32_trunc_sat_f64_u(c9)
	da = *(*float64)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, _consts[116])) = base.I32_trunc_sat_f64_u(da)
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = g
	aY = 4678957438349606912
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aY
	aZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aY
	Fn693(m, b+560, b+192, b+176, b+160)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	cR = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, _consts[55])) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, _consts[54])) = cS
	a0 = 4681891485128327168
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = a0
	a1 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = a1
	a2 = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a2
	a3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a3
	Fn807(m, b+608, b+144, b+128, 132808088)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	a4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a4
	a5 = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a4
	cT = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cW
	Fn498(m, b+560, b+112, b+96, b+80, 0)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[117])) = 7
	*(*int64)(unsafe.Add(a, _consts[118])) = 0
	av = b + 560
	cb = 3
	aw = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(aw<<1)+uint32(_consts[3]))))
	P = aw * 12
	y = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[4])))
	cc = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[5])))
	if uint32(cc) <= uint32(y) {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[4]))) = y + ax
	cd = *(*int32)(unsafe.Add(a, _consts[6]))
	ce = 7
	*(*uint8)(unsafe.Add(a, uint32(cd+int32(uint32(y)>>4)))) = uint8(ce)
	z = y
w:
	*(*int64)(unsafe.Add(a, uint32(av)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(av))) = base.F64_convert_i32_u(z)
	cg = 0
	ch = *(*int32)(unsafe.Add(a, _consts[0]))
	A = ch + z
	*(*uint16)(unsafe.Add(a, uint32(A)+2)) = uint16(cb)
	*(*uint16)(unsafe.Add(a, uint32(A))) = uint16(cg)
	*(*int64)(unsafe.Add(a, uint32(A)+4)) = 65536
	ay = z + 16
	az = 2147483647
	if uint32(ay) < uint32(az) {
		goto x
	}
	aA = az
y:
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = aA
	cX = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cY
	db = *(*float64)(unsafe.Add(a, uint32(b)+624))
	k = E + base.I32_trunc_sat_f64_u(db)
	W = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = W
	ci = 2
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(ci)
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = W
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = W
	cj = 514
	*(*uint16)(unsafe.Add(a, uint32(k)+17)) = uint16(cj)
	aB = 3
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(aB)
	ck = 0
	cl = m.G0
	f = cl - 32
	m.G0 = f
	cm = *(*int32)(unsafe.Add(a, _consts[0]))
	n = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[119])))
	Q = Fn1828(m, n, n)
	a = m.M
	aC = n << (uint(aB) % 32)
	if aC == ck {
		goto z
	}
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	cn = *(*int32)(unsafe.Add(a, uint32(R+Q)+4))
	base.MemoryCopy(m, R+cn, R+63560, aC)
z:
	if n < 1 {
		goto A
	}
	co = 0
	cp = *(*int32)(unsafe.Add(a, _consts[0]))
	S = 63560
	T = co
	U = cp
B:
	a6 = *(*int64)(unsafe.Add(a, uint32(U+S)))
	if a6&-8796093022208 != -1618481116086272 {
		aD = U
		goto C
	}
	cq = Fn1837(m, base.I32_wrap_i64(a6))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = base.F64_convert_i32_u(cq)
	a7 = 72
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = a7
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = a7
	cZ = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f))) = cZ
	Fn1834(m, Q, T, f)
	a = m.M
	cr = *(*int32)(unsafe.Add(a, _consts[0]))
	aD = cr
C:
	aE = T + 1
	if n != aE {
		S = S + 8
		T = aE
		U = aD
		goto B
	}
A:
	m.G0 = f + 32
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(Q)
	a8 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a8
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c2
	Fn721(m, b+560, b+64, 1049648, b+48)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, _consts[120])) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, _consts[121])) = c4
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = h
	a9 = 4678971732000768000
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a9
	ba = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b))) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ba
	Fn693(m, b+560, b+32, b+16, b)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, _consts[122])) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, _consts[123])) = c6
	m.G0 = b + 640
	return
c:
	bg = Fn1760(m, Y, 37)
	a = m.M
	p = bg
	goto d
e:
	bo = Fn1760(m, ad, 7)
	a = m.M
	r = bo
	goto f
g:
	ag = ae
	goto h
i:
	bv = Fn1760(m, aj, 7)
	a = m.M
	u = bv
	goto j
k:
	am = ak
	goto l
a:
	return
q:
	bN = Fn1760(m, ar, 72)
	a = m.M
	i = bN
	goto r
t:
	bT = *(*int32)(unsafe.Add(a, uint32(O)+4))
	j = *(*int64)(unsafe.Add(a, uint32(au+bT+0)))
	if j == 0 {
		aO = 0
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = aO
		*(*int64)(unsafe.Add(a, uint32(d))) = aO
		goto b
	}
	if !(18444492273895866367 < uint64(j)) {
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(d))) = j
		goto b
	}
	if j&4398046511104 != 0 {
		Fn1739(m, d, j)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d))) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto b
v:
	cf = Fn1760(m, ax, 7)
	a = m.M
	z = cf
	goto w
x:
	aA = ay
	goto y
}
func Fn468(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, aU, aV, aW, aX, aY, Q, R, S, T, U, p, V, W, aZ, a0 int64
	var a1, a2, X, Y, a3, a4, Z, aa, a5, a6, a7, a8, ab, a9, ac, ad int64
	var ae, ba, bb, bc, bd, be, bf, af, bg, bh, bi, h, bj, bk, i, ag int64
	var ah, bl, bm, w, bn, ai, j, aj, bo, bp, bq, br, bs, bt, bu, bv int64
	var ak, al, bw, bx, by, bz, am, bA, bB, x, an, ao, bC, bD, bE, bF int64
	var bG, bH, ap, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT int64
	var bU, b, bV, aq, ar, as, y, q, bW, bX, bY, z, bZ, b0, b1, at int32
	var b2, A, au, av, b3, l, B, aw, b4, b5, b6, b7, ax, ay, C, r int32
	var b8, b9, ca, cb, n, cc, az, s, aA, cd, D, ce, cf, aB, d, aC int32
	var cg, ch, E, F, G, aD, k, f, aE, ci, cj, aF, ck, cl, cm, cn int32
	var aG, H, co, cp, cq, t, cr, cs, c, aH, I, ct, cu, cv, cw, cx int32
	var cy, cz, J, cA, cB, cC, u, cD, K, aI, cE, o, aJ, aK, v, L int32
	var cF int32
	var aL, cG, g, cH, cI, cJ, cK, cL, aM, aN, aO, aP, N, cM, aQ, aR float64
	var aS, aT, O, cN, cO, P float64
	_, _, _ = ce, cr, cw
	e = 0
	bU = m.G0
	b = bU - 656
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = e
	bV = 1
	aq = int32(*(*uint8)(unsafe.Add(a, _consts[124])))
	ar = 41
	as = int32(*(*uint16)(unsafe.Add(a, uint32(aq<<(uint(bV)%32))+uint32(_consts[3]))))
	y = aq * 12
	q = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[4])))
	bW = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[5])))
	if uint32(bW) <= uint32(q) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[4]))) = q + as
	bX = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(bX+int32(uint32(q)>>4)))) = uint8(ar)
	z = q
u:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 41
	aL = base.F64_convert_i32_u(z)
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = aL
	bZ = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if bZ != 0 {
		goto o
	}
	cG = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(cG) != 0 {
		goto o
	}
	p = -2251799813685248
e:
	b3 = 0
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(l+z))) = p
	B = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if B&-129 == 67 {
		goto c
	}
	if B < 6 {
		goto c
	}
	cH = *(*float64)(unsafe.Add(a, uint32(l5)))
	aw = 0
	if base.B2i32(B != 7)|base.B2i32(base.I32_trunc_sat_f64_u(cH) != aw) == aw {
		goto c
	}
	V = 4662791318886416384
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = V
	W = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = W
	aZ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = W
	Fn616(m, b+640, b+400, b+384)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	cI = *(*float64)(unsafe.Add(a, uint32(b)+640))
	if base.F64_eq(cI, float64(0)) != 0 {
		goto c
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a2
	Fn797(m, l0, b+368)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	X = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = X
	Y = 4662791318886416384
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = Y
	a3 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = X
	Fn807(m, b+576, b+352, b+336, 1689480292)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	Z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = Z
	aa = 4662791318886416384
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aa
	a5 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = Z
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a8
	Fn646(m, b+640, b+320, b+304, b+288, 10)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
c:
	ax = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(ax<<1)+uint32(_consts[3]))))
	C = ax * 12
	r = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[4])))
	b8 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[5])))
	if uint32(b8) <= uint32(r) {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[4]))) = r + ay
	b9 = *(*int32)(unsafe.Add(a, _consts[6]))
	ca = 72
	*(*uint8)(unsafe.Add(a, uint32(b9+int32(uint32(r)>>4)))) = uint8(ca)
	n = r
w:
	cc = 0
	az = *(*int32)(unsafe.Add(a, _consts[0]))
	s = az + n
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = cc
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 4
	aA = n + 16
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	base.MemoryFill(m, az+aA, int32(0), int32(32))
	ab = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a9
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ac
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(n)
	ad = 72
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ad
	ae = ab & 4294967295
	if ae == ad {
		E = b3
		goto x
	}
	ba = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bb
	Fn469(m, b+576, b+272)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bd
	D = b + 256
	ce = 0
	cf = m.G0
	aB = 48
	d = cf - aB
	m.G0 = d
	cJ = *(*float64)(unsafe.Add(a, uint32(D)))
	be = *(*int64)(unsafe.Add(a, _consts[125]))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = be
	bf = *(*int64)(unsafe.Add(a, _consts[126]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bf
	aC = base.I32_trunc_sat_f64_u(cJ)
	Fn1834(m, aC, 4, d+16)
	a = m.M
	cg = *(*int32)(unsafe.Add(a, _consts[23]))
	ch = *(*int32)(unsafe.Add(a, _consts[127]))
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_s(cg - ch)
	af = 1
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = af
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = af
	bg = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = bg
	Fn1834(m, aC, 5, d)
	a = m.M
	bh = *(*int64)(unsafe.Add(a, uint32(D)+8))
	*(*int64)(unsafe.Add(a, _consts[125])) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, _consts[126])) = bi
	m.G0 = d + aB
	cK = *(*float64)(unsafe.Add(a, uint32(b)+576))
	E = base.I32_trunc_sat_f64_u(cK)
x:
	F = l + E
	cL = *(*float64)(unsafe.Add(a, uint32(l0)))
	G = l + base.I32_trunc_sat_f64_u(cL)
	aD = 0
	k = aD
	f = aD
p:
	if ae != 72 {
		goto y
	}
	aE = *(*int32)(unsafe.Add(a, uint32(G)))
	if aE <= f {
		goto f
	}
	if uint32(aE) <= uint32(f) {
		goto g
	}
	ci = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if uint32(ci) <= uint32(f) {
		goto g
	}
	cj = *(*int32)(unsafe.Add(a, uint32(G)+4))
	h = *(*int64)(unsafe.Add(a, uint32(l+cj+f<<3)))
	if h == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(h) {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = h
h:
	bI = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bJ
	o = f + 1
i:
	bK = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 1
	P = base.F64_convert_i32_s(k)
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = P
	aJ = k + 1
	if -1 < k {
		v = k
		goto A
	}
	if base.F64_gt(P, float64(0)) != 0 {
		goto B
	}
	aK = 0
C:
	v = aK
A:
	if aJ < k {
		goto D
	}
	L = aJ
E:
	if 2147483646 < uint32(v) {
		goto q
	}
	if base.F64_ne(P, base.F64_convert_i32_u(v)) != 0 {
		goto q
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b))) = bN
	Fn1834(m, n, v, b)
	a = m.M
	k = L
	f = o
	goto p
t:
	bY = Fn1760(m, as, ar)
	a = m.M
	z = bY
	goto u
o:
	aU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if aU&4294967167 != 67 {
		goto F
	}
	aV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aW
G:
	g = *(*float64)(unsafe.Add(a, uint32(b)+512))
	Q = *(*int64)(unsafe.Add(a, uint32(b)+520))
	R = Q + -1
	if 3 < uint64(R) {
		goto j
	}
	switch base.I32_wrap_i64(R) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto H
	}
	S = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(S) {
		goto I
	}
	T = S
J:
	p = T
	goto e
F:
	aX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aY
	Fn694(m, b+512, b+416)
	a = m.M
	b0 = m.ExcPending
	if b0 == 0 {
		goto G
	}
a:
	return
j:
	p = Q<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto e
H:
	if base.F64_ge(g, float64(0)) == 0 {
		goto K
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto j
	}
K:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto r
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto r
	}
	av = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
L:
	p = base.I64_extend_i32_u(av) | -2212217395085312
	goto e
I:
	T = 9221120237041090560
	goto J
r:
	b1 = 0
	at = Fn1738(m, b1, 4)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, _consts[0]))
	A = at + b2
	U = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(A))) = base.F64_lt(g, float64(0))
	if uint64(U) < 4294967296 {
		goto M
	}
	au = 2
N:
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = au
	av = at
	goto L
M:
	au = 1
	goto N
v:
	cb = Fn1760(m, ay, 72)
	a = m.M
	n = cb
	goto w
g:
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ap
	goto h
f:
	bn = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if bn != 0 {
		goto O
	}
	if E == 0 {
		goto P
	}
O:
	cr = 0
	cs = m.G0
	c = cs - 16
	m.G0 = c
	aH = *(*int32)(unsafe.Add(a, _consts[0]))
	cM = *(*float64)(unsafe.Add(a, _consts[126]))
	I = aH + base.I32_trunc_sat_f64_u(cM)
	ct = *(*int32)(unsafe.Add(a, uint32(I)))
	if uint32(ct) < 5 {
		goto Q
	}
	cu = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if 4 < uint32(cu) {
		goto R
	}
Q:
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ai
	*(*int64)(unsafe.Add(a, uint32(c))) = ai
d:
	cw = 0
	bo = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, _consts[125])) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, _consts[126])) = bp
	m.G0 = c + 16
	bq = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = br
	Fn839(m, b+640, b+208)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
P:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bt
	Fn797(m, b+640, b+192)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bv
	ak = 4674186657396686848
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ak
	al = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = al
	bw = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = al
	by = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bz
	Fn646(m, b+640, b+176, b+160, b+144, 10)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 41
	*(*float64)(unsafe.Add(a, uint32(l0))) = aL
	am = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(am+-1) {
		goto S
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(l1)))
	aR = float64(0)
	if base.F64_gt(aQ, aR)|base.F64_lt(aQ, aR) == 1 {
		goto s
	}
b:
	m.G0 = b + 656
	return
y:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bk
	Fn613(m, b+528, b+240)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	cl = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(cl) < 3 {
		goto k
	}
	cm = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if uint32(cm) <= 2 {
		goto k
	}
	cn = *(*int32)(unsafe.Add(a, uint32(F)+4))
	i = *(*int64)(unsafe.Add(a, uint32(l+cn)+16))
	if i == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(i) {
		goto T
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = i
l:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if 1 < uint64(ah+-1) {
		goto U
	}
	aM = *(*float64)(unsafe.Add(a, uint32(b)+448))
	aN = float64(0)
	if base.F64_gt(aM, aN)|base.F64_lt(aM, aN) != 1 {
		o = f
		goto i
	}
	goto f
z:
	if h&4398046511104 != 0 {
		aF = b + 640
		*(*int64)(unsafe.Add(a, uint32(aF)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aF))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto h
k:
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ag
	goto l
T:
	if i&4398046511104 != 0 {
		aG = b + 448
		*(*int64)(unsafe.Add(a, uint32(aG)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aG))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto l
U:
	if ah == 0 {
		o = f
		goto i
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bm
	H = b + 224
	w = *(*int64)(unsafe.Add(a, uint32(H)+8))
	if w != 1 {
		goto V
	}
	aO = *(*float64)(unsafe.Add(a, uint32(H)))
	aP = float64(0)
	t = base.F64_gt(aO, aP) | base.F64_lt(aO, aP)
m:
	if t == 0 {
		o = f
		goto i
	}
	goto f
V:
	N = *(*float64)(unsafe.Add(a, uint32(H)))
	if w&-129 == 67 {
		co = 0
		cp = *(*int32)(unsafe.Add(a, _consts[0]))
		cq = *(*int32)(unsafe.Add(a, uint32(cp+base.I32_trunc_sat_f64_u(N))))
		t = base.B2i32(cq != co)
		goto m
	}
	if w == 4 {
		t = base.F64_ne(N, float64(0))
		goto m
	}
	t = base.B2i32(base.I32_trunc_sat_f64_u(N) != 0)
	goto m
R:
	cv = *(*int32)(unsafe.Add(a, uint32(I)+4))
	j = *(*int64)(unsafe.Add(a, uint32(aH+cv)+32))
	if j == 0 {
		aj = 0
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = aj
		*(*int64)(unsafe.Add(a, uint32(c))) = aj
		goto d
	}
	if !(18444492273895866367 < uint64(j)) {
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(c))) = j
		goto d
	}
	if j&4398046511104 != 0 {
		Fn1739(m, c, j)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c))) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto d
s:
	cN = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(cN) == 57200 {
		goto b
	}
	an = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = an
	ao = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ao
	bC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ao
	Fn807(m, b+640, b+112, b+96, 132808088)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+648))
	if K&-129 == 67 {
		goto b
	}
	if K < 6 {
		goto b
	}
	cO = *(*float64)(unsafe.Add(a, uint32(b)+640))
	aI = 0
	if base.B2i32(K != 7)|base.B2i32(base.I32_trunc_sat_f64_u(cO) != aI) == aI {
		goto b
	}
	bE = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bH
	Fn816(m, b+608, b+80, b+64)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	goto b
S:
	if am == 0 {
		goto b
	}
	bA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bB
	J = b + 128
	x = *(*int64)(unsafe.Add(a, uint32(J)+8))
	if x != 1 {
		goto W
	}
	aS = *(*float64)(unsafe.Add(a, uint32(J)))
	aT = float64(0)
	u = base.F64_gt(aS, aT) | base.F64_lt(aS, aT)
n:
	if u == 0 {
		goto b
	}
	goto s
W:
	O = *(*float64)(unsafe.Add(a, uint32(J)))
	if x&-129 == 67 {
		cA = 0
		cB = *(*int32)(unsafe.Add(a, _consts[0]))
		cC = *(*int32)(unsafe.Add(a, uint32(cB+base.I32_trunc_sat_f64_u(O))))
		u = base.B2i32(cC != cA)
		goto n
	}
	if x == 4 {
		u = base.F64_ne(O, float64(0))
		goto n
	}
	u = base.B2i32(base.I32_trunc_sat_f64_u(O) != 0)
	goto n
B:
	aK = -1
	goto C
D:
	L = 2147483647
	goto E
q:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bT
	Fn794(m, b+640, b+48, b+32, b+16)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	k = L
	f = o
	goto p
}
func Fn513(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, a5, cH, cI, cJ, a6, cK, cL, a7, a8, a9, cM, cN, cO, cP, r int64
	var cQ, cR, cS, cT, cU, ba, al, bb, y, cV, cW, bc, k, bd, be, bf int64
	var bg, bh, cX, cY, cZ, c0, c1, c2, c3, c4, bi, bj, bk, bl, bm, A int64
	var bn, bo, bp, bq, br, c5, c6 int64
	var c7, b, c8, bs, bt, am, an, ao, B, bu, C, D, bv, c9, bw, bx int32
	var ap, E, da, db, dc, dd, l, by, bz, F, bA, bB, s, G, aq, ar int32
	var as, bC, bD, de, df, at, H, dg, dh, di, dj, dk, bE, bF, au, av int32
	var aw, I, bG, J, K, bH, dl, bI, bJ, ax, L, dm, dn, do, dp, n int32
	var bK, bL, N, bM, bN, t, O, ay, az, aA, bO, bP, dq, dr, aB, ds int32
	var dt, bQ, bR, bS, aC, aD, aE, P, bT, Q, R, bU, du, bV, bW, aF int32
	var S, dv, dw, dx, dy, o, bX, bY, T, bZ, b0, u, U, aG, aH, aI int32
	var b1, b2, dz, dA, aJ, b3, b4, dB, dC, dD, dE, b5, b6, aK, aL, aM int32
	var V, b7, W, X, b8, dF, b9, ca, aN, Y, dG, dH, dI, dJ, p, cb int32
	var cc, Z, cd, ce, v, aa, aO, aP, aQ, cf, cg, dK, dL, aR, dM, ch int32
	var ci, aS, aT, aU, ab, cj, ac, ad, ck, dN, cl, cm, aV, ae, dO, dP int32
	var dQ, dR, q, cn, co, af, cp, cq, w, ag, aW, aX, aY, cr, cs, dS int32
	var dT, aZ, z, a0, dU, c, ct, dV, cu, a1, dW, dX, dY, dZ, d0, d1 int32
	var cv, d2, cw, cx, a2, ah, d3, d4, d5, d6, ai, d7, d8, aj, cy, cz int32
	var cA, d9, ea, cB, eb, cC, ec, a3, cD, cE, cF, ed, ee, ef int32
	var d, eg, e, ak, f, a4, x, g, cG, h, eh, ei, ej, i float64
	j = 0
	c7 = m.G0
	b = c7 - 432
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = j
	c8 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c8 == 72 {
		goto G
	}
	d = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(d, float64(2.147483647e+09)) != 0 {
		goto H
	}
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto g
	}
	am = base.I32_trunc_sat_f64_s(d)
I:
	an = 0
	if 65536 < am {
		goto J
	}
	ao = am
K:
	if an < ao {
		goto L
	}
	B = an
M:
	bu = 4
	if bu < B {
		goto N
	}
	C = bu
O:
	if 16777217 <= B {
		goto P
	}
	D = C << 3
	bv = D + 16
	if uint32(bv) < 8193 {
		goto Q
	}
	c9 = Fn1760(m, bv, 72)
	a = m.M
	l = c9
h:
	by = 0
	bz = *(*int32)(unsafe.Add(a, _consts[0]))
	F = bz + l
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = by
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = C
	bA = l + 16
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = bA
	*(*int32)(unsafe.Add(a, uint32(F))) = an
	if D == by {
		goto R
	}
	base.MemoryFill(m, bz+bA, int32(0), D)
R:
	if base.F64_gt(d, float64(-1)) == 0 {
		goto i
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto i
	}
	s = base.I32_trunc_sat_f64_u(d)
S:
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	aq = G + l
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if uint32(ar) <= uint32(s) {
		at = G
		goto j
	}
	as = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	if uint32(as) <= uint32(s) {
		at = G
		goto j
	}
	if uint32(ar) < uint32(as) {
		goto T
	}
	bC = as
U:
	bD = (bC - s) << 3
	if bD == 0 {
		goto V
	}
	de = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	base.MemoryFill(m, G+de+s<<3, int32(0), bD)
V:
	df = *(*int32)(unsafe.Add(a, _consts[0]))
	at = df
j:
	*(*int32)(unsafe.Add(a, uint32(at+l))) = s
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(l)
b:
	m.G0 = b + 432
	return
W:
	Fn1758(m, 42, 5984)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	Fn1758(m, 45, 5936)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cV = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cW
	z = b + 416
	a0 = b + 144
	dU = m.G0
	c = dU - 48
	m.G0 = c
	ct = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	if ct == 6 {
		goto Y
	}
	if ct != 33 {
		goto Z
	}
	dV = 0
	cu = *(*int32)(unsafe.Add(a, _consts[0]))
	eh = *(*float64)(unsafe.Add(a, uint32(a0)))
	a1 = cu + base.I32_trunc_sat_f64_u(eh)
	dW = *(*int32)(unsafe.Add(a, uint32(a1)))
	if dW == dV {
		goto aa
	}
	dX = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	if dX != 0 {
		goto ab
	}
aa:
	bc = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bc
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bc
d:
	be = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bf
	*(*int64)(unsafe.Add(a, uint32(c))) = bf
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = be
	Fn726(m, z, c)
	a = m.M
k:
	m.G0 = c + 48
	ej = *(*float64)(unsafe.Add(a, uint32(b)+416))
	if base.F64_eq(ej, float64(0)) != 0 {
		goto W
	}
	cv = b + 368
	d2 = 4
	cw = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(cw<<1)+uint32(_consts[3]))))
	a2 = cw * 12
	ah = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[4])))
	d3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[5])))
	if uint32(d3) <= uint32(ah) {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[4]))) = ah + cx
	d4 = *(*int32)(unsafe.Add(a, _consts[6]))
	d5 = 7
	*(*uint8)(unsafe.Add(a, uint32(d4+int32(uint32(ah)>>4)))) = uint8(d5)
	ai = ah
ad:
	*(*int64)(unsafe.Add(a, uint32(cv)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(cv))) = base.F64_convert_i32_u(ai)
	d7 = 0
	d8 = *(*int32)(unsafe.Add(a, _consts[0]))
	aj = d8 + ai
	*(*uint16)(unsafe.Add(a, uint32(aj)+2)) = uint16(d2)
	*(*uint16)(unsafe.Add(a, uint32(aj))) = uint16(d7)
	*(*int64)(unsafe.Add(a, uint32(aj)+4)) = 65536
	cy = ai + 16
	cz = 2147483647
	if uint32(cy) < uint32(cz) {
		goto ae
	}
	cA = cz
af:
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = cA
	bg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bg
	bh = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bg
	cX = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cY
	Fn807(m, b+352, b+128, b+112, 132808088)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c2
	Fn816(m, b+416, b+96, b+80)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[129]))) = 2
	*(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[130]))) = 4503668346847232
	c3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c4
	cB = b + 64
	i = *(*float64)(unsafe.Add(a, uint32(cB)))
	bi = *(*int64)(unsafe.Add(a, uint32(cB)+8))
	bj = bi + -1
	if 3 < uint64(bj) {
		goto f
	}
	switch base.I32_wrap_i64(bj) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto ag
	}
	bk = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(bk) {
		goto ah
	}
	bl = bk
ai:
	A = bl
l:
	cF = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[130]))) = 1
	if A == 0 {
		goto aj
	}
	bn = A
ak:
	*(*int64)(unsafe.Add(a, uint32(cF)+uint32(_consts[131]))) = bn
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[130]))) = 1
	bo = 4697254411347427328
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bo
	bp = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = br
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = br
	*(*int64)(unsafe.Add(a, uint32(b))) = bo
	Fn1703(m, l0, b+48, b+32, b+16, b)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	goto b
m:
	if base.I32_trunc_sat_f64_u(cG) != 0 {
		goto e
	}
	h = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(h, float64(2.147483647e+09)) != 0 {
		goto X
	}
	if base.F64_gt(h, float64(-2.147483649e+09)) == 0 {
		goto n
	}
	if base.F64_lt(h, float64(2.147483648e+09)) == 0 {
		goto n
	}
	aS = base.I32_trunc_sat_f64_s(h)
al:
	aT = 0
	if 65536 < aS {
		goto am
	}
	aU = aS
an:
	if aT < aU {
		goto ao
	}
	ab = aT
ap:
	cj = 4
	if cj < ab {
		goto aq
	}
	ac = cj
ar:
	if 16777217 <= ab {
		goto as
	}
	ad = ac << 3
	ck = ad + 16
	if uint32(ck) < 8193 {
		goto at
	}
	dN = Fn1760(m, ck, 72)
	a = m.M
	q = dN
o:
	cn = 0
	co = *(*int32)(unsafe.Add(a, _consts[0]))
	af = co + q
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = cn
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = ac
	cp = q + 16
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = cp
	*(*int32)(unsafe.Add(a, uint32(af))) = aT
	if ad == cn {
		goto au
	}
	base.MemoryFill(m, co+cp, int32(0), ad)
au:
	if base.F64_gt(h, float64(-1)) == 0 {
		goto p
	}
	if base.F64_lt(h, float64(4.294967296e+09)) == 0 {
		goto p
	}
	w = base.I32_trunc_sat_f64_u(h)
av:
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	aW = ag + q
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	if uint32(aX) <= uint32(w) {
		aZ = ag
		goto q
	}
	aY = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	if uint32(aY) <= uint32(w) {
		aZ = ag
		goto q
	}
	if uint32(aX) < uint32(aY) {
		goto aw
	}
	cr = aY
ax:
	cs = (cr - w) << 3
	if cs == 0 {
		goto ay
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	base.MemoryFill(m, ag+dS+w<<3, int32(0), cs)
ay:
	dT = *(*int32)(unsafe.Add(a, _consts[0]))
	aZ = dT
q:
	*(*int32)(unsafe.Add(a, uint32(aZ+q))) = w
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(q)
	goto b
c:
	switch base.I32_wrap_i64(y) {
	case 0:
		cG = x
		goto m
	default:
		goto e
	case 6:
		goto az
	}
aA:
	Fn1758(m, 45, 5936)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	Fn1758(m, 45, 5936)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn1758(m, 45, 5936)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	eg = *(*float64)(unsafe.Add(a, uint32(l1)))
	dg = *(*int32)(unsafe.Add(a, uint32(H+base.I32_trunc_sat_f64_u(eg))+12))
	if dg != 0 {
		goto aC
	}
	Fn714(m, b+384, 72)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	di = Fn663(m)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(di)
	a5 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a5
	cH = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cJ
	dk = Fn1863(m, b+240, b+224)
	a = m.M
	switch dk {
	case 0, 2:
		goto aD
	default:
	}
	e = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(e, float64(2.147483647e+09)) != 0 {
		goto aB
	}
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto r
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto r
	}
	au = base.I32_trunc_sat_f64_s(e)
aE:
	av = 0
	if 65536 < au {
		goto aF
	}
	aw = au
aG:
	if av < aw {
		goto aH
	}
	I = av
aI:
	bG = 4
	if bG < I {
		goto aJ
	}
	J = bG
aK:
	if 16777217 <= I {
		goto aL
	}
	K = J << 3
	bH = K + 16
	if uint32(bH) < 8193 {
		goto aM
	}
	dl = Fn1760(m, bH, 72)
	a = m.M
	n = dl
s:
	bK = 0
	bL = *(*int32)(unsafe.Add(a, _consts[0]))
	N = bL + n
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = bK
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = J
	bM = n + 16
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = bM
	*(*int32)(unsafe.Add(a, uint32(N))) = av
	if K == bK {
		goto aN
	}
	base.MemoryFill(m, bL+bM, int32(0), K)
aN:
	if base.F64_gt(e, float64(-1)) == 0 {
		goto t
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto t
	}
	t = base.I32_trunc_sat_f64_u(e)
aO:
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	ay = O + n
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if uint32(az) <= uint32(t) {
		aB = O
		goto u
	}
	aA = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	if uint32(aA) <= uint32(t) {
		aB = O
		goto u
	}
	if uint32(az) < uint32(aA) {
		goto aP
	}
	bO = aA
aQ:
	bP = (bO - t) << 3
	if bP == 0 {
		goto aR
	}
	dq = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	base.MemoryFill(m, O+dq+t<<3, int32(0), bP)
aR:
	dr = *(*int32)(unsafe.Add(a, _consts[0]))
	aB = dr
u:
	*(*int32)(unsafe.Add(a, uint32(aB+n))) = t
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(n)
	goto b
g:
	if base.F64_lt(d, float64(0)) != 0 {
		goto aS
	}
	bs = 2147483647
aT:
	if base.F64_ne(d, d) != 0 {
		goto aU
	}
	bt = bs
aV:
	am = bt
	goto I
aS:
	bs = -2147483648
	goto aT
aU:
	bt = 0
	goto aV
J:
	ao = 4
	goto K
L:
	B = ao
	goto M
N:
	C = B
	goto O
P:
	Fn1827(m, base.I64_extend_i32_u(C))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(D+23)>>3))+uint32(_consts[132]))))
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(bw<<1)+uint32(_consts[3]))))
	ap = bw * 12
	E = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[4])))
	da = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[5])))
	if !(uint32(da) <= uint32(E)) {
		*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[4]))) = E + bx
		db = *(*int32)(unsafe.Add(a, _consts[6]))
		dc = 72
		*(*uint8)(unsafe.Add(a, uint32(db+int32(uint32(E)>>4)))) = uint8(dc)
		l = E
		goto h
	}
	dd = Fn1760(m, bx, 72)
	a = m.M
	l = dd
	goto h
i:
	if base.F64_gt(d, float64(0)) != 0 {
		goto aW
	}
	bB = 0
aX:
	s = bB
	goto S
aW:
	bB = -1
	goto aX
T:
	bC = ar
	goto U
v:
	ak = *(*float64)(unsafe.Add(a, uint32(b)+400))
	bQ = base.I32_trunc_sat_f64_u(ak)
	r = int64(*(*uint32)(unsafe.Add(a, uint32(b)+408)))
	if r != 6 {
		goto w
	}
	if bQ != 57208 {
		goto w
	}
	f = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(f, float64(2.147483647e+09)) != 0 {
		goto aA
	}
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto x
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto x
	}
	aC = base.I32_trunc_sat_f64_s(f)
aY:
	aD = 0
	if 65536 < aC {
		goto aZ
	}
	aE = aC
a0:
	if aD < aE {
		goto a1
	}
	P = aD
a2:
	bT = 4
	if bT < P {
		goto a3
	}
	Q = bT
a4:
	if 16777217 <= P {
		goto a5
	}
	R = Q << 3
	bU = R + 16
	if uint32(bU) < 8193 {
		goto a6
	}
	du = Fn1760(m, bU, 72)
	a = m.M
	o = du
y:
	bX = 0
	bY = *(*int32)(unsafe.Add(a, _consts[0]))
	T = bY + o
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = bX
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = Q
	bZ = o + 16
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = bZ
	*(*int32)(unsafe.Add(a, uint32(T))) = aD
	if R == bX {
		goto a7
	}
	base.MemoryFill(m, bY+bZ, int32(0), R)
a7:
	if base.F64_gt(f, float64(-1)) == 0 {
		goto z
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto z
	}
	u = base.I32_trunc_sat_f64_u(f)
a8:
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	aG = U + o
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if uint32(aH) <= uint32(u) {
		aJ = U
		goto A
	}
	aI = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	if uint32(aI) <= uint32(u) {
		aJ = U
		goto A
	}
	if uint32(aH) < uint32(aI) {
		goto a9
	}
	b1 = aI
ba:
	b2 = (b1 - u) << 3
	if b2 == 0 {
		goto bb
	}
	dz = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	base.MemoryFill(m, U+dz+u<<3, int32(0), b2)
bb:
	dA = *(*int32)(unsafe.Add(a, _consts[0]))
	aJ = dA
A:
	*(*int32)(unsafe.Add(a, uint32(aJ+o))) = u
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(o)
	goto b
aC:
	a8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a8
	a9 = 4625196817309499392
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a9
	cM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cM
	Fn789(m, b+416, b+272, b+256)
	a = m.M
	dt = m.ExcPending
	if dt == 0 {
		cO = *(*int64)(unsafe.Add(a, uint32(b)+424))
		*(*int64)(unsafe.Add(a, uint32(b)+408)) = cO
		cP = *(*int64)(unsafe.Add(a, uint32(b)+416))
		*(*int64)(unsafe.Add(a, uint32(b)+400)) = cP
		goto v
	}
a:
	return
aD:
	a6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a6
	cK = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cL
	a7 = 4625196817309499392
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a6
	Fn789(m, b+400, b+208, b+192)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	goto v
r:
	if base.F64_lt(e, float64(0)) != 0 {
		goto bc
	}
	bE = 2147483647
bd:
	if base.F64_ne(e, e) != 0 {
		goto be
	}
	bF = bE
bf:
	au = bF
	goto aE
bc:
	bE = -2147483648
	goto bd
be:
	bF = 0
	goto bf
aF:
	aw = 4
	goto aG
aH:
	I = aw
	goto aI
aJ:
	J = I
	goto aK
aL:
	Fn1827(m, base.I64_extend_i32_u(J))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(K+23)>>3))+uint32(_consts[132]))))
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(bI<<1)+uint32(_consts[3]))))
	ax = bI * 12
	L = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[4])))
	dm = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[5])))
	if !(uint32(dm) <= uint32(L)) {
		*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[4]))) = L + bJ
		dn = *(*int32)(unsafe.Add(a, _consts[6]))
		do = 72
		*(*uint8)(unsafe.Add(a, uint32(dn+int32(uint32(L)>>4)))) = uint8(do)
		n = L
		goto s
	}
	dp = Fn1760(m, bJ, 72)
	a = m.M
	n = dp
	goto s
t:
	if base.F64_gt(e, float64(0)) != 0 {
		goto bg
	}
	bN = 0
bh:
	t = bN
	goto aO
bg:
	bN = -1
	goto bh
aP:
	bO = az
	goto aQ
w:
	b3 = base.I32_wrap_i64(r)
	if b3&-129 == 67 {
		x = ak
		y = r
		goto c
	}
	if b3 < 6 {
		x = ak
		y = r
		goto c
	}
	b4 = 0
	if base.B2i32(r != 7)|base.B2i32(bQ != b4) == b4 {
		x = ak
		y = r
		goto c
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cR
	cS = *(*int64)(unsafe.Add(a, _consts[133]))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cS
	cT = *(*int64)(unsafe.Add(a, _consts[134]))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cT
	Fn789(m, b+368, b+176, b+160)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	cU = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cU
	ba = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ba
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+400))
	al = ba & 4294967295
	if al != 7 {
		x = a4
		y = al
		goto c
	}
	if base.I32_trunc_sat_f64_u(a4) != 0 {
		x = a4
		y = al
		goto c
	}
	bb = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bb
	cG = float64(0)
	goto m
x:
	if base.F64_lt(f, float64(0)) != 0 {
		goto bi
	}
	bR = 2147483647
bj:
	if base.F64_ne(f, f) != 0 {
		goto bk
	}
	bS = bR
bl:
	aC = bS
	goto aY
bi:
	bR = -2147483648
	goto bj
bk:
	bS = 0
	goto bl
aZ:
	aE = 4
	goto a0
a1:
	P = aE
	goto a2
a3:
	Q = P
	goto a4
a5:
	Fn1827(m, base.I64_extend_i32_u(Q))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(R+23)>>3))+uint32(_consts[132]))))
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(bV<<1)+uint32(_consts[3]))))
	aF = bV * 12
	S = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[4])))
	dv = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[5])))
	if !(uint32(dv) <= uint32(S)) {
		*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[4]))) = S + bW
		dw = *(*int32)(unsafe.Add(a, _consts[6]))
		dx = 72
		*(*uint8)(unsafe.Add(a, uint32(dw+int32(uint32(S)>>4)))) = uint8(dx)
		o = S
		goto y
	}
	dy = Fn1760(m, bW, 72)
	a = m.M
	o = dy
	goto y
z:
	if base.F64_gt(f, float64(0)) != 0 {
		goto bm
	}
	b0 = 0
bn:
	u = b0
	goto a8
bm:
	b0 = -1
	goto bn
a9:
	b1 = aH
	goto ba
az:
	if base.I32_trunc_sat_f64_u(x) != 57208 {
		goto e
	}
	g = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(g, float64(2.147483647e+09)) != 0 {
		goto bo
	}
	if base.F64_gt(g, float64(-2.147483649e+09)) == 0 {
		goto B
	}
	if base.F64_lt(g, float64(2.147483648e+09)) == 0 {
		goto B
	}
	aK = base.I32_trunc_sat_f64_s(g)
bp:
	aL = 0
	if 65536 < aK {
		goto bq
	}
	aM = aK
br:
	if aL < aM {
		goto bs
	}
	V = aL
bt:
	b7 = 4
	if b7 < V {
		goto bu
	}
	W = b7
bv:
	if 16777217 <= V {
		goto bw
	}
	X = W << 3
	b8 = X + 16
	if uint32(b8) < 8193 {
		goto bx
	}
	dF = Fn1760(m, b8, 72)
	a = m.M
	p = dF
C:
	cb = 0
	cc = *(*int32)(unsafe.Add(a, _consts[0]))
	Z = cc + p
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = cb
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = W
	cd = p + 16
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = cd
	*(*int32)(unsafe.Add(a, uint32(Z))) = aL
	if X == cb {
		goto by
	}
	base.MemoryFill(m, cc+cd, int32(0), X)
by:
	if base.F64_gt(g, float64(-1)) == 0 {
		goto D
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto D
	}
	v = base.I32_trunc_sat_f64_u(g)
bz:
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	aO = aa + p
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if uint32(aP) <= uint32(v) {
		aR = aa
		goto E
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	if uint32(aQ) <= uint32(v) {
		aR = aa
		goto E
	}
	if uint32(aP) < uint32(aQ) {
		goto bA
	}
	cf = aQ
bB:
	cg = (cf - v) << 3
	if cg == 0 {
		goto bC
	}
	dK = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	base.MemoryFill(m, aa+dK+v<<3, int32(0), cg)
bC:
	dL = *(*int32)(unsafe.Add(a, _consts[0]))
	aR = dL
E:
	*(*int32)(unsafe.Add(a, uint32(aR+p))) = v
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(p)
	goto b
bo:
	Fn1758(m, 45, 5936)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	if base.F64_lt(g, float64(0)) != 0 {
		goto bD
	}
	b5 = 2147483647
bE:
	if base.F64_ne(g, g) != 0 {
		goto bF
	}
	b6 = b5
bG:
	aK = b6
	goto bp
bD:
	b5 = -2147483648
	goto bE
bF:
	b6 = 0
	goto bG
bq:
	aM = 4
	goto br
bs:
	V = aM
	goto bt
bu:
	W = V
	goto bv
bw:
	Fn1827(m, base.I64_extend_i32_u(W))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(X+23)>>3))+uint32(_consts[132]))))
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(b9<<1)+uint32(_consts[3]))))
	aN = b9 * 12
	Y = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[4])))
	dG = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[5])))
	if !(uint32(dG) <= uint32(Y)) {
		*(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[4]))) = Y + ca
		dH = *(*int32)(unsafe.Add(a, _consts[6]))
		dI = 72
		*(*uint8)(unsafe.Add(a, uint32(dH+int32(uint32(Y)>>4)))) = uint8(dI)
		p = Y
		goto C
	}
	dJ = Fn1760(m, ca, 72)
	a = m.M
	p = dJ
	goto C
D:
	if base.F64_gt(g, float64(0)) != 0 {
		goto bH
	}
	ce = 0
bI:
	v = ce
	goto bz
bH:
	ce = -1
	goto bI
bA:
	cf = aP
	goto bB
n:
	if base.F64_lt(h, float64(0)) != 0 {
		goto bJ
	}
	ch = 2147483647
bK:
	if base.F64_ne(h, h) != 0 {
		goto bL
	}
	ci = ch
bM:
	aS = ci
	goto al
bJ:
	ch = -2147483648
	goto bK
bL:
	ci = 0
	goto bM
am:
	aU = 4
	goto an
ao:
	ab = aU
	goto ap
aq:
	ac = ab
	goto ar
as:
	Fn1827(m, base.I64_extend_i32_u(ac))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ad+23)>>3))+uint32(_consts[132]))))
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(cl<<1)+uint32(_consts[3]))))
	aV = cl * 12
	ae = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[4])))
	dO = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[5])))
	if !(uint32(dO) <= uint32(ae)) {
		*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[4]))) = ae + cm
		dP = *(*int32)(unsafe.Add(a, _consts[6]))
		dQ = 72
		*(*uint8)(unsafe.Add(a, uint32(dP+int32(uint32(ae)>>4)))) = uint8(dQ)
		q = ae
		goto o
	}
	dR = Fn1760(m, cm, 72)
	a = m.M
	q = dR
	goto o
p:
	if base.F64_gt(h, float64(0)) != 0 {
		goto bN
	}
	cq = 0
bO:
	w = cq
	goto av
bN:
	cq = -1
	goto bO
aw:
	cr = aX
	goto ax
Y:
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 2
	dZ = *(*int32)(unsafe.Add(a, _consts[0]))
	ei = *(*float64)(unsafe.Add(a, uint32(a0)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ+base.I32_trunc_sat_f64_u(ei))))
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(d0)+uint32(_consts[128]))))
	*(*float64)(unsafe.Add(a, uint32(z))) = base.F64_convert_i32_u(int32(uint32(d1)>>4) & 1)
	goto k
Z:
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(z))) = 0
	goto k
ab:
	dY = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	k = *(*int64)(unsafe.Add(a, uint32(cu+dY)))
	if k == 0 {
		bd = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = bd
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = bd
		goto d
	}
	if !(18444492273895866367 < uint64(k)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = k
		goto d
	}
	if k&4398046511104 != 0 {
		Fn1739(m, c+32, k)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto d
ac:
	d6 = Fn1760(m, cx, 7)
	a = m.M
	ai = d6
	goto ad
ae:
	cA = cy
	goto af
f:
	A = bi<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto l
ag:
	if base.F64_ge(i, float64(0)) == 0 {
		goto bP
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto f
	}
bP:
	if base.F64_ge(i, float64(2.251799813685248e+15)) == 0 {
		goto F
	}
	if base.F64_lt(i, float64(2.251804108652544e+15)) == 0 {
		goto F
	}
	cE = base.I32_trunc_sat_f64_u(base.F64_add(i, float64(-2.251799813685248e+15)))
bQ:
	A = base.I64_extend_i32_u(cE) | -2212217395085312
	goto l
ah:
	bl = 9221120237041090560
	goto ai
F:
	eb = 0
	cC = Fn1738(m, eb, 4)
	a = m.M
	ec = *(*int32)(unsafe.Add(a, _consts[0]))
	a3 = cC + ec
	bm = base.I64_trunc_sat_f64_u(base.F64_abs(i))
	*(*int64)(unsafe.Add(a, uint32(a3)+8)) = bm
	*(*int32)(unsafe.Add(a, uint32(a3))) = base.F64_lt(i, float64(0))
	if uint64(bm) < 4294967296 {
		goto bR
	}
	cD = 2
bS:
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = cD
	cE = cC
	goto bQ
bR:
	cD = 1
	goto bS
aj:
	bn = -2243003720663040
	goto ak
}
func Fn616(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var S, T, z, U, V, aG, aH, aI, f, aJ, aK, aL, aM, W, X, aN int64
	var aO, A, Y, Z, aP, aQ, aR, g, aS, aT, aU, aV, aa, aW, aX, aY int64
	var B, aZ, a0, a1, a2, a3, a4, a5, a6, a7, ab, a8, a9, C, l, ac int64
	var ba, bb, bc, bd, be, bf, bg, D, e, bh, E, ad, ae, bi, bj, bk int64
	var h, bl, bm, bn, bo, af, ag, bp, bq, br, bs, bt, bu, ah, bv, bw int64
	var F int64
	var bx, b, ai, by, aj, bz, bA, bB, ak, bC, bD, bE, al, bF, am, n int32
	var bG, o, p, an, i, ao, ap, j, G, bH, H, I, bI, aq, bJ, J int32
	var bK, bL, bM, q, bN, ar, bO, bP, bQ, as, bR, bS, bT, at, bU, bV int32
	var au, bW, K, bX, bY, bZ, r int32
	var L, b0, s, N, b1, t, u, b2, c, av, aw, k, b3, v, d, O float64
	var ax, ay, az, aA, P, b4, w, b5, b6, aB, Q, b7, x, y, aC, aD float64
	var aE, aF, R float64
	S = 0
	bx = m.G0
	b = bx - 480
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ai = base.I32_wrap_i64(T)
	if ai != 33 {
		goto z
	}
	L = *(*float64)(unsafe.Add(a, uint32(l2)))
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(z) != 7 {
		f = z
		s = L
		goto k
	}
	if base.I32_trunc_sat_f64_u(L) == 0 {
		f = z
		s = L
		goto k
	}
	U = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = U
	V = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = V
	aG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = U
	Fn795(m, b+448, b+64, b+48)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	b0 = *(*float64)(unsafe.Add(a, uint32(b)+448))
	aI = *(*int64)(unsafe.Add(a, uint32(b)+456))
	f = aI
	s = b0
k:
	aj = base.I32_wrap_i64(f)
	if aj != 5 {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = s
l:
	W = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = X
	aN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aO
	*(*int64)(unsafe.Add(a, uint32(b))) = X
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = W
	Fn730(m, l0, b+16, b)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
b:
	m.G0 = b + 480
	return
z:
	if 11 < uint32(ai+-80) {
		goto d
	}
	N = *(*float64)(unsafe.Add(a, uint32(l2)))
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(A) != 7 {
		t = N
		g = A
		goto m
	}
	if base.I32_trunc_sat_f64_u(N) == 0 {
		t = N
		g = A
		goto m
	}
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = Y
	Z = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = Z
	aP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = Y
	Fn795(m, b+448, b+368, b+352)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	b1 = *(*float64)(unsafe.Add(a, uint32(b)+448))
	aR = *(*int64)(unsafe.Add(a, uint32(b)+456))
	t = b1
	g = aR
m:
	ak = base.I32_wrap_i64(g)
	if ak != 5 {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = t
n:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aa
	aW = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aW
	if aa&4294967167 != 67 {
		goto d
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aY
	Fn1071(m, b+464, b+320)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if base.I32_wrap_i64(B) != 1 {
		goto d
	}
	u = *(*float64)(unsafe.Add(a, uint32(b)+464))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = B
	if B == 1 {
		c = u
		goto C
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a0
	Fn489(m, b+464, b+96)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	b2 = *(*float64)(unsafe.Add(a, uint32(b)+464))
	c = b2
C:
	av = float64(0)
	if base.F64_gt(c, av) == 0 {
		goto o
	}
	if base.F64_le(c, float64(2.147483647e+09)) == 0 {
		goto o
	}
	aw = float64(0)
	if base.F64_eq(base.F64_sub(c, base.F64_trunc(c)), aw) != 0 {
		goto e
	}
	if base.F64_eq(c, base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(c))) != 0 {
		goto e
	}
	O = aw
p:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = O
	goto b
a:
	return
A:
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = s
	if aj&-129 == 67 {
		aJ = *(*int64)(unsafe.Add(a, uint32(b)+472))
		*(*int64)(unsafe.Add(a, uint32(b)+456)) = aJ
		aK = *(*int64)(unsafe.Add(a, uint32(b)+464))
		*(*int64)(unsafe.Add(a, uint32(b)+448)) = aK
		goto l
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aM
	Fn694(m, b+448, b+32)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto l
d:
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a7
	Fn821(m, b+400, b+304, b+288)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if 1 < uint64(ab+-1) {
		goto D
	}
	ax = *(*float64)(unsafe.Add(a, uint32(b)+400))
	ay = float64(0)
	if base.F64_gt(ax, ay)|base.F64_lt(ax, ay) == 1 {
		goto q
	}
r:
	b4 = *(*float64)(unsafe.Add(a, uint32(l1)))
	bN = *(*int32)(unsafe.Add(a, _consts[0]))
	l = T
	w = b4
f:
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ac
	ba = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ba
	ar = base.I32_wrap_i64(ac)
	if ar == 7 {
		goto s
	}
	if ar != 33 {
		goto E
	}
	bb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bc
	Fn799(m, b+448, b+256)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+456))
	b5 = *(*float64)(unsafe.Add(a, uint32(b)+448))
	D = bd
	aB = b5
F:
	if base.I32_wrap_i64(D) == 0 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = aB
G:
	e = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = e
	bh = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l1))) = bh
	if base.I32_wrap_i64(e) != 33 {
		goto H
	}
	Q = *(*float64)(unsafe.Add(a, uint32(l2)))
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(E) != 7 {
		h = E
		x = Q
		goto u
	}
	if base.I32_trunc_sat_f64_u(Q) == 0 {
		h = E
		x = Q
		goto u
	}
	ad = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ad
	ae = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ae
	bi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ad
	Fn795(m, b+448, b+176, b+160)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	b7 = *(*float64)(unsafe.Add(a, uint32(b)+448))
	bk = *(*int64)(unsafe.Add(a, uint32(b)+456))
	h = bk
	x = b7
u:
	at = base.I32_wrap_i64(h)
	if at != 5 {
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = x
v:
	af = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ag
	bp = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = af
	Fn730(m, l0, b+128, b+112)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto b
B:
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = t
	if ak&-129 == 67 {
		aS = *(*int64)(unsafe.Add(a, uint32(b)+472))
		*(*int64)(unsafe.Add(a, uint32(b)+456)) = aS
		aT = *(*int64)(unsafe.Add(a, uint32(b)+464))
		*(*int64)(unsafe.Add(a, uint32(b)+448)) = aT
		goto n
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aV
	Fn694(m, b+448, b+336)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto n
e:
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a2
	k = float64(0)
	al = b + 80
	bF = 0
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	b3 = *(*float64)(unsafe.Add(a, uint32(al)))
	n = am + base.I32_trunc_sat_f64_u(b3)
	bG = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o = *(*int32)(unsafe.Add(a, uint32(n)+8))
	p = *(*int32)(unsafe.Add(a, uint32(am+(bG-o)+-4)))
	if p < bF {
		d = k
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(n)))
	if -1 < an {
		I = an
		goto w
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(al)+8))
	i = base.I32_wrap_i64(a3)
	if 83 <= i {
		goto J
	}
	j = 1
g:
	G = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if -1 < G {
		goto K
	}
	if p < o {
		d = k
		goto c
	}
	v = base.F64_floor(base.F64_div(base.F64_convert_i32_s(p-o), base.F64_convert_i32_u(j)))
	if base.F64_gt(v, float64(-2.147483649e+09)) == 0 {
		goto x
	}
	if base.F64_lt(v, float64(2.147483648e+09)) == 0 {
		goto x
	}
	H = base.I32_trunc_sat_f64_s(v)
L:
	if H < 0 {
		d = k
		goto c
	}
	I = H
w:
	d = base.F64_convert_i32_u(I)
c:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto y
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto y
	}
	aq = base.I32_trunc_sat_f64_s(d)
M:
	O = base.F64_convert_i32_u(base.F64_ge(u, k) & base.F64_lt(u, base.F64_convert_i32_s(aq)))
	goto p
o:
	if base.F64_ne(base.F64_sub(c, base.F64_trunc(c)), float64(0)) != 0 {
		O = av
		goto p
	}
	goto e
J:
	if !(85 <= uint32(i)) {
		j = 2
		goto g
	}
	if !(87 <= uint32(i)) {
		j = 4
		goto g
	}
	if i == 90 {
		goto N
	}
	ao = 8
O:
	if i == 89 {
		goto P
	}
	ap = ao
Q:
	j = ap
	goto g
N:
	ao = 4
	goto O
P:
	ap = 2
	goto Q
x:
	bH = Fn1747(m, v)
	a = m.M
	H = bH
	goto L
K:
	if G*j+o <= p {
		I = G
		goto w
	}
	d = k
	goto c
y:
	bI = Fn1747(m, d)
	a = m.M
	aq = bI
	goto M
q:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
D:
	if ab == 0 {
		goto r
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a9
	J = b + 272
	C = *(*int64)(unsafe.Add(a, uint32(J)+8))
	if C != 1 {
		goto R
	}
	az = *(*float64)(unsafe.Add(a, uint32(J)))
	aA = float64(0)
	q = base.F64_gt(az, aA) | base.F64_lt(az, aA)
h:
	if q == 0 {
		goto r
	}
	goto q
R:
	P = *(*float64)(unsafe.Add(a, uint32(J)))
	if C&-129 == 67 {
		bK = 0
		bL = *(*int32)(unsafe.Add(a, _consts[0]))
		bM = *(*int32)(unsafe.Add(a, uint32(bL+base.I32_trunc_sat_f64_u(P))))
		q = base.B2i32(bM != bK)
		goto h
	}
	if C == 4 {
		q = base.F64_ne(P, float64(0))
		goto h
	}
	q = base.B2i32(base.I32_trunc_sat_f64_u(P) != 0)
	goto h
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
S:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
t:
	Fn714(m, b+464, base.I32_wrap_i64(l))
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto G
s:
	b6 = *(*float64)(unsafe.Add(a, uint32(b)+464))
	as = bN + base.I32_trunc_sat_f64_u(b6)
	bg = int64(*(*uint8)(unsafe.Add(a, uint32(as)+5)))
	bR = *(*int32)(unsafe.Add(a, uint32(as)+8))
	D = bg
	aB = base.F64_convert_i32_s(bR)
	goto F
E:
	be = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bf
	Fn797(m, b+464, b+240)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+472))
	if bQ != 7 {
		goto t
	}
	goto s
H:
	if e == 0 {
		goto i
	}
	y = *(*float64)(unsafe.Add(a, uint32(l1)))
	au = base.I32_trunc_sat_f64_u(y)
	if au == base.I32_trunc_sat_f64_u(w) {
		goto i
	}
	if base.B2i32(e == 7)&base.B2i32(au == 0) != 0 {
		goto i
	}
	br = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bu
	Fn821(m, b+384, b+224, b+208)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if 1 < uint64(ah+-1) {
		goto T
	}
	aC = *(*float64)(unsafe.Add(a, uint32(b)+384))
	aD = float64(0)
	if base.F64_gt(aC, aD)|base.F64_lt(aC, aD) != 1 {
		l = e
		w = y
		goto f
	}
U:
	goto S
I:
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = x
	if at&-129 == 67 {
		bl = *(*int64)(unsafe.Add(a, uint32(b)+472))
		*(*int64)(unsafe.Add(a, uint32(b)+456)) = bl
		bm = *(*int64)(unsafe.Add(a, uint32(b)+464))
		*(*int64)(unsafe.Add(a, uint32(b)+448)) = bm
		goto v
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bo
	Fn694(m, b+448, b+144)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto v
T:
	if ah == 0 {
		l = e
		w = y
		goto f
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bw
	K = b + 192
	F = *(*int64)(unsafe.Add(a, uint32(K)+8))
	if F != 1 {
		goto V
	}
	aE = *(*float64)(unsafe.Add(a, uint32(K)))
	aF = float64(0)
	r = base.F64_gt(aE, aF) | base.F64_lt(aE, aF)
j:
	if r == 0 {
		l = e
		w = y
		goto f
	}
	goto U
V:
	R = *(*float64)(unsafe.Add(a, uint32(K)))
	if F&-129 == 67 {
		bX = 0
		bY = *(*int32)(unsafe.Add(a, _consts[0]))
		bZ = *(*int32)(unsafe.Add(a, uint32(bY+base.I32_trunc_sat_f64_u(R))))
		r = base.B2i32(bZ != bX)
		goto j
	}
	if F == 4 {
		r = base.F64_ne(R, float64(0))
		goto j
	}
	r = base.B2i32(base.I32_trunc_sat_f64_u(R) != 0)
	goto j
}
func Fn655(m *base.Module) int32 {
	b := m.M
	var ah, a, l, ai, n, o, p, j, d, aj, ak, al, c, k, q, r int32
	var s, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA int32
	var aB, aC, aD, t int32
	var u, v, w, x, y, aE, z, A, e, f, aF, aG, B, C, g, h int64
	var aH, aI, D, E, F, G, aJ, aK, H, I, J, K, aL, aM, L, N int64
	var O, P, aN, aO, Q, R, aP, aQ, aR, aS, S, T, U, V, aT, aU int64
	var W, X, Y, Z, aV, aW, aa, i, ab, aX, aY, ac, ad, ae, aZ, a0 int64
	var a1, a2, a3, af, ag, a4, a5, a6, a7 int64
	ah = m.G0
	a = ah - 1088
	m.G0 = a
	l = *(*int32)(unsafe.Add(b, _consts[135]))
	if l != 0 {
		t = l
		goto b
	}
	ai = *(*int32)(unsafe.Add(b, _consts[0]))
	n = int32(*(*uint8)(unsafe.Add(b, _consts[136])))
	o = 7
	p = int32(*(*uint16)(unsafe.Add(b, uint32(n<<1)+uint32(_consts[3]))))
	j = n * 12
	d = *(*int32)(unsafe.Add(b, uint32(j)+uint32(_consts[4])))
	aj = *(*int32)(unsafe.Add(b, uint32(j)+uint32(_consts[5])))
	if uint32(aj) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(j)+uint32(_consts[4]))) = d + p
	ak = *(*int32)(unsafe.Add(b, _consts[6]))
	*(*uint8)(unsafe.Add(b, uint32(ak+int32(uint32(d)>>4)))) = uint8(o)
	c = d
d:
	k = ai + c
	*(*int32)(unsafe.Add(b, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(k))) = 281474977759232
	q = c + 16
	r = 2147483647
	if uint32(q) < uint32(r) {
		goto e
	}
	s = r
f:
	*(*int32)(unsafe.Add(b, uint32(k)+12)) = s
	*(*int32)(unsafe.Add(b, _consts[135])) = c
	*(*float64)(unsafe.Add(b, uint32(a)+992)) = base.F64_convert_i32_u(c)
	u = 4657548847445180416
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = u
	v = 4678183382163652608
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = v
	w = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = w
	x = 195
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = x
	y = 6
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = y
	aE = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = v
	Fn646(m, a+1072, a+608, a+592, a+576, 10)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	z = 4676042633024372736
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = z
	A = 195
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = A
	e = 4678181183140397056
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = e
	f = 6
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = f
	aF = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = aG
	Fn649(m, a+1072, a+560, a+544, a+528, a+512, 3)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	B = 4676044832047628288
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = B
	C = 195
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = C
	g = 4678181183140397056
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = g
	h = 6
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = h
	aH = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = aI
	Fn649(m, a+1072, a+496, a+480, a+464, a+448, 3)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	D = 4675934880884850688
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = D
	E = 195
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = E
	F = 4678182282652024832
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = F
	G = 6
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = G
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = aK
	Fn646(m, a+1072, a+432, a+416, a+400, 10)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	H = 4665016730421035008
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = H
	I = 195
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = I
	J = 4678177884605513728
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = J
	K = 6
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = K
	aL = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = aM
	Fn646(m, a+1072, a+384, a+368, a+352, 10)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	L = 4676056926675533824
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = L
	N = 195
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = N
	O = 4678180083628769280
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = O
	P = 6
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = P
	aN = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = aO
	Fn646(m, a+1072, a+336, a+320, a+304, 10)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	Q = 4678176785093885952
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = Q
	R = 6
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = R
	aP = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = aQ
	as = 0
	aR = *(*int64)(unsafe.Add(b, _consts[137]))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = aR
	aS = *(*int64)(unsafe.Add(b, _consts[138]))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = aS
	Fn646(m, a+1072, a+288, a+272, a+256, as)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	S = 4676061324722044928
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = S
	T = 195
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = T
	U = 4678178984117141504
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = U
	V = 6
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = V
	aT = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = aU
	Fn646(m, a+1072, a+240, a+224, a+208, 10)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	W = 4644055640749113344
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = W
	X = 195
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = X
	Y = 0
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = Y
	Z = 1
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = Z
	aV = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = aW
	Fn646(m, a+1072, a+192, a+176, a+160, 2)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aa = 4644337115725824000
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = aa
	i = 195
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = i
	ab = 0
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = i
	aX = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = aY
	Fn646(m, a+1072, a+144, a+128, a+112, 2)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = 4625196817309499392
	ax = *(*int32)(unsafe.Add(b, _consts[139]))
	if ax != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(b, _consts[139])) = 1
	ac = 4678099819279941632
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = ac
	ad = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = ad
	Fn797(m, a+1072, a+96)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = 4644477853214179328
	az = Fn655(m)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1024)) = base.F64_convert_i32_u(az)
	ae = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = ae
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = a3
	Fn498(m, a+1008, a+80, a+64, a+48, 0)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
g:
	af = 6
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = af
	ag = 4678099819279941632
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = ag
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = a7
	*(*int64)(unsafe.Add(b, uint32(a))) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = af
	Fn646(m, a+1072, a+32, a+16, a, 10)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(b, _consts[135]))
	t = aD
b:
	m.G0 = a + 1088
	return t
c:
	al = Fn1760(m, p, o)
	b = m.M
	c = al
	goto d
e:
	s = q
	goto f
a:
	return 0
}
func Fn662(m *base.Module) int32 {
	b := m.M
	var am, a, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA int32
	var aB, aC, aD, aE, aF int32
	var c, d, e, f, g, h, i, aG, aH, j, k, l, n, aI, aJ, o int64
	var p, q, r, aK, aL, s, t, u, v, aM, aN, w, x, y, z, aO int64
	var aP, A, B, C, D, aQ, aR, E, F, G, H, aS, aT, I, J, K int64
	var L, aU, aV, N, O, P, Q, aW, aX, R, S, T, U, aY, aZ, V int64
	var W, X, Y, a0, a1, Z, aa, ab, ac, a2, a3, ad, ae, af, ag, a4 int64
	var a5, ah, ai, aj, ak, a6, a7, al, a8, a9, ba, bb, bc int64
	am = m.G0
	a = am - 1264
	m.G0 = a
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = c
	an = *(*int32)(unsafe.Add(b, _consts[140]))
	if an != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[140])) = 1
	d = 4678104217326452736
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = d
	e = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = e
	Fn797(m, a+1248, a+720)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	f = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = f
	g = 4676195465140633600
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = g
	h = 4678263646512480256
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = h
	i = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = i
	aG = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = aH
	Fn498(m, a+1184, a+704, a+688, a+672, 10)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	j = 4676174574419705856
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = j
	k = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = k
	l = 4678280139186896896
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = l
	n = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = n
	aI = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = aJ
	Fn498(m, a+1184, a+656, a+640, a+624, 10)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	o = 4676279028024344576
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = o
	p = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = p
	q = 4678260347977596928
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = q
	r = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = r
	aK = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = aL
	Fn498(m, a+1184, a+608, a+592, a+576, 10)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	s = 4676281227047600128
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = s
	t = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = t
	u = 4678252651396202496
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = u
	v = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = v
	aM = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = aN
	Fn498(m, a+1184, a+560, a+544, a+528, 10)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	w = 4676283426070855680
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = w
	x = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = x
	y = 4678261447489224704
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = y
	z = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = z
	aO = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = aP
	Fn498(m, a+1184, a+512, a+496, a+480, 10)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	A = 4675536857675595776
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = A
	B = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = B
	C = 4678264746024108032
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = C
	D = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = D
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = aR
	Fn498(m, a+1184, a+464, a+448, a+432, 10)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	E = 4675530260605829120
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = E
	F = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = F
	G = 4678262547000852480
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = G
	H = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = H
	aS = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = aT
	Fn498(m, a+1184, a+416, a+400, a+384, 10)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	I = 4675521464512806912
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = I
	J = 195
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = J
	K = 4678257049442713600
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = K
	L = 6
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = L
	aU = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = aV
	Fn498(m, a+1184, a+368, a+352, a+336, 10)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	N = 4676284525582483456
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = N
	O = 195
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = O
	P = 4678258148954341376
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = P
	Q = 6
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = Q
	aW = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = aX
	Fn498(m, a+1184, a+320, a+304, a+288, 10)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	R = 4675510469396529152
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = R
	S = 195
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = S
	T = 4678255949931085824
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = T
	U = 6
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = U
	aY = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = aZ
	Fn498(m, a+1184, a+272, a+256, a+240, 10)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	V = 4676287824117366784
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = V
	W = 195
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = W
	X = 4678254850419458048
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = X
	Y = 6
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = Y
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = a1
	Fn498(m, a+1184, a+224, a+208, a+192, 10)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Z = 4676291122652250112
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = Z
	aa = 195
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = aa
	ab = 4678253750907830272
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = ab
	ac = 6
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = ac
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = a3
	Fn498(m, a+1184, a+176, a+160, a+144, 10)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	ad = 4675544554256990208
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = ad
	ae = 195
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = ae
	af = 4678259248465969152
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = af
	ag = 6
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = ag
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = a5
	Fn498(m, a+1184, a+128, a+112, a+96, 10)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	ah = 4675558847908151296
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = ah
	ai = 195
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = ai
	aj = 4678279039675269120
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = aj
	ak = 6
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = ak
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = a7
	Fn498(m, a+1184, a+80, a+64, a+48, 10)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = 4644477853214179328
	aD = Fn663(m)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+736)) = base.F64_convert_i32_u(aD)
	al = 7
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = al
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a))) = bc
	Fn498(m, a+1184, a+32, a+16, a, 0)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
b:
	m.G0 = a + 1264
	return 57272
a:
	return 0
}
func Fn663(m *base.Module) int32 {
	b := m.M
	var ap, a, h, aq, i, j, k, g, e, ar, as, at, d, c, l, n int32
	var o, p, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH int32
	var aI, aJ, aK, aL, aM, q int32
	var r, s, t, u, v, aN, w, x, y, z, aO, aP, A, B, C, f int64
	var D, aQ, aR, E, F, G, H, aS, aT, I, J, K, L, aU, aV, N int64
	var O, P, Q, aW, aX, R, S, T, U, aY, aZ, V, W, X, Y, a0 int64
	var a1, Z, aa, ab, ac, a2, a3, ad, ae, af, ag, a4, a5, ah, ai, aj int64
	var ak, a6, a7, al, am, a8, a9, an, ao, ba, bb, bc, bd int64
	_ = aJ
	ap = m.G0
	a = ap - 1072
	m.G0 = a
	h = *(*int32)(unsafe.Add(b, _consts[141]))
	if h != 0 {
		q = h
		goto b
	}
	aq = *(*int32)(unsafe.Add(b, _consts[0]))
	i = int32(*(*uint8)(unsafe.Add(b, _consts[136])))
	j = 7
	k = int32(*(*uint16)(unsafe.Add(b, uint32(i<<1)+uint32(_consts[3]))))
	g = i * 12
	e = *(*int32)(unsafe.Add(b, uint32(g)+uint32(_consts[4])))
	ar = *(*int32)(unsafe.Add(b, uint32(g)+uint32(_consts[5])))
	if uint32(ar) <= uint32(e) {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(g)+uint32(_consts[4]))) = e + k
	as = *(*int32)(unsafe.Add(b, _consts[6]))
	*(*uint8)(unsafe.Add(b, uint32(as+int32(uint32(e)>>4)))) = uint8(j)
	d = e
d:
	c = aq + d
	l = 0
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l
	*(*uint8)(unsafe.Add(b, uint32(c)+5)) = uint8(l)
	n = d + 16
	o = 2147483647
	if uint32(n) < uint32(o) {
		goto e
	}
	p = o
f:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = p
	*(*int32)(unsafe.Add(b, _consts[141])) = d
	au = 1
	*(*uint16)(unsafe.Add(b, uint32(c)+6)) = uint16(au)
	*(*int32)(unsafe.Add(b, uint32(c))) = 1048576
	av = 2
	*(*uint8)(unsafe.Add(b, uint32(c)+4)) = uint8(av)
	r = 4678272442605502464
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = r
	s = 4675899696512761856
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = s
	t = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = t
	*(*float64)(unsafe.Add(b, uint32(a)+1056)) = base.F64_convert_i32_u(d)
	u = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = u
	v = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = t
	aN = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = aN
	Fn646(m, a+1008, a+608, a+592, a+576, 10)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	w = 4675908492605784064
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = w
	x = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = x
	y = 4678274641628758016
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = y
	z = 6
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = z
	aO = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = aP
	Fn646(m, a+1008, a+560, a+544, a+528, 10)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	A = 4645040803167600640
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = A
	B = 195
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = B
	C = 4678270243582246912
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = C
	f = 6
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = f
	D = 4678271343093874688
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = f
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = aR
	Fn649(m, a+1008, a+512, a+496, a+480, a+464, 3)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	E = 4675922786256945152
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = E
	F = 195
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = F
	G = 4678273542117130240
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = G
	H = 6
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = H
	aS = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = aT
	Fn646(m, a+1008, a+448, a+432, a+416, 10)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	I = 4657548847445180416
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = I
	J = 195
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = J
	K = 4678276840652013568
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = K
	L = 6
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = L
	aU = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = aV
	Fn646(m, a+1008, a+400, a+384, a+368, 10)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	N = 4675934880884850688
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = N
	O = 195
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = O
	P = 4678275741140385792
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = P
	Q = 6
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = Q
	aW = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = aX
	Fn646(m, a+1008, a+352, a+336, a+320, 10)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	R = 4657584031817269248
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = R
	S = 195
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = S
	T = 4678277940163641344
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = T
	U = 6
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = U
	aY = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = aZ
	Fn646(m, a+1008, a+304, a+288, a+272, 10)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	V = 4675946975512756224
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = V
	W = 195
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = W
	X = 4678265845535735808
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = X
	Y = 6
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = Y
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = a1
	Fn646(m, a+1008, a+256, a+240, a+224, 10)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Z = 4675950274047639552
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = Z
	aa = 195
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = aa
	ab = 4678266945047363584
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = ab
	ac = 6
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = ac
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = a3
	Fn646(m, a+1008, a+208, a+192, a+176, 10)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	ad = 4675953572582522880
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = ad
	ae = 195
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = ae
	af = 4678268044558991360
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = af
	ag = 6
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = ag
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = a5
	Fn646(m, a+1008, a+160, a+144, a+128, 10)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	ah = 4675956871117406208
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = ah
	ai = 195
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = ai
	aj = 4678269144070619136
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = aj
	ak = 6
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = ak
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = a7
	Fn646(m, a+1008, a+112, a+96, a+80, 10)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	al = 0
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = al
	am = 7
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = am
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = a9
	Fn816(m, a+1008, a+64, a+48)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = 4625196817309499392
	aI = *(*int32)(unsafe.Add(b, _consts[140]))
	if aI != 0 {
		goto g
	}
	aJ = Fn662(m)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
g:
	an = 6
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = an
	ao = 4678104217326452736
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = ao
	ba = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = bd
	*(*int64)(unsafe.Add(b, uint32(a))) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = an
	Fn646(m, a+1008, a+32, a+16, a, 10)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(b, _consts[141]))
	q = aM
b:
	m.G0 = a + 1072
	return q
c:
	at = Fn1760(m, k, j)
	b = m.M
	d = at
	goto d
e:
	p = n
	goto f
a:
	return 0
}
func Fn670(m *base.Module) int32 {
	b := m.M
	var at, a, g, au, h, i, j, e, d, av, aw, ax, c, f, k, l int32
	var n, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM int32
	var o int32
	var p, q, r, s, t, aN, u, v, w, x, aO, aP, y, z, A, B int64
	var aQ, aR, C, D, E, F, aS, aT, G, H, I, J, aU, aV, K, L int64
	var N, O, aW, aX, P, Q, R, S, aY, aZ, T, U, V, W, a0, a1 int64
	var X, Y, Z, aa, a2, a3, ab, ac, ad, ae, a4, a5, af, ag, ah, ai int64
	var a6, a7, aj, ak, al, am, a8, a9, an, ao, ap, aq, ba, bb, ar, as int64
	var bc, bd, be, bf int64
	at = m.G0
	a = at - 1136
	m.G0 = a
	g = *(*int32)(unsafe.Add(b, _consts[142]))
	if g != 0 {
		o = g
		goto b
	}
	au = *(*int32)(unsafe.Add(b, _consts[0]))
	h = int32(*(*uint8)(unsafe.Add(b, _consts[136])))
	i = 7
	j = int32(*(*uint16)(unsafe.Add(b, uint32(h<<1)+uint32(_consts[3]))))
	e = h * 12
	d = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[4])))
	av = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[5])))
	if uint32(av) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[4]))) = d + j
	aw = *(*int32)(unsafe.Add(b, _consts[6]))
	*(*uint8)(unsafe.Add(b, uint32(aw+int32(uint32(d)>>4)))) = uint8(i)
	c = d
d:
	f = au + c
	*(*int32)(unsafe.Add(b, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(f))) = 281474977759232
	k = c + 16
	l = 2147483647
	if uint32(k) < uint32(l) {
		goto e
	}
	n = l
f:
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = n
	*(*int32)(unsafe.Add(b, _consts[142])) = c
	*(*float64)(unsafe.Add(b, uint32(a)+1120)) = base.F64_convert_i32_u(c)
	p = 4663626947723526144
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = p
	q = 4678795810140323840
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = q
	r = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = r
	s = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = s
	t = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = t
	aN = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = q
	Fn646(m, a+1072, a+656, a+640, a+624, 10)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	u = 4663635743816548352
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = u
	v = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = v
	w = 4678803506721718272
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = w
	x = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = x
	aO = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = aP
	Fn646(m, a+1072, a+608, a+592, a+576, 10)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	y = 4675509369884901376
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = y
	z = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = z
	A = 4678799108675207168
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = A
	B = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = B
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = aR
	Fn646(m, a+1072, a+560, a+544, a+528, 10)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	C = 4675510469396529152
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = C
	D = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = D
	E = 4678793611117068288
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = E
	F = 6
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = F
	aS = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = aT
	Fn646(m, a+1072, a+512, a+496, a+480, 10)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	G = 4675518165977923584
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = G
	H = 195
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = H
	I = 4678794710628696064
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = I
	J = 6
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = J
	aU = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = aV
	Fn646(m, a+1072, a+464, a+448, a+432, 10)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	K = 4675521464512806912
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = K
	L = 195
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = L
	N = 4678796909651951616
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = N
	O = 6
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = O
	aW = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = aX
	Fn646(m, a+1072, a+416, a+400, a+384, 10)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	P = 4675530260605829120
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = P
	Q = 195
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = Q
	R = 4678800208186834944
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = R
	S = 6
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = S
	aY = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = aZ
	Fn646(m, a+1072, a+368, a+352, a+336, 10)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	T = 4675536857675595776
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = T
	U = 195
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = U
	V = 4678802407210090496
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = V
	W = 6
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = W
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = a1
	Fn646(m, a+1072, a+320, a+304, a+288, 10)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	X = 4675544554256990208
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = X
	Y = 195
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = Y
	Z = 4678798009163579392
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = Z
	aa = 6
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = aa
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = a3
	Fn646(m, a+1072, a+272, a+256, a+240, 10)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	ab = 4675558847908151296
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = ab
	ac = 195
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = ac
	ad = 4678804606233346048
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = ad
	ae = 6
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = ae
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = a5
	Fn646(m, a+1072, a+224, a+208, a+192, 10)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	af = 4675562146443034624
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = af
	ag = 195
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = ag
	ah = 4678801307698462720
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = ah
	ai = 6
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = ai
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = a7
	Fn646(m, a+1072, a+176, a+160, a+144, 10)
	b = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aj = 4665016730421035008
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = aj
	ak = 195
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = ak
	al = 4678791412093812736
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = al
	am = 6
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = am
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = a9
	Fn646(m, a+1072, a+128, a+112, a+96, 10)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	an = 4664867196839657472
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = an
	ao = 195
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = ao
	ap = 4678792511605440512
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = ap
	aq = 6
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = aq
	ba = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = bb
	Fn646(m, a+1072, a+80, a+64, a+48, 10)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	ar = 4675574241070940160
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = ar
	as = 195
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = as
	*(*int64)(unsafe.Add(b, uint32(a))) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = as
	bc = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = bd
	be = *(*int64)(unsafe.Add(b, _consts[143]))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = be
	bf = *(*int64)(unsafe.Add(b, _consts[144]))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = bf
	Fn646(m, a+1072, a+32, a+16, a, 2)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(b, _consts[142]))
	o = aM
b:
	m.G0 = a + 1136
	return o
c:
	ax = Fn1760(m, j, i)
	b = m.M
	c = ax
	goto d
e:
	n = k
	goto f
a:
	return 0
}
func Fn712(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bH, b, bI, bJ, bK, c, v, K, an, i, L, ao, ap, aq, ar, as int32
	var N, O, n, at, au, av, aw, P, w, o, ax, ay, az, Q, R, aA int32
	var aB, aC, aD, aE, S, x, aF, aG, bL, aH, y, T, bM, aI, U, aJ int32
	var aK, p, aL, aM, g, d, e, z, bN, V, q, aN, aO, aP, aQ, A int32
	var aR, bO, bP, aS, aT, r, W, bQ, aU, bR, aV, aW, bS, aX, B, bT int32
	var X, Y, C, aY, aZ, bU, D, Z, E, bV, a0, s, a1, a2, bW, a3 int32
	var a4, bX, a5, aa, bY, bZ, a6, ab, a7, a8, t, a9, b0, b1, ac, ad int32
	var ae, b2, ba, b3, j, b4, bb, b5, b6, b7, F, af, b8, b9, bc, bd int32
	var be, bf, bg, G, ca, ag, ah, cb, bh, bi, cc, H, bj, cd, bk, bl int32
	var ce, bm, bn, ai, cf, cg, I, J, bo, ch, ci, cj, ck, cl, cm, cn int32
	var co, k, bp, bq, cp, br, bs, bt, cq, bu, bv, cr, bw, bx, cs, ct int32
	var cu, by, cv, cw, aj, cx, cy, cz, ak, cA, cB, bz, cC, cD, cE int32
	var cF, cG, cH, cI, h, bA, bB, cJ, cK, cL, cM, bC, bD, cN, cO, bE int64
	var cP, cQ, cR, cS, cT, cU, cV, cW, al, cX, cY, bF int64
	var f, am, cZ, u, l, bG float64
	_ = cl
	bH = m.G0
	b = bH - 224
	m.G0 = b
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bI == 7 {
		goto p
	}
	cF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cG
	Fn797(m, b+208, b+160)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto f
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l1))) = cI
p:
	bK = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*float64)(unsafe.Add(a, uint32(l2)))
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	v = base.I32_wrap_i64(h)
	if v == 5 {
		g = bK
		goto g
	}
	K = base.I32_trunc_sat_f64_u(f)
	an = 2147483647
	if uint32(K) < uint32(an) {
		goto q
	}
	i = an
r:
	L = *(*int32)(unsafe.Add(a, uint32(c+K)))
	if v != 67 {
		goto s
	}
	ao = 1
	ap = L << (uint(ao) % 32)
	if ao <= ap {
		goto t
	}
	p = 374761393
e:
	aL = (int32(uint32(p)>>15) ^ p) * -2048144777
	aM = (int32(uint32(aL)>>13) ^ aL) * -1028477379
	g = int32(uint32(aM)>>16) ^ aM
g:
	am = *(*float64)(unsafe.Add(a, uint32(l1)))
	d = base.I32_trunc_sat_f64_u(am)
	if d == 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	e = c + d
	z = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	if z != 0 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bA
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = am
	bN = *(*int32)(unsafe.Add(a, uint32(e)))
	V = bN * 20
	q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aN = V + q
	if v != 5 {
		goto v
	}
	if V < 1 {
		goto a
	}
	aO = base.I32_trunc_sat_f64_u(f)
	aP = 2147483647
	if uint32(aO) < uint32(aP) {
		goto w
	}
	aQ = aP
x:
	A = q
y:
	aR = c + A
	bO = *(*int32)(unsafe.Add(a, uint32(aR+4)))
	if bO != aQ {
		goto z
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(aR+18))))
	if bP&255 == 5 {
		j = A
		goto c
	}
z:
	aS = A + 20
	if aS < aN {
		A = aS
		goto y
	}
a:
	cR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cU
	cf = Fn502(m, b+16, b, g, 14)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto f
	}
	k = cf
h:
	bp = c + d
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	al = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bG = *(*float64)(unsafe.Add(a, uint32(l3)))
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(bp)+6)))
	if cp != 0 {
		goto A
	}
	br = c + bq + k*20
	*(*uint8)(unsafe.Add(a, uint32(br)+17)) = uint8(al)
	*(*float64)(unsafe.Add(a, uint32(br)+8)) = bG
B:
	if uint32(base.I32_wrap_i64(al)) < 3 {
		goto b
	}
	if d == 0 {
		goto b
	}
	cq = 0
	bu = *(*int32)(unsafe.Add(a, _consts[49]))
	if bu == cq {
		goto b
	}
	bv = int32(uint32(d) >> 4)
	if uint32(d) < uint32(bu) {
		goto C
	}
	cr = *(*int32)(unsafe.Add(a, _consts[50]))
	bw = int32(uint32(d) >> 5)
	bx = cr + bw&134217472 + bw&224
	cX = *(*int64)(unsafe.Add(a, uint32(bx)))
	cY = *(*int64)(unsafe.Add(a, uint32(bx)+16))
	if cX&(int64(1)<<(uint(base.I64_extend_i32_u(bv))%64))&(cY^-1) == 0 {
		goto D
	}
C:
	cs = *(*int32)(unsafe.Add(a, _consts[51]))
	ct = 1
	*(*uint8)(unsafe.Add(a, uint32(cs+int32(uint32(d)>>9)))) = uint8(ct)
D:
	cu = *(*int32)(unsafe.Add(a, _consts[6]))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(cu+bv))))
	if by == 7 {
		goto b
	}
	if by == 246 {
		goto b
	}
	cv = 7
	cw = *(*int32)(unsafe.Add(a, _consts[145]))
	aj = int32(uint32(d) >> 13)
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(cw+aj))))
	switch cx + -1 {
	case 0:
		goto E
	case 1:
		goto F
	default:
	}
b:
	bF = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bF
	*(*int64)(unsafe.Add(a, uint32(l0))) = bF
	m.G0 = b + 224
	return
f:
	return
q:
	i = K
	goto r
s:
	S = L + i
	if L < 4 {
		y = i
		T = 374761393
		goto G
	}
	x = i
	aF = 374761393
H:
	aG = x + 4
	bL = *(*int32)(unsafe.Add(a, uint32(c+4+x)))
	aH = base.I32_rotl(bL*-1028477379+aF, int32(17)) * 668265263
	if x+8 <= S {
		x = aG
		aF = aH
		goto H
	}
	y = aG
	T = aH
G:
	if S == y {
		U = T
		goto I
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c+y)+4))
	aI = -1
	U = base.I32_rotl(bM&int32(int64(aI<<(uint((S-y)<<3)%32))^int64(aI))*-1028477379+T, int32(17)) * 668265263
I:
	aJ = (int32(uint32(U)>>15) ^ U) * -2048144777
	aK = (int32(uint32(aJ)>>13) ^ aJ) * -1028477379
	g = int32(uint32(aK)>>16) ^ aK
	goto g
t:
	aq = ap + i
	ar = 0
	as = ar
	N = ar
	O = 374761393
	n = i + 2
J:
	at = int32(*(*uint16)(unsafe.Add(a, uint32(c+n+2))))
	au = int32(int64(at&255<<(uint(N)%32)) | int64(as))
	av = N + 8
	if av != 32 {
		P = au
		w = av
		o = O
		goto K
	}
	aw = 0
	P = aw
	w = aw
	o = base.I32_rotl(au*-1028477379+O, int32(17)) * 668265263
K:
	ax = int32(uint32(at) >> 8)
	if ax == 0 {
		Q = P
		R = w
		goto L
	}
	ay = int32(int64(ax<<(uint(w)%32)) | int64(P))
	az = w + 8
	if az == 32 {
		goto M
	}
	Q = ay
	R = az
L:
	if aq <= n {
		goto N
	}
	aC = Q
	aD = R
	aE = o
O:
	as = aC
	N = aD
	O = aE
	n = n + 2
	goto J
N:
	if R == 0 {
		p = o
		goto e
	}
	p = base.I32_rotl(Q*-1028477379+o, int32(17)) * 668265263
	goto e
M:
	aA = base.I32_rotl(ay*-1028477379+o, int32(17)) * 668265263
	aB = 0
	if n < aq {
		aC = aB
		aD = aB
		aE = aA
		goto O
	}
	p = aA
	goto e
d:
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bA
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = am
	J = I + -1
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	if bo == 0 {
		goto P
	}
	ch = *(*int32)(unsafe.Add(a, _consts[146]))
	ci = *(*int32)(unsafe.Add(a, uint32(c+ch+bo*24)+8))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(c+ci+J*12+16))))
	if cj == 14 {
		k = J
		goto h
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cW
	Fn503(m, b+208, b+32)
	a = m.M
P:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ck&16 == 0 {
		goto Q
	}
	cl = 0
	cm = *(*int32)(unsafe.Add(a, _consts[147]))
	*(*int32)(unsafe.Add(a, _consts[147])) = cm + 1
Q:
	cn = *(*int32)(unsafe.Add(a, uint32(e)+12))
	co = 14
	*(*uint8)(unsafe.Add(a, uint32(c+cn+J*20)+16)) = uint8(co)
	k = J
	goto h
R:
	I = af + 1
	goto d
i:
	if ai != 0 {
		I = ai
		goto d
	}
	goto a
j:
	if base.F64_lt(l, float64(0)) != 0 {
		goto S
	}
	bm = 2147483647
T:
	if base.F64_ne(l, l) != 0 {
		goto U
	}
	bn = bm
V:
	ai = bn
	goto i
u:
	if v != 5 {
		goto W
	}
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if bb == 0 {
		goto a
	}
	b5 = 0
	b6 = *(*int32)(unsafe.Add(a, _consts[146]))
	b7 = *(*int32)(unsafe.Add(a, uint32(c+b6+z*24)+8))
	F = b7 + c + 17
	af = b5
X:
	b8 = *(*int32)(unsafe.Add(a, uint32(F+-5)))
	if b8 != base.I32_trunc_sat_f64_u(f) {
		goto Y
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if b9&255 == 5 {
		goto R
	}
Y:
	bc = af + 1
	if bb != bc {
		F = F + 12
		af = bc
		goto X
	}
	goto a
c:
	if j == 0 {
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	l = base.F64_add(base.F64_div(base.F64_convert_i32_s(j-b4), float64(20)), float64(1))
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto j
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto j
	}
	ai = base.I32_trunc_sat_f64_s(l)
	goto i
v:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aT&8 != 0 {
		goto Z
	}
	if V < 1 {
		goto a
	}
	r = q
aa:
	W = c + r
	bQ = *(*int32)(unsafe.Add(a, uint32(W)))
	if bQ != g {
		goto ab
	}
	aU = *(*int32)(unsafe.Add(a, uint32(W+4)))
	if aU == base.I32_trunc_sat_f64_u(f) {
		j = r
		goto c
	}
	bB = int64(*(*uint8)(unsafe.Add(a, uint32(W+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_s(aU)
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bB
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cK
	bR = Fn1850(m, b+64, b+48)
	a = m.M
	if bR != 0 {
		j = r
		goto c
	}
ab:
	aV = r + 20
	if aV < aN {
		r = aV
		goto aa
	}
	goto a
w:
	aQ = aO
	goto x
Z:
	if aT&32 == 0 {
		goto ac
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cM
	aW = b + 208
	bS = 0
	aX = *(*int32)(unsafe.Add(a, _consts[0]))
	cZ = *(*float64)(unsafe.Add(a, uint32(b+112)))
	B = aX + base.I32_trunc_sat_f64_u(cZ)
	bT = *(*int32)(unsafe.Add(a, uint32(B)+12))
	X = aX + bT
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X)+19)))
	C = Y & 31
	aY = *(*int32)(unsafe.Add(a, uint32(B)))
	aZ = int32(1) << (uint(Y) % 32)
	if aZ < 16 {
		D = bS
		goto k
	}
	if 15 < uint32(C) {
		goto ad
	}
	u = base.F64_convert_i32_u(int32(5) << (uint(C) % 32))
ae:
	if base.F64_gt(u, float64(-2.147483649e+09)) == 0 {
		goto l
	}
	if base.F64_lt(u, float64(2.147483648e+09)) == 0 {
		goto l
	}
	D = base.I32_trunc_sat_f64_s(u)
k:
	Z = int32(int64(X) + int64(int32(20)<<(uint(Y)%32)))
	if D == 0 {
		goto af
	}
	base.MemoryFill(m, Z, int32(0), D)
af:
	if aY < 1 {
		goto ag
	}
	E = 0
ah:
	bV = *(*int32)(unsafe.Add(a, uint32(X+E*20)))
	a0 = bV
ai:
	s = a0 & int32(int64(int32(2)<<(uint(C)%32))+int64(int32(-1)))
	if aZ < 32769 {
		goto aj
	}
	a1 = 2
	a2 = Z + int32(uint32(s)>>(uint(a1)%32))*20 + s<<(uint(a1)%32)&12
	bW = *(*int32)(unsafe.Add(a, uint32(a2)))
	if bW != 0 {
		goto m
	}
	a3 = E + 1
	*(*int32)(unsafe.Add(a, uint32(a2))) = a3
	aa = a3
ak:
	if aa != aY {
		E = aa
		goto ah
	}
ag:
	bC = 0
	*(*int64)(unsafe.Add(a, uint32(aW))) = bC
	*(*int64)(unsafe.Add(a, uint32(aW)+8)) = bC
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	bZ = bY & 223
	*(*uint8)(unsafe.Add(a, uint32(B)+4)) = uint8(bZ)
ac:
	a6 = c + q
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+19)))
	a7 = int32(int64(a6) + int64(int32(20)<<(uint(ab)%32)))
	a8 = g
al:
	t = a8 & int32(int64(int32(2)<<(uint(ab)%32))+int64(int32(-1)))
	if int32(1)<<(uint(ab)%32) < 32769 {
		goto am
	}
	a9 = 2
	b0 = *(*int32)(unsafe.Add(a, uint32(a7+int32(uint32(t)>>(uint(a9)%32))*20+t<<(uint(a9)%32)&12)))
	ac = b0
an:
	if ac == 0 {
		goto a
	}
	ad = q + -20 + ac*20
	ae = c + ad
	b2 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if b2 != g {
		goto ao
	}
	ba = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if ba == base.I32_trunc_sat_f64_u(f) {
		j = ad
		goto c
	}
	bD = int64(*(*uint8)(unsafe.Add(a, uint32(ae)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_s(ba)
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bD
	cN = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cO
	b3 = Fn1850(m, b+96, b+80)
	a = m.M
	if b3 != 0 {
		j = ad
		goto c
	}
ao:
	a8 = t + 1
	goto al
l:
	bU = Fn1747(m, u)
	a = m.M
	D = bU
	goto k
ad:
	u = base.F64_convert_i32_s(int32(10) << (uint(C) % 32))
	goto ae
ap:
	a5 = E + 1
	*(*uint16)(unsafe.Add(a, uint32(a4))) = uint16(a5)
	aa = a5
	goto ak
m:
	a0 = s + 1
	goto ai
aj:
	a4 = Z + s>>3*20 + s<<1&14
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(a4))))
	if bX == 0 {
		goto ap
	}
	goto m
am:
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(a7+t>>3*20+t<<1&14))))
	ac = b1
	goto an
W:
	if z == 1 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, _consts[146]))
	be = z * 24
	bf = bd + be
	bg = c + bf
	G = int32(*(*uint16)(unsafe.Add(a, uint32(bg)+6)))
	if 11 < uint32(G) {
		goto aq
	}
	if G == 0 {
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	ag = c + ca + 8
	ah = 0
ar:
	cb = *(*int32)(unsafe.Add(a, uint32(ag)))
	if cb == g {
		goto as
	}
	bh = ah + 1
	if G != bh {
		ag = ag + 12
		ah = bh
		goto ar
	}
	goto a
n:
	cd = *(*int32)(unsafe.Add(a, uint32(c+bj+be)+8))
	bk = c + cd + H*12
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	if bl == base.I32_trunc_sat_f64_u(f) {
		I = H
		goto d
	}
	bE = int64(*(*uint8)(unsafe.Add(a, uint32(bk+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_s(bl)
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bE
	cP = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cQ
	ce = Fn1850(m, b+144, b+128)
	a = m.M
	if ce == 0 {
		goto a
	}
	I = H
	goto d
as:
	H = ah + 1
	bj = bd
	goto n
aq:
	bi = Fn942(m, bf, G, g)
	a = m.M
	if bi == 0 {
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, _consts[146]))
	H = bi
	bj = cc
	goto n
S:
	bm = -2147483648
	goto T
U:
	bn = 0
	goto V
A:
	bs = c + bq
	bt = k << 3
	*(*float64)(unsafe.Add(a, uint32(bs+bt+k&-8+8))) = bG
	*(*uint8)(unsafe.Add(a, uint32(bs+k+bt&-64))) = uint8(al)
	goto B
o:
	cE = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(cE+int32(uint32(d)>>4)))) = uint8(cv)
	goto b
F:
	if d&8191 != 0 {
		goto b
	}
	goto o
E:
	cy = 0
	cz = *(*int32)(unsafe.Add(a, _consts[148]))
	ak = cz + aj*12
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+2)))
	if cA&8 == cy {
		bz = aj
		goto at
	}
	cB = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	bz = cB
at:
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(ak))))
	cD = base.I32_rem_u_s(d-bz<<13, cC)
	if cD == 0 {
		goto o
	}
	goto b
	goto b
}
func Fn721(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bt, bu, b, c, e, bv, n, af, ag, i, bw, bx, by, ah, bz, ai int32
	var C, aj, j, D, ak, al, am, an, E, o, ao, F, ap, aq, ar, as int32
	var u, G, p, at, au, av, H, I, aw, ax, ay, az, aA, J, aB, v int32
	var aC, bA, aD, K, w, bB, aE, L, aF, aG, q, aH, aI, N, O, bC int32
	var aJ, P, bD, Q, d, aK, bE, k, bF, bG, bH, aL, aM, R, aN, l int32
	var S, aO, aP, aQ, aR, T, r, aS, U, aT, aU, aV, aW, x, V, s int32
	var aX, aY, aZ, W, X, a0, a1, a2, a3, a4, Y, a5, y, a6, bI, a7 int32
	var Z, z, bJ, a8, aa, a9, ba, t, bb, bc, ab, A, bd, be, bf, bK int32
	var bg, bL, bh, bi, bM, bj, bk, bN, bO, bP, bl, bQ, bR, ac, bS, bT int32
	var bU, ad, bV, bW, bm, bX, bY, bZ int32
	var bn, f, bo, b0, b1, b2, bp, b3, b4, b5, b6, b7, b8, g, bq, ae int64
	var b9, ca, cb, br int64
	var cc, B, cd, bs, ce, cf, h float64
	bt = 0
	bn = 0
	bu = m.G0
	b = bu - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bn
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	cc = *(*float64)(unsafe.Add(a, uint32(l3)))
	e = c + base.I32_trunc_sat_f64_u(cc)
	bv = *(*int32)(unsafe.Add(a, uint32(e)))
	if bv != 0 {
		goto o
	}
	Q = 1
p:
	*(*int32)(unsafe.Add(a, uint32(c+l2))) = Q
	ce = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*uint16)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(ce))+6)) = uint16(Q)
a:
	br = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = br
	*(*int64)(unsafe.Add(a, uint32(l0))) = br
	m.G0 = b + 112
	return
q:
	cf = *(*float64)(unsafe.Add(a, uint32(l1)))
	d = base.I32_trunc_sat_f64_u(cf)
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(c+d))))
	b7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = b8
	bE = Fn524(m, b)
	a = m.M
	if aK == 0 {
		goto r
	}
	k = 0
s:
	bF = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(bF) <= uint32(k) {
		goto c
	}
	bG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(bG) <= uint32(k) {
		goto c
	}
	bH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = *(*int64)(unsafe.Add(a, uint32(c+bH+k<<3)))
	if g == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(g) {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = g
d:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ae
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b9
	h = *(*float64)(unsafe.Add(a, uint32(b)+96))
	aM = base.I32_wrap_i64(ae)
	if aM == 5 {
		ab = 0
		goto i
	}
	R = base.I32_trunc_sat_f64_u(h)
	aN = 2147483647
	if uint32(R) < uint32(aN) {
		goto u
	}
	l = aN
v:
	S = *(*int32)(unsafe.Add(a, uint32(c+R)))
	if aM != 67 {
		goto w
	}
	aO = 1
	aP = S << (uint(aO) % 32)
	if aO <= aP {
		goto x
	}
	t = 374761393
e:
	bb = (int32(uint32(t)>>15) ^ t) * -2048144777
	bc = (int32(uint32(bb)>>13) ^ bb) * -1028477379
	ab = int32(uint32(bc)>>16) ^ bc
i:
	A = c + bE + k*20
	*(*int32)(unsafe.Add(a, uint32(A))) = ab
	if base.F64_gt(h, float64(-2.147483649e+09)) == 0 {
		goto j
	}
	if base.F64_lt(h, float64(2.147483648e+09)) == 0 {
		goto j
	}
	bf = base.I32_trunc_sat_f64_s(h)
y:
	*(*uint8)(unsafe.Add(a, uint32(A)+18)) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = bf
	bK = 14
	*(*uint8)(unsafe.Add(a, uint32(A)+16)) = uint8(bK)
	bg = k + 1
	if bg != aK {
		k = bg
		goto s
	}
r:
	if d == 0 {
		goto a
	}
	bL = 0
	bh = *(*int32)(unsafe.Add(a, _consts[49]))
	if bh == bL {
		goto a
	}
	bi = int32(uint32(d) >> 4)
	if uint32(d) < uint32(bh) {
		goto z
	}
	bM = *(*int32)(unsafe.Add(a, _consts[50]))
	bj = int32(uint32(d) >> 5)
	bk = bM + bj&134217472 + bj&224
	ca = *(*int64)(unsafe.Add(a, uint32(bk)))
	cb = *(*int64)(unsafe.Add(a, uint32(bk)+16))
	if ca&(int64(1)<<(uint(base.I64_extend_i32_u(bi))%64))&(cb^-1) == 0 {
		goto A
	}
z:
	bN = *(*int32)(unsafe.Add(a, _consts[51]))
	bO = 1
	*(*uint8)(unsafe.Add(a, uint32(bN+int32(uint32(d)>>9)))) = uint8(bO)
A:
	bP = *(*int32)(unsafe.Add(a, _consts[6]))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(bP+bi))))
	if bl == 7 {
		goto a
	}
	if bl == 246 {
		goto a
	}
	bQ = 7
	bR = *(*int32)(unsafe.Add(a, _consts[145]))
	ac = int32(uint32(d) >> 13)
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(bR+ac))))
	switch bS + -1 {
	case 0:
		goto B
	case 1:
		goto C
	default:
	}
b:
	goto a
o:
	n = bt
	af = 1
	B = float64(0)
D:
	if -1 < n {
		i = n
		goto E
	}
	if base.F64_gt(B, float64(0)) != 0 {
		goto F
	}
	ag = 0
G:
	i = ag
E:
	if 2147483646 < uint32(i) {
		goto k
	}
	if base.F64_ne(B, base.F64_convert_i32_u(i)) != 0 {
		goto k
	}
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(bw) <= uint32(i) {
		goto f
	}
	bx = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(bx) <= uint32(i) {
		goto f
	}
	by = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = *(*int64)(unsafe.Add(a, uint32(c+by+i<<3)))
	if f == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(f) {
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f
g:
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b4
I:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ai == 5 {
		N = 0
		goto l
	}
	cd = *(*float64)(unsafe.Add(a, uint32(b)+96))
	C = base.I32_trunc_sat_f64_u(cd)
	aj = 2147483647
	if uint32(C) < uint32(aj) {
		goto J
	}
	j = aj
K:
	D = *(*int32)(unsafe.Add(a, uint32(c+C)))
	if ai != 67 {
		goto L
	}
	ak = 1
	al = D << (uint(ak) % 32)
	if ak <= al {
		goto M
	}
	q = 374761393
h:
	aH = (int32(uint32(q)>>15) ^ q) * -2048144777
	aI = (int32(uint32(aH)>>13) ^ aH) * -1028477379
	N = int32(uint32(aI)>>16) ^ aI
l:
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b6
	O = Fn819(m, af, b+16, N, 14)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto m
	}
	if O == 0 {
		goto q
	}
	aJ = n + 1
	if aJ < n {
		goto N
	}
	P = aJ
O:
	bs = base.F64_convert_i32_s(P)
	bD = *(*int32)(unsafe.Add(a, uint32(e)))
	if base.F64_lt(bs, base.F64_convert_i32_u(bD)) != 0 {
		n = P
		af = O
		B = bs
		goto D
	}
	Q = O
	goto p
F:
	ag = -1
	goto G
f:
	bp = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bp
	goto g
k:
	bo = 1
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bo
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = B
	b0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bo
	Fn789(m, b+96, b+48, b+32)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto m
	}
	goto I
H:
	if f&4398046511104 != 0 {
		ah = b + 80
		*(*int64)(unsafe.Add(a, uint32(ah)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ah))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto g
m:
	return
J:
	j = C
	goto K
L:
	J = j + D
	if D < 4 {
		K = 374761393
		w = j
		goto P
	}
	aB = 374761393
	v = j
Q:
	aC = v + 4
	bA = *(*int32)(unsafe.Add(a, uint32(c+4+v)))
	aD = base.I32_rotl(bA*-1028477379+aB, int32(17)) * 668265263
	if v+8 <= J {
		aB = aD
		v = aC
		goto Q
	}
	K = aD
	w = aC
P:
	if J == w {
		L = K
		goto R
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c+w)+4))
	aE = -1
	L = base.I32_rotl(bB&int32(int64(aE<<(uint((J-w)<<3)%32))^int64(aE))*-1028477379+K, int32(17)) * 668265263
R:
	aF = (int32(uint32(L)>>15) ^ L) * -2048144777
	aG = (int32(uint32(aF)>>13) ^ aF) * -1028477379
	N = int32(uint32(aG)>>16) ^ aG
	goto l
M:
	am = j + al
	an = 0
	E = an
	o = j + 2
	ao = an
	F = 374761393
S:
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(c+o+2))))
	aq = int32(int64(ap&255<<(uint(E)%32)) | int64(ao))
	ar = E + 8
	if ar != 32 {
		u = ar
		G = aq
		p = F
		goto T
	}
	as = 0
	u = as
	G = as
	p = base.I32_rotl(aq*-1028477379+F, int32(17)) * 668265263
T:
	at = int32(uint32(ap) >> 8)
	if at == 0 {
		H = u
		I = G
		goto U
	}
	au = int32(int64(at<<(uint(u)%32)) | int64(G))
	av = u + 8
	if av == 32 {
		goto V
	}
	H = av
	I = au
U:
	if am <= o {
		goto W
	}
	ay = H
	az = I
	aA = p
X:
	E = ay
	o = o + 2
	ao = az
	F = aA
	goto S
W:
	if H == 0 {
		q = p
		goto h
	}
	q = base.I32_rotl(I*-1028477379+p, int32(17)) * 668265263
	goto h
V:
	aw = base.I32_rotl(au*-1028477379+p, int32(17)) * 668265263
	ax = 0
	if o < am {
		ay = ax
		az = ax
		aA = aw
		goto X
	}
	q = aw
	goto h
N:
	P = 2147483647
	goto O
c:
	bq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bq
	goto d
t:
	if g&4398046511104 != 0 {
		aL = b + 80
		*(*int64)(unsafe.Add(a, uint32(aL)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aL))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto d
u:
	l = R
	goto v
w:
	Y = S + l
	if S < 4 {
		Z = 374761393
		z = l
		goto Y
	}
	a5 = 374761393
	y = l
Z:
	a6 = y + 4
	bI = *(*int32)(unsafe.Add(a, uint32(c+4+y)))
	a7 = base.I32_rotl(bI*-1028477379+a5, int32(17)) * 668265263
	if y+8 <= Y {
		a5 = a7
		y = a6
		goto Z
	}
	Z = a7
	z = a6
Y:
	if Y == z {
		aa = Z
		goto aa
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c+z)+4))
	a8 = -1
	aa = base.I32_rotl(bJ&int32(int64(a8<<(uint((Y-z)<<3)%32))^int64(a8))*-1028477379+Z, int32(17)) * 668265263
aa:
	a9 = (int32(uint32(aa)>>15) ^ aa) * -2048144777
	ba = (int32(uint32(a9)>>13) ^ a9) * -1028477379
	ab = int32(uint32(ba)>>16) ^ ba
	goto i
x:
	aQ = aP + l
	aR = 0
	T = aR
	r = l + 2
	aS = aR
	U = 374761393
ab:
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(c+r+2))))
	aU = int32(int64(aT&255<<(uint(T)%32)) | int64(aS))
	aV = T + 8
	if aV != 32 {
		x = aV
		V = aU
		s = U
		goto ac
	}
	aW = 0
	x = aW
	V = aW
	s = base.I32_rotl(aU*-1028477379+U, int32(17)) * 668265263
ac:
	aX = int32(uint32(aT) >> 8)
	if aX == 0 {
		W = x
		X = V
		goto ad
	}
	aY = int32(int64(aX<<(uint(x)%32)) | int64(V))
	aZ = x + 8
	if aZ == 32 {
		goto ae
	}
	W = aZ
	X = aY
ad:
	if aQ <= r {
		goto af
	}
	a2 = W
	a3 = X
	a4 = s
ag:
	T = a2
	r = r + 2
	aS = a3
	U = a4
	goto ab
af:
	if W == 0 {
		t = s
		goto e
	}
	t = base.I32_rotl(X*-1028477379+s, int32(17)) * 668265263
	goto e
ae:
	a0 = base.I32_rotl(aY*-1028477379+s, int32(17)) * 668265263
	a1 = 0
	if r < aQ {
		a2 = a1
		a3 = a1
		a4 = a0
		goto ag
	}
	t = a0
	goto e
j:
	if base.F64_lt(h, float64(0)) != 0 {
		goto ah
	}
	bd = 2147483647
ai:
	if base.F64_ne(h, h) != 0 {
		goto aj
	}
	be = bd
ak:
	bf = be
	goto y
ah:
	bd = -2147483648
	goto ai
aj:
	be = 0
	goto ak
n:
	bZ = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(bZ+int32(uint32(d)>>4)))) = uint8(bQ)
	goto b
C:
	if d&8191 != 0 {
		goto b
	}
	goto n
B:
	bT = 0
	bU = *(*int32)(unsafe.Add(a, _consts[148]))
	ad = bU + ac*12
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+2)))
	if bV&8 == bT {
		bm = ac
		goto al
	}
	bW = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	bm = bW
al:
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(ad))))
	bY = base.I32_rem_u_s(d-bm<<13, bX)
	if bY == 0 {
		goto n
	}
	goto b
	goto b
}
func Fn724(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var a9, b, ba, X, bb, bc, bd, be, Y, bf, bg, i, Z, aa, bh, c int32
	var ab, ac, ad, bi, bj, s, d, n, E, F, j, ae, t, af, bk, bl int32
	var ag, ah, o, G, bm, ai, bn, aj, H, I, u, ak, al, am, v, J int32
	var w, bo, an, p, ao, ap, bp, aq, ar, bq, as, K, br, bs, at, L int32
	var au, av, q, aw, bt, bu, N, O, P, bv, ax, bw, k, bx, ay, by int32
	var bz, bA, x, Q, bB, bC, az, aA, aB, aC, aD, y, bD, R, S, bE int32
	var aE, aF, bF, z, aG, bG, aH, aI, bH, aJ, aK, T, U, bI, r, aL int32
	var aM, aN, aO, aP, bJ, bK, aQ, aR, bL, aS, aT, aU, bM, bN, aV, bO int32
	var bP, bQ, bR, bS, aW, aX int32
	var bT, bU, aY, bV, bW, bX, bY, bZ, b0, b1, V, aZ, b2, f, a0, A int64
	var b3, b4, b5, b6, a1, b7, b8, a2, b9, ca, a3, cb, cc, a4, cd, ce int64
	var cf, cg, ch, a5, a6, B int64
	var ci, cj, a7, C, ck, a8, g, cl, h, l, cm, W, D, e float64
	a9 = m.G0
	b = a9 - 256
	m.G0 = b
	bT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bU
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aY
	bV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bV
	X = base.I32_wrap_i64(aY)
	if X == 7 {
		goto f
	}
	if X != 33 {
		goto q
	}
	bW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bX
	Fn799(m, b+224, b+176)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+232))
	ci = *(*float64)(unsafe.Add(a, uint32(b)+224))
	V = bY
	a7 = ci
r:
	if base.I32_wrap_i64(V) == 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = V
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = a7
s:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aZ
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = b2
	C = *(*float64)(unsafe.Add(a, uint32(l2)))
	i = base.I32_trunc_sat_f64_u(C)
	Z = 2147483647
	if uint32(i) < uint32(Z) {
		goto t
	}
	aa = Z
u:
	bh = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	a0 = f & 4294967295
	ck = *(*float64)(unsafe.Add(a, uint32(b)+208))
	A = aZ
	a8 = ck
	ab = bh
v:
	g = float64(0)
	if A == 0 {
		e = g
		goto c
	}
	ac = base.I32_trunc_sat_f64_u(a8)
	if A != 7 {
		goto w
	}
	if ac == 0 {
		e = g
		goto c
	}
w:
	ad = base.I32_wrap_i64(A)
	if ad == 7 {
		goto x
	}
	if ad == 33 {
		e = g
		goto c
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b4
	Fn797(m, b+192, b+144)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
y:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if bj != 7 {
		e = g
		goto c
	}
	cl = *(*float64)(unsafe.Add(a, uint32(b)+192))
	s = base.I32_trunc_sat_f64_u(cl)
	if s == 0 {
		goto a
	}
	d = c + s
	n = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	if n != 0 {
		goto z
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	F = E * 20
	j = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ae = F + j
	if a0 != 5 {
		goto A
	}
	if F < 1 {
		goto a
	}
	t = j
B:
	af = c + t
	bk = *(*int32)(unsafe.Add(a, uint32(af+4)))
	if bk != aa {
		goto C
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(af+18))))
	if bl&255 == 5 {
		k = t
		goto d
	}
C:
	ag = t + 20
	if ag < ae {
		t = ag
		goto B
	}
a:
	aV = c + s
	a5 = int64(*(*uint8)(unsafe.Add(a, uint32(aV)+5)))
	if a5 == 0 {
		goto D
	}
	bO = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	B = a5
	D = base.F64_convert_i32_s(bO)
E:
	aW = base.I32_trunc_sat_f64_u(D)
	if base.B2i32(B != 7)|base.B2i32(aW != 0) != 1 {
		goto F
	}
	if aW == ac {
		e = g
		goto c
	}
F:
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = D
	aX = ab + 1
	if aX != 10000 {
		A = B
		a8 = D
		ab = aX
		goto v
	}
	e = g
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = e
	m.G0 = b + 256
	return
g:
	Fn714(m, b+240, ba)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto b
	}
	goto s
f:
	be = *(*int32)(unsafe.Add(a, _consts[0]))
	cj = *(*float64)(unsafe.Add(a, uint32(b)+240))
	Y = be + base.I32_trunc_sat_f64_u(cj)
	b1 = int64(*(*uint8)(unsafe.Add(a, uint32(Y)+5)))
	bf = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	V = b1
	a7 = base.F64_convert_i32_s(bf)
	goto r
q:
	bZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b0
	Fn797(m, b+240, b+160)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if bd != 7 {
		goto g
	}
	goto f
b:
	return
t:
	aa = i
	goto u
x:
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b6
	goto y
h:
	aM = aL & 65535
	if aM != 0 {
		goto G
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aO = r * 20
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(c+aN+aO+16))))
	if aP&1 == 0 {
		aR = aP
		goto i
	}
	aS = aO + 8
	aT = aN
H:
	aU = *(*int32)(unsafe.Add(a, uint32(c+aS+aT)+4))
	if aU == 0 {
		goto j
	}
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(aU)
	a4 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a4
	cd = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ch
	Fn1159(m, b+240, b+32, b+16, b)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto b
	}
	e = float64(1)
	goto c
e:
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	r = U + -1
	aL = bI
	goto h
k:
	if T == 0 {
		goto a
	}
	U = T
	goto e
l:
	if base.F64_lt(l, float64(0)) != 0 {
		goto I
	}
	aJ = 2147483647
J:
	if base.F64_ne(l, l) != 0 {
		goto K
	}
	aK = aJ
L:
	T = aK
	goto k
z:
	if a0 != 5 {
		goto M
	}
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if ay == 0 {
		goto a
	}
	by = 0
	bz = *(*int32)(unsafe.Add(a, _consts[146]))
	bA = *(*int32)(unsafe.Add(a, uint32(c+bz+n*24)+8))
	x = c + 17 + bA
	Q = by
N:
	bB = *(*int32)(unsafe.Add(a, uint32(x+-5)))
	if bB != i {
		goto O
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if bC&255 == 5 {
		r = Q
		aL = n
		goto h
	}
O:
	az = Q + 1
	if ay != az {
		x = x + 12
		Q = az
		goto N
	}
	goto a
d:
	if k == 0 {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(d)+12))
	l = base.F64_add(base.F64_div(base.F64_convert_i32_s(k-bx), float64(20)), float64(1))
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto l
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto l
	}
	T = base.I32_trunc_sat_f64_s(l)
	goto k
A:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ah&8 != 0 {
		goto P
	}
	if F < 1 {
		goto a
	}
	o = j
Q:
	G = c + o
	bm = *(*int32)(unsafe.Add(a, uint32(G)))
	if bm != l3 {
		goto R
	}
	ai = *(*int32)(unsafe.Add(a, uint32(G+4)))
	if ai == i {
		k = o
		goto d
	}
	a1 = int64(*(*uint8)(unsafe.Add(a, uint32(G+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_s(ai)
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a1
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b8
	bn = Fn1850(m, b+64, b+48)
	a = m.M
	if bn != 0 {
		k = o
		goto d
	}
R:
	aj = o + 20
	if aj < ae {
		o = aj
		goto Q
	}
	goto a
P:
	if ah&32 == 0 {
		goto S
	}
	H = c + j
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+19)))
	u = I & 31
	ak = int32(1) << (uint(I) % 32)
	if ak < 16 {
		v = 0
		goto m
	}
	if 15 < uint32(u) {
		goto T
	}
	h = base.F64_convert_i32_u(int32(5) << (uint(u) % 32))
U:
	if base.F64_gt(h, float64(-2.147483649e+09)) == 0 {
		goto n
	}
	if base.F64_lt(h, float64(2.147483648e+09)) == 0 {
		goto n
	}
	v = base.I32_trunc_sat_f64_s(h)
m:
	J = int32(int64(H) + int64(int32(20)<<(uint(I)%32)))
	if v == 0 {
		goto V
	}
	base.MemoryFill(m, J, int32(0), v)
V:
	if E < 1 {
		goto W
	}
	w = 0
X:
	bo = *(*int32)(unsafe.Add(a, uint32(H+w*20)))
	an = bo
Y:
	p = an & int32(int64(int32(2)<<(uint(u)%32))+int64(int32(-1)))
	if ak < 32769 {
		goto Z
	}
	ao = 2
	ap = J + int32(uint32(p)>>(uint(ao)%32))*20 + p<<(uint(ao)%32)&12
	bp = *(*int32)(unsafe.Add(a, uint32(ap)))
	if bp != 0 {
		goto o
	}
	aq = w + 1
	*(*int32)(unsafe.Add(a, uint32(ap))) = aq
	K = aq
aa:
	if K != E {
		w = K
		goto X
	}
W:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	bs = br & 223
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(bs)
S:
	at = c + j
	L = int32(*(*uint8)(unsafe.Add(a, uint32(at)+19)))
	au = int32(int64(at) + int64(int32(20)<<(uint(L)%32)))
	av = l3
ab:
	q = av & int32(int64(int32(2)<<(uint(L)%32))+int64(int32(-1)))
	if int32(1)<<(uint(L)%32) < 32769 {
		goto ac
	}
	aw = 2
	bt = *(*int32)(unsafe.Add(a, uint32(au+int32(uint32(q)>>(uint(aw)%32))*20+q<<(uint(aw)%32)&12)))
	N = bt
ad:
	if N == 0 {
		goto a
	}
	O = j + -20 + N*20
	P = c + O
	bv = *(*int32)(unsafe.Add(a, uint32(P)))
	if bv != l3 {
		goto ae
	}
	ax = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if ax == i {
		k = O
		goto d
	}
	a2 = int64(*(*uint8)(unsafe.Add(a, uint32(P)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_s(ax)
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a2
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ca
	bw = Fn1850(m, b+96, b+80)
	a = m.M
	if bw != 0 {
		k = O
		goto d
	}
ae:
	av = q + 1
	goto ab
n:
	if base.F64_lt(h, float64(0)) != 0 {
		goto af
	}
	al = 2147483647
ag:
	if base.F64_ne(h, h) != 0 {
		goto ah
	}
	am = al
ai:
	v = am
	goto m
T:
	h = base.F64_convert_i32_s(int32(10) << (uint(u) % 32))
	goto U
af:
	al = -2147483648
	goto ag
ah:
	am = 0
	goto ai
aj:
	as = w + 1
	*(*uint16)(unsafe.Add(a, uint32(ar))) = uint16(as)
	K = as
	goto aa
o:
	an = p + 1
	goto Y
Z:
	ar = J + p>>3*20 + p<<1&14
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(ar))))
	if bq == 0 {
		goto aj
	}
	goto o
ac:
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(au+q>>3*20+q<<1&14))))
	N = bu
	goto ad
M:
	if n == 1 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, _consts[146]))
	aB = n * 24
	aC = aA + aB
	aD = c + aC
	y = int32(*(*uint16)(unsafe.Add(a, uint32(aD)+6)))
	if 11 < uint32(y) {
		goto ak
	}
	if y == 0 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	R = c + bD + 8
	S = 0
al:
	bE = *(*int32)(unsafe.Add(a, uint32(R)))
	if bE == l3 {
		goto am
	}
	aE = S + 1
	if y != aE {
		R = R + 12
		S = aE
		goto al
	}
	goto a
p:
	bG = *(*int32)(unsafe.Add(a, uint32(c+aG+aB)+8))
	aH = c + bG + z*12
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if aI == i {
		U = z
		goto e
	}
	a3 = int64(*(*uint8)(unsafe.Add(a, uint32(aH+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_s(aI)
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a3
	cb = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cc
	bH = Fn1850(m, b+128, b+112)
	a = m.M
	if bH == 0 {
		goto a
	}
	U = z
	goto e
am:
	z = S + 1
	aG = aA
	goto p
ak:
	aF = Fn942(m, aC, y, l3)
	a = m.M
	if aF == 0 {
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, _consts[146]))
	z = aF
	aG = bF
	goto p
I:
	aJ = -2147483648
	goto J
K:
	aK = 0
	goto L
j:
	cm = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.F64_eq(cm, float64(0)) != 0 {
		e = float64(1)
		goto c
	}
	Fn1758(m, 42, 3320)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
an:
	bL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aS = r<<3 + r&-8 + 8
	aT = bL
	goto H
i:
	if aR&8 != 0 {
		e = g
		goto c
	}
	goto j
G:
	bJ = *(*int32)(unsafe.Add(a, _consts[146]))
	bK = *(*int32)(unsafe.Add(a, uint32(c+bJ+aM*24)+8))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(c+bK+r*12+16))))
	if aQ&1 != 0 {
		goto an
	}
	aR = aQ
	goto i
D:
	bP = Fn663(m)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto b
	}
	if bP == s {
		W = float64(0)
		goto ao
	}
	bR = Fn663(m)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto b
	}
	W = base.F64_convert_i32_u(bR)
ao:
	a6 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a6
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = W
	B = a6
	D = W
	goto E
}
func Fn800(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, d, X, i, t, e, u, Y, Z, v, w, aa, ab, k, x, ac int64
	var ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as int64
	var at, au, l, av, aw, n, ax, ay, az, aA, y, z, aB, aC, A, B int64
	var aD, aE, C, D, aF, aG, E, F, aH, aI, G, aJ, aK, H, aL, aM int64
	var aN, aO, I, J, aP, aQ int64
	var aR, b, o, f, aS, aT, aU, K, aV, aW, aX, L, aY, aZ, a0, p int32
	var a1, a2, a3, j, a4, a5, a6, a7, a8, a9, ba, N, O, P, bb, Q int32
	var R, S, bc, bd, be, bf, bg, bh, bi, bj int32
	var bk, bl, q, T, r, U, V, W, s, bm, bn, g, h, bo, bp, bq float64
	c = 0
	aR = m.G0
	b = aR - 688
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	bk = *(*float64)(unsafe.Add(a, uint32(l1)))
	f = o + base.I32_trunc_sat_f64_u(bk)
	aS = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(aS) < 2 {
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(aT) < 2 {
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = *(*int64)(unsafe.Add(a, uint32(o+aU)+8))
	if d == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(d) {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = d
m:
	aW = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aW != 0 {
		goto n
	}
o:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = t
d:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = Z
	v = 4663635743816548352
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = v
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = w
	aa = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = w
	Fn723(m, b+672, b+448, b+432)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+672))
	k = *(*int64)(unsafe.Add(a, uint32(b)+680))
	x = k & 4294967295
	if x != 0 {
		goto f
	}
	if base.I32_trunc_sat_f64_u(T) != 0 {
		goto f
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	Fn500(m, l0, b+48, b+32, b+16, b)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
g:
	m.G0 = b + 688
	return
p:
	Fn1758(m, 42, 46040)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aA
	Fn809(m, b+560, b+304, b+288)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+568))
	if a7 != 0 {
		goto q
	}
	bm = *(*float64)(unsafe.Add(a, uint32(b)+560))
	if base.I32_trunc_sat_f64_u(bm) == 0 {
		goto b
	}
q:
	y = 4663609355537481728
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = y
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = z
	aB = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = z
	Fn807(m, b+672, b+272, b+256, 378559351)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+680))
	if a9 != 2 {
		goto b
	}
	bn = *(*float64)(unsafe.Add(a, uint32(b)+672))
	if base.I32_trunc_sat_f64_u(bn) != 0 {
		goto b
	}
	A = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = A
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = B
	aD = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = B
	Fn616(m, b+672, b+240, b+224)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	g = *(*float64)(unsafe.Add(a, uint32(b)+672))
	if base.F64_gt(g, float64(-2.147483649e+09)) == 0 {
		goto i
	}
	if base.F64_lt(g, float64(2.147483648e+09)) == 0 {
		goto i
	}
	P = base.I32_trunc_sat_f64_s(g)
r:
	C = 4663574171165392896
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = C
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = D
	aF = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = D
	Fn616(m, b+640, b+208, b+192)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+640))
	if base.F64_gt(h, float64(-2.147483649e+09)) == 0 {
		goto j
	}
	if base.F64_lt(h, float64(2.147483648e+09)) == 0 {
		goto j
	}
	S = base.I32_trunc_sat_f64_s(h)
s:
	if S|P == 0 {
		goto t
	}
	E = 4663574171165392896
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = E
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = F
	aH = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = F
	Fn807(m, b+672, b+176, b+160, 1217607948)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)+680))
	if bd != 2 {
		goto b
	}
	bo = *(*float64)(unsafe.Add(a, uint32(b)+672))
	if base.I32_trunc_sat_f64_u(bo) != 0 {
		goto b
	}
	G = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = G
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aK
	H = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = G
	Fn807(m, b+544, b+144, b+128, 344506837)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aO
	Fn607(m, b+672, b+112, b+96)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bp = *(*float64)(unsafe.Add(a, uint32(b)+672))
	if base.F64_ne(bp, float64(0)) != 0 {
		goto b
	}
	Fn1758(m, 42, 45952)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn1758(m, 42, 45880)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn1758(m, 42, 7248)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e = *(*int64)(unsafe.Add(a, uint32(o+aX)))
	if e != 0 {
		goto v
	}
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = u
	goto d
l:
	if d&4398046511104 == 0 {
		goto w
	}
	K = b + 672
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(K))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
	X = *(*int64)(unsafe.Add(a, uint32(b)+680))
	bl = *(*float64)(unsafe.Add(a, uint32(b)+672))
	i = X
	q = bl
x:
	if i == 0 {
		goto c
	}
	if i != 7 {
		goto y
	}
	if base.I32_trunc_sat_f64_u(q) == 0 {
		goto c
	}
y:
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = q
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	if aV == 0 {
		goto o
	}
	goto m
w:
	i = int64(uint64(d)>>43) & 255
	q = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto x
v:
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(b)+680)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+672)) = e
		goto d
	}
	if e&4398046511104 != 0 {
		L = b + 672
		*(*int64)(unsafe.Add(a, uint32(L)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(L))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto d
a:
	return
f:
	if x != 6 {
		goto u
	}
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = k
	ak = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = k
	am = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = au
	Fn1697(m, b+672, b+416, b+400, b+384, b+368, b+352, b+336)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+672))
	l = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = r
	if 1 < uint64(l+-1) {
		goto z
	}
	U = float64(0)
	if base.F64_gt(r, U)|base.F64_lt(r, U) == 1 {
		goto h
	}
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto g
z:
	if l == 0 {
		goto k
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aw
	p = b + 320
	n = *(*int64)(unsafe.Add(a, uint32(p)+8))
	if n != 1 {
		goto A
	}
	V = *(*float64)(unsafe.Add(a, uint32(p)))
	W = float64(0)
	j = base.F64_gt(V, W) | base.F64_lt(V, W)
e:
	if j != 0 {
		goto h
	}
	goto k
A:
	s = *(*float64)(unsafe.Add(a, uint32(p)))
	if n&-129 == 67 {
		a1 = 0
		a2 = *(*int32)(unsafe.Add(a, _consts[0]))
		a3 = *(*int32)(unsafe.Add(a, uint32(a2+base.I32_trunc_sat_f64_u(s))))
		j = base.B2i32(a3 != a1)
		goto e
	}
	if n == 4 {
		j = base.F64_ne(s, float64(0))
		goto e
	}
	j = base.B2i32(base.I32_trunc_sat_f64_u(s) != 0)
	goto e
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto g
i:
	if base.F64_lt(g, float64(0)) != 0 {
		goto B
	}
	N = 2147483647
C:
	if base.F64_ne(g, g) != 0 {
		goto D
	}
	O = N
E:
	P = O
	goto r
B:
	N = -2147483648
	goto C
D:
	O = 0
	goto E
j:
	if base.F64_lt(h, float64(0)) != 0 {
		goto F
	}
	Q = 2147483647
G:
	if base.F64_ne(h, h) != 0 {
		goto H
	}
	R = Q
I:
	S = R
	goto s
F:
	Q = -2147483648
	goto G
H:
	R = 0
	goto I
t:
	I = 4663635743816548352
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = I
	J = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = J
	aP = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = J
	Fn807(m, b+672, b+80, b+64, 1512546099)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+680))
	if bi != 0 {
		goto b
	}
	bq = *(*float64)(unsafe.Add(a, uint32(b)+672))
	if base.I32_trunc_sat_f64_u(bq) == 0 {
		goto p
	}
	goto b
	goto b
}
func Fn872(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var al, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, am, y, bw, bx, by int64
	var an, z, bz, bA, bB, ao, ap, aq, A, bC, bD, bE, ar, B, bF, bG int64
	var bH, as, at, C, au, D, bI, bJ, bK, av, E, bL, bM, bN, aw, ax int64
	var bO, b, c, F, Q, h, ay, bP, G, H, az, aA, r, R, aB, aC int32
	var S, aD, aE, aF, e, aG, bQ, aH, aI, aJ, s, I, J, T, U, V int32
	var aK, aL, bR, aM, bS, W, aN, aO, bT, aP, f, bU, g, aQ, bV, aR int32
	var aS, i, t, u, bW, aT, bX, aU, X, bY, bZ, aV, aW, j, K, Y int32
	var Z, aa, aX, aY, b0, b1, ab, ac, aZ, b2, a0, a1, a2, b3, b4, a3 int32
	var a4, a5, k, L, ad, ae, af, a6, a7, b5, b6, ag, v, b7, b8, N int32
	var a8, a9, l, O, ah, ai, aj, ba, bb, b9, ca, ak, w int32
	var cb, P, n, d, bc, o, cc, cd, bd, p, q, be, bf, bg, bh, bi float64
	var bj, x, bk, bl, ce float64
	_ = bU
	al = 0
	bO = m.G0
	b = bO - 512
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = al
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	cb = *(*float64)(unsafe.Add(a, uint32(l1)))
	Q = base.I32_trunc_sat_f64_u(cb)
	h = F + Q
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	if ay != -1 {
		e = ay
		goto f
	}
	P = float64(0)
	bP = *(*int32)(unsafe.Add(a, uint32(h)+4))
	G = *(*int32)(unsafe.Add(a, uint32(h)+8))
	H = *(*int32)(unsafe.Add(a, uint32(F+(bP-G)+-4)))
	if H < 0 {
		d = P
		goto b
	}
	if 83 <= c {
		goto q
	}
	r = 1
e:
	R = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if -1 < R {
		goto r
	}
	if H < G {
		d = P
		goto b
	}
	n = base.F64_floor(base.F64_div(base.F64_convert_i32_s(H-G), base.F64_convert_i32_u(r)))
	if base.F64_gt(n, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(n, float64(2.147483648e+09)) == 0 {
		goto g
	}
	S = base.I32_trunc_sat_f64_s(n)
s:
	if S < 0 {
		d = P
		goto b
	}
	aD = S
t:
	d = base.F64_convert_i32_u(aD)
b:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto h
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto h
	}
	e = base.I32_trunc_sat_f64_s(d)
f:
	if e == 0 {
		goto u
	}
	aG = 0
	bc = *(*float64)(unsafe.Add(a, uint32(l4)))
	if aG < e {
		goto v
	}
	v = aG
	x = base.F64_convert_i32_u(Q)
c:
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 0
	bk = base.F64_convert_i32_s(e)
	bl = base.F64_convert_i32_s(v)
	if c != 195 {
		goto w
	}
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = bl
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = bk
	au = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = au
	D = 1
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = D
	bI = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = D
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bK
	Fn1001(m, b+432, b+96, b+80, b+64)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
x:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ax
	N = base.I32_trunc_sat_f64_u(bc)
	Fn1842(m, b+496, N, b+48)
	a = m.M
	ce = *(*float64)(unsafe.Add(a, uint32(b)+496))
	a8 = base.I32_trunc_sat_f64_s(ce)
	a9 = 0
	if a9 < a8 {
		goto y
	}
	l = a9
z:
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	ah = O + N
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	if uint32(ai) <= uint32(l) {
		ak = O
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if uint32(aj) <= uint32(l) {
		ak = O
		goto i
	}
	if uint32(ai) < uint32(aj) {
		goto A
	}
	ba = aj
B:
	bb = (ba - l) << 3
	if bb == 0 {
		goto C
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	base.MemoryFill(m, O+b9+l<<3, int32(0), bb)
C:
	ca = *(*int32)(unsafe.Add(a, _consts[0]))
	ak = ca
i:
	*(*int32)(unsafe.Add(a, uint32(ak+N))) = l
	w = N
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(w)
	m.G0 = b + 512
	return
q:
	if !(85 <= uint32(c)) {
		r = 2
		goto e
	}
	if !(87 <= uint32(c)) {
		r = 4
		goto e
	}
	if c == 90 {
		goto D
	}
	az = 8
E:
	if c == 89 {
		goto F
	}
	aA = az
G:
	r = aA
	goto e
D:
	az = 4
	goto E
F:
	aA = 2
	goto G
g:
	if base.F64_lt(n, float64(0)) != 0 {
		goto H
	}
	aB = 2147483647
I:
	if base.F64_ne(n, n) != 0 {
		goto J
	}
	aC = aB
K:
	S = aC
	goto s
r:
	if R*r+G <= H {
		aD = R
		goto t
	}
	d = P
	goto b
H:
	aB = -2147483648
	goto I
J:
	aC = 0
	goto K
h:
	if base.F64_lt(d, float64(0)) != 0 {
		goto L
	}
	aE = 2147483647
M:
	if base.F64_ne(d, d) != 0 {
		goto N
	}
	aF = aE
O:
	e = aF
	goto f
L:
	aE = -2147483648
	goto M
N:
	aF = 0
	goto O
v:
	cd = *(*float64)(unsafe.Add(a, uint32(l2)))
	aN = F + base.I32_trunc_sat_f64_u(cd)
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(aN)+6)))
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(aN)+4)))
	aP = 0
	bd = *(*float64)(unsafe.Add(a, uint32(l3)))
	f = base.I32_trunc_sat_f64_u(bc)
	p = base.F64_convert_i32_u(Q)
	bU = base.B2i32(c != 195)
	g = aP
P:
	aQ = g
Q:
	bs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bv
	Fn855(m, b+496, b+416, b+400, 2, aQ)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	q = *(*float64)(unsafe.Add(a, uint32(b)+496))
	if base.F64_gt(q, float64(-2.147483649e+09)) == 0 {
		goto j
	}
	if base.F64_lt(q, float64(2.147483648e+09)) == 0 {
		goto j
	}
	i = base.I32_trunc_sat_f64_s(q)
R:
	if i == -1 {
		v = g
		x = p
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[149]))
	if e <= t {
		v = g
		x = p
		goto c
	}
	if i != g {
		goto S
	}
	u = t + 1
	if base.B2i32(bT&144 == aP)|base.B2i32(c != 67)|base.B2i32(e <= u) != 0 {
		X = u
		goto T
	}
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(h+u<<1)+4)))
	if uint32((bW+8192)&65535) < 64512 {
		goto U
	}
	aT = t + 2
V:
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(h+t<<1)+4)))
	if bX&64512 != 55296 {
		goto W
	}
	aU = aT
X:
	X = aU
T:
	if e <= X {
		v = g
		x = p
		goto c
	}
	aQ = X
	goto Q
u:
	bm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bp
	Fn855(m, b+496, b+32, b+16, 2, 0)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	o = *(*float64)(unsafe.Add(a, uint32(b)+496))
	if base.F64_gt(o, float64(-2.147483649e+09)) == 0 {
		goto k
	}
	if base.F64_lt(o, float64(2.147483648e+09)) == 0 {
		goto k
	}
	aJ = base.I32_trunc_sat_f64_s(o)
Y:
	cc = *(*float64)(unsafe.Add(a, uint32(l4)))
	s = base.I32_trunc_sat_f64_u(cc)
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	T = J + s
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if uint32(U) <= uint32(I) {
		W = J
		goto l
	}
	V = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if uint32(V) <= uint32(I) {
		W = J
		goto l
	}
	if uint32(U) < uint32(V) {
		goto Z
	}
	aK = V
aa:
	aL = (aK - I) << 3
	if aL == 0 {
		goto ab
	}
	bR = *(*int32)(unsafe.Add(a, uint32(T)+4))
	aM = 0
	base.MemoryFill(m, J+bR+aM, aM, aL)
ab:
	bS = *(*int32)(unsafe.Add(a, _consts[0]))
	W = bS
l:
	*(*int32)(unsafe.Add(a, uint32(W+s))) = I
	if aJ != -1 {
		w = s
		goto d
	}
	bq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = br
	Fn1842(m, b+496, s, b)
	a = m.M
	w = s
	goto d
a:
	return
k:
	if base.F64_lt(o, float64(0)) != 0 {
		goto ac
	}
	aH = 2147483647
ad:
	if base.F64_ne(o, o) != 0 {
		goto ae
	}
	aI = aH
af:
	aJ = aI
	goto Y
ac:
	aH = -2147483648
	goto ad
ae:
	aI = 0
	goto af
Z:
	aK = U
	goto aa
ag:
	v = i
	x = p
	goto c
S:
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 0
	be = base.F64_convert_i32_s(t)
	bf = base.F64_convert_i32_s(g)
	if c != 195 {
		goto ah
	}
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = bf
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = be
	am = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = am
	y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = y
	bw = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = y
	bx = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = by
	Fn1001(m, b+432, b+336, b+320, b+304)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
ai:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ap
	Fn1842(m, b+496, f, b+288)
	a = m.M
	bg = *(*float64)(unsafe.Add(a, uint32(b)+496))
	if base.F64_le(bd, base.F64_trunc(bg)) != 0 {
		goto aj
	}
	if aO == 0 {
		goto m
	}
	ac = F
	aZ = aO
ak:
	b2 = *(*int32)(unsafe.Add(a, _consts[150]))
	a0 = ac + b2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if a1 == -1 {
		goto n
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(a0+4)))
	if a2 == -1 {
		goto n
	}
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 0
	bh = base.F64_convert_i32_s(a2)
	bi = base.F64_convert_i32_s(a1)
	if c != 195 {
		goto al
	}
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = bi
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = bh
	aq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aq
	A = 1
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = A
	bC = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = A
	bD = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bE
	Fn1001(m, b+432, b+208, b+192, b+176)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
am:
	as = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = at
	Fn1842(m, b+496, f, b+160)
	a = m.M
an:
	bj = *(*float64)(unsafe.Add(a, uint32(b)+496))
	if base.F64_le(bd, base.F64_trunc(bj)) != 0 {
		goto ao
	}
	a3 = aZ + -1
	if a3 == 0 {
		goto m
	}
	ac = ac + 8
	aZ = a3
	goto ak
j:
	if base.F64_lt(q, float64(0)) != 0 {
		goto ap
	}
	aR = 2147483647
aq:
	if base.F64_ne(q, q) != 0 {
		goto ar
	}
	aS = aR
as:
	i = aS
	goto R
ap:
	aR = -2147483648
	goto aq
ar:
	aS = 0
	goto as
U:
	aT = u
	goto V
W:
	aU = u
	goto X
ah:
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = bf
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = be
	an = 67
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = an
	z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = z
	bz = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = z
	bA = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bB
	Fn634(m, b+432, b+384, b+368, b+352)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto ai
m:
	if i < e {
		g = i
		goto P
	}
	goto ag
aj:
	aV = base.I32_trunc_sat_f64_s(bg)
	aW = 0
	if aW < aV {
		goto at
	}
	j = aW
au:
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = K + f
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if uint32(Z) <= uint32(j) {
		ab = K
		goto o
	}
	aa = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if uint32(aa) <= uint32(j) {
		ab = K
		goto o
	}
	if uint32(Z) < uint32(aa) {
		goto av
	}
	aX = aa
aw:
	aY = (aX - j) << 3
	if aY == 0 {
		goto ax
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	base.MemoryFill(m, K+b0+j<<3, int32(0), aY)
ax:
	b1 = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = b1
o:
	*(*int32)(unsafe.Add(a, uint32(ab+f))) = j
	w = f
	goto d
at:
	j = aV
	goto au
av:
	aX = Z
	goto aw
ao:
	a4 = base.I32_trunc_sat_f64_s(bj)
	a5 = 0
	if a5 < a4 {
		goto ay
	}
	k = a5
az:
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	ad = L + f
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if uint32(ae) <= uint32(k) {
		ag = L
		goto p
	}
	af = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if uint32(af) <= uint32(k) {
		ag = L
		goto p
	}
	if uint32(ae) < uint32(af) {
		goto aA
	}
	a6 = af
aB:
	a7 = (a6 - k) << 3
	if a7 == 0 {
		goto aC
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	base.MemoryFill(m, L+b5+k<<3, int32(0), a7)
aC:
	b6 = *(*int32)(unsafe.Add(a, _consts[0]))
	ag = b6
p:
	*(*int32)(unsafe.Add(a, uint32(ag+f))) = k
	w = f
	goto d
n:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = C
	Fn1842(m, b+496, f, b+272)
	a = m.M
	goto an
al:
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = bi
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = bh
	ar = 67
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ar
	B = 1
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = B
	bF = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = B
	bG = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bH
	Fn634(m, b+432, b+256, b+240, b+224)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto am
ay:
	k = a4
	goto az
aA:
	a6 = ae
	goto aB
w:
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = bl
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = bk
	av = 67
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = av
	E = 1
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = E
	bL = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = E
	bM = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bN
	Fn634(m, b+432, b+144, b+128, b+112)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto x
y:
	l = a8
	goto z
A:
	ba = ai
	goto B
}
func Fn896(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, u, S, bb, bc, v, T, U, bd, be, bf, bg, bh, bi, bj, bk int64
	var V, W, X, Y, Z, i, aa, ab, ac, ad, ae, af, bl, bm, bn, ag int64
	var bo, bp, w, ah, ai, bq, br, bs, bt, bu, bv, aj, ak, al, am, bw int64
	var bx, an, by, bz, x, ao, ap, bA, bB, bC, bD, bE, bF, aq, ar, bG int64
	var bH, bI, bJ, as, bK, bL, y, bM, bN, bO, bP, at, bQ, bR, z, bS int64
	var bT, bU, bV, bW, bX int64
	var bY, b, bZ, au, av, aw, A, j, b0, b1, b2, k, B, ax, ay, az int32
	var aA, C, b3, b4, b5, l, e, b6, D, aB, b7, aC, b8, aD, aE, aF int32
	var E, n, b9, ca, cb, f, o, aG, cc, aH, cd, F, aI, aJ, ce, cf int32
	var aK, cg, aL, G, ch, ci, cj, p, g, ck, H, aM, cl, cm, aN, I int32
	var cn, co, cp, q, h, cq, J, aO, cr, cs, aP, K, ct, cu, cv, r int32
	var aQ, cw, L, cx, cy, cz, s, cA, c int32
	var cB, aR, aS, aT, aU, N, cC, cD, d, aV, aW, aX, aY, O, cE, cF float64
	var aZ, a0, a1, a2, P, cG, cH, a3, a4, a5, a6, Q, cI, a7, a8, a9 float64
	var ba, R, cJ float64
	t = 0
	bY = m.G0
	b = bY - 688
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if u == t {
		goto p
	}
	if u != 7 {
		goto i
	}
	cB = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(cB) != 0 {
		goto i
	}
p:
	bZ = *(*int32)(unsafe.Add(a, _consts[0]))
	au = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	av = 7
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(au<<1)+uint32(_consts[3]))))
	A = au * 12
	j = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[4])))
	b0 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[5])))
	if uint32(b0) <= uint32(j) {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[4]))) = j + aw
	b1 = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(b1+int32(uint32(j)>>4)))) = uint8(av)
	k = j
r:
	B = bZ + k
	*(*int64)(unsafe.Add(a, uint32(B))) = 281474976710656
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 0
	ax = k + 16
	ay = 2147483647
	if uint32(ax) < uint32(ay) {
		goto s
	}
	az = ay
t:
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(k)
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(S+-1) {
		goto u
	}
	aR = *(*float64)(unsafe.Add(a, uint32(l1)))
	aS = float64(0)
	if base.F64_gt(aR, aS)|base.F64_lt(aR, aS) == 1 {
		goto j
	}
	c = b + 624
a:
	bW = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bX
	m.G0 = b + 688
	return
i:
	aC = base.I32_wrap_i64(u)
	if aC&-129 != 67 {
		goto v
	}
	b8 = *(*int32)(unsafe.Add(a, _consts[0]))
	aD = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	aE = 72
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(aD<<1)+uint32(_consts[3]))))
	E = aD * 12
	n = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[4])))
	b9 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[5])))
	if uint32(b9) <= uint32(n) {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[4]))) = n + aF
	ca = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(ca+int32(uint32(n)>>4)))) = uint8(aE)
	f = n
x:
	o = b8 + f
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = f + 16
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	bj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bk
	aG = b + 224
	d = *(*float64)(unsafe.Add(a, uint32(aG)))
	V = *(*int64)(unsafe.Add(a, uint32(aG)+8))
	W = V + -1
	if 3 < uint64(W) {
		goto c
	}
	switch base.I32_wrap_i64(W) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto y
	}
	X = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(X) {
		goto z
	}
	Y = X
A:
	i = Y
k:
	ce = 0
	cf = *(*int32)(unsafe.Add(a, _consts[0]))
	aK = cf + f
	*(*int32)(unsafe.Add(a, uint32(aK))) = 1
	if i == 0 {
		goto B
	}
	aa = i
C:
	*(*int64)(unsafe.Add(a, uint32(aK+ce)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(o))) = 1
	ab = 4678111913907847168
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ab
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ac
	ad = 6
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ad
	ae = 7
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(f)
	af = 72
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ac
	bl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bm = *(*int64)(unsafe.Add(a, uint32(l3)))
	bn = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bl
	Fn579(m, b+624, b+208, b+192, b+176, b+160)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto b
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(ag+-1) {
		goto D
	}
	aV = *(*float64)(unsafe.Add(a, uint32(l1)))
	aW = float64(0)
	if base.F64_gt(aV, aW)|base.F64_lt(aV, aW) == 1 {
		goto l
	}
	c = b + 624
	goto a
q:
	b2 = Fn1760(m, aw, av)
	a = m.M
	k = b2
	goto r
s:
	az = ax
	goto t
j:
	e = b + 624
	cC = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(cC) == 57272 {
		c = e
		goto a
	}
	T = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = T
	U = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = U
	bd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = U
	Fn807(m, b+672, b+48, b+32, 132808088)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+680))
	if D&-129 == 67 {
		c = e
		goto a
	}
	if D < 6 {
		c = e
		goto a
	}
	cD = *(*float64)(unsafe.Add(a, uint32(b)+672))
	aB = 0
	if base.B2i32(D != 7)|base.B2i32(base.I32_trunc_sat_f64_u(cD) != aB) == aB {
		c = e
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b))) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bi
	Fn816(m, b+640, b+16, b)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto b
	}
	c = e
	goto a
u:
	aA = b + 624
	if S == 0 {
		c = aA
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bc
	C = b + 64
	v = *(*int64)(unsafe.Add(a, uint32(C)+8))
	if v != 1 {
		goto E
	}
	aT = *(*float64)(unsafe.Add(a, uint32(C)))
	aU = float64(0)
	l = base.F64_gt(aT, aU) | base.F64_lt(aT, aU)
d:
	if l == 0 {
		c = aA
		goto a
	}
	goto j
E:
	N = *(*float64)(unsafe.Add(a, uint32(C)))
	if v&-129 == 67 {
		b3 = 0
		b4 = *(*int32)(unsafe.Add(a, _consts[0]))
		b5 = *(*int32)(unsafe.Add(a, uint32(b4+base.I32_trunc_sat_f64_u(N))))
		l = base.B2i32(b5 != b3)
		goto d
	}
	if v == 4 {
		l = base.F64_ne(N, float64(0))
		goto d
	}
	l = base.B2i32(base.I32_trunc_sat_f64_u(N) != 0)
	goto d
b:
	return
v:
	switch aC + -1 {
	case 0:
		goto F
	case 1:
		goto G
	default:
	}
	at = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(at+-1) {
		goto H
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(l1)))
	a8 = float64(0)
	if base.F64_gt(a7, a8)|base.F64_lt(a7, a8) == 1 {
		goto m
	}
	c = l3
	goto a
w:
	cb = Fn1760(m, aF, aE)
	a = m.M
	f = cb
	goto x
c:
	i = V<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto k
y:
	if base.F64_ge(d, float64(0)) == 0 {
		goto I
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto c
	}
I:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto n
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto n
	}
	aJ = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
J:
	i = base.I64_extend_i32_u(aJ) | -2212217395085312
	goto k
z:
	Y = 9221120237041090560
	goto A
n:
	cc = 0
	aH = Fn1738(m, cc, 4)
	a = m.M
	cd = *(*int32)(unsafe.Add(a, _consts[0]))
	F = aH + cd
	Z = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(F))) = base.F64_lt(d, float64(0))
	if uint64(Z) < 4294967296 {
		goto K
	}
	aI = 2
L:
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = aI
	aJ = aH
	goto J
K:
	aI = 1
	goto L
B:
	aa = -2243003720663040
	goto C
l:
	g = b + 624
	cE = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(cE) == 57272 {
		c = g
		goto a
	}
	ah = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ah
	ai = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ai
	bq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ai
	Fn807(m, b+672, b+128, b+112, 132808088)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+680))
	if H&-129 == 67 {
		c = g
		goto a
	}
	if H < 6 {
		c = g
		goto a
	}
	cF = *(*float64)(unsafe.Add(a, uint32(b)+672))
	aM = 0
	if base.B2i32(H != 7)|base.B2i32(base.I32_trunc_sat_f64_u(cF) != aM) == aM {
		c = g
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bv
	Fn816(m, b+640, b+96, b+80)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto b
	}
	c = g
	goto a
D:
	aL = b + 624
	if ag == 0 {
		c = aL
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bp
	G = b + 144
	w = *(*int64)(unsafe.Add(a, uint32(G)+8))
	if w != 1 {
		goto M
	}
	aX = *(*float64)(unsafe.Add(a, uint32(G)))
	aY = float64(0)
	p = base.F64_gt(aX, aY) | base.F64_lt(aX, aY)
e:
	if p == 0 {
		c = aL
		goto a
	}
	goto l
M:
	O = *(*float64)(unsafe.Add(a, uint32(G)))
	if w&-129 == 67 {
		ch = 0
		ci = *(*int32)(unsafe.Add(a, _consts[0]))
		cj = *(*int32)(unsafe.Add(a, uint32(ci+base.I32_trunc_sat_f64_u(O))))
		p = base.B2i32(cj != ch)
		goto e
	}
	if w == 4 {
		p = base.F64_ne(O, float64(0))
		goto e
	}
	p = base.B2i32(base.I32_trunc_sat_f64_u(O) != 0)
	goto e
G:
	aq = 6
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aq
	ar = 4678096520745058304
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aq
	bG = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bJ
	Fn894(m, b+624, b+496, b+480, b+464)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto b
	}
	as = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(as+-1) {
		goto N
	}
	a3 = *(*float64)(unsafe.Add(a, uint32(l1)))
	a4 = float64(0)
	if base.F64_gt(a3, a4)|base.F64_lt(a3, a4) == 1 {
		goto o
	}
	c = b + 624
	goto a
F:
	aj = 7
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aj
	ak = 6
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ak
	al = 4678103117814824960
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = al
	am = 0
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aj
	bw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bx
	Fn476(m, b+624, b+400, b+384, b+368)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto b
	}
	an = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(an+-1) {
		goto O
	}
	aZ = *(*float64)(unsafe.Add(a, uint32(l1)))
	a0 = float64(0)
	if base.F64_gt(aZ, a0)|base.F64_lt(aZ, a0) != 1 {
		c = b + 624
		goto a
	}
P:
	h = b + 624
	cG = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(cG) == 57272 {
		c = h
		goto a
	}
	ao = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ao
	ap = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ap
	bA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ap
	Fn807(m, b+672, b+336, b+320, 132808088)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+680))
	if J&-129 == 67 {
		c = h
		goto a
	}
	if J < 6 {
		c = h
		goto a
	}
	cH = *(*float64)(unsafe.Add(a, uint32(b)+672))
	aO = 0
	if base.B2i32(J != 7)|base.B2i32(base.I32_trunc_sat_f64_u(cH) != aO) == aO {
		c = h
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bF
	Fn816(m, b+640, b+304, b+288)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto b
	}
	c = h
	goto a
O:
	aN = b + 624
	if an == 0 {
		c = aN
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bz
	I = b + 352
	x = *(*int64)(unsafe.Add(a, uint32(I)+8))
	if x != 1 {
		goto Q
	}
	a1 = *(*float64)(unsafe.Add(a, uint32(I)))
	a2 = float64(0)
	q = base.F64_gt(a1, a2) | base.F64_lt(a1, a2)
f:
	if q == 0 {
		c = aN
		goto a
	}
	goto P
Q:
	P = *(*float64)(unsafe.Add(a, uint32(I)))
	if x&-129 == 67 {
		cn = 0
		co = *(*int32)(unsafe.Add(a, _consts[0]))
		cp = *(*int32)(unsafe.Add(a, uint32(co+base.I32_trunc_sat_f64_u(P))))
		q = base.B2i32(cp != cn)
		goto f
	}
	if x == 4 {
		q = base.F64_ne(P, float64(0))
		goto f
	}
	q = base.B2i32(base.I32_trunc_sat_f64_u(P) != 0)
	goto f
o:
	aQ = b + 624
	cI = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(cI) == 57272 {
		c = aQ
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bP
	Fn470(m, b+672, b+432, b+416)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto b
	}
	c = aQ
	goto a
N:
	aP = b + 624
	if as == 0 {
		c = aP
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bL
	K = b + 448
	y = *(*int64)(unsafe.Add(a, uint32(K)+8))
	if y != 1 {
		goto R
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(K)))
	a6 = float64(0)
	r = base.F64_gt(a5, a6) | base.F64_lt(a5, a6)
g:
	if r == 0 {
		c = aP
		goto a
	}
	goto o
R:
	Q = *(*float64)(unsafe.Add(a, uint32(K)))
	if y&-129 == 67 {
		ct = 0
		cu = *(*int32)(unsafe.Add(a, _consts[0]))
		cv = *(*int32)(unsafe.Add(a, uint32(cu+base.I32_trunc_sat_f64_u(Q))))
		r = base.B2i32(cv != ct)
		goto g
	}
	if y == 4 {
		r = base.F64_ne(Q, float64(0))
		goto g
	}
	r = base.B2i32(base.I32_trunc_sat_f64_u(Q) != 0)
	goto g
m:
	cJ = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(cJ) == 57272 {
		c = l3
		goto a
	}
	bS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bV
	Fn470(m, b+672, b+256, b+240)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto b
	}
	c = l3
	goto a
H:
	if at == 0 {
		c = l3
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bR
	L = b + 272
	z = *(*int64)(unsafe.Add(a, uint32(L)+8))
	if z != 1 {
		goto S
	}
	a9 = *(*float64)(unsafe.Add(a, uint32(L)))
	ba = float64(0)
	s = base.F64_gt(a9, ba) | base.F64_lt(a9, ba)
h:
	if s == 0 {
		c = l3
		goto a
	}
	goto m
S:
	R = *(*float64)(unsafe.Add(a, uint32(L)))
	if z&-129 == 67 {
		cx = 0
		cy = *(*int32)(unsafe.Add(a, _consts[0]))
		cz = *(*int32)(unsafe.Add(a, uint32(cy+base.I32_trunc_sat_f64_u(R))))
		s = base.B2i32(cz != cx)
		goto h
	}
	if z == 4 {
		s = base.F64_ne(R, float64(0))
		goto h
	}
	s = base.B2i32(base.I32_trunc_sat_f64_u(R) != 0)
	goto h
}
func Fn988(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, Q, R, aS, aT, S, aU, aV, T, U, aW, aX, aY, aZ, a0, a1 int64
	var V, W, a2, a3, w, X, a4, Y, Z, a5, a6, a7, a8, a9, ba, aa int64
	var bb, bc, bd, be, h, bf, bg, i, ab, ac, bh, bi, x, bj, ad, j int64
	var ae, bk, bl, bm, bn, af, bo, bp, bq, br, p, bs, bt, bu, bv, bw int64
	var bx, by, bz, bA, bB, bC, ag, bD, bE, y, ah, ai, bF, bG, bH, bI int64
	var bJ, bK int64
	var bL, b, aj, ak, z, q, bM, bN, bO, bP, k, bQ, al, r, am, an int32
	var s, A, l, bR, bS, bT, bU, bV, bW, ao, d, ap, aq, ar, as, n int32
	var t, bX, at, au, bY, av, aw, bZ, b0, b1, ax, b2, b3, B, b4, b5 int32
	var b6, C, b7, b8, ay, b9, ca, cb, cc, D, az, cd, ce, aA, cf, E int32
	var cg, ch, aB, f, aC, ci, cj, F, G, H, g, aD, ck, cl, aE, cm int32
	var cn, co, cp, aF, I, cq, cr, cs, u, ct, cu, c, aG, J, cv, cw int32
	var cx, cy, cz, o, cA, cB, cC, cD, cE, K, cF, cG, cH, v, cI, L int32
	var aH, cJ int32
	var N, aI, cK, cL, cM, aJ, cN, cO, cP, aK, aL, aM, aN, O, cQ, aO float64
	var aP, aQ, aR, P, cR, cS float64
	_, _, _ = cg, ct, cy
	e = 0
	bL = m.G0
	b = bL - 512
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = e
	Q = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	if Q == e {
		goto s
	}
	aj = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(aj<<1)+uint32(_consts[3]))))
	z = aj * 12
	q = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[4])))
	bM = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[5])))
	if uint32(bM) <= uint32(q) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[4]))) = q + ak
	bN = *(*int32)(unsafe.Add(a, _consts[6]))
	bO = 72
	*(*uint8)(unsafe.Add(a, uint32(bN+int32(uint32(q)>>4)))) = uint8(bO)
	k = q
u:
	bQ = 0
	al = *(*int32)(unsafe.Add(a, _consts[0]))
	r = al + k
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = bQ
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 4
	am = k + 16
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	base.MemoryFill(m, al+am, int32(0), int32(32))
	an = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	s = int32(*(*uint16)(unsafe.Add(a, uint32(an<<1)+uint32(_consts[3]))))
	A = an * 12
	l = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[4])))
	bR = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[5])))
	if uint32(bR) <= uint32(l) {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[4]))) = l + s
	bS = *(*int32)(unsafe.Add(a, _consts[6]))
	bT = -2
	*(*uint8)(unsafe.Add(a, uint32(bS+int32(uint32(l)>>4)))) = uint8(bT)
	if s == 0 {
		ao = l
		goto o
	}
	bU = 0
	bV = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, bV+l, bU, s)
	d = l
w:
	if -1 < k {
		ar = k
		goto x
	}
	N = base.F64_convert_i32_u(k)
	if base.F64_lt(N, float64(0)) != 0 {
		goto y
	}
	ap = 2147483647
z:
	if base.F64_ne(N, N) != 0 {
		goto A
	}
	aq = ap
B:
	ar = aq
x:
	as = 0
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	t = n + d
	R = 0
	*(*int64)(unsafe.Add(a, uint32(t)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(t))) = ar
	*(*int64)(unsafe.Add(a, uint32(t)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 11
	aI = base.F64_convert_i32_u(d)
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = aI
	if d == as {
		goto b
	}
	bX = 0
	at = *(*int32)(unsafe.Add(a, _consts[49]))
	if at == bX {
		goto b
	}
	au = int32(uint32(d) >> 4)
	if uint32(d) < uint32(at) {
		goto C
	}
	bY = *(*int32)(unsafe.Add(a, _consts[50]))
	av = int32(uint32(d) >> 5)
	aw = bY + av&134217472 + av&224
	aS = *(*int64)(unsafe.Add(a, uint32(aw)))
	aT = *(*int64)(unsafe.Add(a, uint32(aw)+16))
	if aS&(int64(1)<<(uint(base.I64_extend_i32_u(au))%64))&(aT^-1) == 0 {
		goto D
	}
C:
	bZ = *(*int32)(unsafe.Add(a, _consts[51]))
	b0 = 1
	*(*uint8)(unsafe.Add(a, uint32(bZ+int32(uint32(d)>>9)))) = uint8(b0)
D:
	b1 = *(*int32)(unsafe.Add(a, _consts[6]))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b1+au))))
	if ax == 11 {
		goto b
	}
	if ax == 246 {
		goto b
	}
	b2 = 11
	b3 = *(*int32)(unsafe.Add(a, _consts[145]))
	B = int32(uint32(d) >> 13)
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b3+B))))
	switch b4 + -1 {
	case 0:
		goto E
	case 1:
		goto F
	default:
	}
b:
	S = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if S == 0 {
		goto d
	}
	if S != 7 {
		goto G
	}
	cK = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(cK) == 0 {
		goto d
	}
G:
	if Q != 6 {
		goto H
	}
	cL = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(cL) == 57320 {
		goto e
	}
H:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aV
	T = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = T
	U = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = U
	aW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = U
	Fn807(m, b+496, b+336, b+320, 132808088)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if D&-129 == 67 {
		goto e
	}
	if D < 6 {
		goto e
	}
	cM = *(*float64)(unsafe.Add(a, uint32(b)+496))
	az = 0
	if base.B2i32(D != 7)|base.B2i32(base.I32_trunc_sat_f64_u(cM) != az) == az {
		goto e
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a1
	Fn816(m, b+464, b+304, b+288)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
e:
	V = 4674867255094280192
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = V
	W = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = W
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = W
	Fn789(m, b+496, b+272, b+256)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if base.I32_wrap_i64(w) != 6 {
		goto I
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+496))
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a4
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = Y
	aA = 0
	Z = X & 4294967295
	if Z == 72 {
		F = aA
		goto J
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a6
	Fn469(m, b+432, b+240)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a8
	E = b + 224
	cg = 0
	ch = m.G0
	aB = 48
	f = ch - aB
	m.G0 = f
	cN = *(*float64)(unsafe.Add(a, uint32(E)))
	a9 = *(*int64)(unsafe.Add(a, _consts[125]))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = a9
	ba = *(*int64)(unsafe.Add(a, _consts[126]))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = ba
	aC = base.I32_trunc_sat_f64_u(cN)
	Fn1834(m, aC, 4, f+16)
	a = m.M
	ci = *(*int32)(unsafe.Add(a, _consts[23]))
	cj = *(*int32)(unsafe.Add(a, _consts[127]))
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = base.F64_convert_i32_s(ci - cj)
	aa = 1
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = aa
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aa
	bb = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f))) = bb
	Fn1834(m, aC, 5, f)
	a = m.M
	bc = *(*int64)(unsafe.Add(a, uint32(E)+8))
	*(*int64)(unsafe.Add(a, _consts[125])) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, _consts[126])) = bd
	m.G0 = f + aB
	cO = *(*float64)(unsafe.Add(a, uint32(b)+432))
	F = base.I32_trunc_sat_f64_u(cO)
J:
	G = n + F
	cP = *(*float64)(unsafe.Add(a, uint32(l0)))
	H = n + base.I32_trunc_sat_f64_u(cP)
	be = int64(*(*uint32)(unsafe.Add(a, uint32(b)+456)))
	g = aA
p:
	if Z != 72 {
		goto K
	}
	aD = *(*int32)(unsafe.Add(a, uint32(H)))
	if aD <= g {
		goto g
	}
	if uint32(aD) <= uint32(g) {
		goto h
	}
	ck = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if uint32(ck) <= uint32(g) {
		goto h
	}
	cl = *(*int32)(unsafe.Add(a, uint32(H)+4))
	h = *(*int64)(unsafe.Add(a, uint32(n+cl+g<<3)))
	if h == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(h) {
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = h
i:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bp
	o = g + 1
j:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = br
	if base.I32_trunc_sat_f64_u(aJ) != 62672 {
		goto M
	}
	if be != 11 {
		goto N
	}
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = p
	bs = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = p
	Fn843(m, b+480, b+112, b+96, b+80)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	g = o
	goto p
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 11
	*(*float64)(unsafe.Add(a, uint32(l0))) = aI
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(ag+-1) {
		goto O
	}
	aO = *(*float64)(unsafe.Add(a, uint32(l1)))
	aP = float64(0)
	if base.F64_gt(aO, aP)|base.F64_lt(aO, aP) == 1 {
		goto q
	}
c:
	m.G0 = b + 512
	return
s:
	Fn1758(m, 42, 33680)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	bP = Fn1760(m, ak, 72)
	a = m.M
	k = bP
	goto u
o:
	d = ao
	goto w
v:
	bW = Fn1760(m, s, 0)
	a = m.M
	ao = bW
	goto o
y:
	ap = -2147483648
	goto z
A:
	aq = 0
	goto B
r:
	cb = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(cb+int32(uint32(d)>>4)))) = uint8(b2)
	goto b
F:
	if d&8191 != 0 {
		goto b
	}
	goto r
E:
	b5 = 0
	b6 = *(*int32)(unsafe.Add(a, _consts[148]))
	C = b6 + B*12
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(C)+2)))
	if b7&8 == b5 {
		ay = B
		goto P
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	ay = b8
P:
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	ca = base.I32_rem_u_s(d-ay<<13, b9)
	if ca == 0 {
		goto r
	}
	goto b
a:
	return
I:
	Fn1758(m, 42, 33728)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn1758(m, 42, 33768)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	af = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = af
	goto i
g:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if bj != 0 {
		goto Q
	}
	if F == 0 {
		goto d
	}
Q:
	ct = 0
	cu = m.G0
	c = cu - 16
	m.G0 = c
	aG = *(*int32)(unsafe.Add(a, _consts[0]))
	cQ = *(*float64)(unsafe.Add(a, _consts[126]))
	J = aG + base.I32_trunc_sat_f64_u(cQ)
	cv = *(*int32)(unsafe.Add(a, uint32(J)))
	if uint32(cv) < 5 {
		goto R
	}
	cw = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if 4 < uint32(cw) {
		goto S
	}
R:
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ad
	*(*int64)(unsafe.Add(a, uint32(c))) = ad
f:
	cy = 0
	bk = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, _consts[125])) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, _consts[126])) = bl
	m.G0 = c + 16
	bm = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bn
	Fn839(m, b+496, b+176)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	goto d
K:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bg
	Fn613(m, b+400, b+208)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(G)))
	if uint32(cn) < 3 {
		goto k
	}
	co = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if uint32(co) <= 2 {
		goto k
	}
	cp = *(*int32)(unsafe.Add(a, uint32(G)+4))
	i = *(*int64)(unsafe.Add(a, uint32(n+cp)+16))
	if i == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(i) {
		goto T
	}
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = i
l:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+360))
	if 1 < uint64(ac+-1) {
		goto U
	}
	aK = *(*float64)(unsafe.Add(a, uint32(b)+352))
	aL = float64(0)
	if base.F64_gt(aK, aL)|base.F64_lt(aK, aL) != 1 {
		o = g
		goto j
	}
	goto g
L:
	if h&4398046511104 != 0 {
		aE = b + 496
		*(*int64)(unsafe.Add(a, uint32(aE)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aE))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto i
k:
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ab
	goto l
T:
	if i&4398046511104 != 0 {
		aF = b + 352
		*(*int64)(unsafe.Add(a, uint32(aF)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aF))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto l
U:
	if ac == 0 {
		o = g
		goto j
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bi
	I = b + 192
	x = *(*int64)(unsafe.Add(a, uint32(I)+8))
	if x != 1 {
		goto V
	}
	aM = *(*float64)(unsafe.Add(a, uint32(I)))
	aN = float64(0)
	u = base.F64_gt(aM, aN) | base.F64_lt(aM, aN)
m:
	if u == 0 {
		o = g
		goto j
	}
	goto g
V:
	O = *(*float64)(unsafe.Add(a, uint32(I)))
	if x&-129 == 67 {
		cq = 0
		cr = *(*int32)(unsafe.Add(a, _consts[0]))
		cs = *(*int32)(unsafe.Add(a, uint32(cr+base.I32_trunc_sat_f64_u(O))))
		u = base.B2i32(cs != cq)
		goto m
	}
	if x == 4 {
		u = base.F64_ne(O, float64(0))
		goto m
	}
	u = base.B2i32(base.I32_trunc_sat_f64_u(O) != 0)
	goto m
S:
	cx = *(*int32)(unsafe.Add(a, uint32(J)+4))
	j = *(*int64)(unsafe.Add(a, uint32(aG+cx)+32))
	if j == 0 {
		ae = 0
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = ae
		*(*int64)(unsafe.Add(a, uint32(c))) = ae
		goto f
	}
	if !(18444492273895866367 < uint64(j)) {
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(c))) = j
		goto f
	}
	if j&4398046511104 != 0 {
		Fn1739(m, c, j)
		a = m.M
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c))) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto f
M:
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = w
	bw = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bA
	Fn1159(m, b+496, b+160, b+144, b+128)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bC
	g = o
	goto p
q:
	cR = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(cR) == 57320 {
		goto c
	}
	ah = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ah
	ai = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ai
	bF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ai
	Fn807(m, b+496, b+48, b+32, 132808088)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if L&-129 == 67 {
		goto c
	}
	if L < 6 {
		goto c
	}
	cS = *(*float64)(unsafe.Add(a, uint32(b)+496))
	aH = 0
	if base.B2i32(L != 7)|base.B2i32(base.I32_trunc_sat_f64_u(cS) != aH) == aH {
		goto c
	}
	bH = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b))) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bK
	Fn816(m, b+464, b+16, b)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	goto c
O:
	if ag == 0 {
		goto c
	}
	bD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bE
	K = b + 64
	y = *(*int64)(unsafe.Add(a, uint32(K)+8))
	if y != 1 {
		goto W
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(K)))
	aR = float64(0)
	v = base.F64_gt(aQ, aR) | base.F64_lt(aQ, aR)
n:
	if v == 0 {
		goto c
	}
	goto q
W:
	P = *(*float64)(unsafe.Add(a, uint32(K)))
	if y&-129 == 67 {
		cF = 0
		cG = *(*int32)(unsafe.Add(a, _consts[0]))
		cH = *(*int32)(unsafe.Add(a, uint32(cG+base.I32_trunc_sat_f64_u(P))))
		v = base.B2i32(cH != cF)
		goto n
	}
	if y == 4 {
		v = base.F64_ne(P, float64(0))
		goto n
	}
	v = base.B2i32(base.I32_trunc_sat_f64_u(P) != 0)
	goto n
}
func Fn1065(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, fn, c, d, al, b, am, bR, an, ao, bS, ap, bT, bU, bV, bW int32
	var N, bX, aq, ar, bY, O, bZ, as, fo, fp, fq, b0, at, fr, b1, f int32
	var fs, b2, P, au, p, ft, fu, fv, fw, fx, fy, fz, y, b3, av, fA int32
	var fB, b4, b5, fC, fD, fE, b6, b7, b8, b9, fF, fG, ca, fH, cb, aw int32
	var cc, cd, ce, g, Q, e, ax, cf, ay, h, cg, az, ch, ci, cj, aA int32
	var aB, ck, cl, aC, aD, cm, cn, co, cp, aE, aF, cq, R, cr, q, cs int32
	var ct, cu, cv, cw, cx, aG, cy, aH, aI, cz, aJ, cA, cB, cC, aK, aL int32
	var cD, aM, cE, aN, cF, cG, aO, cH, cI, cJ, fI, fJ, fK, cK, aP, fL int32
	var cL, i, fM, cM, S, aQ, r, fN, fO, fP, fQ, fR, fS, fT, z, cN int32
	var aR, fU, fV, cO, cP, fW, fX, fY, cQ, cR, cS, cT, cU, cV, fZ, f0 int32
	var aS, T, cW, f1, aT, U, aU, cX, cY, cZ, f2, f3, c0, aV, f4, c1 int32
	var j, f5, c2, V, aW, s, f6, f7, f8, f9, ga, gb, gc, A, c3, aX int32
	var gd, ge, c4, c5, gf, gg, gh, c6, c7, c8, c9, da, gi, gj, db, dc int32
	var aY, aZ, dd, de, df, gk, gl, dg, a0, gm, dh, k, gn, di, W, a1 int32
	var t, gp, gq, gr, gs, gt, gu, gv, B, dj, a2, gw, gx, dk, dl, gy int32
	var gz, gA, dm, dn, do, dp, gB, gC, dq, a3, l, dr, ds, a4, a5, dt int32
	var du, dv, dw, dx, dy, dz, a6, X, Y, gD, a7, gE, gF, dA, a8, gG int32
	var dB, n, gH, dC, Z, a9, u, gI, gJ, gK, gL, gM, gN, gO, C, dD int32
	var ba, gP, gQ, dE, dF, gR, gS, gT, dG, dH, dI, dJ, gU, gV, dK, aa int32
	var dL, dM, ab, dN, dO, dP, dQ, gW, bb, dR, dS, bc, bd, be, dT, bf int32
	var bg, bh, dU, dV, bi, dW, dX, dY, bj, dZ, bk, bl, d0, bm, d1, d2 int32
	var d3, bn, bo, d4, d5, d6, bp, d7, bq, d8, d9, ea, eb, ec, br, bs int32
	var ed, ee, bt, bu, ef, eg, bv, eh, bw, bx, ei, by, ej, ek, bz, el int32
	var em, bA, gX, en, gY, gZ, eo, bB, g0, ep, o, g1, eq, ac, bC, v int32
	var g2, g3, g4, g5, g6, g7, g8, D, er, bD, g9, ha, es, et, hb, hc int32
	var hd, eu, ev, ew, ex, he, hf, ey, ad, ez, bE, eA, bF, eB, hg, bG int32
	var bH, eC, w, bI, eD, hh, eE, E, eF, eG, eH, eI, eJ, eK, eL, hi int32
	var eM, eN, bJ, eO, eP, eQ, eR, eS, bK, hj, ae, af, eT, ag, x, eU int32
	var bL, bM, eV, eW, eX, hk, eY, eZ, e0, e1, e2, e3, e4, e5, ah, e6 int32
	var bN, e7 int32
	var F, e8, hl, hm, G, e9, hn, ho, bO, H, fa, fb, bP, I, fc, fd float64
	var ai, bQ, J, fe, ff, aj, ak, K, fg, hp, hq, hr float64
	var fh, fi, fj, fk, fl, fm int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = fp, fC, fD, fF, fJ, fW, fX, fZ, f2, gf, gg, gi, gk, gy, gz, gB
	_, _, _, _, _, _, _, _, _, _, _ = gE, gR, gS, gU, gW, gY, hb, hc, he, hg, hj
	L = 0
	fn = m.G0
	c = fn - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, _consts[151])) = L
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	al = d + 51212
	b = *(*int32)(unsafe.Add(a, _consts[152]))
	am = L
	bR = L
	an = L
y:
	ao = am + 1
	bS = int32(*(*int8)(unsafe.Add(a, uint32(al+am))))
	ap = int32(int64(bS&127<<(uint(an)%32)) | int64(bR))
	if bS < 0 {
		am = ao
		bR = ap
		an = an + 7
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[151])) = ao
	if ap < 1 {
		g = b
		goto z
	}
	bT = 0
	bU = ao
	bV = b
	bW = bT
	N = bT
A:
	bX = 0
	aq = bU
	ar = bX
	bY = bX
B:
	O = aq + 1
	bZ = int32(*(*int8)(unsafe.Add(a, uint32(al+aq))))
	as = int32(int64(bZ&127<<(uint(ar)%32)) | int64(bY))
	if bZ < 0 {
		aq = O
		ar = ar + 7
		bY = as
		goto B
	}
	*(*int32)(unsafe.Add(a, _consts[151])) = O
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(al+O))))
	if l0 != fo {
		cb = O
		aw = bV
		goto C
	}
	fp = 0
	fq = *(*int32)(unsafe.Add(a, _consts[152]))
	b0 = (fq + 1) << 3
	at = *(*int32)(unsafe.Add(a, _consts[153]))
	if b0 <= at {
		goto D
	}
	if at != 0 {
		goto E
	}
	F = float64(4096)
F:
	if base.F64_gt(F, float64(-2.147483649e+09)) == 0 {
		goto i
	}
	if base.F64_lt(F, float64(2.147483648e+09)) == 0 {
		goto i
	}
	b1 = base.I32_trunc_sat_f64_s(F)
G:
	f = b1
H:
	if f < b0 {
		f = f << 1
		goto H
	}
	if uint32(f) < 8193 {
		goto I
	}
	fs = Fn1760(m, f, 0)
	a = m.M
	y = fs
a:
	b3 = 2147483647
	if uint32(y) < uint32(b3) {
		goto J
	}
	av = b3
K:
	e8 = *(*float64)(unsafe.Add(a, _consts[154]))
	if base.F64_eq(e8, float64(0)) != 0 {
		goto j
	}
	fA = 0
	fB = *(*int32)(unsafe.Add(a, _consts[152]))
	b4 = fB << 3
	if b4 == fA {
		goto j
	}
	b5 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, b5+av, b5+base.I32_trunc_sat_f64_u(e8), b4)
j:
	*(*int64)(unsafe.Add(a, _consts[155])) = 195
	fC = 0
	*(*float64)(unsafe.Add(a, _consts[154])) = base.F64_convert_i32_u(av)
	*(*int32)(unsafe.Add(a, _consts[153])) = f
D:
	fh = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = fh
	*(*int64)(unsafe.Add(a, uint32(c))) = fh
	fD = 0
	fE = *(*int32)(unsafe.Add(a, _consts[152]))
	hl = *(*float64)(unsafe.Add(a, _consts[154]))
	b6 = fE<<3 + base.I32_trunc_sat_f64_u(hl)
	b7 = 2147483647
	if uint32(b6) < uint32(b7) {
		goto L
	}
	b8 = b7
M:
	b9 = d + b8
	*(*int32)(unsafe.Add(a, uint32(b9)+4)) = N + as + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = N
	fF = 0
	fG = *(*int32)(unsafe.Add(a, _consts[152]))
	ca = fG + 1
	*(*int32)(unsafe.Add(a, _consts[152])) = ca
	fH = *(*int32)(unsafe.Add(a, _consts[151]))
	cb = fH
	aw = ca
C:
	cc = 1
	cd = cb + cc
	*(*int32)(unsafe.Add(a, _consts[151])) = cd
	ce = bW + cc
	if ce != ap {
		bU = cd
		bV = aw
		bW = ce
		N = as + N
		goto A
	}
	g = aw
z:
	hm = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ne(hm, float64(0)) != 0 {
		goto N
	}
	e7 = g - b
O:
	m.G0 = c + 16
	return e7
i:
	fr = Fn1747(m, F)
	a = m.M
	b1 = fr
	goto G
E:
	F = base.F64_convert_i32_s(at)
	goto F
I:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f+7)>>3))+uint32(_consts[132]))))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(b2<<1)+uint32(_consts[3]))))
	au = b2 * 12
	p = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[4])))
	ft = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[5])))
	if uint32(ft) <= uint32(p) {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[4]))) = p + P
	fu = 0
	fv = *(*int32)(unsafe.Add(a, _consts[6]))
	fw = 254
	*(*uint8)(unsafe.Add(a, uint32(fv+int32(uint32(p)>>4)))) = uint8(fw)
	if P == fu {
		y = p
		goto a
	}
	fx = 0
	fy = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, fy+p, fx, P)
	y = p
	goto a
P:
	fz = Fn1760(m, P, 0)
	a = m.M
	y = fz
	goto a
J:
	av = y
	goto K
L:
	b8 = b6
	goto M
N:
	Q = 0
	*(*int32)(unsafe.Add(a, _consts[151])) = Q
	e = d + 54748
	ax = Q
	cf = Q
	ay = Q
Q:
	h = ay + 1
	cg = int32(*(*int8)(unsafe.Add(a, uint32(e+ay))))
	az = int32(int64(cg&127<<(uint(ax)%32)) | int64(cf))
	if cg < 0 {
		ax = ax + 7
		cf = az
		ay = h
		goto Q
	}
	*(*int32)(unsafe.Add(a, _consts[151])) = h
	if az < 1 {
		co = h
		goto R
	}
	ch = h
	ci = 0
S:
	cj = 0
	aA = cj
	aB = ch
	ck = cj
T:
	cl = int32(*(*int8)(unsafe.Add(a, uint32(e+aB))))
	aC = int32(int64(cl&127<<(uint(aA)%32)) | int64(ck))
	aD = aB + 1
	if cl < 0 {
		aA = aA + 7
		aB = aD
		ck = aC
		goto T
	}
	cm = aC + aD
	*(*int32)(unsafe.Add(a, _consts[151])) = cm
	cn = ci + 1
	if cn != az {
		ch = cm
		ci = cn
		goto S
	}
	co = aC + aD
R:
	cp = 0
	aE = cp
	aF = co
	cq = cp
U:
	R = aF + 1
	cr = int32(*(*int8)(unsafe.Add(a, uint32(e+aF))))
	q = int32(int64(cr&127<<(uint(aE)%32)) | int64(cq))
	if cr < 0 {
		aE = aE + 7
		aF = R
		cq = q
		goto U
	}
	*(*int32)(unsafe.Add(a, _consts[151])) = R
	cs = g - b
	if 1 <= q {
		goto V
	}
	de = 0
	df = g
W:
	gk = 0
	gl = *(*int32)(unsafe.Add(a, _consts[152]))
	dg = (gl + 1) << 3
	a0 = *(*int32)(unsafe.Add(a, _consts[153]))
	if dg <= a0 {
		goto X
	}
	if a0 != 0 {
		goto Y
	}
	I = float64(4096)
Z:
	if base.F64_gt(I, float64(-2.147483649e+09)) == 0 {
		goto k
	}
	if base.F64_lt(I, float64(2.147483648e+09)) == 0 {
		goto k
	}
	dh = base.I32_trunc_sat_f64_s(I)
aa:
	k = dh
ab:
	if k < dg {
		k = k << 1
		goto ab
	}
	if uint32(k) < 8193 {
		goto ac
	}
	gn = Fn1760(m, k, 0)
	a = m.M
	B = gn
b:
	dj = 2147483647
	if uint32(B) < uint32(dj) {
		goto ad
	}
	a2 = dj
ae:
	fc = *(*float64)(unsafe.Add(a, _consts[154]))
	if base.F64_eq(fc, float64(0)) != 0 {
		goto l
	}
	gw = 0
	gx = *(*int32)(unsafe.Add(a, _consts[152]))
	dk = gx << 3
	if dk == gw {
		goto l
	}
	dl = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, dl+a2, dl+base.I32_trunc_sat_f64_u(fc), dk)
l:
	*(*int64)(unsafe.Add(a, _consts[155])) = 195
	gy = 0
	*(*float64)(unsafe.Add(a, _consts[154])) = base.F64_convert_i32_u(a2)
	*(*int32)(unsafe.Add(a, _consts[153])) = k
X:
	fk = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = fk
	*(*int64)(unsafe.Add(a, uint32(c))) = fk
	gz = 0
	gA = *(*int32)(unsafe.Add(a, _consts[152]))
	fd = *(*float64)(unsafe.Add(a, _consts[154]))
	dm = gA<<3 + base.I32_trunc_sat_f64_u(fd)
	dn = 2147483647
	if uint32(dm) < uint32(dn) {
		goto af
	}
	do = dn
ag:
	dp = d + do
	*(*int32)(unsafe.Add(a, uint32(dp)+4)) = 1114111
	*(*int32)(unsafe.Add(a, uint32(dp))) = de
	gB = 0
	gC = *(*int32)(unsafe.Add(a, _consts[152]))
	dq = gC + 1
	*(*int32)(unsafe.Add(a, _consts[152])) = dq
	a3 = df
	l = dq
	ai = fd
ah:
	if 1 <= cs {
		goto ai
	}
	ab = l
	ak = ai
c:
	dN = ab - l
	dO = dN << 3
	if dO == 0 {
		goto aj
	}
	dP = d + base.I32_trunc_sat_f64_u(ak)
	dQ = 3
	base.MemoryCopy(m, dP+b<<(uint(dQ)%32), dP+l<<(uint(dQ)%32), dO)
aj:
	gW = 0
	*(*int32)(unsafe.Add(a, _consts[151])) = R
	bb = dN + b
	*(*int32)(unsafe.Add(a, _consts[152])) = bb
	if q < 1 {
		eA = bb
		goto m
	}
	dR = 0
	dS = dR
	bc = R
	bd = dR
	be = bb
ak:
	dT = 0
	bf = d + 54750 + bc
	bg = dT
	bh = bc
	dU = dT
al:
	dV = 1
	bi = bh + dV
	dW = int32(*(*int8)(unsafe.Add(a, uint32(e+bh))))
	dX = int32(int64(dW&127<<(uint(bg)%32)) | int64(dU))
	if dW < 0 {
		bf = bf + dV
		bg = bg + 7
		bh = bi
		dU = dX
		goto al
	}
	dY = 0
	*(*int32)(unsafe.Add(a, _consts[151])) = bi
	bj = dY
	dZ = dY
	bk = bf
	bl = bi
am:
	d0 = 1
	bm = bl + d0
	d1 = int32(*(*int8)(unsafe.Add(a, uint32(e+bl))))
	d2 = int32(int64(d1&127<<(uint(bj)%32)) | int64(dZ))
	if d1 < 0 {
		bj = bj + 7
		dZ = d2
		bk = bk + d0
		bl = bm
		goto am
	}
	d3 = 0
	*(*int32)(unsafe.Add(a, _consts[151])) = bm
	bn = d3
	bo = bk
	d4 = d3
	d5 = bm
an:
	d6 = 1
	bp = d5 + d6
	d7 = int32(*(*int8)(unsafe.Add(a, uint32(bo))))
	bq = int32(int64(d7&127<<(uint(bn)%32)) | int64(d4))
	if d7 < 0 {
		bn = bn + 7
		bo = bo + d6
		d4 = bq
		d5 = bp
		goto an
	}
	*(*int32)(unsafe.Add(a, _consts[151])) = h
	d8 = dX + dS
	d9 = d2 + d8
	if bq < 1 {
		bv = h
		goto ao
	}
	ea = 0
	eb = h
ap:
	ec = 0
	br = ec
	bs = eb
	ed = ec
aq:
	ee = int32(*(*int8)(unsafe.Add(a, uint32(e+bs))))
	bt = int32(int64(ee&127<<(uint(br)%32)) | int64(ed))
	bu = bs + 1
	if ee < 0 {
		br = br + 7
		bs = bu
		ed = bt
		goto aq
	}
	ef = bt + bu
	*(*int32)(unsafe.Add(a, _consts[151])) = ef
	eg = ea + 1
	if eg != bq {
		ea = eg
		eb = ef
		goto ap
	}
	bv = bt + bu
ao:
	eh = 0
	bw = eh
	bx = bv
	ei = eh
	by = d + 54749 + bv
ar:
	ej = 1
	ek = int32(*(*int8)(unsafe.Add(a, uint32(e+bx))))
	bz = int32(int64(ek&127<<(uint(bw)%32)) | int64(ei))
	el = bx + ej
	if ek < 0 {
		bw = bw + 7
		bx = el
		ei = bz
		by = by + ej
		goto ar
	}
	*(*int32)(unsafe.Add(a, _consts[151])) = el
	if bz < 1 {
		ad = be
		goto d
	}
	em = bz
	bA = by
as:
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	if l0 == gX {
		goto at
	}
	en = em + -1
	if en == 0 {
		ad = be
		goto d
	}
	em = en
	bA = bA + 1
	goto as
V:
	ct = 0
	cu = ct
	cv = ct
au:
	cw = 0
	cx = *(*int32)(unsafe.Add(a, _consts[151]))
	aG = cw
	cy = cw
	aH = cx
	aI = d + 54750 + cx
av:
	cz = 1
	aJ = aH + cz
	cA = int32(*(*int8)(unsafe.Add(a, uint32(e+aH))))
	cB = int32(int64(cA&127<<(uint(aG)%32)) | int64(cy))
	if cA < 0 {
		aG = aG + 7
		cy = cB
		aH = aJ
		aI = aI + cz
		goto av
	}
	cC = 0
	*(*int32)(unsafe.Add(a, _consts[151])) = aJ
	aK = aJ
	aL = cC
	cD = cC
	aM = aI
aw:
	cE = 1
	aN = aK + cE
	cF = int32(*(*int8)(unsafe.Add(a, uint32(e+aK))))
	cG = int32(int64(cF&127<<(uint(aL)%32)) | int64(cD))
	if cF < 0 {
		aK = aN
		aL = aL + 7
		cD = cG
		aM = aM + cE
		goto aw
	}
	*(*int32)(unsafe.Add(a, _consts[151])) = aN
	aO = aM
	cH = aN
ax:
	cI = 1
	cJ = cH + cI
	fI = int32(*(*int8)(unsafe.Add(a, uint32(aO))))
	if fI < 0 {
		aO = aO + cI
		cH = cJ
		goto ax
	}
	fJ = 0
	*(*int32)(unsafe.Add(a, _consts[151])) = cJ
	fK = *(*int32)(unsafe.Add(a, _consts[152]))
	cK = (fK + 1) << 3
	aP = *(*int32)(unsafe.Add(a, _consts[153]))
	if cK <= aP {
		goto ay
	}
	if aP != 0 {
		goto az
	}
	G = float64(4096)
aA:
	if base.F64_gt(G, float64(-2.147483649e+09)) == 0 {
		goto n
	}
	if base.F64_lt(G, float64(2.147483648e+09)) == 0 {
		goto n
	}
	cL = base.I32_trunc_sat_f64_s(G)
aB:
	i = cL
aC:
	if i < cK {
		i = i << 1
		goto aC
	}
	if uint32(i) < 8193 {
		goto aD
	}
	fM = Fn1760(m, i, 0)
	a = m.M
	z = fM
e:
	cN = 2147483647
	if uint32(z) < uint32(cN) {
		goto aE
	}
	aR = cN
aF:
	e9 = *(*float64)(unsafe.Add(a, _consts[154]))
	if base.F64_eq(e9, float64(0)) != 0 {
		goto o
	}
	fU = 0
	fV = *(*int32)(unsafe.Add(a, _consts[152]))
	cO = fV << 3
	if cO == fU {
		goto o
	}
	cP = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, cP+aR, cP+base.I32_trunc_sat_f64_u(e9), cO)
o:
	*(*int64)(unsafe.Add(a, _consts[155])) = 195
	fW = 0
	*(*float64)(unsafe.Add(a, _consts[154])) = base.F64_convert_i32_u(aR)
	*(*int32)(unsafe.Add(a, _consts[153])) = i
ay:
	fi = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = fi
	*(*int64)(unsafe.Add(a, uint32(c))) = fi
	fX = 0
	fY = *(*int32)(unsafe.Add(a, _consts[152]))
	hn = *(*float64)(unsafe.Add(a, _consts[154]))
	cQ = fY<<3 + base.I32_trunc_sat_f64_u(hn)
	cR = 2147483647
	if uint32(cQ) < uint32(cR) {
		goto aG
	}
	cS = cR
aH:
	cT = d + cS
	cU = cB + cv
	cV = cG + cU
	*(*int32)(unsafe.Add(a, uint32(cT)+4)) = cV
	*(*int32)(unsafe.Add(a, uint32(cT))) = cU
	fZ = 0
	f0 = *(*int32)(unsafe.Add(a, _consts[152]))
	aS = 1
	T = f0 + aS
	*(*int32)(unsafe.Add(a, _consts[152])) = T
	cW = cu + aS
	if cW != q {
		cu = cW
		cv = cV + aS
		goto au
	}
	f1 = 0
	ho = *(*float64)(unsafe.Add(a, _consts[154]))
	aT = g + 1
	U = d + g<<3
	aU = f1
	cX = T
	bO = ho
aI:
	cY = base.I32_trunc_sat_f64_u(bO)
	cZ = *(*int32)(unsafe.Add(a, uint32(U+cY)))
	if cZ <= aU {
		dc = cY
		aY = cX
		bP = bO
		goto aJ
	}
	f2 = 0
	f3 = *(*int32)(unsafe.Add(a, _consts[152]))
	c0 = (f3 + 1) << 3
	aV = *(*int32)(unsafe.Add(a, _consts[153]))
	if c0 <= aV {
		goto aK
	}
	if aV != 0 {
		goto aL
	}
	H = float64(4096)
aM:
	if base.F64_gt(H, float64(-2.147483649e+09)) == 0 {
		goto p
	}
	if base.F64_lt(H, float64(2.147483648e+09)) == 0 {
		goto p
	}
	c1 = base.I32_trunc_sat_f64_s(H)
aN:
	j = c1
aO:
	if j < c0 {
		j = j << 1
		goto aO
	}
	if uint32(j) < 8193 {
		goto aP
	}
	f5 = Fn1760(m, j, 0)
	a = m.M
	A = f5
f:
	c3 = 2147483647
	if uint32(A) < uint32(c3) {
		goto aQ
	}
	aX = c3
aR:
	fa = *(*float64)(unsafe.Add(a, _consts[154]))
	if base.F64_eq(fa, float64(0)) != 0 {
		goto q
	}
	gd = 0
	ge = *(*int32)(unsafe.Add(a, _consts[152]))
	c4 = ge << 3
	if c4 == gd {
		goto q
	}
	c5 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, c5+aX, c5+base.I32_trunc_sat_f64_u(fa), c4)
q:
	*(*int64)(unsafe.Add(a, _consts[155])) = 195
	gf = 0
	*(*float64)(unsafe.Add(a, _consts[154])) = base.F64_convert_i32_u(aX)
	*(*int32)(unsafe.Add(a, _consts[153])) = j
aK:
	fj = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = fj
	*(*int64)(unsafe.Add(a, uint32(c))) = fj
	gg = 0
	gh = *(*int32)(unsafe.Add(a, _consts[152]))
	fb = *(*float64)(unsafe.Add(a, _consts[154]))
	c6 = base.I32_trunc_sat_f64_u(fb)
	c7 = gh<<3 + c6
	c8 = 2147483647
	if uint32(c7) < uint32(c8) {
		goto aS
	}
	c9 = c8
aT:
	da = d + c9
	*(*int32)(unsafe.Add(a, uint32(da)+4)) = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = aU
	gi = 0
	gj = *(*int32)(unsafe.Add(a, _consts[152]))
	db = gj + 1
	*(*int32)(unsafe.Add(a, _consts[152])) = db
	dc = c6
	aY = db
	bP = fb
aJ:
	aZ = *(*int32)(unsafe.Add(a, uint32(U+dc+4)))
	dd = aZ + 1
	if 1114110 < aZ {
		goto aU
	}
	if aT < g+q {
		aT = aT + 1
		U = U + 8
		aU = dd
		cX = aY
		bO = bP
		goto aI
	}
aU:
	if 1114110 < aZ {
		a3 = T
		l = aY
		ai = bP
		goto ah
	}
	de = dd
	df = T
	goto W
n:
	fL = Fn1747(m, G)
	a = m.M
	cL = fL
	goto aB
az:
	G = base.F64_convert_i32_s(aP)
	goto aA
aD:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+7)>>3))+uint32(_consts[132]))))
	S = int32(*(*uint16)(unsafe.Add(a, uint32(cM<<1)+uint32(_consts[3]))))
	aQ = cM * 12
	r = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[4])))
	fN = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[5])))
	if uint32(fN) <= uint32(r) {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[4]))) = r + S
	fO = 0
	fP = *(*int32)(unsafe.Add(a, _consts[6]))
	fQ = 254
	*(*uint8)(unsafe.Add(a, uint32(fP+int32(uint32(r)>>4)))) = uint8(fQ)
	if S == fO {
		z = r
		goto e
	}
	fR = 0
	fS = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, fS+r, fR, S)
	z = r
	goto e
aV:
	fT = Fn1760(m, S, 0)
	a = m.M
	z = fT
	goto e
aE:
	aR = z
	goto aF
aG:
	cS = cQ
	goto aH
p:
	f4 = Fn1747(m, H)
	a = m.M
	c1 = f4
	goto aN
aL:
	H = base.F64_convert_i32_s(aV)
	goto aM
aP:
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j+7)>>3))+uint32(_consts[132]))))
	V = int32(*(*uint16)(unsafe.Add(a, uint32(c2<<1)+uint32(_consts[3]))))
	aW = c2 * 12
	s = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[4])))
	f6 = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[5])))
	if uint32(f6) <= uint32(s) {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[4]))) = s + V
	f7 = 0
	f8 = *(*int32)(unsafe.Add(a, _consts[6]))
	f9 = 254
	*(*uint8)(unsafe.Add(a, uint32(f8+int32(uint32(s)>>4)))) = uint8(f9)
	if V == f7 {
		A = s
		goto f
	}
	ga = 0
	gb = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, gb+s, ga, V)
	A = s
	goto f
aW:
	gc = Fn1760(m, V, 0)
	a = m.M
	A = gc
	goto f
aQ:
	aX = A
	goto aR
aS:
	c9 = c7
	goto aT
k:
	gm = Fn1747(m, I)
	a = m.M
	dh = gm
	goto aa
Y:
	I = base.F64_convert_i32_s(a0)
	goto Z
ac:
	di = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k+7)>>3))+uint32(_consts[132]))))
	W = int32(*(*uint16)(unsafe.Add(a, uint32(di<<1)+uint32(_consts[3]))))
	a1 = di * 12
	t = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[4])))
	gp = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[5])))
	if uint32(gp) <= uint32(t) {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[4]))) = t + W
	gq = 0
	gr = *(*int32)(unsafe.Add(a, _consts[6]))
	gs = 254
	*(*uint8)(unsafe.Add(a, uint32(gr+int32(uint32(t)>>4)))) = uint8(gs)
	if W == gq {
		B = t
		goto b
	}
	gt = 0
	gu = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, gu+t, gt, W)
	B = t
	goto b
aX:
	gv = Fn1760(m, W, 0)
	a = m.M
	B = gv
	goto b
ad:
	a2 = B
	goto ae
af:
	do = dm
	goto ag
ai:
	dr = l - a3
	if !(1 <= dr) {
		ab = l
		ak = ai
		goto c
	}
	ds = 0
	a4 = ds
	a5 = ds
	dt = l
	bQ = ai
aY:
	du = d + base.I32_trunc_sat_f64_u(bQ)
	dv = 3
	dw = du + (a5+b)<<(uint(dv)%32)
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = du + (a4+a3)<<(uint(dv)%32)
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	if dz < dx {
		goto aZ
	}
	a6 = dz
a0:
	X = *(*int32)(unsafe.Add(a, uint32(dw)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(dy)+4))
	gD = base.B2i32(X < Y)
	if X < Y {
		goto a1
	}
	a7 = Y
a2:
	if a7 < a6 {
		aa = dt
		aj = bQ
		goto a3
	}
	gE = 0
	gF = *(*int32)(unsafe.Add(a, _consts[152]))
	dA = (gF + 1) << 3
	a8 = *(*int32)(unsafe.Add(a, _consts[153]))
	if dA <= a8 {
		goto a4
	}
	if a8 != 0 {
		goto a5
	}
	J = float64(4096)
a6:
	if base.F64_gt(J, float64(-2.147483649e+09)) == 0 {
		goto r
	}
	if base.F64_lt(J, float64(2.147483648e+09)) == 0 {
		goto r
	}
	dB = base.I32_trunc_sat_f64_s(J)
a7:
	n = dB
a8:
	if n < dA {
		n = n << 1
		goto a8
	}
	if uint32(n) < 8193 {
		goto a9
	}
	gH = Fn1760(m, n, 0)
	a = m.M
	C = gH
g:
	dD = 2147483647
	if uint32(C) < uint32(dD) {
		goto ba
	}
	ba = dD
bb:
	fe = *(*float64)(unsafe.Add(a, _consts[154]))
	if base.F64_eq(fe, float64(0)) != 0 {
		goto s
	}
	gP = 0
	gQ = *(*int32)(unsafe.Add(a, _consts[152]))
	dE = gQ << 3
	if dE == gP {
		goto s
	}
	dF = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, dF+ba, dF+base.I32_trunc_sat_f64_u(fe), dE)
s:
	*(*int64)(unsafe.Add(a, _consts[155])) = 195
	gR = 0
	*(*float64)(unsafe.Add(a, _consts[154])) = base.F64_convert_i32_u(ba)
	*(*int32)(unsafe.Add(a, _consts[153])) = n
a4:
	fl = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = fl
	*(*int64)(unsafe.Add(a, uint32(c))) = fl
	gS = 0
	gT = *(*int32)(unsafe.Add(a, _consts[152]))
	ff = *(*float64)(unsafe.Add(a, _consts[154]))
	dG = gT<<3 + base.I32_trunc_sat_f64_u(ff)
	dH = 2147483647
	if uint32(dG) < uint32(dH) {
		goto bc
	}
	dI = dH
bd:
	dJ = d + dI
	*(*int32)(unsafe.Add(a, uint32(dJ)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(dJ))) = a6
	gU = 0
	gV = *(*int32)(unsafe.Add(a, _consts[152]))
	dK = gV + 1
	*(*int32)(unsafe.Add(a, _consts[152])) = dK
	aa = dK
	aj = ff
a3:
	dL = a5 + gD
	if cs <= dL {
		ab = aa
		ak = aj
		goto c
	}
	dM = a4 + base.B2i32(Y <= X)
	if dM < dr {
		a4 = dM
		a5 = dL
		dt = aa
		bQ = aj
		goto aY
	}
	ab = aa
	ak = aj
	goto c
aZ:
	a6 = dx
	goto a0
a1:
	a7 = X
	goto a2
r:
	gG = Fn1747(m, J)
	a = m.M
	dB = gG
	goto a7
a5:
	J = base.F64_convert_i32_s(a8)
	goto a6
a9:
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n+7)>>3))+uint32(_consts[132]))))
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(dC<<1)+uint32(_consts[3]))))
	a9 = dC * 12
	u = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[4])))
	gI = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[5])))
	if uint32(gI) <= uint32(u) {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[4]))) = u + Z
	gJ = 0
	gK = *(*int32)(unsafe.Add(a, _consts[6]))
	gL = 254
	*(*uint8)(unsafe.Add(a, uint32(gK+int32(uint32(u)>>4)))) = uint8(gL)
	if Z == gJ {
		C = u
		goto g
	}
	gM = 0
	gN = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, gN+u, gM, Z)
	C = u
	goto g
be:
	gO = Fn1760(m, Z, 0)
	a = m.M
	C = gO
	goto g
ba:
	ba = C
	goto bb
bc:
	dI = dG
	goto bd
m:
	bF = eA - b
	eB = bF + b
	if bF < 2 {
		goto bf
	}
	hg = 0
	bG = *(*int32)(unsafe.Add(a, _consts[0]))
	hq = *(*float64)(unsafe.Add(a, _consts[154]))
	bH = base.I32_trunc_sat_f64_u(hq)
	eC = bG + bH
	w = b + 1
bg:
	bI = w << 3
	eD = eC + bI
	hh = *(*int32)(unsafe.Add(a, uint32(eD)+4))
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	if w <= b {
		bJ = bI
		goto t
	}
	E = bI
	eF = w + -1
bh:
	eG = eC + E
	eH = *(*int32)(unsafe.Add(a, uint32(eG+-8)))
	if eH <= eE {
		bJ = E
		goto t
	}
	eI = bH + E
	eJ = 2147483647
	if uint32(eI) < uint32(eJ) {
		goto bi
	}
	eK = eJ
bj:
	eL = bG + eK
	hi = *(*int32)(unsafe.Add(a, uint32(eG+-4)))
	*(*int32)(unsafe.Add(a, uint32(eL)+4)) = hi
	*(*int32)(unsafe.Add(a, uint32(eL))) = eH
	eM = E + -8
	eN = eF + -1
	if b <= eN {
		E = eM
		eF = eN
		goto bh
	}
	bJ = eM
t:
	eO = bJ + bH
	eP = 2147483647
	if uint32(eO) < uint32(eP) {
		goto bk
	}
	eQ = eP
bl:
	eR = bG + eQ
	*(*int32)(unsafe.Add(a, uint32(eR)+4)) = hh
	*(*int32)(unsafe.Add(a, uint32(eR))) = eE
	eS = w + 1
	if eS < w {
		goto bm
	}
	bK = eS
bn:
	if bK < eB {
		w = bK
		goto bg
	}
bf:
	if bF < 1 {
		bN = b
		goto bo
	}
	hj = 0
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	hr = *(*float64)(unsafe.Add(a, _consts[154]))
	af = base.I32_trunc_sat_f64_u(hr)
	eT = ae + af
	ag = ae + (af + b<<3)
	x = b
	eU = b
bp:
	bL = x << 3
	bM = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	eV = *(*int32)(unsafe.Add(a, uint32(ag)))
	if x <= b {
		goto u
	}
	eW = *(*int32)(unsafe.Add(a, uint32(eT+bL+-4)))
	if eW+1 < eV {
		goto u
	}
	if bM <= eW {
		ah = x
		goto v
	}
	eX = bL + -8
	hk = *(*int32)(unsafe.Add(a, uint32(eT+eX)))
	eY = eX + af
	eZ = 2147483647
	if uint32(eY) < uint32(eZ) {
		goto bq
	}
	e0 = eZ
br:
	e1 = ae + e0
	*(*int32)(unsafe.Add(a, uint32(e1)+4)) = bM
	*(*int32)(unsafe.Add(a, uint32(e1))) = hk
	ah = x
v:
	e6 = eU + 1
	if e6 < eB {
		ag = ag + 8
		x = ah
		eU = e6
		goto bp
	}
	bN = ah
bo:
	*(*int32)(unsafe.Add(a, _consts[152])) = bN
	e7 = bN - b
	goto O
bs:
	eA = ad
	goto m
d:
	*(*int32)(unsafe.Add(a, _consts[151])) = bp
	ez = bd + 1
	if ez < bd {
		goto bt
	}
	bE = ez
bu:
	if bE < q {
		dS = d9 + 1
		bc = bp
		bd = bE
		be = ad
		goto ak
	}
	goto bs
at:
	gY = 0
	gZ = *(*int32)(unsafe.Add(a, _consts[152]))
	eo = (gZ + 1) << 3
	bB = *(*int32)(unsafe.Add(a, _consts[153]))
	if eo <= bB {
		goto bv
	}
	if bB != 0 {
		goto bw
	}
	K = float64(4096)
bx:
	if base.F64_gt(K, float64(-2.147483649e+09)) == 0 {
		goto w
	}
	if base.F64_lt(K, float64(2.147483648e+09)) == 0 {
		goto w
	}
	ep = base.I32_trunc_sat_f64_s(K)
by:
	o = ep
bz:
	if o < eo {
		o = o << 1
		goto bz
	}
	if uint32(o) < 8193 {
		goto bA
	}
	g1 = Fn1760(m, o, 0)
	a = m.M
	D = g1
h:
	er = 2147483647
	if uint32(D) < uint32(er) {
		goto bB
	}
	bD = er
bC:
	fg = *(*float64)(unsafe.Add(a, _consts[154]))
	if base.F64_eq(fg, float64(0)) != 0 {
		goto x
	}
	g9 = 0
	ha = *(*int32)(unsafe.Add(a, _consts[152]))
	es = ha << 3
	if es == g9 {
		goto x
	}
	et = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, et+bD, et+base.I32_trunc_sat_f64_u(fg), es)
x:
	*(*int64)(unsafe.Add(a, _consts[155])) = 195
	hb = 0
	*(*float64)(unsafe.Add(a, _consts[154])) = base.F64_convert_i32_u(bD)
	*(*int32)(unsafe.Add(a, _consts[153])) = o
bv:
	fm = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = fm
	*(*int64)(unsafe.Add(a, uint32(c))) = fm
	hc = 0
	hd = *(*int32)(unsafe.Add(a, _consts[152]))
	hp = *(*float64)(unsafe.Add(a, _consts[154]))
	eu = hd<<3 + base.I32_trunc_sat_f64_u(hp)
	ev = 2147483647
	if uint32(eu) < uint32(ev) {
		goto bD
	}
	ew = ev
bE:
	ex = d + ew
	*(*int32)(unsafe.Add(a, uint32(ex)+4)) = d9
	*(*int32)(unsafe.Add(a, uint32(ex))) = d8
	he = 0
	hf = *(*int32)(unsafe.Add(a, _consts[152]))
	ey = hf + 1
	*(*int32)(unsafe.Add(a, _consts[152])) = ey
	ad = ey
	goto d
w:
	g0 = Fn1747(m, K)
	a = m.M
	ep = g0
	goto by
bw:
	K = base.F64_convert_i32_s(bB)
	goto bx
bA:
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o+7)>>3))+uint32(_consts[132]))))
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(eq<<1)+uint32(_consts[3]))))
	bC = eq * 12
	v = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[4])))
	g2 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[5])))
	if uint32(g2) <= uint32(v) {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[4]))) = v + ac
	g3 = 0
	g4 = *(*int32)(unsafe.Add(a, _consts[6]))
	g5 = 254
	*(*uint8)(unsafe.Add(a, uint32(g4+int32(uint32(v)>>4)))) = uint8(g5)
	if ac == g3 {
		D = v
		goto h
	}
	g6 = 0
	g7 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, g7+v, g6, ac)
	D = v
	goto h
bF:
	g8 = Fn1760(m, ac, 0)
	a = m.M
	D = g8
	goto h
bB:
	bD = D
	goto bC
bD:
	ew = eu
	goto bE
bt:
	bE = 2147483647
	goto bu
bi:
	eK = eI
	goto bj
bk:
	eQ = eO
	goto bl
bm:
	bK = 2147483647
	goto bn
u:
	e2 = bL + af
	e3 = 2147483647
	if uint32(e2) < uint32(e3) {
		goto bG
	}
	e4 = e3
bH:
	e5 = ae + e4
	*(*int32)(unsafe.Add(a, uint32(e5)+4)) = bM
	*(*int32)(unsafe.Add(a, uint32(e5))) = eV
	ah = x + 1
	goto v
bq:
	e0 = eY
	goto br
bG:
	e4 = e2
	goto bH
}
func Fn1163(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var I, b, J, K, L, l, N, O, P, g, Q, R, S, T, s, t int32
	var U, V, n, W, X, Y, h, Z, aa, ab, ac, u, v, ad, ae, af int32
	var ag, ah, ai, aj, w, x, ak, al, am, i, an, ao, ap, j, aq, ar int32
	var as, k, at, au, av, aw int32
	var f, ax, ay, y, az, aA, o, aB, aC, aD, aE, aF, aG, aH, aI, c int64
	var aJ, aK, aL, aM, aN, aO, aP, aQ, z, aR, aS, p, aT, aU, aV, aW int64
	var aX, aY, aZ, a0, d, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb int64
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, e, bn, bo, bp, bq int64
	var br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE int64
	var A, B, C, D, q, bF, E, F, G, H, r, bG, bH float64
	_, _, _ = ao, ar, au
	I = m.G0
	b = I - 2784
	m.G0 = b
	if 33030144 <= uint32(b+688) {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(J-(b+688)) < 131073 {
		goto g
	}
	Fn390(m, b+688)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
g:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = f
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch L + -11 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	case 20:
		goto n
	}
	bb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = be
	Fn1867(m, b+656, b+128, 38392, 1287048)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bg
	ah = *(*int32)(unsafe.Add(a, uint32(b)+664))
	if ah == 6 {
		goto o
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bm
	Fn1158(m, b+608, b+112, b+96, b+80)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
h:
	br = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bs
b:
	m.G0 = b + 2784
	return
a:
	return
i:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bE
	goto b
c:
	bz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bC
	Fn736(m, b+672, b+160, b+144)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto i
j:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(l0))) = by
	goto b
d:
	bt = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bw
	Fn504(m, b+672, b+368, b+352)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto j
p:
	as = m.G0
	k = as - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 33561408
	*(*int32)(unsafe.Add(a, uint32(k))) = 33561770
	at = *(*int32)(unsafe.Add(a, _consts[156]))
	au = Fn1732(m, at, 33561788, k)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ap = m.G0
	j = ap - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 33561408
	*(*int32)(unsafe.Add(a, uint32(j))) = 33561770
	aq = *(*int32)(unsafe.Add(a, _consts[156]))
	ar = Fn1732(m, aq, 33561788, j)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	am = m.G0
	i = am - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 33561408
	*(*int32)(unsafe.Add(a, uint32(i))) = 33561770
	an = *(*int32)(unsafe.Add(a, _consts[156]))
	ao = Fn1732(m, an, 33561788, i)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ba
	Fn555(m, l0, b+576, b+560)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
m:
	aP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aQ
	Fn993(m, b+592, b+544)
	a = m.M
	z = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if 1 < uint64(z+-1) {
		goto s
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+592))
	F = float64(0)
	if base.F64_gt(E, F)|base.F64_lt(E, F) == 1 {
		goto k
	}
	goto d
l:
	ax = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ay
	Fn993(m, b+624, b+336)
	a = m.M
	y = *(*int64)(unsafe.Add(a, uint32(b)+632))
	if 1 < uint64(y+-1) {
		goto t
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+624))
	B = float64(0)
	if base.F64_gt(A, B)|base.F64_lt(A, B) != 1 {
		goto c
	}
u:
	aB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aC
	Fn1867(m, b+640, b+304, 38392, 1286904)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+648))
	if R == 6 {
		goto v
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aI
	Fn1158(m, b+608, b+288, b+272, b+256)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
w:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aO
	goto i
t:
	if y == 0 {
		goto c
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aA
	l = b + 320
	o = *(*int64)(unsafe.Add(a, uint32(l)+8))
	if o != 1 {
		goto x
	}
	C = *(*float64)(unsafe.Add(a, uint32(l)))
	D = float64(0)
	g = base.F64_gt(C, D) | base.F64_lt(C, D)
e:
	if g == 0 {
		goto c
	}
	goto u
x:
	q = *(*float64)(unsafe.Add(a, uint32(l)))
	if o&-129 == 67 {
		N = 0
		O = *(*int32)(unsafe.Add(a, _consts[0]))
		P = *(*int32)(unsafe.Add(a, uint32(O+base.I32_trunc_sat_f64_u(q))))
		g = base.B2i32(P != N)
		goto e
	}
	if o == 4 {
		g = base.F64_ne(q, float64(0))
		goto e
	}
	g = base.B2i32(base.I32_trunc_sat_f64_u(q) != 0)
	goto e
v:
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	bF = *(*float64)(unsafe.Add(a, uint32(b)+640))
	s = base.I32_trunc_sat_f64_u(bF)
	t = *(*int32)(unsafe.Add(a, uint32(T+s)))
	if 1274 <= uint32(t) {
		goto r
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = c
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	U = *(*int32)(unsafe.Add(a, uint32(t<<2)+uint32(_consts[157])))
	m.T0[U].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+608, base.I64_extend_i32_u(s)|4294967296, b+240, b+224, b+208, b+192, b+176)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto w
k:
	aT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aU
	Fn1867(m, b+640, b+512, 38392, 1286976)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+648))
	if aa == 6 {
		goto y
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a0
	Fn1158(m, b+608, b+496, b+480, b+464)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
z:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = a6
	goto j
s:
	if z == 0 {
		goto d
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aS
	n = b + 528
	p = *(*int64)(unsafe.Add(a, uint32(n)+8))
	if p != 1 {
		goto A
	}
	G = *(*float64)(unsafe.Add(a, uint32(n)))
	H = float64(0)
	h = base.F64_gt(G, H) | base.F64_lt(G, H)
f:
	if h == 0 {
		goto d
	}
	goto k
A:
	r = *(*float64)(unsafe.Add(a, uint32(n)))
	if p&-129 == 67 {
		W = 0
		X = *(*int32)(unsafe.Add(a, _consts[0]))
		Y = *(*int32)(unsafe.Add(a, uint32(X+base.I32_trunc_sat_f64_u(r))))
		h = base.B2i32(Y != W)
		goto f
	}
	if p == 4 {
		h = base.F64_ne(r, float64(0))
		goto f
	}
	h = base.B2i32(base.I32_trunc_sat_f64_u(r) != 0)
	goto f
y:
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	bG = *(*float64)(unsafe.Add(a, uint32(b)+640))
	u = base.I32_trunc_sat_f64_u(bG)
	v = *(*int32)(unsafe.Add(a, uint32(ac+u)))
	if 1274 <= uint32(v) {
		goto q
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = d
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	ad = *(*int32)(unsafe.Add(a, uint32(v<<2)+uint32(_consts[157])))
	m.T0[ad].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+608, base.I64_extend_i32_u(u)|4294967296, b+448, b+432, b+416, b+400, b+384)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto z
o:
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	bH = *(*float64)(unsafe.Add(a, uint32(b)+656))
	w = base.I32_trunc_sat_f64_u(bH)
	x = *(*int32)(unsafe.Add(a, uint32(aj+w)))
	if 1274 <= uint32(x) {
		goto p
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = e
	bn = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	ak = *(*int32)(unsafe.Add(a, uint32(x<<2)+uint32(_consts[157])))
	m.T0[ak].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+608, base.I64_extend_i32_u(w)|4294967296, b+64, b+48, b+32, b+16, b)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn1846(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b0, b, g, h, w, b1, b2, b3, b4, e, c, o, aD, aE, b5, i int32
	var p, b6, b7, b8, P, b9, aF, Q, x, ca, cb, aG, cc, cd, ce, cf int32
	var aH, aI, R, y, cg, ch, ci, aJ, cj, j, q, ck, cl, cm, S, cn int32
	var aK, T, z, co, cp, aL, cq, cr, cs, ct, r, cu, aM, aN, aO, aP int32
	var aQ, aR, aS, aT, cv, k, s, cw, cx, cy, U, cz, aU, V, A, cA int32
	var cB, aV, cC, cD, cE, cF, aW, aX, W, B, cG, cH, cI, aY, cJ, l int32
	var t, cK, cL, cM, X, cN, aZ, Y, C, cO, cP, a0, cQ, cR, cS, cT int32
	var d, f, a1, a2, a3, Z, aa, a4, D, E, F, cU, a5, cV, a6, cW int32
	var cX, ab, ac, a7, ad, ae, a8, cY, a9, ba, bb, cZ, bc, af, ag, G int32
	var ah, H, c0, bd, c1, be, c2, c3, ai, aj, bf, bg, ak, al, bh, c4 int32
	var bi, bj, c5, u, c6, I, n, c7, c8, c9, da, db, dc, bk, am, dd int32
	var de, bl, bm, J, df, dg, dh, an, bn, di, ao, dj int32
	var dk, dl float64
	var ap, bo, dm, dn, bp, aq, do, dp, bq, br, ar, bs, as, bt, bu, K int64
	var bv, bw, bx, dq, dr, ds, by, at, dt, du, bz, bA, au, bB, av, bC int64
	var bD, L, bE, bF, bG, dv, dw, dx, bH, aw, dy, dz, bI, bJ, ax, bK int64
	var ay, bL, bM, N, bN, bO, bP, dA, dB, dC, bQ, az, dD, dE, bR, bS int64
	var aA, bT, aB, bU, bV, O, bW, bX, bY, dF, aC, v, bZ, dG, dH, dI int64
	var dJ, dK, dL, dM, dN, dO int64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = b7, cc, cf, cl, cq, ct, cx, cC, cF, cL, cQ, cT, dd
	b0 = m.G0
	b = b0 - 112
	m.G0 = b
	dk = *(*float64)(unsafe.Add(a, uint32(l1)))
	g = base.I32_trunc_sat_f64_u(dk)
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	dl = *(*float64)(unsafe.Add(a, uint32(l2)))
	h = base.I32_trunc_sat_f64_u(dl)
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = h
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ap == 58 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	b2 = *(*int32)(unsafe.Add(a, uint32(w+b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	b4 = *(*int32)(unsafe.Add(a, uint32(w+b3)))
	if 1023 < uint32(b2+b4) {
		goto q
	}
	bo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = h
	e = *(*int32)(unsafe.Add(a, uint32(w+h)))
	c = *(*int32)(unsafe.Add(a, uint32(w+g)))
	o = e + c
	if ap != 195 {
		goto f
	}
	if bo != 195 {
		goto f
	}
	aD = o + 4
	if uint32(aD) < 8193 {
		goto r
	}
	aE = 195
	b5 = m.G0
	i = b5 - 32
	m.G0 = i
	p = aD
g:
	b6 = *(*int32)(unsafe.Add(a, _consts[49]))
	if b6 != 0 {
		goto s
	}
	Fn1762(m)
	a = m.M
	goto g
h:
	m.G0 = b + 112
	return
e:
	dL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dO
	Fn1845(m, l0, b+16, b)
	a = m.M
	goto h
q:
	c6 = 0
	I = int32(*(*uint16)(unsafe.Add(a, _consts[3])))
	n = *(*int32)(unsafe.Add(a, _consts[4]))
	c7 = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(c7) <= uint32(n) {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = n + I
	c8 = *(*int32)(unsafe.Add(a, _consts[6]))
	c9 = -2
	*(*uint8)(unsafe.Add(a, uint32(c8+int32(uint32(n)>>4)))) = uint8(c9)
	if I == 0 {
		bk = n
		goto i
	}
	da = 0
	db = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, db+n, da, I)
	am = n
u:
	dd = 0
	de = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(am+de)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = am
	bl = 58
	bm = int32(*(*uint16)(unsafe.Add(a, _consts[3])))
	J = *(*int32)(unsafe.Add(a, _consts[4]))
	df = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(df) <= uint32(J) {
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = J + bm
	dg = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(dg+int32(uint32(J)>>4)))) = uint8(bl)
	an = J
w:
	bn = 0
	di = *(*int32)(unsafe.Add(a, _consts[0]))
	ao = an + di
	*(*int32)(unsafe.Add(a, uint32(ao))) = bn
	dj = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = bn
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = dj
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_convert_i32_u(an)
	bZ = 58
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bZ
	dG = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dI
	Fn1845(m, b+80, b+48, b+32)
	a = m.M
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l1))) = dK
	goto e
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(u)
	goto h
f:
	aR = o << 1
	aS = aR + 4
	if uint32(aS) < 8193 {
		goto x
	}
	aT = 67
	cv = m.G0
	k = cv - 32
	m.G0 = k
	s = aS
j:
	cw = *(*int32)(unsafe.Add(a, _consts[49]))
	if cw != 0 {
		goto y
	}
	Fn1762(m)
	a = m.M
	goto j
c:
	cu = 0
	aM = *(*int32)(unsafe.Add(a, _consts[0]))
	aN = aM + r
	*(*int32)(unsafe.Add(a, uint32(aN))) = o
	if c == cu {
		goto z
	}
	aO = 4
	base.MemoryCopy(m, aN+aO, aM+g+aO, c)
z:
	if e == 0 {
		goto A
	}
	aP = *(*int32)(unsafe.Add(a, _consts[0]))
	aQ = 4
	base.MemoryCopy(m, aP+r+c+aQ, aP+h+aQ, e)
A:
	v = 195
	u = r
	goto a
r:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o+11)>>3))+uint32(_consts[132]))))
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(aH<<1)+uint32(_consts[3]))))
	R = aH * 12
	y = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[4])))
	cg = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[5])))
	if uint32(cg) <= uint32(y) {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[4]))) = y + aI
	ch = *(*int32)(unsafe.Add(a, _consts[6]))
	ci = 195
	*(*uint8)(unsafe.Add(a, uint32(ch+int32(uint32(y)>>4)))) = uint8(ci)
	r = y
	goto c
C:
	r = aG
	goto c
D:
	cc = 0
	cd = *(*int32)(unsafe.Add(a, _consts[158]))
	*(*int32)(unsafe.Add(a, uint32(i+16))) = cd
	*(*int32)(unsafe.Add(a, uint32(i))) = p
	dq = *(*int64)(unsafe.Add(a, _consts[159]))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = int64(uint64(dq) >> 20)
	ce = *(*int32)(unsafe.Add(a, _consts[156]))
	cf = Fn1732(m, ce, 33561946, i)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.G0 = i + 32
	goto C
E:
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[4]))) = x + aF
	cb = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(cb+int32(uint32(x)>>4)))) = uint8(aE)
	aG = x
	goto k
s:
	b7 = 0
	dm = *(*int64)(unsafe.Add(a, _consts[160]))
	dn = *(*int64)(unsafe.Add(a, _consts[161]))
	bp = dm + dn
	aq = int64(*(*uint32)(unsafe.Add(a, _consts[162])))
	do = *(*int64)(unsafe.Add(a, _consts[163]))
	if do < 51 {
		as = aq
		goto F
	}
	dp = *(*int64)(unsafe.Add(a, _consts[164]))
	bq = dp << 1
	br = 134217728
	if bq < br {
		goto G
	}
	ar = br
H:
	if aq < ar {
		goto I
	}
	bs = aq
J:
	as = bs
F:
	bt = 134217728
	bu = int64(*(*uint32)(unsafe.Add(a, _consts[158])))
	if uint64(bu) < uint64(bt) {
		goto K
	}
	K = 0
L:
	bv = 1048576
	if uint64(bv) < uint64(K) {
		goto M
	}
	bw = bv
N:
	if uint64(K) < uint64(as) {
		goto O
	}
	bx = as
P:
	if bp < bx {
		goto Q
	}
	*(*int64)(unsafe.Add(a, _consts[160])) = 0
	Fn1781(m, bp)
	a = m.M
Q:
	if uint32(p) < 8193 {
		goto R
	}
	b8 = Fn1782(m, p, aE)
	a = m.M
	aG = b8
	goto k
G:
	ar = bq
	goto H
I:
	bs = ar
	goto J
K:
	K = int64(uint64(bt-bu) >> 2)
	goto L
M:
	bw = K
	goto N
O:
	bx = bw
	goto P
R:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(p+7)>>3))+uint32(_consts[132]))))
	b9 = Fn1780(m, P)
	a = m.M
	if b9 == 0 {
		goto D
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(P<<1)+uint32(_consts[3]))))
	Q = P * 12
	x = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[4])))
	ca = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[5])))
	if uint32(ca) <= uint32(x) {
		p = aF
		goto g
	}
	goto E
B:
	aJ = 195
	cj = m.G0
	j = cj - 32
	m.G0 = j
	q = aI
l:
	ck = *(*int32)(unsafe.Add(a, _consts[49]))
	if ck != 0 {
		goto S
	}
	Fn1762(m)
	a = m.M
	goto l
T:
	r = aL
	goto c
U:
	cq = 0
	cr = *(*int32)(unsafe.Add(a, _consts[158]))
	*(*int32)(unsafe.Add(a, uint32(j+16))) = cr
	*(*int32)(unsafe.Add(a, uint32(j))) = q
	dv = *(*int64)(unsafe.Add(a, _consts[159]))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = int64(uint64(dv) >> 20)
	cs = *(*int32)(unsafe.Add(a, _consts[156]))
	ct = Fn1732(m, cs, 33561946, j)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	m.G0 = j + 32
	goto T
V:
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[4]))) = z + aK
	cp = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(cp+int32(uint32(z)>>4)))) = uint8(aJ)
	aL = z
	goto m
S:
	cl = 0
	dr = *(*int64)(unsafe.Add(a, _consts[160]))
	ds = *(*int64)(unsafe.Add(a, _consts[161]))
	by = dr + ds
	at = int64(*(*uint32)(unsafe.Add(a, _consts[162])))
	dt = *(*int64)(unsafe.Add(a, _consts[163]))
	if dt < 51 {
		av = at
		goto W
	}
	du = *(*int64)(unsafe.Add(a, _consts[164]))
	bz = du << 1
	bA = 134217728
	if bz < bA {
		goto X
	}
	au = bA
Y:
	if at < au {
		goto Z
	}
	bB = at
aa:
	av = bB
W:
	bC = 134217728
	bD = int64(*(*uint32)(unsafe.Add(a, _consts[158])))
	if uint64(bD) < uint64(bC) {
		goto ab
	}
	L = 0
ac:
	bE = 1048576
	if uint64(bE) < uint64(L) {
		goto ad
	}
	bF = bE
ae:
	if uint64(L) < uint64(av) {
		goto af
	}
	bG = av
ag:
	if by < bG {
		goto ah
	}
	*(*int64)(unsafe.Add(a, _consts[160])) = 0
	Fn1781(m, by)
	a = m.M
ah:
	if uint32(q) < 8193 {
		goto ai
	}
	cm = Fn1782(m, q, aJ)
	a = m.M
	aL = cm
	goto m
X:
	au = bz
	goto Y
Z:
	bB = au
	goto aa
ab:
	L = int64(uint64(bC-bD) >> 2)
	goto ac
ad:
	bF = L
	goto ae
af:
	bG = bF
	goto ag
ai:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(q+7)>>3))+uint32(_consts[132]))))
	cn = Fn1780(m, S)
	a = m.M
	if cn == 0 {
		goto U
	}
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(S<<1)+uint32(_consts[3]))))
	T = S * 12
	z = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[4])))
	co = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[5])))
	if uint32(co) <= uint32(z) {
		q = aK
		goto l
	}
	goto V
d:
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	a1 = f + d
	*(*int32)(unsafe.Add(a, uint32(a1))) = o
	a2 = a1 + 4
	if ap != 195 {
		goto aj
	}
	if c == 0 {
		goto b
	}
	a3 = c & 3
	if uint32(c) < 4 {
		ac = 0
		goto ak
	}
	Z = d
	aa = g
	a4 = 0
al:
	D = f + Z
	E = 4
	F = f + aa
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(F+E))))
	*(*uint16)(unsafe.Add(a, uint32(D+E))) = uint16(cU)
	a5 = 6
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(F+5))))
	*(*uint16)(unsafe.Add(a, uint32(D+a5))) = uint16(cV)
	a6 = 8
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(F+a5))))
	*(*uint16)(unsafe.Add(a, uint32(D+a6))) = uint16(cW)
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(F+7))))
	*(*uint16)(unsafe.Add(a, uint32(D+10))) = uint16(cX)
	ab = a4 + E
	if c&-4 != ab {
		Z = Z + a6
		aa = aa + E
		a4 = ab
		goto al
	}
	if a3 == 0 {
		goto b
	}
	ac = ab
ak:
	a7 = 4
	ad = ac + g + f + a7
	ae = d + ac<<1 + f + a7
	a8 = a3
am:
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	*(*uint16)(unsafe.Add(a, uint32(ae))) = uint16(cY)
	a9 = a8 + -1
	if a9 != 0 {
		ad = ad + 1
		ae = ae + 2
		a8 = a9
		goto am
	}
b:
	if bo != 195 {
		goto an
	}
	aC = 67
	if e == 0 {
		v = aC
		u = d
		goto a
	}
	bb = e & 3
	cZ = 0
	bc = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(e) < 4 {
		aj = cZ
		goto ao
	}
	af = 0
	ag = f + c<<1
ap:
	G = ag + d
	ah = 4
	H = bc + h + af
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(H+ah))))
	*(*uint16)(unsafe.Add(a, uint32(G+ah))) = uint16(c0)
	bd = 6
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(H+5))))
	*(*uint16)(unsafe.Add(a, uint32(G+bd))) = uint16(c1)
	be = 8
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(H+bd))))
	*(*uint16)(unsafe.Add(a, uint32(G+be))) = uint16(c2)
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(H+7))))
	*(*uint16)(unsafe.Add(a, uint32(G+10))) = uint16(c3)
	ai = af + ah
	if e&-4 != ai {
		af = ai
		ag = ag + be
		goto ap
	}
	if bb == 0 {
		v = aC
		u = d
		goto a
	}
	aj = ai
ao:
	bf = 1
	bg = 4
	ak = d + aj<<(uint(bf)%32) + c<<(uint(bf)%32) + f + bg
	al = aj + h + bc + bg
	bh = bb
aq:
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	*(*uint16)(unsafe.Add(a, uint32(ak))) = uint16(c4)
	bi = bh + -1
	if bi != 0 {
		ak = ak + 2
		al = al + 1
		bh = bi
		goto aq
	}
	v = aC
	u = d
	goto a
x:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aR+11)>>3))+uint32(_consts[132]))))
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(aW<<1)+uint32(_consts[3]))))
	W = aW * 12
	B = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[4])))
	cG = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[5])))
	if uint32(cG) <= uint32(B) {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[4]))) = B + aX
	cH = *(*int32)(unsafe.Add(a, _consts[6]))
	cI = 67
	*(*uint8)(unsafe.Add(a, uint32(cH+int32(uint32(B)>>4)))) = uint8(cI)
	d = B
	goto d
as:
	d = aV
	goto d
at:
	cC = 0
	cD = *(*int32)(unsafe.Add(a, _consts[158]))
	*(*int32)(unsafe.Add(a, uint32(k+16))) = cD
	*(*int32)(unsafe.Add(a, uint32(k))) = s
	dA = *(*int64)(unsafe.Add(a, _consts[159]))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = int64(uint64(dA) >> 20)
	cE = *(*int32)(unsafe.Add(a, _consts[156]))
	cF = Fn1732(m, cE, 33561946, k)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.G0 = k + 32
	goto as
au:
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[4]))) = A + aU
	cB = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(cB+int32(uint32(A)>>4)))) = uint8(aT)
	aV = A
	goto n
y:
	cx = 0
	dw = *(*int64)(unsafe.Add(a, _consts[160]))
	dx = *(*int64)(unsafe.Add(a, _consts[161]))
	bH = dw + dx
	aw = int64(*(*uint32)(unsafe.Add(a, _consts[162])))
	dy = *(*int64)(unsafe.Add(a, _consts[163]))
	if dy < 51 {
		ay = aw
		goto av
	}
	dz = *(*int64)(unsafe.Add(a, _consts[164]))
	bI = dz << 1
	bJ = 134217728
	if bI < bJ {
		goto aw
	}
	ax = bJ
ax:
	if aw < ax {
		goto ay
	}
	bK = aw
az:
	ay = bK
av:
	bL = 134217728
	bM = int64(*(*uint32)(unsafe.Add(a, _consts[158])))
	if uint64(bM) < uint64(bL) {
		goto aA
	}
	N = 0
aB:
	bN = 1048576
	if uint64(bN) < uint64(N) {
		goto aC
	}
	bO = bN
aD:
	if uint64(N) < uint64(ay) {
		goto aE
	}
	bP = ay
aF:
	if bH < bP {
		goto aG
	}
	*(*int64)(unsafe.Add(a, _consts[160])) = 0
	Fn1781(m, bH)
	a = m.M
aG:
	if uint32(s) < 8193 {
		goto aH
	}
	cy = Fn1782(m, s, aT)
	a = m.M
	aV = cy
	goto n
aw:
	ax = bI
	goto ax
ay:
	bK = ax
	goto az
aA:
	N = int64(uint64(bL-bM) >> 2)
	goto aB
aC:
	bO = N
	goto aD
aE:
	bP = bO
	goto aF
aH:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(s+7)>>3))+uint32(_consts[132]))))
	cz = Fn1780(m, U)
	a = m.M
	if cz == 0 {
		goto at
	}
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(U<<1)+uint32(_consts[3]))))
	V = U * 12
	A = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[4])))
	cA = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[5])))
	if uint32(cA) <= uint32(A) {
		s = aU
		goto j
	}
	goto au
ar:
	aY = 67
	cJ = m.G0
	l = cJ - 32
	m.G0 = l
	t = aX
o:
	cK = *(*int32)(unsafe.Add(a, _consts[49]))
	if cK != 0 {
		goto aI
	}
	Fn1762(m)
	a = m.M
	goto o
aJ:
	d = a0
	goto d
aK:
	cQ = 0
	cR = *(*int32)(unsafe.Add(a, _consts[158]))
	*(*int32)(unsafe.Add(a, uint32(l+16))) = cR
	*(*int32)(unsafe.Add(a, uint32(l))) = t
	dF = *(*int64)(unsafe.Add(a, _consts[159]))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = int64(uint64(dF) >> 20)
	cS = *(*int32)(unsafe.Add(a, _consts[156]))
	cT = Fn1732(m, cS, 33561946, l)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.G0 = l + 32
	goto aJ
aL:
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[4]))) = C + aZ
	cP = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(cP+int32(uint32(C)>>4)))) = uint8(aY)
	a0 = C
	goto p
aI:
	cL = 0
	dB = *(*int64)(unsafe.Add(a, _consts[160]))
	dC = *(*int64)(unsafe.Add(a, _consts[161]))
	bQ = dB + dC
	az = int64(*(*uint32)(unsafe.Add(a, _consts[162])))
	dD = *(*int64)(unsafe.Add(a, _consts[163]))
	if dD < 51 {
		aB = az
		goto aM
	}
	dE = *(*int64)(unsafe.Add(a, _consts[164]))
	bR = dE << 1
	bS = 134217728
	if bR < bS {
		goto aN
	}
	aA = bS
aO:
	if az < aA {
		goto aP
	}
	bT = az
aQ:
	aB = bT
aM:
	bU = 134217728
	bV = int64(*(*uint32)(unsafe.Add(a, _consts[158])))
	if uint64(bV) < uint64(bU) {
		goto aR
	}
	O = 0
aS:
	bW = 1048576
	if uint64(bW) < uint64(O) {
		goto aT
	}
	bX = bW
aU:
	if uint64(O) < uint64(aB) {
		goto aV
	}
	bY = aB
aW:
	if bQ < bY {
		goto aX
	}
	*(*int64)(unsafe.Add(a, _consts[160])) = 0
	Fn1781(m, bQ)
	a = m.M
aX:
	if uint32(t) < 8193 {
		goto aY
	}
	cM = Fn1782(m, t, aY)
	a = m.M
	a0 = cM
	goto p
aN:
	aA = bR
	goto aO
aP:
	bT = aA
	goto aQ
aR:
	O = int64(uint64(bU-bV) >> 2)
	goto aS
aT:
	bX = O
	goto aU
aV:
	bY = bX
	goto aW
aY:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(t+7)>>3))+uint32(_consts[132]))))
	cN = Fn1780(m, X)
	a = m.M
	if cN == 0 {
		goto aK
	}
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(X<<1)+uint32(_consts[3]))))
	Y = X * 12
	C = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[4])))
	cO = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[5])))
	if uint32(cO) <= uint32(C) {
		t = aZ
		goto o
	}
	goto aL
aj:
	ba = c << 1
	if ba == 0 {
		goto b
	}
	base.MemoryCopy(m, a2, f+g+4, ba)
	goto b
an:
	bj = e << 1
	if bj == 0 {
		goto aZ
	}
	c5 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, a2+c<<1, c5+h+4, bj)
aZ:
	v = 67
	u = d
	goto a
i:
	am = bk
	goto u
t:
	dc = Fn1760(m, I, c6)
	a = m.M
	bk = dc
	goto i
v:
	dh = Fn1760(m, bm, bl)
	a = m.M
	an = dh
	goto w
}
func Fn1907(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) {
	a := m.M
	var dW, b, bq, br, bs, bt, bu, bv, u, ap, bw, v, aq, bx, by, bz int32
	var bA, bB, bC, bD, bE, bF, bG, bH, R, bI, bJ, w, bK, bL int32
	var bM, x, y, h, bN, S, bO, o, bP, bQ, bR, bS, ar, as, dX, dY int64
	var at, au, bT, bU, av, aw, dZ, d0, bV, z, e, p, ax, i, bW, d int64
	var bX, A, B, bY, bZ, T, b0, b1, b2, b3, b4, ay, d1, az, C, b5 int64
	var b6, U, b7, b8, b9, ca, cb, d2, d3, D, cc, E, cd, ce, V, cf int64
	var cg, ch, ci, cj, aA, d4, aB, F, ck, cl, W, cm, cn, co, cp, cq int64
	var d5, d6, G, cr, H, cs, ct, X, cu, cv, cw, cx, cy, aC, d7, aD int64
	var I, cz, cA, Y, cB, cC, cD, cE, cF, d8, d9, J, cG, K, cH, cI int64
	var Z, cJ, cK, cL, cM, cN, aE, ea, aF, L, cO, cP, aa, cQ, cR, cS int64
	var cT, cU, eb, ec, N, cV, O, cW, cX, ab, cY, cZ, c0, c1, c2, aG int64
	var ed, aH, P, c3, c4, ac, c5, c6, c7, c8, c9, da, db, c, ad, aI int64
	var ee, ef, dc, dd, j, de, df, dg, q, k, dh, aJ, di, dj, aK, aL int64
	var dk, dl, aM, aN, dm, aO, dn, do, dp, dq, dr, aP, ds, dt, aQ, aR int64
	var du, dv, aS, aT, dw, aU, aV, dx, ae, dy, af, dz, ag, aW, ah, ai int64
	var aX, aY, dA, aZ, a0, a1, a2, dB, a3, a4, dC, a5, a6, a7, a8, dD int64
	var dE, a9, Q, l, n, ba, aj, bb, dF, bc, bd, be, dG, bf, dH, dI int64
	var ak, r, bg, al, bh, dJ, bi, bj, bk, dK, bl, bm, dL, s, t, am int64
	var an, dM, dN, dO, dP, dQ, dR, bn, ao, dS, bo, bp, eg, eh, dT, dU int64
	var dV, f, g int64
	dW = m.G0
	b = dW - 208
	m.G0 = b
	bM = 281474976710655
	x = l4 & bM
	y = l2 & bM
	h = (l4 ^ l2) & int64(-9223372036854775807-1)
	bN = 48
	bq = 32767
	br = base.I32_wrap_i64(int64(uint64(l4)>>(uint(bN)%64))) & bq
	bs = base.I32_wrap_i64(int64(uint64(l2)>>(uint(bN)%64))) & bq
	if uint32(bs+-32767) < 4294934530 {
		goto g
	}
	if 4294934530 <= uint32(br+-32767) {
		z = l1
		e = l3
		p = x
		ax = y
		aq = 0
		goto b
	}
g:
	S = l2 & 9223372036854775807
	bO = 9223090561878065152
	if S == bO {
		goto h
	}
	bt = base.B2i32(uint64(S) < uint64(bO))
i:
	if bt != 0 {
		goto j
	}
	f = l1
	g = l2 | 140737488355328
a:
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	m.G0 = b + 208
	return
b:
	bx = b + 160
	i = p | 281474976710656
	bW = i << 15
	d = int64(uint64(e)>>49) | bW
	bX = 0
	A = 8432131806905394308 - d
	B = 32
	bY = int64(uint64(A) >> (uint(B) % 64))
	bZ = int64(uint64(d) >> (uint(B) % 64))
	T = 4294967295
	b0 = A & T
	b1 = d & T
	b2 = b0 * b1
	b3 = int64(uint64(b2)>>(uint(B)%64)) + b0*bZ
	b4 = b3&T + bY*b1
	*(*int64)(unsafe.Add(a, uint32(bx)+8)) = bX*d + bX*A + bY*bZ + int64(uint64(b3)>>(uint(B)%64)) + int64(uint64(b4)>>(uint(B)%64))
	*(*int64)(unsafe.Add(a, uint32(bx))) = b4<<(uint(B)%64) | b2&T
	by = b + 144
	ay = 0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+168))
	az = ay - d1
	C = 32
	b5 = int64(uint64(A) >> (uint(C) % 64))
	b6 = int64(uint64(az) >> (uint(C) % 64))
	U = 4294967295
	b7 = A & U
	b8 = az & U
	b9 = b7 * b8
	ca = int64(uint64(b9)>>(uint(C)%64)) + b7*b6
	cb = ca&U + b5*b8
	*(*int64)(unsafe.Add(a, uint32(by)+8)) = ay*az + ay*A + b5*b6 + int64(uint64(ca)>>(uint(C)%64)) + int64(uint64(cb)>>(uint(C)%64))
	*(*int64)(unsafe.Add(a, uint32(by))) = cb<<(uint(C)%64) | b9&U
	bz = b + 128
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+152))
	D = int64(uint64(d2)>>63) | d3<<1
	cc = 0
	E = 32
	cd = int64(uint64(d) >> (uint(E) % 64))
	ce = int64(uint64(D) >> (uint(E) % 64))
	V = 4294967295
	cf = d & V
	cg = D & V
	ch = cf * cg
	ci = int64(uint64(ch)>>(uint(E)%64)) + cf*ce
	cj = ci&V + cd*cg
	*(*int64)(unsafe.Add(a, uint32(bz)+8)) = cc*D + cc*d + cd*ce + int64(uint64(ci)>>(uint(E)%64)) + int64(uint64(cj)>>(uint(E)%64))
	*(*int64)(unsafe.Add(a, uint32(bz))) = cj<<(uint(E)%64) | ch&V
	bA = b + 112
	aA = 0
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	aB = aA - d4
	F = 32
	ck = int64(uint64(aB) >> (uint(F) % 64))
	cl = int64(uint64(D) >> (uint(F) % 64))
	W = 4294967295
	cm = aB & W
	cn = D & W
	co = cm * cn
	cp = int64(uint64(co)>>(uint(F)%64)) + cm*cl
	cq = cp&W + ck*cn
	*(*int64)(unsafe.Add(a, uint32(bA)+8)) = aA*D + aA*aB + ck*cl + int64(uint64(cp)>>(uint(F)%64)) + int64(uint64(cq)>>(uint(F)%64))
	*(*int64)(unsafe.Add(a, uint32(bA))) = cq<<(uint(F)%64) | co&W
	bB = b + 96
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	G = int64(uint64(d5)>>63) | d6<<1
	cr = 0
	H = 32
	cs = int64(uint64(d) >> (uint(H) % 64))
	ct = int64(uint64(G) >> (uint(H) % 64))
	X = 4294967295
	cu = d & X
	cv = G & X
	cw = cu * cv
	cx = int64(uint64(cw)>>(uint(H)%64)) + cu*ct
	cy = cx&X + cs*cv
	*(*int64)(unsafe.Add(a, uint32(bB)+8)) = cr*G + cr*d + cs*ct + int64(uint64(cx)>>(uint(H)%64)) + int64(uint64(cy)>>(uint(H)%64))
	*(*int64)(unsafe.Add(a, uint32(bB))) = cy<<(uint(H)%64) | cw&X
	bC = b + 80
	aC = 0
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	aD = aC - d7
	I = 32
	cz = int64(uint64(aD) >> (uint(I) % 64))
	cA = int64(uint64(G) >> (uint(I) % 64))
	Y = 4294967295
	cB = aD & Y
	cC = G & Y
	cD = cB * cC
	cE = int64(uint64(cD)>>(uint(I)%64)) + cB*cA
	cF = cE&Y + cz*cC
	*(*int64)(unsafe.Add(a, uint32(bC)+8)) = aC*G + aC*aD + cz*cA + int64(uint64(cE)>>(uint(I)%64)) + int64(uint64(cF)>>(uint(I)%64))
	*(*int64)(unsafe.Add(a, uint32(bC))) = cF<<(uint(I)%64) | cD&Y
	bD = b + 64
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	J = int64(uint64(d8)>>63) | d9<<1
	cG = 0
	K = 32
	cH = int64(uint64(d) >> (uint(K) % 64))
	cI = int64(uint64(J) >> (uint(K) % 64))
	Z = 4294967295
	cJ = d & Z
	cK = J & Z
	cL = cJ * cK
	cM = int64(uint64(cL)>>(uint(K)%64)) + cJ*cI
	cN = cM&Z + cH*cK
	*(*int64)(unsafe.Add(a, uint32(bD)+8)) = cG*J + cG*d + cH*cI + int64(uint64(cM)>>(uint(K)%64)) + int64(uint64(cN)>>(uint(K)%64))
	*(*int64)(unsafe.Add(a, uint32(bD))) = cN<<(uint(K)%64) | cL&Z
	bE = b + 48
	aE = 0
	ea = *(*int64)(unsafe.Add(a, uint32(b)+72))
	aF = aE - ea
	L = 32
	cO = int64(uint64(aF) >> (uint(L) % 64))
	cP = int64(uint64(J) >> (uint(L) % 64))
	aa = 4294967295
	cQ = aF & aa
	cR = J & aa
	cS = cQ * cR
	cT = int64(uint64(cS)>>(uint(L)%64)) + cQ*cP
	cU = cT&aa + cO*cR
	*(*int64)(unsafe.Add(a, uint32(bE)+8)) = aE*J + aE*aF + cO*cP + int64(uint64(cT)>>(uint(L)%64)) + int64(uint64(cU)>>(uint(L)%64))
	*(*int64)(unsafe.Add(a, uint32(bE))) = cU<<(uint(L)%64) | cS&aa
	bF = b + 32
	eb = *(*int64)(unsafe.Add(a, uint32(b)+48))
	ec = *(*int64)(unsafe.Add(a, uint32(b)+56))
	N = int64(uint64(eb)>>63) | ec<<1
	cV = 0
	O = 32
	cW = int64(uint64(d) >> (uint(O) % 64))
	cX = int64(uint64(N) >> (uint(O) % 64))
	ab = 4294967295
	cY = d & ab
	cZ = N & ab
	c0 = cY * cZ
	c1 = int64(uint64(c0)>>(uint(O)%64)) + cY*cX
	c2 = c1&ab + cW*cZ
	*(*int64)(unsafe.Add(a, uint32(bF)+8)) = cV*N + cV*d + cW*cX + int64(uint64(c1)>>(uint(O)%64)) + int64(uint64(c2)>>(uint(O)%64))
	*(*int64)(unsafe.Add(a, uint32(bF))) = c2<<(uint(O)%64) | c0&ab
	bG = b + 16
	aG = 0
	ed = *(*int64)(unsafe.Add(a, uint32(b)+40))
	aH = aG - ed
	P = 32
	c3 = int64(uint64(aH) >> (uint(P) % 64))
	c4 = int64(uint64(N) >> (uint(P) % 64))
	ac = 4294967295
	c5 = aH & ac
	c6 = N & ac
	c7 = c5 * c6
	c8 = int64(uint64(c7)>>(uint(P)%64)) + c5*c4
	c9 = c8&ac + c3*c6
	*(*int64)(unsafe.Add(a, uint32(bG)+8)) = aG*N + aG*aH + c3*c4 + int64(uint64(c8)>>(uint(P)%64)) + int64(uint64(c9)>>(uint(P)%64))
	*(*int64)(unsafe.Add(a, uint32(bG))) = c9<<(uint(P)%64) | c7&ac
	bH = aq + (bs - br)
	da = 2
	db = z << (uint(da) % 64)
	c = 32
	ad = int64(uint64(db) >> (uint(c) % 64))
	aI = 0
	ee = *(*int64)(unsafe.Add(a, uint32(b)+16))
	ef = *(*int64)(unsafe.Add(a, uint32(b)+24))
	dc = -1
	dd = int64(uint64(ee)>>63) | ef<<1 + dc
	j = int64(uint64(dd) >> (uint(c) % 64))
	de = e << 15
	df = int64(uint64(de) >> (uint(c) % 64))
	dg = j * df
	q = 4294967295
	k = dd & q
	dh = d & q
	aJ = dg + k*dh
	di = de & 4294934528
	dj = j * di
	aK = dj + k*df
	aL = aJ + (int64(uint64(aK)>>(uint(c)%64)) | base.I64_extend_i32_u(base.B2i32(uint64(aK) < uint64(dj)))<<(uint(c)%64))
	dk = j * dh
	dl = int64(uint64(bW) >> (uint(c) % 64))
	aM = dk + k*dl
	aN = aL + aM<<(uint(c)%64)
	dm = aK << (uint(c) % 64)
	aO = aN + base.I64_extend_i32_u(base.B2i32(uint64(dm+k*di) < uint64(dm)))
	dn = aI - aO
	do = int64(uint64(dn) >> (uint(c) % 64))
	dp = do * j
	dq = aI - (int64(uint64(aM)>>(uint(c)%64)) | base.I64_extend_i32_u(base.B2i32(uint64(aM) < uint64(dk)))<<(uint(c)%64) + j*dl + (base.I64_extend_i32_u(base.B2i32(uint64(aJ) < uint64(dg))) + base.I64_extend_i32_u(base.B2i32(uint64(aL) < uint64(aJ))) + base.I64_extend_i32_u(base.B2i32(uint64(aN) < uint64(aL))) + base.I64_extend_i32_u(base.B2i32(uint64(aO) < uint64(aN)))) + base.I64_extend_i32_u(base.B2i32(aO != aI)))
	dr = dq & q
	aP = dp + dr*k
	ds = dn & q
	dt = ds * j
	aQ = dt + do*k
	aR = aP + (int64(uint64(aQ)>>(uint(c)%64)) | base.I64_extend_i32_u(base.B2i32(uint64(aQ) < uint64(dt)))<<(uint(c)%64))
	du = dr * j
	dv = int64(uint64(dq) >> (uint(c) % 64))
	aS = du + dv*k
	aT = aR + aS<<(uint(c)%64)
	dw = aQ << (uint(c) % 64)
	aU = aT + base.I64_extend_i32_u(base.B2i32(uint64(dw+ds*k) < uint64(dw)))
	aV = aU + -2
	dx = base.I64_extend_i32_u(base.B2i32(uint64(aP) < uint64(dp))) + base.I64_extend_i32_u(base.B2i32(uint64(aR) < uint64(aP))) + base.I64_extend_i32_u(base.B2i32(uint64(aT) < uint64(aR))) + (int64(uint64(aS)>>(uint(c)%64)) | base.I64_extend_i32_u(base.B2i32(uint64(aS) < uint64(du)))<<(uint(c)%64) + dv*j) + base.I64_extend_i32_u(base.B2i32(uint64(aU) < uint64(aT))) + base.I64_extend_i32_u(base.B2i32(uint64(aV) < uint64(aU))) + dc
	ae = int64(uint64(dx) >> (uint(c) % 64))
	dy = ad * ae
	af = int64(uint64(aV) >> (uint(c) % 64))
	dz = ax << (uint(da) % 64)
	ag = int64(uint64(dz)>>(uint(c)%64)) | 262144
	aW = dy + af*ag
	ah = dx & q
	ai = (int64(uint64(z)>>62) | dz) & q
	aX = aW + ah*ai
	aY = aV & q
	dA = aY * ai
	aZ = dA + af*ad
	a0 = db & 4294967292
	a1 = aZ + ah*a0
	a2 = aX + (base.I64_extend_i32_u(base.B2i32(uint64(aZ) < uint64(dA))) + base.I64_extend_i32_u(base.B2i32(uint64(a1) < uint64(aZ))))
	dB = ah * ag
	a3 = dB + ai*ae
	a4 = a2 + a3<<(uint(c)%64)
	dC = aY * ag
	a5 = dC + af*ai
	a6 = a5 + a0*ae
	a7 = a6 + ah*ad
	a8 = a4 + (int64(uint64(a7)>>(uint(c)%64)) | (base.I64_extend_i32_u(base.B2i32(uint64(a5) < uint64(dC)))+base.I64_extend_i32_u(base.B2i32(uint64(a6) < uint64(a5)))+base.I64_extend_i32_u(base.B2i32(uint64(a7) < uint64(a6))))<<(uint(c)%64))
	dD = aY * ad
	dE = dD + af*a0
	a9 = a1 + (int64(uint64(dE)>>(uint(c)%64)) | base.I64_extend_i32_u(base.B2i32(uint64(dE) < uint64(dD)))<<(uint(c)%64))
	Q = a8 + (base.I64_extend_i32_u(base.B2i32(uint64(a9) < uint64(a1))) + base.I64_extend_i32_u(base.B2i32(uint64(a9+a7<<(uint(c)%64)) < uint64(a9))))
	l = base.I64_extend_i32_u(base.B2i32(uint64(aW) < uint64(dy))) + base.I64_extend_i32_u(base.B2i32(uint64(aX) < uint64(aW))) + ag*ae + base.I64_extend_i32_u(base.B2i32(uint64(a2) < uint64(aX))) + (base.I64_extend_i32_u(base.B2i32(uint64(a3) < uint64(dB)))<<(uint(c)%64) | int64(uint64(a3)>>(uint(c)%64))) + base.I64_extend_i32_u(base.B2i32(uint64(a4) < uint64(a2))) + base.I64_extend_i32_u(base.B2i32(uint64(a8) < uint64(a4))) + base.I64_extend_i32_u(base.B2i32(uint64(Q) < uint64(a8)))
	if 562949953421312 <= uint64(l) {
		goto k
	}
	n = 32
	ba = int64(uint64(Q) >> (uint(n) % 64))
	aj = 4294967295
	bb = e & aj
	dF = ba * bb
	bc = Q & aj
	bd = int64(uint64(e) >> (uint(n) % 64))
	be = dF + bc*bd
	dG = be << (uint(n) % 64)
	bf = dG + bc*bb
	dH = 0
	s = dH - bf
	t = Q
	am = l
	R = bH + -1
	an = z<<49 - (base.I64_extend_i32_u(base.B2i32(uint64(bf) < uint64(dG))) + (int64(uint64(be)>>(uint(n)%64)) | base.I64_extend_i32_u(base.B2i32(uint64(be) < uint64(dF)))<<(uint(n)%64) + (bc*(p&aj) + ba*bd + l&aj*bb)) + (e*int64(uint64(l)>>(uint(n)%64))+Q*int64(uint64(i)>>(uint(n)%64))+ba*p+bd*l)<<(uint(n)%64)) - base.I64_extend_i32_u(base.B2i32(bf != dH))
l:
	if R <= 16383 {
		goto m
	}
	f = 0
	g = h | 9223090561878065152
	goto a
j:
	o = l4 & 9223372036854775807
	bP = 9223090561878065152
	if o == bP {
		goto n
	}
	bu = base.B2i32(uint64(o) < uint64(bP))
o:
	if bu != 0 {
		goto p
	}
	f = l3
	g = l4 | 140737488355328
	goto a
h:
	bt = base.B2i32(l1 == 0)
	goto i
p:
	if l1|(S^9223090561878065152) != 0 {
		goto q
	}
	if base.B2i32(l3|(o^9223090561878065152) == 0) == 0 {
		goto r
	}
	f = 0
	g = 9223231299366420480
	goto a
n:
	bu = base.B2i32(l3 == 0)
	goto o
c:
	f = 0
	g = bV
	goto a
q:
	if l3|(o^9223090561878065152) == 0 {
		bV = h
		goto c
	}
	if l1|S != 0 {
		goto s
	}
	if l3|o == 0 {
		goto t
	}
	bQ = h
u:
	f = 0
	g = bQ
	goto a
r:
	bV = h | 9223090561878065152
	goto c
s:
	if l3|o != 0 {
		goto v
	}
	f = 0
	g = h | 9223090561878065152
	goto a
t:
	bQ = 9223231299366420480
	goto u
v:
	if 281474976710656 <= uint64(S) {
		at = l1
		au = y
		ap = 0
		goto w
	}
	bv = b + 192
	if y != 0 {
		goto x
	}
	bR = base.I64_clz(l1) + 64
y:
	u = (base.I32_wrap_i64(bR) + -15) & 255
	if u <= 63 {
		goto z
	}
	ar = 0
	as = l1 << (uint(base.I64_extend_i32_u(u)) % 64)
d:
	*(*int64)(unsafe.Add(a, uint32(bv))) = ar
	*(*int64)(unsafe.Add(a, uint32(bv)+8)) = as
	dX = *(*int64)(unsafe.Add(a, uint32(b)+200))
	dY = *(*int64)(unsafe.Add(a, uint32(b)+192))
	at = dY
	au = dX
	ap = 1 - u
w:
	if 281474976710656 <= uint64(o) {
		z = at
		e = l3
		p = x
		ax = au
		aq = ap
		goto b
	}
	bw = b + 176
	if x != 0 {
		goto A
	}
	bT = base.I64_clz(l3) + 64
B:
	v = (base.I32_wrap_i64(bT) + -15) & 255
	if v <= 63 {
		goto C
	}
	av = 0
	aw = l3 << (uint(base.I64_extend_i32_u(v)) % 64)
e:
	*(*int64)(unsafe.Add(a, uint32(bw))) = av
	*(*int64)(unsafe.Add(a, uint32(bw)+8)) = aw
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+184))
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	z = at
	e = d0
	p = dZ
	ax = au
	aq = v + ap + -1
	goto b
x:
	bR = base.I64_clz(y)
	goto y
z:
	if u == 0 {
		ar = l1
		as = y
		goto d
	}
	bS = base.I64_extend_i32_u(u)
	ar = l1 << (uint(bS) % 64)
	as = int64(uint64(l1)>>(uint(base.I64_extend_i32_u(0-u))%64)) | y<<(uint(bS)%64)
	goto d
A:
	bT = base.I64_clz(x)
	goto B
C:
	if v == 0 {
		av = l3
		aw = x
		goto e
	}
	bU = base.I64_extend_i32_u(v)
	av = l3 << (uint(bU) % 64)
	aw = int64(uint64(l3)>>(uint(base.I64_extend_i32_u(0-v))%64)) | x<<(uint(bU)%64)
	goto e
k:
	dI = 1
	ak = int64(uint64(Q)>>(uint(dI)%64)) | l<<63
	r = 32
	bg = int64(uint64(ak) >> (uint(r) % 64))
	al = 4294967295
	bh = e & al
	dJ = bg * bh
	bi = ak & al
	bj = int64(uint64(e) >> (uint(r) % 64))
	bk = dJ + bi*bj
	dK = bk << (uint(r) % 64)
	bl = dK + bi*bh
	bm = int64(uint64(l) >> (uint(dI) % 64))
	dL = 0
	s = dL - bl
	t = ak
	am = bm
	R = bH
	an = z<<48 - (base.I64_extend_i32_u(base.B2i32(uint64(bl) < uint64(dK))) | (ak*int64(uint64(i)>>(uint(r)%64))+e*int64(uint64(l)>>33)+bj*bm+bg*p)<<(uint(r)%64) + (int64(uint64(bk)>>(uint(r)%64)) | base.I64_extend_i32_u(base.B2i32(uint64(bk) < uint64(dJ)))<<(uint(r)%64) + (bm&al*bh + bg*bj + bi*(p&al)))) - base.I64_extend_i32_u(base.B2i32(bl != dL))
	goto l
m:
	bI = R + 16383
	if -16383 < R {
		goto D
	}
	if bI != 0 {
		goto E
	}
	dM = 1
	dN = an<<(uint(dM)%64) | int64(uint64(s)>>63)
	if dN == i {
		goto F
	}
	bJ = base.B2i32(uint64(i) < uint64(dN))
G:
	dO = t + base.I64_extend_i32_u(bJ)
	dP = am&281474976710655 + base.I64_extend_i32_u(base.B2i32(uint64(dO) < uint64(t)))
	if uint64(dP) < 281474976710656 {
		goto H
	}
	f = 0
	g = h | 281474976710656
	goto a
I:
	f = 0
	g = h
	goto a
D:
	dT = 1
	dU = an<<(uint(dT)%64) | int64(uint64(s)>>63)
	if dU == i {
		goto J
	}
	bL = base.B2i32(uint64(i) <= uint64(dU))
K:
	dV = t + base.I64_extend_i32_u(bL)
	f = dV
	g = am&281474976710655 | h + base.I64_extend_i32_u(base.B2i32(uint64(dV) < uint64(t))) + base.I64_extend_i32_u(bI)<<48
	goto a
E:
	w = (2 - R) & 127
	if 112 < uint32(w) {
		goto I
	}
	dQ = 1
	dR = an<<(uint(dQ)%64) | int64(uint64(s)>>63)
	if dR == i {
		goto L
	}
	bK = base.B2i32(uint64(i) < uint64(dR))
M:
	bn = t + base.I64_extend_i32_u(bK)
	ao = am + base.I64_extend_i32_u(base.B2i32(uint64(bn) < uint64(t)))
	if w <= 63 {
		goto N
	}
	bo = int64(uint64(ao) >> (uint(base.I64_extend_i32_u(w)) % 64))
	bp = 0
f:
	*(*int64)(unsafe.Add(a, uint32(b))) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bp
	eg = *(*int64)(unsafe.Add(a, uint32(b)+8))
	eh = *(*int64)(unsafe.Add(a, uint32(b)))
	f = eh
	g = eg&281474976710655 | h
	goto a
H:
	f = dO
	g = dP | h
	goto a
F:
	bJ = base.B2i32(uint64(e) < uint64(s<<(uint(dM)%64)))
	goto G
L:
	bK = base.B2i32(uint64(e) < uint64(s<<(uint(dQ)%64)))
	goto M
N:
	if w == 0 {
		bo = bn
		bp = ao
		goto f
	}
	dS = base.I64_extend_i32_u(w)
	bo = ao<<(uint(base.I64_extend_i32_u(0-w))%64) | int64(uint64(bn)>>(uint(dS)%64))
	bp = int64(uint64(ao) >> (uint(dS) % 64))
	goto f
J:
	bL = base.B2i32(uint64(e) <= uint64(s<<(uint(dT)%64)))
	goto K
}
